package upload

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// Dependencies contains the inputs used to assemble the upload module.
type Dependencies struct {
	Options     Options
	Storage     ObjectStorage
	Processor   ImageProcessor
	Environment string
	OSS         OSSConfig
}

// Module contains the upload service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the upload module without making network requests or starting workers.
// Explicit Storage and Processor values take precedence over runtime adapter selection.
func NewModule(deps Dependencies) (*Module, error) {
	options := deps.Options
	storage := deps.Storage
	if storage == nil {
		switch deps.Environment {
		case "":
			// Preserve the explicit-dependency constructor path; NewService reports missing storage.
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

// RegisterRoutes registers the upload module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}

// LocalFileServer returns the local file handler when local storage is active.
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
