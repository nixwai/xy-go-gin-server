package transport

import (
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
)

// MeResponse combines the administrator profile and authorization data.
type MeResponse struct {
	dto.PublicAdmin
	contract.AuthorizationView
}
