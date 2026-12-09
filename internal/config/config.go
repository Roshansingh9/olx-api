package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	Port string
	Env  string
}

func MustLoad() Config {

	// Load environment variables
	godotenv.Load()

	// Get PORT from environment
	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is required")
	}

	return Config{
		Port: port,
		Env:  env,
	}
}
