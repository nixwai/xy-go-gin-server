package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerLocalFiles(engine *gin.Engine, handler http.Handler) {
	if handler == nil {
		return
	}
	engine.GET("/images/*filepath", gin.WrapH(handler))
	engine.GET("/assets/*filepath", gin.WrapH(handler))
}
