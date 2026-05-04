package main

import (
	"context"
	"encoding/json"
	"flag"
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
	"github.com/go-co-op/gocron"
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
	var promptFile string
	flag.StringVar(&promptFile, "prompt", "", "Path to a custom prompt template file (required)")
	flag.StringVar(&promptFile, "p", "", "Path to a custom prompt template file (shorthand, required)")
	flag.Parse()

	if promptFile == "" {
		slog.Error("Prompt file is required (use --prompt or -p)")
		os.Exit(1)
	}

	appConfig, err := config.LoadConfig()
	if err != nil {
		slog.Error("Error while parsing env file", "err", err.Error())
		os.Exit(1)
	}

	promptContent, err := prompt.GenerateMarkdown(promptFile, appConfig.NewsCount)
	if err != nil {
		slog.Error("Error while generating prompt", "err", err.Error())
		os.Exit(1)
	}
	slog.Debug("Generated prompt content", "content", promptContent)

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

	generateContentAndUpdateRSS := func() {
		slog.Info("Starting scheduled content generation")
		ctx := context.Background()
		config := &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: models.ArticleSchema,
			},
		}

		res, err := client.Models.GenerateContent(
			ctx, model,
			genai.Text(promptContent),
			config,
		)
		if err != nil {
			slog.Error("Failed to generate content", "error", err)
			return
		}

		// Validate response
		text := res.Text()
		if text == "" {
			slog.Error("Empty response from Gemini API")
			return
		}
		if !strings.HasPrefix(strings.TrimSpace(text), "[") {
			slog.Error("Invalid JSON response from Gemini, expected array starting with '['")
			return
		}

		var articles []models.Article
		if err := json.Unmarshal([]byte(text), &articles); err != nil {
			slog.Error("Failed to parse Gemini JSON reply", "error", err)
			return
		}

		slog.Info("Articles received", "count", len(articles))

		// Save articles to database with tracking URL
		for i, article := range articles {
			if err := db.SaveArticle(&article, trackingBaseURL); err != nil {
				slog.Error("Failed to save article", "index", i, "error", err)
				continue
			}
		}

		// Update RSS feed
		articles, err = db.GetLastArticles(newsCount)
		if err != nil {
			slog.Error("Failed to retrieve articles for RSS", "error", err)
			return
		}

		// Generate RSS feed
		rssFeedTitle := appConfig.RSSFeedTitle
		rssFeedLink := appConfig.RSSFeedLink
		rssFeedDescription := appConfig.RSSFeedDescription

		feedContent, err := rss.PublishRSSFeed(articles, rssFeedTitle, rssFeedLink, rssFeedDescription)
		if err != nil {
			slog.Error("Failed to publish RSS feed", "error", err)
			return
		}

		slog.Info("RSS feed generated", "articles", len(articles))

		if s3cfg.Endpoint != "" && s3cfg.AccessKeyID != "" && s3cfg.SecretAccessKey != "" && s3cfg.Bucket != "" {
			ctx := context.Background()
			if err := rss.SaveRSSToS3(ctx, s3cfg, feedContent, appConfig.RSSFeedKey); err != nil {
				slog.Error("Failed to upload RSS to S3", "error", err)
				return
			}
		}
	}

	// Schedule the task
	s := gocron.NewScheduler(time.UTC)
	s.Every(1).Day().At(appConfig.ScheduleTime).Do(generateContentAndUpdateRSS)
	slog.Info("Scheduled content generation", "daily_time", appConfig.ScheduleTime)

	// Run once immediately
	generateContentAndUpdateRSS()

	// Start the scheduler
	s.StartAsync()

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
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
		close(serverErr)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		slog.Info("Shutting down server", "signal", sig.String())
		s.Stop()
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
