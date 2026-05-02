package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lormayna/tazebao/internal/config"
	"github.com/lormayna/tazebao/internal/db"
	"github.com/lormayna/tazebao/internal/handlers"
	"github.com/lormayna/tazebao/internal/models"
	"github.com/lormayna/tazebao/internal/prompt"
	"github.com/lormayna/tazebao/internal/rss"
	"google.golang.org/genai"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	appConfig, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	model := appConfig.Model
	apiKey := appConfig.APIKey
	s3cfg := appConfig.S3Config

	if err := db.InitDB(appConfig.DBPath); err != nil {
		return fmt.Errorf("init database: %w", err)
	}
	defer func() {
		if cerr := db.CloseDB(); cerr != nil {
			slog.Error("Failed to close database", "error", cerr)
		}
	}()

	newsCount := appConfig.NewsCount
	trackingBaseURL := appConfig.TrackingBaseURL

	slog.Info("Generating content with Gemini API", "model", model, "news_count", newsCount)
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return fmt.Errorf("create Gemini API client: %w", err)
	}

	config := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type:       genai.TypeObject,
			Properties: models.ArticleSchema,
		},
	}

	res, err := client.Models.GenerateContent(
		ctx, model,
		genai.Text(prompt.GenerateContentPrompt(newsCount)),
		config,
	)
	if err != nil {
		return fmt.Errorf("generate content: %w", err)
	}

	// Validate response
	text := res.Text()
	if text == "" {
		return fmt.Errorf("empty response from Gemini API")
	}
	if !strings.HasPrefix(strings.TrimSpace(text), "[") {
		return fmt.Errorf("invalid JSON response from Gemini, expected array starting with '['")
	}

	var articles []models.Article
	if err := json.Unmarshal([]byte(text), &articles); err != nil {
		return fmt.Errorf("parse Gemini JSON reply: %w", err)
	}

	slog.Info("Articles received", "count", len(articles))

	// Save articles to database with tracking URL
	for i, article := range articles {
		if err := db.SaveArticle(&article, trackingBaseURL); err != nil {
			return fmt.Errorf("save article index %d: %w", i, err)
		}
	}

	articles, err = db.GetLastArticles(newsCount)
	if err != nil {
		return fmt.Errorf("retrieve articles: %w", err)
	}

	// Generate RSS feed
	rssFeedTitle := appConfig.RSSFeedTitle
	rssFeedLink := appConfig.RSSFeedLink
	rssFeedDescription := appConfig.RSSFeedDescription

	feedContent, err := rss.PublishRSSFeed(articles, rssFeedTitle, rssFeedLink, rssFeedDescription)
	if err != nil {
		return fmt.Errorf("publish RSS feed: %w", err)
	}

	slog.Info("RSS feed generated", "articles", len(articles))

	if s3cfg.Endpoint != "" && s3cfg.AccessKeyID != "" && s3cfg.SecretAccessKey != "" && s3cfg.Bucket != "" {
		ctx := context.Background()
		if err := rss.SaveRSSToS3(ctx, s3cfg, feedContent, appConfig.RSSFeedKey); err != nil {
			return fmt.Errorf("upload RSS to S3: %w", err)
		}
	}

	httpPort := appConfig.HTTPPort

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Get("/t/{token}", handlers.TrackingHandler)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:    httpPort,
		Handler: router,
	}

	serverErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
		close(serverErr)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		slog.Info("Shutting down server", "signal", sig.String())
	case err := <-serverErr:
		if err != nil {
			return fmt.Errorf("server failed: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}
	slog.Info("Server exited")

	return nil
}
