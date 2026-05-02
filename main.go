package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		slog.Error("Failed to load .env file", "error", err)
		os.Exit(1)
	}

	// Retrieve the GEMINI_API_KEY from environment variables
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		slog.Error("GEMINI_API_KEY not found or empty")
		os.Exit(1)
	}

	// Print the API key to stdout
	fmt.Println("GEMINI_API_KEY:", apiKey)
}
