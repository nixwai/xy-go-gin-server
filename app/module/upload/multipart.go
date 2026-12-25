package upload

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// ParseMultipart reads one file field and whitelisted text fields into memory.
func (s *Service) ParseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parseMultipart(c, field, maxFiles, allowedFields...)
}

// ParseMultipartPartial reads an asset batch using the configured file-count and size limits.
func (s *Service) ParseMultipartPartial(c *gin.Context, field string, allowedFields ...string) ([]File, map[string]string, error) {
	return s.parseMultipart(c, field, s.options.MaxFiles, allowedFields...)
}

func (s *Service) parseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string]string, error) {
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "multipart/form-data" {
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}
	if c.Request.Body != nil {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, s.options.MemoryBudget+16*1024*1024)
	}
	if err := c.Request.ParseMultipartForm(s.options.MemoryBudget); err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.options.MemoryBudget))
		}
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}
	defer form.RemoveAll()

	allowed := make(map[string]struct{}, len(allowedFields))
	for _, name := range allowedFields {
		allowed[name] = struct{}{}
	}
	for name, entries := range form.Value {
		if len(allowed) == 0 {
			return nil, nil, badRequest()
		}
		if _, ok := allowed[name]; !ok {
			return nil, nil, response.New(response.CodeBadRequest, "不允许提交字段："+name)
		}
		if len(entries) > 1 {
			return nil, nil, response.New(response.CodeBadRequest, "请求参数错误")
		}
	}
	for name := range form.File {
		if name != field {
			return nil, nil, badRequest()
		}
	}
	headers := form.File[field]
	if len(headers) == 0 {
		return nil, nil, response.New(response.CodeBadRequest, "请选择要上传的图片")
	}
	if maxFiles > 0 && len(headers) > maxFiles {
		return nil, nil, badRequest()
	}
	for _, header := range headers {
		if header == nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		if header.Size > s.options.MaxFileSize {
			return nil, nil, requestTooLarge()
		}
	}
	var totalSize int64
	for _, header := range headers {
		totalSize += header.Size
	}
	if totalSize > s.options.MemoryBudget {
		return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.options.MemoryBudget))
	}

	files := make([]File, 0, len(headers))
	var readTotal int64
	for _, header := range headers {
		opened, openErr := header.Open()
		if openErr != nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		data, readErr := io.ReadAll(io.LimitReader(opened, s.options.MaxFileSize+1))
		closeErr := opened.Close()
		if readErr != nil || closeErr != nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		if int64(len(data)) > s.options.MaxFileSize {
			return nil, nil, requestTooLarge()
		}
		readTotal += int64(len(data))
		if readTotal > s.options.MemoryBudget {
			return nil, nil, response.New(response.CodeBadRequest, fmt.Sprintf("本次上传文件总大小不能超过 %d 字节", s.options.MemoryBudget))
		}
		size := header.Size
		if size <= 0 {
			size = int64(len(data))
		}
		files = append(files, File{
			FieldName:    field,
			OriginalName: CleanFilename(header.Filename),
			MIMEType:     strings.TrimSpace(header.Header.Get("Content-Type")),
			Size:         size,
			Buffer:       data,
		})
	}

	values := make(map[string]string, len(form.Value))
	for name, entries := range form.Value {
		if len(entries) > 0 {
			values[name] = entries[0]
		}
	}
	return files, values, nil
}

// MultipartBodyLimit returns a middleware limit suitable for the configured file boundary.
func (s *Service) MultipartBodyLimit() int64 {
	return s.options.MaxFileSize*int64(s.options.MaxFiles) + 1024*1024
}

func badRequest() error {
	return response.New(response.CodeBadRequest, "请求参数错误")
}

func requestTooLarge() error {
	return response.New(response.CodeBadRequest, "请求内容过大")
}
