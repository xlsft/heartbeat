package router

import (
	"github.com/gin-gonic/gin"
	handlers "github.com/xlsft/heartbeat/internal/handlers/health"
)

func Router(router *gin.Engine) {
	router.GET("/health", handlers.Health)
}
