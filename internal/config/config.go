package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

var JWTSecretKey string

func Init() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	JWTSecretKey = os.Getenv("JWT_SECRET_KEY")
}
