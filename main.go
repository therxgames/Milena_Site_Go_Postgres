package main

import (
	"milena/internal/config"
	"milena/internal/database"
	"milena/internal/router"
)

func main() {
	config.Init()
	database.Init()
	router.Init()
}
