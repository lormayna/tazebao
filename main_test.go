package main

import (
    "testing"

    "github.com/lormayna/tazebao/internal/db"
)

func TestGenerateTrackingURL(t *testing.T) {
    url, token := db.GenerateTrackingURL("http://example.com")
    if url == "" || token == "" {
        t.Error("GenerateTrackingURL returned empty URL or token")
    }
    if len(token) != 16 {
        t.Errorf("Expected token length 16, got %d", len(token))
    }
}
