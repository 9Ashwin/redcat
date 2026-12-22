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

const (
	ModeHome      = "home"
	ModeLatest    = "latest"
	ModeFollowing = "following"
)

func ValidMode(value string) bool {
	switch value {
	case "", ModeHome, ModeLatest, ModeFollowing:
		return true
	default:
		return false
	}
}

const (
	NotificationLimitDefault = 30
	NotificationLimitMax     = 100
)

// DiscoverRequest is one normalized /api/github/discover query.
type DiscoverRequest struct {
	Window   string
	Channel  string
	Language string
	Search   string
	Mode     string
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
	IsArchived  bool     `json:"isArchived,omitzero"`

	// Editorial fields for the editorial-style card. They are derived from
	// the repository data and README, never from private user content.
	HookTitle   string  `json:"hookTitle,omitempty"`
	Summary     string  `json:"summary,omitempty"`
	Category    string  `json:"category,omitempty"`
	CoverKind   string  `json:"coverKind,omitempty"` // readme | og | poster
	CoverURL    string  `json:"coverUrl,omitempty"`
	Group       string  `json:"group,omitempty"` // new | rising
	Reason      string  `json:"reason,omitempty"`
	StarsPerDay float64 `json:"starsPerDay,omitzero"`
}

type DiscoverResponse struct {
	Mode      string `json:"mode,omitempty"`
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
	Cached    bool   `json:"cached,omitzero"`
	// AuthRequired tells the UI that this mode needs a GitHub sign-in.
	AuthRequired bool `json:"authRequired,omitzero"`
}

// Profile is the signed-in viewer summary shown by the sidebar and settings.
type Profile struct {
	Authenticated    bool   `json:"authenticated"`
	AuthSource       string `json:"authSource,omitempty"`
	Login            string `json:"login,omitempty"`
	Name             string `json:"name,omitempty"`
	AvatarURL        string `json:"avatarUrl,omitempty"`
	UnreadCount      int    `json:"unreadCount"`
	ActionableUnread int    `json:"actionableUnread"`
	Error            string `json:"error,omitempty"`
}

type Notification struct {
	ID        string `json:"id"`
	Unread    bool   `json:"unread"`
	Reason    string `json:"reason"`
	Title     string `json:"title"`
	Repo      string `json:"repo"`
	Type      string `json:"type"`
	URL       string `json:"url"`
	UpdatedAt string `json:"updatedAt"`
}

type NotificationsResponse struct {
	Items         []Notification `json:"items"`
	Authenticated bool           `json:"authenticated"`
	Error         string         `json:"error,omitempty"`
}

type Pull struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	Repo      string `json:"repo"`
	URL       string `json:"url"`
	Draft     bool   `json:"draft"`
	UpdatedAt string `json:"updatedAt"`
	Author    string `json:"author"`
}

type PullsResponse struct {
	Items         []Pull `json:"items"`
	Authenticated bool   `json:"authenticated"`
	Error         string `json:"error,omitempty"`
}

type Issue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	Repo      string `json:"repo"`
	URL       string `json:"url"`
	UpdatedAt string `json:"updatedAt"`
	Author    string `json:"author"`
}

type IssuesResponse struct {
	Items         []Issue `json:"items"`
	Authenticated bool    `json:"authenticated"`
	Error         string  `json:"error,omitempty"`
}

type Repo struct {
	NameWithOwner string `json:"nameWithOwner"`
	Description   string `json:"description"`
	UpdatedAt     string `json:"updatedAt"`
	PushedAt      string `json:"pushedAt,omitempty"`
	IsPrivate     bool   `json:"isPrivate"`
	URL           string `json:"url"`
}

type ReposResponse struct {
	Items         []Repo `json:"items"`
	Authenticated bool   `json:"authenticated"`
	Error         string `json:"error,omitempty"`
}

type StarredResponse struct {
	Items         []Card `json:"items"`
	Page          int    `json:"page"`
	Limit         int    `json:"limit"`
	HasMore       bool   `json:"hasMore"`
	Authenticated bool   `json:"authenticated"`
	Error         string `json:"error,omitempty"`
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
