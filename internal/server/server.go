package server

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/xlsft/heartbeat/internal/router"
)

func Run() {
	app := gin.New(); app.Use(gin.Logger()); app.Use(gin.Recovery())
	router.Router(app)
	log.Fatal(app.Run(":8080"))
}
