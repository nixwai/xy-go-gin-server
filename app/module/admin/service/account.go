package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// ListAdmins returns a page of public administrator records.
func (s *Service) ListAdmins(ctx context.Context, query dto.ListQuery) (dto.ListResult, error) {
	if err := normalizeListQuery(&query); err != nil {
		return dto.ListResult{}, err
	}
	items, total, err := s.repository.List(ctx, query)
	if err != nil {
		return dto.ListResult{}, err
	}
	ids := make([]uint64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	roleIDs, err := s.repository.ListRoleIDsByAdminIDs(ctx, ids)
	if err != nil {
		return dto.ListResult{}, err
	}
	public := make([]dto.PublicAdmin, 0, len(items))
	for _, item := range items {
		public = append(public, toPublic(item, roleIDs[item.ID]))
	}
	totalPages := int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	return dto.ListResult{
		Items: public, Total: total, Page: query.Page, PageSize: query.PageSize,
		TotalPages: totalPages, HasNextPage: query.Page < totalPages,
		HasPreviousPage: query.Page > 1 && total > 0,
	}, nil
}

// GetMe returns the public profile for an administrator.
func (s *Service) GetMe(ctx context.Context, id string) (dto.PublicAdmin, error) {
	item, err := s.FindByID(ctx, id)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	if item == nil {
		return dto.PublicAdmin{}, notFound("管理员")
	}
	roleIDs, err := s.ListRoleIDs(ctx, id)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	return toPublic(*item, parseStringIDs(roleIDs)), nil
}

// CreateAdmin creates an active administrator and assigns the default operator role to non-root accounts.
func (s *Service) CreateAdmin(ctx context.Context, actorID string, input dto.CreateInput) (dto.PublicAdmin, error) {
	if err := validateUsername(input.Username); err != nil {
		return dto.PublicAdmin{}, err
	}
	if err := validatePassword(input.Password, "密码"); err != nil {
		return dto.PublicAdmin{}, err
	}
	if input.IsRoot {
		if input.CurrentPassword == "" {
			return dto.PublicAdmin{}, response.New(response.CodeBadRequest, "创建根管理员必须验证当前密码")
		}
		valid, err := s.verifyPassword(ctx, actorID, input.CurrentPassword)
		if err != nil {
			return dto.PublicAdmin{}, err
		}
		if !valid {
			return dto.PublicAdmin{}, forbidden("当前密码错误")
		}
	}
	hash, salt, err := s.hashPassword(input.Password)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	var operator *model.Role
	if !input.IsRoot && s.deps.Roles != nil {
		operator, err = s.deps.Roles.FindByCode(ctx, "operator")
		if err != nil {
			return dto.PublicAdmin{}, err
		}
	}
	var item *model.Admin
	var createErr error
	err = s.repository.Transaction(ctx, func(txCtx context.Context, repository contract.Repository) error {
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
			return dto.PublicAdmin{}, conflict("管理员用户名已存在")
		}
		return dto.PublicAdmin{}, createErr
	}
	if err != nil {
		if isDuplicate(err) {
			return dto.PublicAdmin{}, conflict("管理员角色关系已存在")
		}
		return dto.PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.create", "admin", strconv.FormatUint(item.ID, 10), map[string]any{"isRoot": item.IsRoot}); err != nil {
		return dto.PublicAdmin{}, err
	}
	return s.publicByID(ctx, item)
}

// UpdateAdmin updates an administrator account.
func (s *Service) UpdateAdmin(ctx context.Context, actorID string, input dto.UpdateInput) (dto.PublicAdmin, error) {
	id, err := parseID(input.ID)
	if err != nil {
		return dto.PublicAdmin{}, notFound("管理员")
	}
	target, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	if target == nil {
		return dto.PublicAdmin{}, notFound("管理员")
	}
	usernameSet := input.UsernameSet || input.Username != nil
	usernameNull := input.UsernameNull || (input.UsernameSet && input.Username == nil)
	if usernameSet && !usernameNull && input.Username != nil {
		if err := validateUsername(*input.Username); err != nil {
			return dto.PublicAdmin{}, err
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
			return dto.PublicAdmin{}, verifyErr
		}
		if !valid {
			return dto.PublicAdmin{}, forbidden("当前密码错误")
		}
		passwordVerified = true
	}
	if target.IsRoot && target.IsActive && disablesActiveRoot(input, isRootSet, isRootNull, isActiveSet, isActiveNull) {
		count, countErr := s.repository.CountActiveRoots(ctx)
		if countErr != nil {
			return dto.PublicAdmin{}, countErr
		}
		if count <= 1 {
			return dto.PublicAdmin{}, forbidden("系统必须至少保留一名启用的根管理员")
		}
	}
	patch := contract.AdminPatch{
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
			return dto.PublicAdmin{}, err
		}
		hash, salt, hashErr := s.hashPassword(input.Password)
		if hashErr != nil {
			return dto.PublicAdmin{}, hashErr
		}
		patch.PasswordHash = &hash
		patch.PasswordSalt = &salt
	}
	var updated *model.Admin
	err = s.rootTransaction(ctx, func(txCtx context.Context, repository contract.Repository) error {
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
			return dto.PublicAdmin{}, conflict("管理员用户名已存在")
		}
		return dto.PublicAdmin{}, err
	}
	if err := s.record(ctx, actorID, "admin.update", "admin", input.ID, map[string]any{"passwordChanged": passwordChanged, "isRoot": updated.IsRoot}); err != nil {
		return dto.PublicAdmin{}, err
	}
	return s.publicByID(ctx, updated)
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
	return s.repository.Restore(ctx, existing.ID, contract.AdminPatch{PasswordHash: &passwordHash, PasswordSalt: &passwordSalt, IsActive: &active, IsRoot: &root})
}

func (s *Service) publicByID(ctx context.Context, item *model.Admin) (dto.PublicAdmin, error) {
	roles, err := s.repository.ListRoleIDs(ctx, item.ID)
	if err != nil {
		return dto.PublicAdmin{}, err
	}
	return toPublic(*item, roles), nil
}
