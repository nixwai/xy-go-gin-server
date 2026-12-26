package articlecategory

import (
	"context"
	"errors"
	"strconv"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/repository"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Service manages category lifecycle and its deletion invariant.
type Service struct {
	store      repository.Store
	references ReferencePort
	adminName  AdminNameResolver
}

// NewService creates the category application service.
func NewService(store repository.Store, references ReferencePort, adminName AdminNameResolver) *Service {
	return &Service{store: store, references: references, adminName: adminName}
}

// SetReferences attaches article-domain reference checks after both modules are wired.
func (s *Service) SetReferences(references ReferencePort) {
	if s == nil {
		return
	}
	s.references = references
}

// List returns active categories with page metadata.
func (s *Service) List(ctx context.Context, query dto.CategoryQuery) (dto.CategoryPage, error) {
	query, err := query.Normalized()
	if err != nil {
		return dto.CategoryPage{}, err
	}
	items, total, err := s.store.List(ctx, query)
	if err != nil {
		return dto.CategoryPage{}, err
	}
	result := make([]dto.CategoryResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toResponse(item))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// Options returns category selector values.
func (s *Service) Options(ctx context.Context, query dto.CategoryQuery) (dto.OptionPage, error) {
	query, err := query.Normalized()
	if err != nil {
		return dto.OptionPage{}, err
	}
	items, total, err := s.store.List(ctx, query)
	if err != nil {
		return dto.OptionPage{}, err
	}
	options := make([]dto.CategoryOption, 0, len(items))
	for _, item := range items {
		options = append(options, dto.CategoryOption{ID: strconv.FormatUint(item.ID, 10), Name: item.Name})
	}
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	}
	return dto.OptionPage{Items: options, Total: total, Page: query.Page, PageSize: query.PageSize, TotalPages: totalPages, HasNextPage: query.Page < totalPages, HasPreviousPage: query.Page > 1 && total > 0}, nil
}

// FindByID implements the narrow article category port.
func (s *Service) FindByID(ctx context.Context, id uint64, lock bool) (string, bool, error) {
	item, err := s.store.FindByID(ctx, id, lock)
	if err != nil || item == nil {
		return "", false, err
	}
	return item.Name, true, nil
}

// FindMany implements the narrow article category port.
func (s *Service) FindMany(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	items, err := s.store.FindMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[uint64]string, len(items))
	for _, item := range items {
		result[item.ID] = item.Name
	}
	return result, nil
}

// LockForReference locks and returns an active category for an article mutation.
func (s *Service) LockForReference(ctx context.Context, id uint64) (string, bool, error) {
	return s.FindByID(ctx, id, true)
}

// Create adds a category and snapshots its creator name.
func (s *Service) Create(ctx context.Context, actorID string, input dto.CreateRequest) (dto.CategoryResponse, error) {
	id, err := parseID(actorID)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 128 {
		return dto.CategoryResponse{}, badRequest("分类名称必须为1至128个字符")
	}
	creator, err := s.resolveName(ctx, actorID)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	sortOrder := 0
	if input.SortOrder.Set {
		if input.SortOrder.Value == nil {
			return dto.CategoryResponse{}, badRequest("排序必须为整数")
		}
		sortOrder = *input.SortOrder.Value
	}
	item := &model.ArticleCategory{Name: name, SortOrder: sortOrder, CreatedBy: id, CreatedByName: creator}
	err = s.store.Run(ctx, func(txctx context.Context, store repository.Store) error { return store.Create(txctx, item) })
	if err != nil {
		if isDuplicate(err) {
			return dto.CategoryResponse{}, conflict("分类名称已存在")
		}
		return dto.CategoryResponse{}, err
	}
	return toResponse(*item), nil
}

// Update changes a category without replacing omitted fields.
func (s *Service) Update(ctx context.Context, input dto.UpdateRequest) (dto.CategoryResponse, error) {
	id, err := parseID(input.ID)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	var result dto.CategoryResponse
	err = s.store.Run(ctx, func(txctx context.Context, store repository.Store) error {
		current, e := store.FindByID(txctx, id, true)
		if e != nil {
			return e
		}
		if current == nil {
			return notFound("分类不存在或已删除")
		}
		changes := map[string]any{"name": current.Name, "sort_order": current.SortOrder}
		if input.Name.Set {
			if input.Name.Value == nil {
				return badRequest("分类名称必须为字符串")
			}
			value := strings.TrimSpace(*input.Name.Value)
			if value == "" || len([]rune(value)) > 128 {
				return badRequest("分类名称必须为1至128个字符")
			}
			changes["name"] = value
		}
		if input.SortOrder.Set {
			if input.SortOrder.Value == nil {
				return badRequest("排序必须为整数")
			}
			changes["sort_order"] = *input.SortOrder.Value
		}
		if e = store.Update(txctx, id, changes); e != nil {
			if isDuplicate(e) {
				return conflict("分类名称已存在")
			}
			return e
		}
		updated, e := store.FindByID(txctx, id, false)
		if e == nil && updated != nil {
			result = toResponse(*updated)
		}
		return e
	})
	return result, err
}

// SoftDelete deletes a category only when no current domain object references it.
func (s *Service) SoftDelete(ctx context.Context, idValue string) error {
	id, err := parseID(idValue)
	if err != nil {
		return err
	}
	return s.store.Run(ctx, func(txctx context.Context, store repository.Store) error {
		current, e := store.FindByID(txctx, id, true)
		if e != nil {
			return e
		}
		if current == nil {
			return notFound("分类不存在或已删除")
		}
		if s.references != nil {
			used, e := s.references.HasCategoryReferences(txctx, id)
			if e != nil {
				return e
			}
			if used {
				return conflict("分类仍被文章、草稿或待审核版本引用，请先调整分类")
			}
		}
		return store.SoftDelete(txctx, id)
	})
}

func (s *Service) resolveName(ctx context.Context, id string) (string, error) {
	if s.adminName == nil {
		return id, nil
	}
	name, err := s.adminName(ctx, id)
	if err != nil {
		return "", err
	}
	if name == "" {
		return id, nil
	}
	return name, nil
}
func toResponse(item model.ArticleCategory) dto.CategoryResponse {
	return dto.CategoryResponse{ID: strconv.FormatUint(item.ID, 10), Name: item.Name, SortOrder: item.SortOrder, CreatedBy: strconv.FormatUint(item.CreatedBy, 10), CreatedByName: item.CreatedByName, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}
func makePage(items []dto.CategoryResponse, total int64, pageNumber, pageSize int) dto.CategoryPage {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return dto.CategoryPage{Items: items, Total: total, Page: pageNumber, PageSize: pageSize, TotalPages: totalPages, HasNextPage: pageNumber < totalPages, HasPreviousPage: pageNumber > 1 && total > 0}
}
func parseID(value string) (uint64, error) {
	if !dto.ValidID(value) {
		return 0, badRequest("分类 ID 必须为正整数字符串")
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, badRequest("分类 ID 必须为正整数字符串")
	}
	return id, nil
}
func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }
func conflict(message string) error   { return response.New(response.CodeConflict, message) }
func notFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}
func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return true
	}
	return repository.IsDuplicate(err)
}
