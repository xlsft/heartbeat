package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/xlsft/heartbeat/internal/server"
)

func main() {
	err := godotenv.Load(); if err != nil { log.Fatal("Could not locate .env file") }
	server.Run()
}
