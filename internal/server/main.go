package server

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/xlsft/heartbeat/internal/router"
)

func Run(port string) {
	app := gin.New()
	app.Use(gin.Logger())
	app.Use(gin.Recovery())
	router.Router(app)
	log.Fatal(app.Run(fmt.Sprint(":", port)))
}
