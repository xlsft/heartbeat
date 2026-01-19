package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xlsft/heartbeat/pkg/sysfetch"
)

func Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{ "data": sysfetch.Fetch() })
}
