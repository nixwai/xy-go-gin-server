package upload

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// Dependencies 保存组装上传模块所需的输入。
type Dependencies struct {
	Options     Options
	Storage     ObjectStorage
	Processor   ImageProcessor
	Environment string
	OSS         OSSConfig
}

// Module 持有单个应用实例的上传服务。
type Module struct {
	Service *Service
}

// NewModule 组装上传模块，不发起网络请求或启动后台任务；显式 Storage 和 Processor 优先于运行时适配器选择。
func NewModule(deps Dependencies) (*Module, error) {
	options := deps.Options
	storage := deps.Storage
	if storage == nil {
		switch deps.Environment {
		case "":
			// 保留显式依赖构造路径；缺少存储时由 NewService 返回错误。
		case "test":
			storage = NewMemoryStorage()
		default:
			if completeOSSConfig(deps.OSS) {
				selected, err := NewAliOSSStorage(deps.OSS)
				if err != nil {
					return nil, fmt.Errorf("configure OSS storage: %w", err)
				}
				storage = selected
			} else if deps.Environment != "development" {
				return nil, fmt.Errorf("production upload storage requires complete OSS configuration")
			} else {
				selected, err := NewLocalStorage(DefaultLocalStorageDir)
				if err != nil {
					return nil, fmt.Errorf("configure local upload storage: %w", err)
				}
				storage = selected
				if strings.TrimSpace(options.PublicBaseURL) == "" {
					options.PublicBaseURL = "/"
				}
			}
		}
	}
	svc, err := NewService(options, storage, deps.Processor)
	if err != nil {
		return nil, err
	}
	return &Module{Service: svc}, nil
}

// RegisterRoutes 注册上传模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}

// LocalFileServer 在启用本地存储时返回本地文件处理器。
func (m *Module) LocalFileServer() http.Handler {
	if m == nil || m.Service == nil {
		return nil
	}
	return m.Service.LocalFileServer()
}

func completeOSSConfig(cfg OSSConfig) bool {
	return strings.TrimSpace(cfg.Region) != "" &&
		strings.TrimSpace(cfg.Bucket) != "" &&
		strings.TrimSpace(cfg.AccessKeyID) != "" &&
		strings.TrimSpace(cfg.AccessKeySecret) != ""
}
