package rss

import (
    "context"
    "io"
    "strings"
    "testing"
    "time"

    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/lormayna/tazebao/internal/models"
)

type fakeS3Client struct {
    putObjectError error
    receivedInput  *s3.PutObjectInput
}

func (f *fakeS3Client) PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
    f.receivedInput = params
    if f.putObjectError != nil {
        return nil, f.putObjectError
    }
    return &s3.PutObjectOutput{}, nil
}

func TestGenerateRSSFeedEmptyArticles(t *testing.T) {
    _, err := GenerateRSSFeed([]models.Article{}, "title", "https://example.com", "description")
    if err == nil {
        t.Fatal("expected error when generating RSS feed with no articles")
    }
}

func TestGenerateRSSFeedValidContent(t *testing.T) {
    publishedAt := time.Date(2026, time.May, 2, 15, 30, 0, 0, time.UTC)
    articles := []models.Article{
        {
            Title:   "News title",
            Excerpt: "A short excerpt.",
            Source:  "Tazebao",
            Link:    "https://example.com/news/1",
            Date:    publishedAt,
            Tags:    []string{"go", "rss"},
        },
    }

    rssContent, err := GenerateRSSFeed(articles, "Feed Title", "https://example.com/feed", "Example RSS feed")
    if err != nil {
        t.Fatalf("unexpected error generating RSS feed: %v", err)
    }
    if !strings.Contains(rssContent, "Feed Title") {
        t.Fatal("RSS output missing feed title")
    }
    if !strings.Contains(rssContent, "https://example.com/news/1") {
        t.Fatal("RSS output missing article link")
    }
    if !strings.Contains(rssContent, "A short excerpt.") {
        t.Fatal("RSS output missing article description")
    }
    if !strings.Contains(rssContent, "Tazebao") {
        t.Fatal("RSS output missing article author/source")
    }
}

func TestPublishRSSFeedEmptyArticles(t *testing.T) {
    feed, err := PublishRSSFeed([]models.Article{}, "Feed Title", "https://example.com/feed", "Example RSS feed")
    if err != nil {
        t.Fatalf("unexpected error publishing empty feed: %v", err)
    }
    if feed != "" {
        t.Fatalf("expected empty feed result for no articles, got %q", feed)
    }
}

func TestPublishRSSFeedSuccess(t *testing.T) {
    publishedAt := time.Date(2026, time.May, 2, 15, 30, 0, 0, time.UTC)
    articles := []models.Article{
        {
            Title:   "Another News",
            Excerpt: "Another excerpt.",
            Source:  "Tazebao",
            Link:    "https://example.com/news/2",
            Date:    publishedAt,
            Tags:    []string{"test"},
        },
    }

    feed, err := PublishRSSFeed(articles, "Feed Title", "https://example.com/feed", "Example RSS feed")
    if err != nil {
        t.Fatalf("unexpected error publishing RSS feed: %v", err)
    }
    if !strings.HasPrefix(feed, "<?xml") {
        t.Fatalf("expected RSS XML output, got %q", feed)
    }
    if !strings.Contains(feed, "Another News") {
        t.Fatal("RSS output missing published article title")
    }
}

func TestSaveFeedToS3WithFakeClient(t *testing.T) {
    fakeClient := &fakeS3Client{}
    content := "<rss>test</rss>"
    key := "feed.xml"

    err := saveFeedToS3(context.Background(), fakeClient, "bucket-name", content, key)
    if err != nil {
        t.Fatalf("expected no error saving feed to S3: %v", err)
    }
    if fakeClient.receivedInput == nil {
        t.Fatal("expected PutObject to be called")
    }
    if *fakeClient.receivedInput.Key != key {
        t.Fatalf("expected key %q, got %q", key, *fakeClient.receivedInput.Key)
    }
    if *fakeClient.receivedInput.Bucket != "bucket-name" {
        t.Fatalf("expected bucket %q, got %q", "bucket-name", *fakeClient.receivedInput.Bucket)
    }
    body, err := io.ReadAll(fakeClient.receivedInput.Body)
    if err != nil {
        t.Fatalf("failed reading body: %v", err)
    }
    if string(body) != content {
        t.Fatalf("expected body %q, got %q", content, string(body))
    }
}
