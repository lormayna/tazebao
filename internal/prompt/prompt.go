package prompt

import "fmt"

func GenerateContentPrompt(newsCount int) string {
	return fmt.Sprintf(`
Write a list of %d news about cybersecurity in the last 24 hours. If possible, include the source of the news and a link to the original article.
focus more on technical news, such as new vulnerabilities, exploits, new tools or security research findings.
The output should be in JSON format, with the following structure:
[
  {
	"title": "Title of the news",
	"excerpt": "Short summary of the news",
	"source": "Source of the news",
	"link": "Link to the original article",
	"date": "Date of the news",
	"tags": ["tag1", "tag2", "tag3"]
  }
]
Choose the most relevant and recent news, and avoid including news that are not directly related to cybersecurity.
For the tags, please use an arbitrary number of tags that are relevant to the news, such as "vulnerability", "exploit", "research", "ransomware", etc.
Date must be in the format RFC3339.

If it's possible, check popular posts in news.ycombinator.com, Lobste.rs Reddit, Twitter/X, Bluesky, Mastodon to find the most relevant news.
My favourite topics are k8s security, cloud security, network security.
`, newsCount)
}
