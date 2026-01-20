package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/xlsft/heartbeat/internal/logger"
	"github.com/xlsft/heartbeat/internal/server"
)

func main() {
	logger.Init()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Could not locate .env file")
	}
	port, _ := os.LookupEnv("PORT")
	server.Run(port)
}
