package transport

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Parser 读取有界多部分请求，不依赖图片处理或存储。
type Parser struct {
	memoryBudget int64
	maxFileSize  int64
	maxFiles     int
}

// NewParser 使用显式请求限制创建多部分表单解析器。
func NewParser(memoryBudget, maxFileSize int64, maxFiles int) *Parser {
	return &Parser{memoryBudget: memoryBudget, maxFileSize: maxFileSize, maxFiles: maxFiles}
}

// ParseMultipart 将一个文件字段和白名单文本字段读入内存。
func (s *Parser) ParseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]contract.File, map[string]string, error) {
	files, entries, err := s.parseMultipartValues(c, field, maxFiles, true, allowedFields...)
	if err != nil {
		return nil, nil, err
	}
	values := make(map[string]string, len(entries))
	for name, items := range entries {
		if len(items) > 1 {
			return nil, nil, badRequest()
		}
		if len(items) == 1 {
			values[name] = items[0]
		}
	}
	return files, values, nil
}

// ParseMultipartValues 读取多部分表单值，并保留重复文本字段供 DTO 校验。
func (s *Parser) ParseMultipartValues(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]contract.File, map[string][]string, error) {
	return s.parseMultipartValues(c, field, maxFiles, false, allowedFields...)
}

// ParseMultipartPartial 按配置的文件数和大小限制读取资源库批量上传。
func (s *Parser) ParseMultipartPartial(c *gin.Context, field string, allowedFields ...string) ([]contract.File, map[string]string, error) {
	return s.ParseMultipart(c, field, s.maxFiles, allowedFields...)
}

// ParseMultipartPartialValues 按配置限制读取资源库批量上传，并保留重复文本字段供 DTO 校验。
func (s *Parser) ParseMultipartPartialValues(c *gin.Context, field string, allowedFields ...string) ([]contract.File, map[string][]string, error) {
	return s.ParseMultipartValues(c, field, s.maxFiles, allowedFields...)
}

func (s *Parser) parseMultipartValues(c *gin.Context, field string, maxFiles int, requireFiles bool, allowedFields ...string) ([]contract.File, map[string][]string, error) {
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "multipart/form-data" {
		return nil, nil, response.New(response.CodeBadRequest, "请求参数错误")
	}
	if c.Request.Body != nil {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, s.memoryBudget+16*1024*1024)
	}
	if err := c.Request.ParseMultipartForm(s.memoryBudget); err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.memoryBudget))
		}
		return nil, nil, response.New(response.CodeBadRequest, "请求参数错误")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, nil, response.New(response.CodeBadRequest, "请求参数错误")
	}
	defer form.RemoveAll()

	allowed := make(map[string]struct{}, len(allowedFields))
	for _, name := range allowedFields {
		allowed[name] = struct{}{}
	}
	for name := range form.Value {
		if len(allowed) == 0 {
			return nil, nil, badRequest()
		}
		if _, ok := allowed[name]; !ok {
			return nil, nil, response.New(response.CodeBadRequest, "不允许提交字段："+name)
		}
	}
	for name := range form.File {
		if name != field {
			return nil, nil, badRequest()
		}
	}
	headers := form.File[field]
	if len(headers) == 0 && requireFiles {
		return nil, nil, response.New(response.CodeBadRequest, "请选择要上传的图片")
	}
	if maxFiles > 0 && len(headers) > maxFiles {
		return nil, nil, badRequest()
	}
	for _, header := range headers {
		if header == nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		if header.Size > s.maxFileSize {
			return nil, nil, requestTooLarge()
		}
	}
	var totalSize int64
	for _, header := range headers {
		totalSize += header.Size
	}
	if totalSize > s.memoryBudget {
		return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.memoryBudget))
	}

	files := make([]contract.File, 0, len(headers))
	var readTotal int64
	for _, header := range headers {
		opened, openErr := header.Open()
		if openErr != nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		data, readErr := io.ReadAll(io.LimitReader(opened, s.maxFileSize+1))
		closeErr := opened.Close()
		if readErr != nil || closeErr != nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		if int64(len(data)) > s.maxFileSize {
			return nil, nil, requestTooLarge()
		}
		readTotal += int64(len(data))
		if readTotal > s.memoryBudget {
			return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.memoryBudget))
		}
		size := header.Size
		if size <= 0 {
			size = int64(len(data))
		}
		files = append(files, contract.File{
			FieldName:    field,
			OriginalName: contract.CleanFilename(header.Filename),
			MIMEType:     strings.TrimSpace(header.Header.Get("Content-Type")),
			Size:         size,
			Buffer:       data,
		})
	}

	values := make(map[string][]string, len(form.Value))
	for name, entries := range form.Value {
		values[name] = append([]string(nil), entries...)
	}
	return files, values, nil
}

// MultipartBodyLimit 返回适用于已配置文件边界的中间件请求体限制。
func (s *Parser) MultipartBodyLimit() int64 {
	return s.maxFileSize*int64(s.maxFiles) + 1024*1024
}

func badRequest() error {
	return response.New(response.CodeBadRequest, "请求参数错误")
}

func requestTooLarge() error {
	return response.New(response.CodeBadRequest, "请求内容过大")
}
