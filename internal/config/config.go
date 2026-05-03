package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"log/slog"

	"github.com/joho/godotenv"
	"github.com/lormayna/tazebao/internal/rss"
)

type Config struct {
	APIKey             string
	Model              string
	NewsCount          int
	TrackingBaseURL    string
	DBPath             string
	RSSFeedTitle       string
	RSSFeedLink        string
	RSSFeedDescription string
	RSSFeedKey         string
	HTTPPort           string
	S3Config           rss.S3Config
	ScheduleTime       string
}

const (
	DefaultModel            = "gemini-2.0-flash"
	DefaultNewsCount        = 5
	MaxNewsCount            = 10
	DefaultTrackingBaseURL  = "http://localhost:8080"
	DefaultDBPath           = "./articles.db"
	DefaultRSSFeedKey       = "feed.xml"
	DefaultHTTPPort         = ":8080"
	DefaultScheduleTime    = "09:00"
)

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		Model:           DefaultModel,
		NewsCount:       DefaultNewsCount,
		TrackingBaseURL: DefaultTrackingBaseURL,
		DBPath:          DefaultDBPath,
		RSSFeedKey:      DefaultRSSFeedKey,
		HTTPPort:        DefaultHTTPPort,
		ScheduleTime:    DefaultScheduleTime,
	}

	cfg.APIKey = os.Getenv("GEMINI_API_KEY")
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not found or empty")
	}

	if model := os.Getenv("GEMINI_MODEL"); model != "" {
		cfg.Model = model
	} else {
		slog.Warn("GEMINI_MODEL not set, using default", "model", cfg.Model)
	}

	if countStr := os.Getenv("NEWS_COUNT"); countStr != "" {
		parsed, err := strconv.Atoi(countStr)
		if err == nil && parsed > 0 && parsed <= MaxNewsCount {
			cfg.NewsCount = parsed
		} else {
			slog.Warn("Invalid NEWS_COUNT, using default", "value", countStr)
		}
	}

	if trackingBaseURL := os.Getenv("TRACKING_BASE_URL"); trackingBaseURL != "" {
		cfg.TrackingBaseURL = strings.TrimRight(trackingBaseURL, "/")
	} else {
		slog.Warn("TRACKING_BASE_URL not set, using default", "base_url", cfg.TrackingBaseURL)
	}

	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		cfg.DBPath = dbPath
	}

	if feedTitle := os.Getenv("RSS_FEED_TITLE"); feedTitle != "" {
		cfg.RSSFeedTitle = feedTitle
	} else {
		return nil, fmt.Errorf("RSS_FEED_TITLE not set")
	}

	cfg.RSSFeedLink = os.Getenv("RSS_FEED_LINK")
	if cfg.RSSFeedLink == "" {
		return nil, fmt.Errorf("RSS_FEED_LINK not set")
	}

	cfg.RSSFeedDescription = os.Getenv("RSS_FEED_DESCRIPTION")

	if rssFeedKey := os.Getenv("RSS_FEED_KEY"); rssFeedKey != "" {
		cfg.RSSFeedKey = rssFeedKey
	}

	if httpPort := os.Getenv("HTTP_PORT"); httpPort != "" {
		if !strings.HasPrefix(httpPort, ":") {
			httpPort = ":" + httpPort
		}
		cfg.HTTPPort = httpPort
	}

	cfg.S3Config = rss.S3Config{
		Endpoint:        os.Getenv("S3_ENDPOINT"),
		Region:          os.Getenv("S3_REGION"),
		AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		Bucket:          os.Getenv("S3_BUCKET"),
	}

	if cfg.S3Config.Endpoint == "" || cfg.S3Config.AccessKeyID == "" || cfg.S3Config.SecretAccessKey == "" || cfg.S3Config.Bucket == "" {
		slog.Warn("S3 configuration incomplete, RSS will not be uploaded to S3")
	}

	if scheduleTime := os.Getenv("SCHEDULE_TIME"); scheduleTime != "" {
		if err := validateTimeFormat(scheduleTime); err == nil {
			cfg.ScheduleTime = scheduleTime
		} else {
			slog.Warn("Invalid SCHEDULE_TIME, using default", "value", scheduleTime)
		}
	}

	return cfg, nil
}

func validateTimeFormat(timeStr string) error {
	_, err := time.Parse("15:04", timeStr)
	return err
}
