package db

// SQL queries for article and tracking management
const (
	// CreateTablesSQL creates the articles and tracking_clicks tables
	CreateTablesSQL = `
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

	// InsertArticleSQL inserts a new article into the database
	InsertArticleSQL = `
	INSERT OR IGNORE INTO articles (title, excerpt, source, link, date, tags, tracking_url, tracking_token)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	// SelectLastArticlesSQL retrieves the last N articles ordered by date descending
	SelectLastArticlesSQL = `
	SELECT title, excerpt, source, link, date, tags, tracking_url
	FROM articles
	ORDER BY date DESC
	LIMIT ?
	`

	// SelectArticleLinkByTokenSQL retrieves the original article link by tracking token
	SelectArticleLinkByTokenSQL = `
	SELECT link FROM articles WHERE tracking_token = ?
	`

	// SelectArticleIDByTokenSQL retrieves the article ID by tracking token
	SelectArticleIDByTokenSQL = `
	SELECT id FROM articles WHERE tracking_token = ?
	`

	// InsertTrackingClickSQL inserts a new tracking click event
	InsertTrackingClickSQL = `
	INSERT INTO tracking_clicks (article_id, tracking_token, ip, user_agent) VALUES (?, ?, ?, ?)
	`

	// SelectLastURLsSQL retrieves the last N URLs
	SelectLastURLsSQL = `
	SELECT link FROM articles ORDER BY date DESC LIMIT ?
	`
)
