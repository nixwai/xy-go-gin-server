package asset

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// Dependencies contains the cross-module capabilities used by asset workflows.
type Dependencies struct {
	Folders       FolderStore
	Images        ImageStore
	Admins        AdminConsumer
	Authorization Authorization
	Uploads       *upload.Service
}

// Service manages folder trees, image metadata, and image object compensation.
type Service struct {
	folders       FolderStore
	images        ImageStore
	admins        AdminConsumer
	authorization Authorization
	uploads       *upload.Service
}

// NewService constructs the asset service from narrow persistence and consumer interfaces.
func NewService(dependencies Dependencies) *Service {
	return &Service{
		folders:       dependencies.Folders,
		images:        dependencies.Images,
		admins:        dependencies.Admins,
		authorization: dependencies.Authorization,
		uploads:       dependencies.Uploads,
	}
}

// GetTree returns the current owner's tree or all folders when the global scope is requested.
func (s *Service) GetTree(ctx context.Context, actorID string, all bool) (FolderTreeResponse, error) {
	actor, err := parseID(actorID)
	if err != nil {
		return FolderTreeResponse{}, err
	}
	var ownerID *uint64
	if all {
		if err := s.requirePermission(ctx, actorID, PermissionFolderAll); err != nil {
			return FolderTreeResponse{}, err
		}
	} else {
		ownerID = &actor
		if err := s.requirePermission(ctx, actorID, PermissionFolderRead); err != nil {
			return FolderTreeResponse{}, err
		}
	}
	items, err := s.folders.List(ctx, ownerID)
	if err != nil {
		return FolderTreeResponse{}, err
	}
	ownerIDs := make(map[uint64]struct{}, len(items))
	for _, item := range items {
		ownerIDs[item.OwnerAdminID] = struct{}{}
	}
	if !all {
		ownerIDs[actor] = struct{}{}
	}
	owners := make([]OwnerResponse, 0, len(ownerIDs))
	for id := range ownerIDs {
		owners = append(owners, s.ownerResponse(ctx, id))
	}
	sort.Slice(owners, func(i, j int) bool { return owners[i].ID < owners[j].ID })

	byOwner := make(map[uint64][]model.AssetFolder)
	for _, item := range items {
		byOwner[item.OwnerAdminID] = append(byOwner[item.OwnerAdminID], item)
	}
	result := FolderTreeResponse{Owners: make([]FolderOwnerTree, 0, len(owners))}
	for _, owner := range owners {
		id, _ := strconv.ParseUint(owner.ID, 10, 64)
		result.Owners = append(result.Owners, FolderOwnerTree{Owner: owner, Children: buildTree(byOwner[id], s.ownerResponse, ctx)})
	}
	return result, nil
}

// CreateFolder creates a folder under an optional parent and owner.
func (s *Service) CreateFolder(ctx context.Context, actorID string, request FolderRequest) (FolderResponse, error) {
	actor, err := parseID(actorID)
	if err != nil {
		return FolderResponse{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len([]rune(name)) > 128 {
		return FolderResponse{}, badRequest("文件夹名称长度必须为1到128个字符")
	}

	var parent *model.AssetFolder
	if request.ParentID != nil && strings.TrimSpace(*request.ParentID) != "" {
		parentID, parseErr := parseID(*request.ParentID)
		if parseErr != nil {
			return FolderResponse{}, parseErr
		}
		parent, err = s.requireFolder(ctx, parentID)
		if err != nil {
			return FolderResponse{}, err
		}
	}
	ownerID := actor
	if parent != nil {
		ownerID = parent.OwnerAdminID
	}
	if request.OwnerID != "" {
		requested, parseErr := parseID(request.OwnerID)
		if parseErr != nil {
			return FolderResponse{}, parseErr
		}
		if parent != nil && requested != parent.OwnerAdminID {
			return FolderResponse{}, forbidden("父子文件夹必须属于同一拥有者")
		}
		ownerID = requested
	}
	if ownerID != actor {
		if err := s.requirePermission(ctx, actorID, PermissionFolderAll); err != nil {
			return FolderResponse{}, err
		}
	}
	if err := s.requireAdmin(ctx, ownerID); err != nil {
		return FolderResponse{}, err
	}
	parentID := parentIDValue(parent)
	duplicate, err := s.folders.FindByName(ctx, ownerID, parentID, name, nil)
	if err != nil {
		return FolderResponse{}, err
	}
	if duplicate != nil {
		return FolderResponse{}, conflict("同级文件夹名称已存在")
	}
	item := &model.AssetFolder{Name: name, ParentID: parentID, OwnerAdminID: ownerID, CreatorAdminID: actor}
	if err := s.folders.Create(ctx, item); err != nil {
		if isDuplicate(err) {
			return FolderResponse{}, conflict("同级文件夹名称已存在")
		}
		return FolderResponse{}, err
	}
	return s.folderResponse(ctx, *item), nil
}

// UpdateFolder renames one active folder without changing its ownership.
func (s *Service) UpdateFolder(ctx context.Context, actorID string, request FolderRequest) (FolderResponse, error) {
	if _, err := parseID(actorID); err != nil {
		return FolderResponse{}, err
	}
	id, err := parseID(request.ID)
	if err != nil {
		return FolderResponse{}, err
	}
	item, err := s.requireFolder(ctx, id)
	if err != nil {
		return FolderResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return FolderResponse{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len([]rune(name)) > 128 {
		return FolderResponse{}, badRequest("文件夹名称长度必须为1到128个字符")
	}
	duplicate, err := s.folders.FindByName(ctx, item.OwnerAdminID, item.ParentID, name, &id)
	if err != nil {
		return FolderResponse{}, err
	}
	if duplicate != nil {
		return FolderResponse{}, conflict("同级文件夹名称已存在")
	}
	if err := s.folders.UpdateName(ctx, id, name); err != nil {
		return FolderResponse{}, err
	}
	item.Name = name
	return s.folderResponse(ctx, *item), nil
}

// SoftDeleteFolder removes a leaf folder and its direct images from active queries.
func (s *Service) SoftDeleteFolder(ctx context.Context, actorID string, request IDRequest) (any, error) {
	id, err := parseID(request.ID)
	if err != nil {
		return nil, err
	}
	item, err := s.requireFolder(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return nil, err
	}
	children, err := s.folders.ListChildren(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(children) != 0 {
		return nil, conflict("文件夹包含子文件夹，请先删除子文件夹")
	}
	now := time.Now().UTC()
	if err := s.images.SoftDeleteByFolderID(ctx, id, now); err != nil {
		return nil, err
	}
	if err := s.folders.SoftDelete(ctx, id, now); err != nil {
		return nil, err
	}
	return nil, nil
}

// ListImages returns only images directly contained by one folder.
func (s *Service) ListImages(ctx context.Context, actorID string, query ImageListQuery) (ImagePage, error) {
	folderID, err := parseID(query.FolderID)
	if err != nil {
		return ImagePage{}, err
	}
	folder, err := s.requireFolder(ctx, folderID)
	if err != nil {
		return ImagePage{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
		return ImagePage{}, err
	}
	page, pageSize, err := normalizePage(query.Page, query.PageSize)
	if err != nil {
		return ImagePage{}, err
	}
	items, total, err := s.images.List(ctx, folderID, page, pageSize)
	if err != nil {
		return ImagePage{}, err
	}
	return s.imagePage(items, total, page, pageSize), nil
}

// SearchImages searches original names inside the selected recursive scope.
func (s *Service) SearchImages(ctx context.Context, actorID string, query ImageSearchQuery) (ImagePage, error) {
	keyword := strings.TrimSpace(query.Keyword)
	if keyword == "" {
		return ImagePage{}, badRequest("请输入搜索关键词")
	}
	page, pageSize, err := normalizePage(query.Page, query.PageSize)
	if err != nil {
		return ImagePage{}, err
	}
	folderIDs, err := s.resolveSearchFolderIDs(ctx, actorID, query)
	if err != nil {
		return ImagePage{}, err
	}
	items, total, err := s.images.Search(ctx, folderIDs, keyword, page, pageSize)
	if err != nil {
		return ImagePage{}, err
	}
	return s.imagePage(items, total, page, pageSize), nil
}

// UpdateImage renames an image while retaining its original extension.
func (s *Service) UpdateImage(ctx context.Context, actorID string, request ImageUpdateRequest) (ImageResponse, error) {
	actor, err := parseID(actorID)
	if err != nil {
		return ImageResponse{}, err
	}
	id, err := parseID(request.ID)
	if err != nil {
		return ImageResponse{}, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return ImageResponse{}, err
	}
	name := normalizeImageName(item.OriginalName, request.OriginalName)
	if name == "" {
		return ImageResponse{}, badRequest("请输入有效的图片名称")
	}
	duplicate, err := s.images.FindByName(ctx, item.FolderID, name, &id)
	if err != nil {
		return ImageResponse{}, err
	}
	if duplicate != nil {
		return ImageResponse{}, badRequest("同一文件夹内图片名称不能重复")
	}
	if err := s.images.UpdateName(ctx, id, name); err != nil {
		return ImageResponse{}, err
	}
	item.OriginalName = name
	item.CreatorAdminID = actor
	return s.imageResponse(*item), nil
}

// SoftDeleteImage removes one active image from asset queries.
func (s *Service) SoftDeleteImage(ctx context.Context, actorID string, request IDRequest) (any, error) {
	id, err := parseID(request.ID)
	if err != nil {
		return nil, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return nil, err
	}
	return nil, s.images.SoftDelete(ctx, id, time.Now().UTC())
}

// MoveImage moves one image across folders within the permitted owner scope.
func (s *Service) MoveImage(ctx context.Context, actorID string, request ImageMoveRequest) (ImageResponse, error) {
	id, err := parseID(request.ID)
	if err != nil {
		return ImageResponse{}, err
	}
	targetID, err := parseID(request.FolderID)
	if err != nil {
		return ImageResponse{}, err
	}
	item, err := s.requireImage(ctx, id)
	if err != nil {
		return ImageResponse{}, err
	}
	target, err := s.requireFolder(ctx, targetID)
	if err != nil {
		return ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return ImageResponse{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, target.OwnerAdminID); err != nil {
		return ImageResponse{}, err
	}
	if item.FolderID == target.ID {
		return ImageResponse{}, badRequest("图片已在目标文件夹中")
	}
	duplicate, err := s.images.FindByName(ctx, target.ID, item.OriginalName, &id)
	if err != nil {
		return ImageResponse{}, err
	}
	if duplicate != nil {
		return ImageResponse{}, badRequest("同一文件夹内图片名称不能重复")
	}
	if err := s.images.Move(ctx, id, target.ID, target.OwnerAdminID); err != nil {
		return ImageResponse{}, err
	}
	item.FolderID, item.OwnerAdminID = target.ID, target.OwnerAdminID
	return s.imageResponse(*item), nil
}

// UploadImages stores asset images and compensates object storage when metadata creation fails.
func (s *Service) UploadImages(ctx context.Context, actorID, folderID string, files []upload.File) (ImageUploadResult, error) {
	if s.uploads == nil {
		return ImageUploadResult{}, errors.New("upload service is not configured")
	}
	owner, err := parseID(actorID)
	if err != nil {
		return ImageUploadResult{}, err
	}
	parsedFolderID, parseErr := parseID(folderID)
	if parseErr != nil {
		return ImageUploadResult{}, parseErr
	}
	folder, err := s.requireFolder(ctx, parsedFolderID)
	if err != nil {
		return ImageUploadResult{}, err
	}
	if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
		return ImageUploadResult{}, err
	}
	if err := s.uploads.ValidateBatch(files); err != nil {
		return ImageUploadResult{}, err
	}

	result := ImageUploadResult{Success: make([]ImageResponse, 0, len(files)), Failed: make([]ImageUploadFailure, 0), TotalCount: len(files)}
	prefix := fmt.Sprintf("assets/%d/%d", folder.OwnerAdminID, folder.ID)
	for _, file := range files {
		stored, uploadErr := s.uploads.UploadImage(ctx, file, "asset", prefix, true)
		if uploadErr != nil {
			result.Failed = append(result.Failed, ImageUploadFailure{Filename: upload.CleanFilename(file.OriginalName), Reason: uploadFailureReason(uploadErr)})
			continue
		}
		item := &model.AssetImage{
			FolderID: folder.ID, OwnerAdminID: folder.OwnerAdminID, CreatorAdminID: owner,
			OriginalName: upload.CleanFilename(file.OriginalName), StorageKey: stored.StorageKey,
			MIMEType: stored.MIMEType, Size: stored.Size, Width: stored.Width, Height: stored.Height,
		}
		if item.OriginalName == "" {
			item.OriginalName = "unnamed"
		}
		if err := s.images.Create(ctx, item); err != nil {
			_ = s.uploads.DeleteObject(ctx, stored.StorageKey)
			result.Failed = append(result.Failed, ImageUploadFailure{Filename: upload.CleanFilename(file.OriginalName), Reason: "图片上传失败，请稍后重试"})
			continue
		}
		result.Success = append(result.Success, s.imageResponse(*item))
		result.SuccessCount++
	}
	if result.SuccessCount == 0 {
		failure := response.New(response.CodeBadRequest, "所有图片上传失败")
		failure.Data = result
		return ImageUploadResult{}, failure
	}
	return result, nil
}

func (s *Service) resolveSearchFolderIDs(ctx context.Context, actorID string, query ImageSearchQuery) ([]uint64, error) {
	if query.FolderID != "" {
		id, err := parseID(query.FolderID)
		if err != nil {
			return nil, err
		}
		folder, err := s.requireFolder(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := s.requireFolderAccess(ctx, actorID, folder.OwnerAdminID); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, &folder.OwnerAdminID)
		if err != nil {
			return nil, err
		}
		return collectSubtree(items, folder.ID), nil
	}
	if query.OwnerID != "" {
		owner, err := parseID(query.OwnerID)
		if err != nil {
			return nil, err
		}
		if err := s.requireFolderAccess(ctx, actorID, owner); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, &owner)
		if err != nil {
			return nil, err
		}
		return folderIDs(items), nil
	}
	if query.All {
		if err := s.requirePermission(ctx, actorID, PermissionFolderAll); err != nil {
			return nil, err
		}
		items, err := s.folders.List(ctx, nil)
		if err != nil {
			return nil, err
		}
		return folderIDs(items), nil
	}
	owner, err := parseID(actorID)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderAccess(ctx, actorID, owner); err != nil {
		return nil, err
	}
	items, err := s.folders.List(ctx, &owner)
	if err != nil {
		return nil, err
	}
	return folderIDs(items), nil
}

func (s *Service) requireFolderAccess(ctx context.Context, actorID string, ownerID uint64) error {
	actor, err := parseID(actorID)
	if err != nil {
		return err
	}
	if actor == ownerID {
		return s.requirePermission(ctx, actorID, PermissionFolderRead)
	}
	return s.requirePermission(ctx, actorID, PermissionFolderAll)
}

func (s *Service) requirePermission(ctx context.Context, actorID, code string) error {
	if s.authorization == nil {
		return nil
	}
	allowed, err := s.authorization.HasPermission(ctx, actorID, code)
	if err != nil {
		return err
	}
	if !allowed {
		return forbidden("无权访问该素材资源")
	}
	return nil
}

func (s *Service) requireAdmin(ctx context.Context, id uint64) error {
	if s.admins == nil {
		return nil
	}
	admin, err := s.admins.FindByID(ctx, strconv.FormatUint(id, 10))
	if err != nil {
		return err
	}
	if admin == nil || !admin.IsActive {
		return notFound("素材归属账号不存在")
	}
	return nil
}

func (s *Service) requireFolder(ctx context.Context, id uint64) (*model.AssetFolder, error) {
	item, err := s.folders.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, notFound("文件夹不存在")
	}
	return item, nil
}

func (s *Service) requireImage(ctx context.Context, id uint64) (*model.AssetImage, error) {
	item, err := s.images.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, notFound("图片不存在")
	}
	return item, nil
}

func (s *Service) ownerResponse(ctx context.Context, id uint64) OwnerResponse {
	value := strconv.FormatUint(id, 10)
	if s.admins == nil {
		return OwnerResponse{ID: value, Username: value}
	}
	admin, err := s.admins.FindByID(ctx, value)
	if err != nil || admin == nil {
		return OwnerResponse{ID: value, Username: value}
	}
	return OwnerResponse{ID: value, Username: admin.Username}
}

func (s *Service) folderResponse(ctx context.Context, item model.AssetFolder) FolderResponse {
	owner := s.ownerResponse(ctx, item.OwnerAdminID)
	creator := s.ownerResponse(ctx, item.CreatorAdminID)
	parent := ""
	if item.ParentID != nil {
		parent = strconv.FormatUint(*item.ParentID, 10)
	}
	return FolderResponse{ID: strconv.FormatUint(item.ID, 10), ParentID: parent, Name: item.Name, OwnerID: owner.ID, CreatorID: creator.ID, OwnerUsername: owner.Username, CreatorUsername: creator.Username, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func (s *Service) imageResponse(item model.AssetImage) ImageResponse {
	return ImageResponse{ID: strconv.FormatUint(item.ID, 10), FolderID: strconv.FormatUint(item.FolderID, 10), OwnerID: strconv.FormatUint(item.OwnerAdminID, 10), CreatorID: strconv.FormatUint(item.CreatorAdminID, 10), OriginalName: item.OriginalName, URL: s.publicURL(item.StorageKey), MIMEType: item.MIMEType, Size: item.Size, Width: item.Width, Height: item.Height, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func (s *Service) publicURL(storageKey string) string {
	if s.uploads == nil {
		return ""
	}
	return s.uploads.PublicURL(storageKey)
}

func (s *Service) imagePage(items []model.AssetImage, total int64, page, pageSize int) ImagePage {
	result := ImagePage{Items: make([]ImageResponse, 0, len(items)), Total: total, Page: page, PageSize: pageSize}
	for _, item := range items {
		result.Items = append(result.Items, s.imageResponse(item))
	}
	result.TotalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	result.HasNextPage = page < result.TotalPages
	result.HasPreviousPage = page > 1
	return result
}

func buildTree(items []model.AssetFolder, owner func(context.Context, uint64) OwnerResponse, ctx context.Context) []FolderTreeNode {
	children := make(map[uint64][]model.AssetFolder)
	roots := make([]model.AssetFolder, 0)
	for _, item := range items {
		if item.ParentID == nil {
			roots = append(roots, item)
		} else {
			children[*item.ParentID] = append(children[*item.ParentID], item)
		}
	}
	var build func([]model.AssetFolder) []FolderTreeNode
	build = func(input []model.AssetFolder) []FolderTreeNode {
		sort.Slice(input, func(i, j int) bool {
			if input[i].Name == input[j].Name {
				return input[i].ID < input[j].ID
			}
			return input[i].Name < input[j].Name
		})
		result := make([]FolderTreeNode, 0, len(input))
		for _, item := range input {
			ownerRecord := owner(ctx, item.OwnerAdminID)
			creatorRecord := owner(ctx, item.CreatorAdminID)
			parent := ""
			if item.ParentID != nil {
				parent = strconv.FormatUint(*item.ParentID, 10)
			}
			result = append(result, FolderTreeNode{Folder: FolderResponse{ID: strconv.FormatUint(item.ID, 10), ParentID: parent, Name: item.Name, OwnerID: ownerRecord.ID, CreatorID: creatorRecord.ID, OwnerUsername: ownerRecord.Username, CreatorUsername: creatorRecord.Username, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}, Owner: ownerRecord, Creator: creatorRecord, Children: build(children[item.ID])})
		}
		return result
	}
	return build(roots)
}

func collectSubtree(items []model.AssetFolder, root uint64) []uint64 {
	children := make(map[uint64][]uint64)
	known := false
	for _, item := range items {
		if item.ID == root {
			known = true
		}
		if item.ParentID != nil {
			children[*item.ParentID] = append(children[*item.ParentID], item.ID)
		}
	}
	if !known {
		return []uint64{}
	}
	result := []uint64{root}
	for index := 0; index < len(result); index++ {
		result = append(result, children[result[index]]...)
	}
	return result
}

func folderIDs(items []model.AssetFolder) []uint64 {
	result := make([]uint64, 0, len(items))
	for _, item := range items {
		result = append(result, item.ID)
	}
	return result
}
func parentIDValue(item *model.AssetFolder) *uint64 {
	if item == nil {
		return nil
	}
	value := item.ID
	return &value
}

func normalizeImageName(current, requested string) string {
	name := upload.CleanFilename(strings.TrimSpace(requested))
	if name == "" {
		return ""
	}
	extension := filepath.Ext(current)
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if strings.TrimSpace(base) == "" {
		return ""
	}
	return strings.TrimSpace(base) + extension
}

func normalizePage(page, pageSize int) (int, int, error) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, 0, badRequest("分页参数错误")
	}
	return page, pageSize, nil
}

func parseID(value string) (uint64, error) {
	parsed, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || parsed == 0 {
		return 0, badRequest("资源 ID 必须为正整数")
	}
	return parsed, nil
}

func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }
func forbidden(message string) error  { return response.New(response.CodeForbidden, message) }
func conflict(message string) error   { return response.New(response.CodeConflict, message) }
func notFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}

func isDuplicate(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 || errors.Is(err, gorm.ErrDuplicatedKey)
}

func uploadFailureReason(err error) string {
	var public *response.Error
	if errors.As(err, &public) && public != nil {
		if public.Message == "图片文件不能为空" || public.Message == "图片处理失败，请检查文件格式" || strings.HasPrefix(public.Message, "图片大小不能超过") || public.Message == "仅支持 JPEG、PNG、WebP、AVIF、TIFF、GIF 图片" {
			return public.Message
		}
	}
	return "图片上传失败，请稍后重试"
}

var _ = sort.Slice
