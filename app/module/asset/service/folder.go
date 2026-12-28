package service

import (
	"context"
	"sort"
	"strconv"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
)

func (s *Service) GetTree(ctx context.Context, actorID string, all bool) (dto.FolderTreeResponse, error) {
	actor, err := parseID(actorID)
	if err != nil {
		return dto.FolderTreeResponse{}, err
	}
	var ownerID *uint64
	if all {
		if err := s.requireGlobalFolderPermission(ctx, actorID); err != nil {
			return dto.FolderTreeResponse{}, err
		}
	} else {
		ownerID = &actor
		if err := s.requirePermission(ctx, actorID, contract.PermissionFolderRead); err != nil {
			return dto.FolderTreeResponse{}, err
		}
	}
	items, err := s.folders.List(ctx, ownerID)
	if err != nil {
		return dto.FolderTreeResponse{}, err
	}
	ownerIDs := make(map[uint64]struct{}, len(items))
	for _, item := range items {
		ownerIDs[item.OwnerAdminID] = struct{}{}
	}
	if !all {
		ownerIDs[actor] = struct{}{}
	}
	owners := make([]dto.OwnerResponse, 0, len(ownerIDs))
	for id := range ownerIDs {
		owners = append(owners, s.ownerResponse(ctx, id))
	}
	sort.Slice(owners, func(i, j int) bool {
		left, _ := strconv.ParseUint(owners[i].ID, 10, 64)
		right, _ := strconv.ParseUint(owners[j].ID, 10, 64)
		return left < right
	})

	byOwner := make(map[uint64][]model.AssetFolder)
	for _, item := range items {
		byOwner[item.OwnerAdminID] = append(byOwner[item.OwnerAdminID], item)
	}
	result := dto.FolderTreeResponse{Owners: make([]dto.FolderOwnerTree, 0, len(owners))}
	for _, owner := range owners {
		id, _ := strconv.ParseUint(owner.ID, 10, 64)
		result.Owners = append(result.Owners, dto.FolderOwnerTree{Owner: owner, Children: buildTree(byOwner[id], s.ownerResponse, ctx)})
	}
	return result, nil
}

// CreateFolder creates a folder under an optional parent and owner.
func (s *Service) CreateFolder(ctx context.Context, actorID string, request dto.FolderRequest) (dto.FolderResponse, error) {
	actor, err := parseID(actorID)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	var parent *model.AssetFolder
	if request.ParentID != nil {
		parentID, parseErr := parseID(*request.ParentID)
		if parseErr != nil {
			return dto.FolderResponse{}, parseErr
		}
		parent, err = s.requireFolder(ctx, parentID)
		if err != nil {
			return dto.FolderResponse{}, err
		}
	}
	ownerID := actor
	if parent != nil {
		ownerID = parent.OwnerAdminID
	}
	if request.OwnerID != nil {
		requested, parseErr := parseID(*request.OwnerID)
		if parseErr != nil {
			return dto.FolderResponse{}, parseErr
		}
		if parent != nil && requested != parent.OwnerAdminID {
			return dto.FolderResponse{}, forbidden("父子文件夹必须属于同一拥有者")
		}
		ownerID = requested
	}
	if ownerID != actor {
		if err := s.requireGlobalFolderPermission(ctx, actorID); err != nil {
			return dto.FolderResponse{}, err
		}
	}
	if err := s.requireAdmin(ctx, ownerID); err != nil {
		return dto.FolderResponse{}, err
	}
	name, err := normalizeFolderName(request.Name)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	parentID := parentIDValue(parent)
	duplicate, err := s.folders.FindByName(ctx, ownerID, parentID, name, nil)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	if duplicate != nil {
		return dto.FolderResponse{}, conflict("同级文件夹名称已存在")
	}
	item := &model.AssetFolder{Name: name, ParentID: parentID, OwnerAdminID: ownerID, CreatorAdminID: actor}
	if err := s.folders.Create(ctx, item); err != nil {
		if isDuplicate(err) {
			return dto.FolderResponse{}, conflict("同级文件夹名称已存在")
		}
		return dto.FolderResponse{}, err
	}
	return s.folderResponse(ctx, *item), nil
}

// UpdateFolder renames one active folder without changing its ownership.
func (s *Service) UpdateFolder(ctx context.Context, actorID string, request dto.UpdateFolderRequest) (dto.FolderResponse, error) {
	if _, err := parseID(actorID); err != nil {
		return dto.FolderResponse{}, err
	}
	id, err := parseID(request.ID)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	item, err := s.requireFolder(ctx, id)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	if err := s.requireFolderManageAccess(ctx, actorID, item.OwnerAdminID); err != nil {
		return dto.FolderResponse{}, err
	}
	name, err := normalizeFolderName(request.Name)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	duplicate, err := s.folders.FindByName(ctx, item.OwnerAdminID, item.ParentID, name, &id)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	if duplicate != nil {
		return dto.FolderResponse{}, conflict("同级文件夹名称已存在")
	}
	if err := s.folders.UpdateName(ctx, id, name); err != nil {
		if isDuplicate(err) {
			return dto.FolderResponse{}, conflict("同级文件夹名称已存在")
		}
		return dto.FolderResponse{}, err
	}
	updated, err := s.requireFolder(ctx, id)
	if err != nil {
		return dto.FolderResponse{}, err
	}
	return s.folderResponse(ctx, *updated), nil
}

// SoftDeleteFolder removes a leaf folder and its direct images from active queries.
func (s *Service) SoftDeleteFolder(ctx context.Context, actorID string, request dto.IDRequest) (any, error) {
	id, err := parseID(request.ID)
	if err != nil {
		return nil, err
	}
	item, err := s.requireFolder(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireFolderManageAccess(ctx, actorID, item.OwnerAdminID); err != nil {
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
