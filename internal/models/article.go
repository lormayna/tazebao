package models

import (
	"time"

	"google.golang.org/genai"
)

type Article struct {
	Title       string    `json:"title"`
	Excerpt     string    `json:"excerpt"`
	Source      string    `json:"source"`
	Link        string    `json:"link"`
	Date        time.Time `json:"date"`
	Tags        []string  `json:"tags"`
	TrackingUrl *string   `json:"tracking_url,omitempty"`
}

var ArticleSchema = map[string]*genai.Schema{
	"title":   {Type: genai.TypeString},
	"excerpt": {Type: genai.TypeString},
	"source":  {Type: genai.TypeString},
	"link":    {Type: genai.TypeString},
	"date":    {Type: genai.TypeString},
	"tags":    {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeString}},
}
