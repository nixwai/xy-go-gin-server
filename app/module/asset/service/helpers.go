package service

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

func buildTree(items []model.AssetFolder, owner func(context.Context, uint64) dto.OwnerResponse, ctx context.Context) []dto.FolderTreeNode {
	children := make(map[uint64][]model.AssetFolder)
	roots := make([]model.AssetFolder, 0)
	for _, item := range items {
		if item.ParentID == nil {
			roots = append(roots, item)
		} else {
			children[*item.ParentID] = append(children[*item.ParentID], item)
		}
	}
	var build func([]model.AssetFolder) []dto.FolderTreeNode
	build = func(input []model.AssetFolder) []dto.FolderTreeNode {
		sort.Slice(input, func(i, j int) bool {
			if input[i].Name == input[j].Name {
				return input[i].ID < input[j].ID
			}
			return input[i].Name < input[j].Name
		})
		result := make([]dto.FolderTreeNode, 0, len(input))
		for _, item := range input {
			ownerRecord := owner(ctx, item.OwnerAdminID)
			creatorRecord := owner(ctx, item.CreatorAdminID)
			var parent *string
			if item.ParentID != nil {
				value := strconv.FormatUint(*item.ParentID, 10)
				parent = &value
			}
			result = append(result, dto.FolderTreeNode{
				ID:        strconv.FormatUint(item.ID, 10),
				ParentID:  parent,
				Name:      item.Name,
				OwnerID:   ownerRecord.ID,
				CreatorID: creatorRecord.ID,
				CreatedAt: ginext.Time(item.CreatedAt),
				UpdatedAt: ginext.Time(item.UpdatedAt),
				Owner:     ownerRecord,
				Creator:   creatorRecord,
				Children:  build(children[item.ID]),
			})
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

func normalizeFolderName(value string) (string, error) {
	name := ginext.JSTrim(value)
	if name == "" || ginext.UTF16Length(name) > 128 {
		return "", badRequest("文件夹名称长度必须为 1 到 128 个字符")
	}
	return name, nil
}

func normalizeImageName(current, requested string) (string, error) {
	name := ginext.JSTrim(requested)
	name = strings.ReplaceAll(name, "\\", "")
	name = strings.ReplaceAll(name, "/", "")
	if name == "" {
		return "", badRequest("请输入图片名称")
	}
	extension := ""
	if index := strings.LastIndex(current, "."); index > 0 {
		extension = current[index:]
	}
	base := name
	if index := strings.LastIndex(name, "."); index >= 0 && index < len(name)-1 {
		base = name[:index]
	}
	base = ginext.JSTrim(base)
	if base == "" {
		return "", badRequest("请输入有效的图片名称")
	}
	return ginext.TruncateUTF16(base+extension, 255), nil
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

func parseID(value string) (uint64, error) { return dto.ParseID(value) }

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
		if public.Message == "图片文件不能为空" || public.Message == "图片处理失败，请检查文件格式" || public.Message == "图片实际格式与文件类型不一致" || strings.HasPrefix(public.Message, "图片大小不能超过") || public.Message == "仅支持 JPEG、PNG、WebP、AVIF、TIFF、GIF 图片" {
			return public.Message
		}
	}
	return "图片上传失败，请稍后重试"
}

var _ = sort.Slice
