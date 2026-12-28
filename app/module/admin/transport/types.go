package transport

import (
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
)

// MeResponse 合并管理员资料与授权数据。
type MeResponse struct {
	dto.PublicAdmin
	contract.AuthorizationView
}
