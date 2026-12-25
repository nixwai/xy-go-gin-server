package admin

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// NewService creates an administrator service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, deps Dependencies) *Service {
	if db == nil {
		return NewServiceWithRepository(NewMemoryRepository(), deps)
	}
	return NewServiceWithRepository(&gormRepository{db: db}, deps)
}

// NewServiceWithRepository creates an administrator service with an explicit repository.
func NewServiceWithRepository(repository Repository, deps Dependencies) *Service {
	return &Service{repository: repository, deps: deps}
}

// SetSessionRevoker completes the circular auth wiring after authentication is constructed.
func (s *Service) SetSessionRevoker(revoker SessionRevoker) {
	s.deps.Sessions = revoker
}

// ListActive returns active administrators used by ownership views.
func (s *Service) ListActive(ctx context.Context) ([]model.Admin, error) {
	result, _, err := s.repository.List(ctx, ListQuery{Page: 1, PageSize: 100})
	if err != nil {
		return nil, err
	}
	items := make([]model.Admin, 0, len(result))
	for _, item := range result {
		if item.IsActive {
			items = append(items, model.Admin{ID: item.ID, Username: item.Username, IsActive: item.IsActive, IsRoot: item.IsRoot, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()})
		}
	}
	return items, nil
}

// FindByID returns an active, non-deleted administrator or nil when absent.
func (s *Service) FindByID(ctx context.Context, id string) (*model.Admin, error) {
	value, err := parseID(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByUsername returns an active, non-deleted administrator or nil when absent.
func (s *Service) FindByUsername(ctx context.Context, username string) (*model.Admin, error) {
	return s.repository.FindByUsername(ctx, username)
}

// ListRoleIDs returns the role identifiers assigned to an administrator.
func (s *Service) ListRoleIDs(ctx context.Context, id string) ([]string, error) {
	value, err := parseID(id)
	if err != nil {
		return []string{}, nil
	}
	ids, err := s.repository.ListRoleIDs(ctx, value)
	if err != nil {
		return nil, err
	}
	return stringifyIDs(ids), nil
}

// ListNonRootIDs returns active, non-deleted administrators that are not root administrators.
func (s *Service) ListNonRootIDs(ctx context.Context) ([]string, error) {
	ids, err := s.repository.ListNonRootIDs(ctx)
	if err != nil {
		return nil, err
	}
	return stringifyIDs(ids), nil
}

// ListAdmins returns a page of public administrator records.
func (s *Service) ListAdmins(ctx context.Context, query ListQuery) (ListResult, error) {
	if err := normalizeListQuery(&query); err != nil {
		return ListResult{}, err
	}
	items, total, err := s.repository.List(ctx, query)
	if err != nil {
		return ListResult{}, err
	}
	ids := make([]uint64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	roleIDs, err := s.repository.ListRoleIDsByAdminIDs(ctx, ids)
	if err != nil {
		return ListResult{}, err
	}
	public := make([]PublicAdmin, 0, len(items))
	for _, item := range items {
		public = append(public, toPublic(item, roleIDs[item.ID]))
	}
	totalPages := int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	return ListResult{
		Items: public, Total: total, Page: query.Page, PageSize: query.PageSize,
		TotalPages: totalPages, HasNextPage: query.Page < totalPages,
		HasPreviousPage: query.Page > 1 && total > 0,
	}, nil
}

// GetMe returns the public profile for an administrator.
func (s *Service) GetMe(ctx context.Context, id string) (PublicAdmin, error) {
	item, err := s.FindByID(ctx, id)
	if err != nil {
		return PublicAdmin{}, err
	}
	if item == nil {
		return PublicAdmin{}, notFound("管理员")
	}
	roleIDs, err := s.ListRoleIDs(ctx, id)
	if err != nil {
		return PublicAdmin{}, err
	}
	return toPublic(*item, parseStringIDs(roleIDs)), nil
}

// CreateAdmin creates an active administrator and assigns the default operator role to non-root accounts.
func (s *Service) CreateAdmin(ctx context.Context, actorID string, input CreateInput) (PublicAdmin, error) {
	if err := validateUsername(input.Username); err != nil {
		return PublicAdmin{}, err
	}
	if err := validatePassword(input.Password, "密码"); err != nil {
		return PublicAdmin{}, err
	}
	if input.IsRoot {
		if input.CurrentPassword == "" {
			return PublicAdmin{}, response.New(response.CodeBadRequest, "创建根管理员必须验证当前密码")
		}
		valid, err := s.verifyPassword(ctx, actorID, input.CurrentPassword)
		if err != nil {
			return PublicAdmin{}, err
		}
		if !valid {
			return PublicAdmin{}, forbidden("当前密码错误")
		}
	}
	hash, salt, err := s.hashPassword(input.Password)
	if err != nil {
		return PublicAdmin{}, err
	}
	var operator *model.Role
	if !input.IsRoot && s.deps.Roles != nil {
		operator, err = s.deps.Roles.FindByCode(ctx, "operator")
		if err != nil {
			return PublicAdmin{}, err
		}
	}
	var item *model.Admin
	var createErr error
	err = s.repository.Transaction(ctx, func(txCtx context.Context, repository Repository) error {
		item, createErr = repository.Create(txCtx, &model.Admin{
			Username: input.Username, PasswordHash: hash, PasswordSalt: salt, IsActive: true, IsRoot: input.IsRoot,
		})
		if createErr != nil {
			return createErr
		}
		if operator != nil {
			return repository.BindRole(txCtx, item.ID, operator.ID)
		}
		return nil
	})
	if createErr != nil {
		if isDuplicate(createErr) {
			return PublicAdmin{}, conflict("管理员用户名已存在")
		}
		return PublicAdmin{}, createErr
	}
	if err != nil {
		if isDuplicate(err) {
			return PublicAdmin{}, conflict("管理员角色关系已存在")
		}
		return PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.create", "admin", strconv.FormatUint(item.ID, 10), map[string]any{"isRoot": item.IsRoot}); err != nil {
		return PublicAdmin{}, err
	}
	return s.publicByID(ctx, item)
}

// UpdateAdmin updates an administrator account.
func (s *Service) UpdateAdmin(ctx context.Context, actorID string, input UpdateInput) (PublicAdmin, error) {
	id, err := parseID(input.ID)
	if err != nil {
		return PublicAdmin{}, notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return PublicAdmin{}, err
	}
	if target == nil {
		return PublicAdmin{}, notFound("管理员")
	}
	usernameSet := input.UsernameSet || input.Username != nil
	usernameNull := input.UsernameNull || (input.UsernameSet && input.Username == nil)
	if usernameSet && !usernameNull && input.Username != nil {
		if err := validateUsername(*input.Username); err != nil {
			return PublicAdmin{}, err
		}
	}
	isActiveSet := input.IsActiveSet || input.IsActive != nil
	isActiveNull := input.IsActiveNull || (input.IsActiveSet && input.IsActive == nil)
	isRootSet := input.IsRootSet || input.IsRoot != nil
	isRootNull := input.IsRootNull || (input.IsRootSet && input.IsRoot == nil)

	needsPassword := target.IsRoot || (isRootSet && !isRootNull && input.IsRoot != nil && *input.IsRoot) || input.Password != ""
	passwordVerified := !needsPassword
	if needsPassword {
		valid, verifyErr := s.verifyPassword(ctx, actorID, input.CurrentPassword)
		if verifyErr != nil {
			return PublicAdmin{}, verifyErr
		}
		if !valid {
			return PublicAdmin{}, forbidden("当前密码错误")
		}
		passwordVerified = true
	}
	if target.IsRoot && target.IsActive && disablesActiveRoot(input, isRootSet, isRootNull, isActiveSet, isActiveNull) {
		count, countErr := s.repository.CountActiveRoots(ctx)
		if countErr != nil {
			return PublicAdmin{}, countErr
		}
		if count <= 1 {
			return PublicAdmin{}, forbidden("系统必须至少保留一名启用的根管理员")
		}
	}
	patch := AdminPatch{
		Username:     input.Username,
		UsernameNull: usernameNull,
		IsActive:     input.IsActive,
		IsActiveNull: isActiveNull,
		IsRoot:       input.IsRoot,
		IsRootNull:   isRootNull,
	}
	passwordChanged := input.Password != ""
	if passwordChanged {
		if err := validatePassword(input.Password, "密码"); err != nil {
			return PublicAdmin{}, err
		}
		hash, salt, hashErr := s.hashPassword(input.Password)
		if hashErr != nil {
			return PublicAdmin{}, hashErr
		}
		patch.PasswordHash = &hash
		patch.PasswordSalt = &salt
	}
	var updated *model.Admin
	err = s.rootTransaction(ctx, func(txCtx context.Context, repository Repository) error {
		current, findErr := repository.FindByID(txCtx, id)
		if findErr != nil {
			return findErr
		}
		if current == nil {
			return notFound("管理员")
		}
		needsPasswordNow := current.IsRoot || (isRootSet && !isRootNull && input.IsRoot != nil && *input.IsRoot) || passwordChanged
		if needsPasswordNow && !passwordVerified {
			return forbidden("当前密码错误")
		}
		if current.IsRoot && current.IsActive && disablesActiveRoot(input, isRootSet, isRootNull, isActiveSet, isActiveNull) {
			count, countErr := repository.CountActiveRoots(txCtx)
			if countErr != nil {
				return countErr
			}
			if count <= 1 {
				return forbidden("系统必须至少保留一名启用的根管理员")
			}
		}
		var updateErr error
		updated, updateErr = repository.Update(txCtx, id, patch)
		return updateErr
	})
	if err != nil {
		if isDuplicate(err) {
			return PublicAdmin{}, conflict("管理员用户名已存在")
		}
		return PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.update", "admin", input.ID, map[string]any{"passwordChanged": passwordChanged, "isRoot": updated.IsRoot}); err != nil {
		return PublicAdmin{}, err
	}
	return s.publicByID(ctx, updated)
}

// ResetAdminPassword changes an administrator password after verifying the actor password.
func (s *Service) ResetAdminPassword(ctx context.Context, actorID, targetID, password, currentPassword string) (PublicAdmin, error) {
	id, err := parseID(targetID)
	if err != nil {
		return PublicAdmin{}, notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return PublicAdmin{}, err
	}
	if target == nil {
		return PublicAdmin{}, notFound("管理员")
	}
	valid, err := s.verifyPassword(ctx, actorID, currentPassword)
	if err != nil {
		return PublicAdmin{}, err
	}
	if !valid {
		return PublicAdmin{}, forbidden("当前密码错误")
	}
	if err := validatePassword(password, "密码"); err != nil {
		return PublicAdmin{}, err
	}
	hash, salt, err := s.hashPassword(password)
	if err != nil {
		return PublicAdmin{}, err
	}
	updated, err := s.repository.Update(ctx, id, AdminPatch{PasswordHash: &hash, PasswordSalt: &salt})
	if err != nil {
		return PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.reset-password", "admin", targetID, nil); err != nil {
		return PublicAdmin{}, err
	}
	return s.publicByID(ctx, updated)
}

// SoftDeleteAdmin soft deletes an administrator after verifying the actor password.
func (s *Service) SoftDeleteAdmin(ctx context.Context, actorID, targetID, currentPassword string) error {
	id, err := parseID(targetID)
	if err != nil {
		return notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if target == nil {
		return notFound("管理员")
	}
	valid, err := s.verifyPassword(ctx, actorID, currentPassword)
	if err != nil {
		return err
	}
	if !valid {
		return forbidden("当前密码错误")
	}
	if target.IsRoot && target.IsActive {
		count, countErr := s.repository.CountActiveRoots(ctx)
		if countErr != nil {
			return countErr
		}
		if count <= 1 {
			return forbidden("系统必须至少保留一名启用的根管理员")
		}
	}
	if err := s.rootTransaction(ctx, func(txCtx context.Context, repository Repository) error {
		current, findErr := repository.FindByID(txCtx, id)
		if findErr != nil {
			return findErr
		}
		if current == nil {
			return notFound("管理员")
		}
		if current.IsRoot && current.IsActive {
			count, countErr := repository.CountActiveRoots(txCtx)
			if countErr != nil {
				return countErr
			}
			if count <= 1 {
				return forbidden("系统必须至少保留一名启用的根管理员")
			}
		}
		if deleteErr := repository.SoftDelete(txCtx, id); deleteErr != nil {
			return deleteErr
		}
		return s.revokeSessions(txCtx, id)
	}); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.soft-delete", "admin", targetID, nil)
}

// BindRole assigns an existing role to an existing administrator.
func (s *Service) BindRole(ctx context.Context, actorID, adminID, roleID string) error {
	adminValue, err := parseID(adminID)
	if err != nil {
		return notFound("管理员")
	}
	item, err := s.repository.FindByID(ctx, adminValue)
	if err != nil {
		return err
	}
	if item == nil {
		return notFound("管理员")
	}
	if s.deps.Roles == nil {
		return errors.New("角色服务未装配")
	}
	role, err := s.deps.Roles.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	if role == nil {
		return notFound("角色")
	}
	roleValue, err := parseID(roleID)
	if err != nil {
		return notFound("角色")
	}
	if err := s.repository.BindRole(ctx, adminValue, roleValue); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.role-bind", "admin", adminID, map[string]any{"roleId": roleID})
}

// UnbindRole removes an existing administrator-role assignment.
func (s *Service) UnbindRole(ctx context.Context, actorID, adminID, roleID string) error {
	adminValue, err := parseID(adminID)
	if err != nil {
		return notFound("管理员")
	}
	item, err := s.repository.FindByID(ctx, adminValue)
	if err != nil {
		return err
	}
	if item == nil {
		return notFound("管理员")
	}
	if s.deps.Roles == nil {
		return errors.New("角色服务未装配")
	}
	role, err := s.deps.Roles.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	if role == nil {
		return notFound("角色")
	}
	roleValue, err := parseID(roleID)
	if err != nil {
		return notFound("角色")
	}
	if err := s.repository.UnbindRole(ctx, adminValue, roleValue); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.role-unbind", "admin", adminID, map[string]any{"roleId": roleID})
}

// CreateInitialAdmin creates or restores the root administrator used by initialization.
func (s *Service) CreateInitialAdmin(ctx context.Context, username, passwordHash, passwordSalt string) (*model.Admin, error) {
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if strings.TrimSpace(passwordHash) == "" || strings.TrimSpace(passwordSalt) == "" {
		return nil, response.New(response.CodeBadRequest, "密码哈希不能为空")
	}
	existing, err := s.repository.FindByUsernameIncludingDeleted(ctx, username)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return s.repository.Create(ctx, &model.Admin{Username: username, PasswordHash: passwordHash, PasswordSalt: passwordSalt, IsActive: true, IsRoot: true})
	}
	active, root := true, true
	return s.repository.Restore(ctx, existing.ID, AdminPatch{PasswordHash: &passwordHash, PasswordSalt: &passwordSalt, IsActive: &active, IsRoot: &root})
}

func (s *Service) publicByID(ctx context.Context, item *model.Admin) (PublicAdmin, error) {
	roles, err := s.repository.ListRoleIDs(ctx, item.ID)
	if err != nil {
		return PublicAdmin{}, err
	}
	return toPublic(*item, roles), nil
}

func (s *Service) decryptPassword(value string) (string, error) {
	if s.deps.Transport == nil {
		if value == "" {
			return "", response.New(response.CodeBadRequest, "密码解密失败")
		}
		return value, nil
	}
	plain, err := s.deps.Transport.DecryptPassword(value)
	if err != nil {
		return "", response.New(response.CodeBadRequest, "密码解密失败")
	}
	return plain, nil
}

func (s *Service) decryptRequiredPassword(value, label string) (string, error) {
	plain, err := s.decryptPassword(value)
	if err != nil {
		return "", err
	}
	if err := validatePassword(plain, label); err != nil {
		return "", err
	}
	return plain, nil
}

func (s *Service) decryptOptionalPassword(value ginext.NullableString, label string) (string, error) {
	if !value.Set || value.Value == nil || *value.Value == "" {
		return "", nil
	}
	return s.decryptRequiredPassword(*value.Value, label)
}
func (s *Service) hashPassword(password string) (string, string, error) {
	if s.deps.Passwords == nil {
		return "", "", errors.New("密码服务未装配")
	}
	hash, salt, err := s.deps.Passwords.Hash(password)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(hash) == "" || strings.TrimSpace(salt) == "" {
		return "", "", errors.New("密码服务返回空哈希")
	}
	return hash, salt, nil
}

func (s *Service) verifyPassword(ctx context.Context, adminID, password string) (bool, error) {
	if password == "" || s.deps.Passwords == nil {
		return false, nil
	}
	item, err := s.FindByID(ctx, adminID)
	if err != nil || item == nil {
		return false, err
	}
	return s.deps.Passwords.Verify(password, item.PasswordHash, item.PasswordSalt), nil
}

type rootTransactionRunner interface {
	RootTransaction(context.Context, func(context.Context, Repository) error) error
}

func (s *Service) rootTransaction(ctx context.Context, work func(context.Context, Repository) error) error {
	if runner, ok := s.repository.(rootTransactionRunner); ok {
		return runner.RootTransaction(ctx, work)
	}
	return s.repository.Transaction(ctx, work)
}

func disablesActiveRoot(input UpdateInput, isRootSet, isRootNull, isActiveSet, isActiveNull bool) bool {
	if isRootSet && !isRootNull && input.IsRoot != nil && !*input.IsRoot {
		return true
	}
	if isActiveSet && !isActiveNull && input.IsActive != nil && !*input.IsActive {
		return true
	}
	return false
}

func (s *Service) revokeSessions(ctx context.Context, id uint64) error {
	if s.deps.Sessions == nil {
		return nil
	}
	return s.deps.Sessions.RevokeAllAdminSessions(ctx, strconv.FormatUint(id, 10))
}

func (s *Service) record(ctx context.Context, actorID, action, resource, targetID string, details map[string]any) error {
	if s.deps.Audit == nil {
		return nil
	}
	var actor *string
	if strings.TrimSpace(actorID) != "" {
		actor = &actorID
	}
	var target *string
	if strings.TrimSpace(targetID) != "" {
		target = &targetID
	}
	return s.deps.Audit.Record(ctx, audit.RecordInput{ActorAdminID: actor, Action: action, ResourceType: resource, TargetID: target, Details: details})
}

func toPublic(item model.Admin, roleIDs []uint64) PublicAdmin {
	return PublicAdmin{ID: strconv.FormatUint(item.ID, 10), Username: item.Username, IsActive: item.IsActive, IsRoot: item.IsRoot, RoleIDs: stringifyIDs(roleIDs), CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func parseStringIDs(ids []string) []uint64 {
	result := make([]uint64, 0, len(ids))
	for _, value := range ids {
		id, err := parseID(value)
		if err == nil {
			result = append(result, id)
		}
	}
	return result
}

func stringifyIDs(ids []uint64) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		result = append(result, strconv.FormatUint(id, 10))
	}
	return result
}

func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func validateUsername(value string) error {
	if !usernamePattern.MatchString(value) {
		return response.New(response.CodeBadRequest, "用户名格式不正确")
	}
	return nil
}

func validatePassword(value, label string) error {
	length := len([]rune(value))
	if length < 8 {
		return response.New(response.CodeBadRequest, label+"长度不能少于8个字符")
	}
	if length > 72 {
		return response.New(response.CodeBadRequest, label+"长度不能超过72个字符")
	}
	hasLetter, hasDigit := false, false
	for _, char := range value {
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
			hasLetter = true
		}
		if char >= '0' && char <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return response.New(response.CodeBadRequest, label+"必须同时包含字母和数字")
	}
	return nil
}

func normalizeListQuery(query *ListQuery) error {
	if query.Page == 0 {
		query.Page = 1
	} else if query.Page < 1 {
		return badRequest("分页参数错误")
	}
	if query.PageSize == 0 {
		query.PageSize = 20
	} else if query.PageSize < 1 || query.PageSize > 100 {
		return badRequest("分页参数错误")
	}
	return nil
}

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

func forbidden(message string) *response.Error {
	return &response.Error{Status: 403, Code: response.CodeForbidden, Message: message}
}

func badRequest(message string) *response.Error {
	return response.New(response.CodeBadRequest, message)
}

func parseUint(value string) uint64 { id, _ := strconv.ParseUint(value, 10, 64); return id }

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
