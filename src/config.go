package main

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var (
	cacheMaxAgeSeconds    int
	cacheMaxAgeConfigured bool
)

func LoadConfig() {
	err := godotenv.Load()
	// Missing .env is OK when all configuration comes from the environment (e.g. containers).
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}
	if s := strings.TrimSpace(os.Getenv("CACHE_CONTROL_TIME_SECONDS")); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			log.Fatalf("CACHE_CONTROL_TIME_SECONDS must be a non-negative integer, got %q", s)
		}
		cacheMaxAgeSeconds = n
		cacheMaxAgeConfigured = true
	}
}
