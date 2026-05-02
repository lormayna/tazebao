package db

import (
	"crypto/md5"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/lormayna/tazebao/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// InitDB initializes the SQLite database and creates the articles table if it doesn't exist
func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		slog.Error("Failed to open database", "error", err)
		return err
	}

	// Create articles and tracking tables
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS articles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		excerpt TEXT NOT NULL,
		source TEXT NOT NULL,
		link TEXT NOT NULL UNIQUE,
		date DATETIME NOT NULL,
		tags TEXT NOT NULL CHECK(json_valid(tags)),
		tracking_url TEXT UNIQUE,
		tracking_token TEXT UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tracking_clicks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		article_id INTEGER NOT NULL,
		tracking_token TEXT NOT NULL,
		ip TEXT,
		user_agent TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(article_id) REFERENCES articles(id)
	);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		slog.Error("Failed to create articles table", "error", err)
		return err
	}

	slog.Info("Database initialized successfully")
	return nil
}

// SaveArticle saves an article to the database
func SaveArticle(article *models.Article, trackingBaseURL string) error {
	trackingToken := ""
	if article.TrackingUrl == nil || *article.TrackingUrl == "" {
		trackingURL, token := GenerateTrackingURL(trackingBaseURL)
		article.TrackingUrl = &trackingURL
		trackingToken = token
	}

	// Marshal tags to JSON
	tagsJSON, err := json.Marshal(article.Tags)
	if err != nil {
		slog.Error("Failed to marshal tags", "error", err)
		return err
	}

	insertSQL := `
	INSERT OR IGNORE INTO articles (title, excerpt, source, link, date, tags, tracking_url, tracking_token)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.Exec(
		insertSQL,
		article.Title,
		article.Excerpt,
		article.Source,
		article.Link,
		article.Date.Format(time.RFC3339),
		string(tagsJSON),
		article.TrackingUrl,
		trackingToken,
	)

	if err != nil {
		slog.Error("Failed to save article", "error", err, "link", article.Link)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		slog.Error("Failed to get last insert id", "error", err)
		return err
	}

	slog.Info("Article saved successfully", "id", id, "title", article.Title)
	return nil
}

// GetLastArticles retrieves the last N articles from the database
func GetLastArticles(limit int) ([]models.Article, error) {
	selectSQL := `
	SELECT title, excerpt, source, link, date, tags, tracking_url
	FROM articles
	ORDER BY date DESC
	LIMIT ?
	`

	rows, err := db.Query(selectSQL, limit)
	if err != nil {
		slog.Error("Failed to query articles", "error", err)
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article

	for rows.Next() {
		var article models.Article
		var dateStr string
		var tagsJSON string
		var trackingUrl sql.NullString

		err := rows.Scan(
			&article.Title,
			&article.Excerpt,
			&article.Source,
			&article.Link,
			&dateStr,
			&tagsJSON,
			&trackingUrl,
		)
		if err != nil {
			slog.Error("Failed to scan article", "error", err)
			return nil, err
		}

		// Parse date from RFC3339
		parsedDate, err := time.Parse(time.RFC3339, dateStr)
		if err != nil {
			slog.Error("Failed to parse date", "error", err, "date", dateStr)
			return nil, err
		}
		article.Date = parsedDate

		// Unmarshal tags from JSON
		var tags []string
		err = json.Unmarshal([]byte(tagsJSON), &tags)
		if err != nil {
			slog.Error("Failed to unmarshal tags", "error", err)
			return nil, err
		}
		article.Tags = tags

		// Set tracking URL if present
		if trackingUrl.Valid {
			article.TrackingUrl = &trackingUrl.String
		}

		articles = append(articles, article)
	}

	if err = rows.Err(); err != nil {
		slog.Error("Error iterating articles", "error", err)
		return nil, err
	}

	return articles, nil
}

// GenerateTrackingURL returns a tracking URL and token for the article
func GenerateTrackingURL(baseURL string) (string, string) {
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// fallback to old method if rand fails
		hash := md5.Sum([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		bytes = hash[:8]
	}
	trackingToken := hex.EncodeToString(bytes)
	trackingURL := fmt.Sprintf("%s/t/%s", strings.TrimRight(baseURL, "/"), trackingToken)
	return trackingURL, trackingToken
}

// GetArticleLinkByTrackingToken returns the original article link for the tracking token
func GetArticleLinkByTrackingToken(token string) (string, error) {
	var link string
	row := db.QueryRow(`SELECT link FROM articles WHERE tracking_token = ?`, token)
	if err := row.Scan(&link); err != nil {
		return "", err
	}
	return link, nil
}

// TrackClick stores a click event against a tracking token
func TrackClick(trackingToken, ip, userAgent string) error {
	var articleID int64
	row := db.QueryRow(`SELECT id FROM articles WHERE tracking_token = ?`, trackingToken)
	if err := row.Scan(&articleID); err != nil {
		return err
	}

	_, err := db.Exec(
		`INSERT INTO tracking_clicks (article_id, tracking_token, ip, user_agent) VALUES (?, ?, ?, ?)`,
		articleID,
		trackingToken,
		ip,
		userAgent,
	)
	return err
}

// CloseDB closes the database connection
func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
