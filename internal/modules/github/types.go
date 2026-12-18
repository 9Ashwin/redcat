// Package github turns GitHub's repository search into redcat's discover feed.
package github

import (
	"net/http"
	"time"
)

// Channels is the fixed first-party channel order shown in the web UI.
var Channels = []string{"推荐", "AI", "效率", "桌面", "前端", "后端", "工具", "其他"}

var channelQualifiers = map[string]string{
	"推荐": "",
	"AI": "topic:ai",
	"效率": "topic:productivity",
	"桌面": "topic:desktop",
	"前端": "topic:frontend",
	"后端": "topic:backend",
	"工具": "topic:cli",
	"其他": "",
}

var windowDays = map[string]int{"24h": 1, "3d": 3, "7d": 7}

func ValidWindow(value string) bool {
	_, ok := windowDays[value]
	return ok
}

func ValidChannel(value string) bool {
	_, ok := channelQualifiers[value]
	return ok
}

// DiscoverRequest is one normalized /api/github/discover query.
type DiscoverRequest struct {
	Window   string
	Channel  string
	Language string
	Search   string
	Page     int
	Limit    int
	Refresh  bool
}

// Card is one repository card in the discover feed.
type Card struct {
	ID          string   `json:"id"`
	FullName    string   `json:"fullName"`
	Owner       string   `json:"owner"`
	RepoName    string   `json:"repoName"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Language    string   `json:"language"`
	Stars       int      `json:"stars"`
	Forks       int      `json:"forks"`
	OpenIssues  int      `json:"openIssues"`
	Topics      []string `json:"topics"`
	CreatedAt   string   `json:"createdAt"`
	PushedAt    string   `json:"pushedAt"`
	UpdatedAt   string   `json:"updatedAt"`
	OwnerAvatar string   `json:"ownerAvatar"`
	IsArchived  bool     `json:"isArchived,omitempty"`
}

type DiscoverResponse struct {
	Window    string `json:"window"`
	Channel   string `json:"channel"`
	Language  string `json:"language"`
	Search    string `json:"search,omitempty"`
	Page      int    `json:"page"`
	Limit     int    `json:"limit"`
	Total     int    `json:"total"`
	HasMore   bool   `json:"hasMore"`
	UpdatedAt string `json:"updatedAt"`
	Cards     []Card `json:"cards"`
	Note      string `json:"note,omitempty"`
	Cached    bool   `json:"cached,omitempty"`
}

// APIError is a failed GitHub call with enough context for the host to map
// rate limits separately from other upstream failures.
type APIError struct {
	StatusCode  int
	Message     string
	RateLimited bool
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "github api: " + http.StatusText(e.StatusCode)
}

// utcTimestamp formats now for the JSON response.
func utcTimestamp(now time.Time) string { return now.UTC().Format(time.RFC3339) }
