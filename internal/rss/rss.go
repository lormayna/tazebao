package rss

import (
    "bytes"
    "context"
    "fmt"
    "log/slog"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/credentials"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/gorilla/feeds"
    "github.com/lormayna/tazebao/internal/models"
)

// GenerateRSSFeed generates an RSS feed from articles using gorilla/feeds
func GenerateRSSFeed(articles []models.Article, feedTitle, feedLink, feedDescription string) (string, error) {
    if len(articles) == 0 {
        return "", fmt.Errorf("no articles to generate RSS")
    }

    now := articles[0].Date

    feed := &feeds.Feed{
        Title:       feedTitle,
        Link:        &feeds.Link{Href: feedLink},
        Description: feedDescription,
        Created:     now,
    }

    for _, article := range articles {
        item := &feeds.Item{
            Title:       article.Title,
            Link:        &feeds.Link{Href: article.Link},
            Description: article.Excerpt,
            Created:     article.Date,
            Updated:     article.Date,
            Author:      &feeds.Author{Name: article.Source},
        }

        feed.Items = append(feed.Items, item)
    }

    rssContent, err := feed.ToRss()
    if err != nil {
        slog.Error("Failed to generate RSS feed", "error", err)
        return "", err
    }

    slog.Info("RSS feed generated successfully", "articles", len(articles))
    return rssContent, nil
}

// PublishRSSFeed writes the RSS feed to a file or returns it as a string
func PublishRSSFeed(articles []models.Article, feedTitle, feedLink, feedDescription string) (string, error) {
    if len(articles) == 0 {
        slog.Warn("No articles to publish")
        return "", nil
    }

    feed, err := GenerateRSSFeed(articles, feedTitle, feedLink, feedDescription)
    if err != nil {
        return "", err
    }

    return feed, nil
}

// S3Config holds S3/Linode Object Storage configuration
type S3Config struct {
    Endpoint        string
    Region          string
    AccessKeyID     string
    SecretAccessKey string
    Bucket          string
}

type s3Uploader interface {
    PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

func saveFeedToS3(ctx context.Context, client s3Uploader, bucket, feedContent, key string) error {
    _, err := client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(bucket),
        Key:         aws.String(key),
        Body:        bytes.NewReader([]byte(feedContent)),
        ContentType: aws.String("application/rss+xml"),
    })
    if err != nil {
        slog.Error("Failed to upload to S3", "error", err, "bucket", bucket, "key", key)
        return err
    }
    slog.Info("RSS feed uploaded to S3 successfully", "bucket", bucket, "key", key)
    return nil
}

// SaveRSSToS3 saves the RSS feed to Linode Object Storage (S3-compatible)
func SaveRSSToS3(ctx context.Context, s3cfg S3Config, feedContent string, key string) error {
    creds := credentials.NewStaticCredentialsProvider(
        s3cfg.AccessKeyID,
        s3cfg.SecretAccessKey,
        "",
    )

    customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
        if service == s3.ServiceID {
            return aws.Endpoint{
                URL:           s3cfg.Endpoint,
                SigningRegion: s3cfg.Region,
            }, nil
        }
        return aws.Endpoint{}, &aws.EndpointNotFoundError{}
    })

    cfg, err := config.LoadDefaultConfig(ctx,
        config.WithRegion(s3cfg.Region),
        config.WithCredentialsProvider(creds),
        config.WithEndpointResolverWithOptions(customResolver),
    )
    if err != nil {
        slog.Error("Failed to load AWS config", "error", err)
        return err
    }

    client := s3.NewFromConfig(cfg, func(o *s3.Options) {
        o.UsePathStyle = true
    })

    return saveFeedToS3(ctx, client, s3cfg.Bucket, feedContent, key)
}
