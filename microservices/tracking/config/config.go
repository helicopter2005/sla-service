package config

import (
	"log"
	"os"
)

type Config struct{ Mock bool }

func LoadConfig() Config {
	env := os.Getenv("APP_ENV")
	if env != "test" && env != "development" {
		log.Fatal("unsafe profile")
	}
	return Config{Mock: os.Getenv("MOCK") == "true"}
}
