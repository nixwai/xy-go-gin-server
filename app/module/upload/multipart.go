package upload

import (
	"io"
	"mime"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// ParseMultipart reads one file field and whitelisted text fields into memory.
func (s *Service) ParseMultipart(c *gin.Context, field string, maxFiles int, allowedFields ...string) ([]File, map[string]string, error) {
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "multipart/form-data" {
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}
	if maxFiles < 1 {
		return nil, nil, response.New(response.CodeBadRequest, "上传数量限制无效")
	}
	if err := c.Request.ParseMultipartForm(s.options.MemoryBudget); err != nil {
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, nil, response.New(response.CodeBadRequest, "请求格式错误")
	}

	allowed := make(map[string]struct{}, len(allowedFields))
	for _, name := range allowedFields {
		allowed[name] = struct{}{}
	}
	for name := range form.Value {
		if _, ok := allowed[name]; !ok {
			return nil, nil, response.New(response.CodeBadRequest, "不允许提交字段："+name)
		}
	}
	for name := range form.File {
		if name != field {
			return nil, nil, response.New(response.CodeBadRequest, "不允许提交字段："+name)
		}
	}
	headers := form.File[field]
	if len(headers) == 0 {
		return nil, nil, response.New(response.CodeBadRequest, "请选择要上传的图片")
	}
	if len(headers) > maxFiles {
		return nil, nil, response.New(response.CodeBadRequest, "上传文件数量超过限制")
	}

	files := make([]File, 0, len(headers))
	for _, header := range headers {
		if header == nil || header.Size > s.options.MaxFileSize {
			return nil, nil, response.New(response.CodeBadRequest, "图片大小超过限制")
		}
		opened, openErr := header.Open()
		if openErr != nil {
			return nil, nil, response.New(response.CodeBadRequest, "上传文件读取失败")
		}
		data, readErr := io.ReadAll(io.LimitReader(opened, s.options.MaxFileSize+1))
		closeErr := opened.Close()
		if readErr != nil || closeErr != nil || int64(len(data)) > s.options.MaxFileSize {
			return nil, nil, response.New(response.CodeBadRequest, "图片大小超过限制")
		}
		files = append(files, File{
			FieldName:    field,
			OriginalName: CleanFilename(header.Filename),
			MIMEType:     strings.TrimSpace(header.Header.Get("Content-Type")),
			Size:         int64(len(data)),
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
