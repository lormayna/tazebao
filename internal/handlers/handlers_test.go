package handlers

import (
    "net/http"
    "net/http/httptest"
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/lormayna/tazebao/internal/db"
    "github.com/lormayna/tazebao/internal/models"
)

func setupTestDB(t *testing.T) func() {
    tmpDir := t.TempDir()
    dbPath := filepath.Join(tmpDir, "test.db")
    if err := db.InitDB(dbPath); err != nil {
        t.Fatalf("failed to init test db: %v", err)
    }
    return func() {
        if err := db.CloseDB(); err != nil {
            t.Fatalf("failed to close db: %v", err)
        }
        _ = os.Remove(dbPath)
    }
}

func insertArticle(t *testing.T, article *models.Article) string {
    article.Date = time.Now().UTC()
    if err := db.SaveArticle(article, "http://localhost:8080"); err != nil {
        t.Fatalf("failed to save article: %v", err)
    }
    if article.TrackingUrl == nil {
        t.Fatal("tracking url was not set")
    }
    return *article.TrackingUrl
}

func TestTrackingHandlerMissingToken(t *testing.T) {
    cleanup := setupTestDB(t)
    defer cleanup()

    req := httptest.NewRequest(http.MethodGet, "/t/", nil)
    w := httptest.NewRecorder()

    h := http.HandlerFunc(TrackingHandler)
    h.ServeHTTP(w, req)

    if w.Code != http.StatusBadRequest {
        t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
    }
}

func TestTrackingHandlerRedirect(t *testing.T) {
    cleanup := setupTestDB(t)
    defer cleanup()

    article := &models.Article{
        Title:   "Test",
        Excerpt: "Excerpt",
        Source:  "Source",
        Link:    "https://example.com/article",
        Tags:    []string{"tag1", "tag2"},
    }
    trackingURL := insertArticle(t, article)

    router := chi.NewRouter()
    router.Get("/t/{token}", TrackingHandler)

    req := httptest.NewRequest(http.MethodGet, trackingURL, nil)
    req.Header.Set("User-Agent", "Go-Test")
    w := httptest.NewRecorder()

    router.ServeHTTP(w, req)

    if w.Code != http.StatusFound {
        t.Fatalf("expected status %d, got %d", http.StatusFound, w.Code)
    }

    loc := w.Header().Get("Location")
    if loc != article.Link {
        t.Fatalf("expected redirect to %s, got %s", article.Link, loc)
    }
}

func TestGetRemoteIPXForwardedFor(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/t/sometoken", nil)
    req.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.1")

    ip := getRemoteIP(req)
    if ip != "203.0.113.1" {
        t.Fatalf("expected IP 203.0.113.1, got %s", ip)
    }
}

func TestGetRemoteIPXRealIP(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/t/sometoken", nil)
    req.Header.Set("X-Real-IP", "198.51.100.2")

    ip := getRemoteIP(req)
    if ip != "198.51.100.2" {
        t.Fatalf("expected IP 198.51.100.2, got %s", ip)
    }
}

func TestGetRemoteIPRemoteAddr(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/t/sometoken", nil)
    req.RemoteAddr = "192.0.2.1:12345"

    ip := getRemoteIP(req)
    if ip != "192.0.2.1" {
        t.Fatalf("expected IP 192.0.2.1, got %s", ip)
    }
}
