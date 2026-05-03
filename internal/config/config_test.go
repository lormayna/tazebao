package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lormayna/tazebao/internal/config"
)

func setupTestEnv(t *testing.T, tmpDir string) {
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get wd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	oldPath := os.Getenv("PATH")
	os.Clearenv()
	t.Setenv("PATH", oldPath)

	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
	})
}

func TestLoadConfigSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_TITLE=Test Feed
RSS_FEED_LINK=https://example.com
HTTP_PORT=8081
NEWS_COUNT=7
RSS_FEED_KEY=custom.xml
TRACKING_BASE_URL=https://tracking.example.com
S3_ENDPOINT=https://s3.example.com
S3_REGION=us-east-1
S3_ACCESS_KEY_ID=access
S3_SECRET_ACCESS_KEY=secret
S3_BUCKET=bucket
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.APIKey != "test-key" {
		t.Fatalf("expected APIKey=test-key, got %q", cfg.APIKey)
	}
	if cfg.RSSFeedTitle != "Test Feed" {
		t.Fatalf("expected RSSFeedTitle=Test Feed, got %q", cfg.RSSFeedTitle)
	}
	if cfg.RSSFeedLink != "https://example.com" {
		t.Fatalf("expected RSSFeedLink=https://example.com, got %q", cfg.RSSFeedLink)
	}
	if cfg.HTTPPort != ":8081" {
		t.Fatalf("expected HTTPPort=:8081, got %q", cfg.HTTPPort)
	}
	if cfg.NewsCount != 7 {
		t.Fatalf("expected NewsCount=7, got %d", cfg.NewsCount)
	}
	if cfg.TrackingBaseURL != "https://tracking.example.com" {
		t.Fatalf("expected TrackingBaseURL=https://tracking.example.com, got %q", cfg.TrackingBaseURL)
	}
	if cfg.RSSFeedKey != "custom.xml" {
		t.Fatalf("expected RSSFeedKey=custom.xml, got %q", cfg.RSSFeedKey)
	}
}

func TestLoadConfigMissingRSSFeedTitle(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_LINK=https://example.com
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	_, err := config.LoadConfig()
	if err == nil {
		t.Fatal("expected LoadConfig to fail without RSS_FEED_TITLE")
	}
}

func TestLoadConfigInvalidNewsCountUsesDefault(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_TITLE=Test Feed
RSS_FEED_LINK=https://example.com
NEWS_COUNT=not-a-number
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.NewsCount != config.DefaultNewsCount {
		t.Fatalf("expected NewsCount=%d, got %d", config.DefaultNewsCount, cfg.NewsCount)
	}
}

func TestLoadConfigScheduleTimeValid(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_TITLE=Test Feed
RSS_FEED_LINK=https://example.com
SCHEDULE_TIME=14:30
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.ScheduleTime != "14:30" {
		t.Fatalf("expected ScheduleTime=14:30, got %q", cfg.ScheduleTime)
	}
}

func TestLoadConfigScheduleTimeInvalidUsesDefault(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_TITLE=Test Feed
RSS_FEED_LINK=https://example.com
SCHEDULE_TIME=25:99
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.ScheduleTime != config.DefaultScheduleTime {
		t.Fatalf("expected ScheduleTime=%s (default), got %q", config.DefaultScheduleTime, cfg.ScheduleTime)
	}
}

func TestLoadConfigScheduleTimeEmptyUsesDefault(t *testing.T) {
	tmpDir := t.TempDir()
	setupTestEnv(t, tmpDir)

	env := `GEMINI_API_KEY=test-key
RSS_FEED_TITLE=Test Feed
RSS_FEED_LINK=https://example.com
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if cfg.ScheduleTime != config.DefaultScheduleTime {
		t.Fatalf("expected ScheduleTime=%s (default), got %q", config.DefaultScheduleTime, cfg.ScheduleTime)
	}
}
