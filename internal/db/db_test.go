package db

import (
    "database/sql"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "testing"
    "time"

    "github.com/lormayna/tazebao/internal/models"
    _ "github.com/mattn/go-sqlite3"
)

func setupTempDB(t *testing.T) string {
    t.Helper()
    tmpDir := t.TempDir()
    dbPath := filepath.Join(tmpDir, "test.db")
    if err := InitDB(dbPath); err != nil {
        t.Fatalf("failed to init temp db: %v", err)
    }
    return dbPath
}

func TestSaveArticleGeneratesTrackingURL(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    article := &models.Article{
        Title:   "Test Article",
        Excerpt: "Excerpt",
        Source:  "Source",
        Link:    "https://example.com/article",
        Date:    time.Now().UTC(),
        Tags:    []string{"tag1"},
    }

    if err := SaveArticle(article, "http://localhost:8080"); err != nil {
        t.Fatalf("SaveArticle failed: %v", err)
    }
    if article.TrackingUrl == nil || *article.TrackingUrl == "" {
        t.Fatalf("expected tracking URL to be generated")
    }
    if !strings.Contains(*article.TrackingUrl, "/t/") {
        t.Fatalf("unexpected tracking URL format: %s", *article.TrackingUrl)
    }
}

func TestGetArticleLinkByTrackingToken(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    article := &models.Article{
        Title:   "Tracking Article",
        Excerpt: "Excerpt",
        Source:  "Source",
        Link:    "https://example.com/track",
        Date:    time.Now().UTC(),
        Tags:    []string{"track"},
    }
    if err := SaveArticle(article, "http://localhost:8080"); err != nil {
        t.Fatalf("SaveArticle failed: %v", err)
    }
    if article.TrackingUrl == nil {
        t.Fatal("expected tracking URL to be set")
    }

    parsed, err := url.Parse(*article.TrackingUrl)
    if err != nil {
        t.Fatalf("failed to parse tracking URL: %v", err)
    }
    token := filepath.Base(parsed.Path)

    link, err := GetArticleLinkByTrackingToken(token)
    if err != nil {
        t.Fatalf("GetArticleLinkByTrackingToken failed: %v", err)
    }
    if link != article.Link {
        t.Fatalf("expected link %q got %q", article.Link, link)
    }
}

func TestGetLastArticlesReturnsMostRecentFirst(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    older := &models.Article{
        Title:   "Older",
        Excerpt: "Old",
        Source:  "Source",
        Link:    "https://example.com/old",
        Date:    time.Now().UTC().Add(-time.Hour),
        Tags:    []string{"old"},
    }
    newer := &models.Article{
        Title:   "Newer",
        Excerpt: "New",
        Source:  "Source",
        Link:    "https://example.com/new",
        Date:    time.Now().UTC(),
        Tags:    []string{"new"},
    }

    if err := SaveArticle(older, "http://localhost:8080"); err != nil {
        t.Fatalf("SaveArticle older failed: %v", err)
    }
    if err := SaveArticle(newer, "http://localhost:8080"); err != nil {
        t.Fatalf("SaveArticle newer failed: %v", err)
    }

    articles, err := GetLastArticles(1)
    if err != nil {
        t.Fatalf("GetLastArticles failed: %v", err)
    }
    if len(articles) != 1 {
        t.Fatalf("expected 1 article, got %d", len(articles))
    }
    if articles[0].Title != "Newer" {
        t.Fatalf("expected newest article first, got %q", articles[0].Title)
    }
}

func TestTrackClickInsertsClickRecord(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    article := &models.Article{
        Title:   "Click Article",
        Excerpt: "Excerpt",
        Source:  "Source",
        Link:    "https://example.com/click",
        Date:    time.Now().UTC(),
        Tags:    []string{"click"},
    }
    if err := SaveArticle(article, "http://localhost:8080"); err != nil {
        t.Fatalf("SaveArticle failed: %v", err)
    }
    if article.TrackingUrl == nil {
        t.Fatal("expected tracking URL to be set")
    }

    parsed, err := url.Parse(*article.TrackingUrl)
    if err != nil {
        t.Fatalf("failed to parse tracking URL: %v", err)
    }
    token := filepath.Base(parsed.Path)

    if err := TrackClick(token, "127.0.0.1", "Go-Test"); err != nil {
        t.Fatalf("TrackClick failed: %v", err)
    }

    verifyDB, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        t.Fatalf("failed to open verify db: %v", err)
    }
    defer verifyDB.Close()

    var count int
    row := verifyDB.QueryRow(`SELECT COUNT(*) FROM tracking_clicks WHERE tracking_token = ?`, token)
    if err := row.Scan(&count); err != nil {
        t.Fatalf("failed to query tracking_clicks: %v", err)
    }
    if count != 1 {
        t.Fatalf("expected 1 click record, got %d", count)
    }
}

func TestGenerateTrackingURLUsesBaseURL(t *testing.T) {
    trackingURL, token := GenerateTrackingURL("https://example.com/base")
    if token == "" {
        t.Fatal("expected a token")
    }
    if !strings.HasPrefix(trackingURL, "https://example.com/base/t/") {
        t.Fatalf("unexpected tracking URL %q", trackingURL)
    }
    if len(token) != 16 {
        t.Fatalf("expected token length 16, got %d", len(token))
    }
}

func TestGetArticleLinkByTrackingTokenNotFound(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    _, err := GetArticleLinkByTrackingToken("unknown-token")
    if err == nil {
        t.Fatal("expected error for unknown tracking token")
    }
}

func TestTrackClickReturnsErrorForUnknownToken(t *testing.T) {
    dbPath := setupTempDB(t)
    defer func() {
        _ = CloseDB()
        _ = os.Remove(dbPath)
    }()

    err := TrackClick("unknown-token", "127.0.0.1", "Go-Test")
    if err == nil {
        t.Fatal("expected error for TrackClick with unknown token")
    }
}

func TestGenerateTrackingURLUsesDefaultBaseURL(t *testing.T) {
    trackingURL, token := GenerateTrackingURL("")
    if token == "" {
        t.Fatal("expected a token")
    }
    if !strings.HasPrefix(trackingURL, "http://localhost:8080/t/") {
        t.Fatalf("expected default base URL prefix, got %q", trackingURL)
    }
    if len(token) != 16 {
        t.Fatalf("expected token length 16, got %d", len(token))
    }
}
