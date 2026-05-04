# Tazebao 🗞️

Tazebao is an automated news aggregator and RSS feed generator powered by **Google Gemini** AI. The system periodically generates news summaries, stores them in a SQLite database, produces an RSS feed, and automatically uploads it to an S3 bucket. It also includes a click-tracking system to monitor engagement.

## ✨ Features

- **AI Generation**: Uses the Gemini 2.0 API to generate curated and synthesized content.
- **Scheduling**: Fully automated via `gocron` for daily generation.
- **Storage**: Local SQLite database for historical article storage and tracking logs.
- **RSS & S3**: Automatic generation of `feed.xml` and upload to S3-compatible storage.
- **Click Tracking**: HTTP endpoint to redirect users to original articles while logging clicks.
- **Modern Logging**: Implemented with `slog` for structured and readable logs.

## 🛠️ Requirements

- Go 1.21 or higher
- A Google Cloud account with a Gemini API Key
- S3-compatible storage (AWS, Cloudflare R2, MinIO, etc.)

## 🚀 Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/your-username/tazebao.git
   cd tazebao
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Create a `.env` file based on the configuration parameters.

4. Run the application:
   ```bash
   go run main.go
   ```

## ⚙️ Configuration

The project uses environment variables (loaded via `.env`) for configuration. Below are the main parameters:

| Variable | Description | Default |
|-----------|-------------|---------|
| `GEMINI_API_KEY` | Your Google Gemini API key | **Required** |
| `RSS_FEED_TITLE` | RSS feed title | **Required** |
| `RSS_FEED_LINK` | Main feed link | **Required** |
| `TRACKING_BASE_URL` | Base URL for tracking links | `http://localhost:8080` |
| `S3_BUCKET` | S3 bucket name | **Required** |
| `SCHEDULE_TIME` | Time for daily generation (HH:MM) | `09:00` |
| `NEWS_COUNT` | Number of articles to generate (max 10) | `5` |

### Example `.env`
```env
GEMINI_API_KEY=your_api_key
RSS_FEED_TITLE="Tazebao News"
RSS_FEED_LINK="https://my-site.com"
S3_ENDPOINT=s3.amazonaws.com
S3_REGION=us-east-1
S3_BUCKET=my-rss-bucket
S3_ACCESS_KEY=access_key
S3_SECRET_KEY=secret_key
```

## 📂 Project Structure

- `main.go`: Entry point, scheduling management, and main AI logic.
- `internal/config`: Environment variable and configuration management.
- `internal/db`: SQLite database logic (schema, queries, persistence).
- `internal/handlers`: HTTP server management for click tracking.
- `internal/rss`: RSS XML generation and S3 interfacing.
- `internal/models`: Data definitions and JSON schema for the AI.

## 🤝 Contributing

Contributions are welcome! Feel free to open an Issue or a Pull Request to suggest improvements or fix bugs.

## 📄 License

This project is distributed under the AGPL 3.0 License. See the `LICENSE` file for details.
