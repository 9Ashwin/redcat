package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultLimit    = 24
	MaxLimit        = 48
	defaultAPIBase  = "https://api.github.com"
	defaultCacheTTL = 2 * time.Minute
	maxResponseBody = 8 << 20
)

type cacheEntry struct {
	at       time.Time
	response DiscoverResponse
}

// Service talks to GitHub's repository search API and keeps a tiny in-memory
// cache so flipping channels and windows does not burn the search quota.
type Service struct {
	apiBase  string
	token    string
	client   *http.Client
	now      func() time.Time
	cacheTTL time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

func New() *Service {
	base := strings.TrimSpace(os.Getenv("REDCAT_GITHUB_API_BASE"))
	if base == "" {
		base = defaultAPIBase
	}
	token := strings.TrimSpace(os.Getenv("REDCAT_GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	return &Service{
		apiBase:  strings.TrimRight(base, "/"),
		token:    token,
		client:   &http.Client{Timeout: 15 * time.Second},
		now:      time.Now,
		cacheTTL: defaultCacheTTL,
		cache:    make(map[string]cacheEntry),
	}
}

// Discover returns one page of repository cards sorted by stars.
func (s *Service) Discover(ctx context.Context, req DiscoverRequest) (DiscoverResponse, error) {
	if req.Window == "" {
		req.Window = "24h"
	}
	if req.Channel == "" {
		req.Channel = "推荐"
	}
	if !ValidWindow(req.Window) {
		return DiscoverResponse{}, fmt.Errorf("invalid window %q", req.Window)
	}
	if !ValidChannel(req.Channel) {
		return DiscoverResponse{}, fmt.Errorf("invalid channel %q", req.Channel)
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = DefaultLimit
	}
	if req.Limit > MaxLimit {
		req.Limit = MaxLimit
	}

	now := s.now()
	search := buildSearch(req, now)
	key := strings.Join([]string{
		req.Window, req.Channel, strings.ToLower(strings.TrimSpace(req.Language)),
		strings.TrimSpace(req.Search), strconv.Itoa(req.Page), strconv.Itoa(req.Limit),
	}, "|")

	if !req.Refresh {
		if hit, ok := s.cacheGet(key, now); ok {
			return hit, nil
		}
	}

	payload, err := s.fetch(ctx, search, req.Page, req.Limit)
	if err != nil {
		return DiscoverResponse{}, err
	}

	cards := make([]Card, 0, len(payload.Items))
	for _, item := range payload.Items {
		fullName := strings.TrimSpace(item.FullName)
		if fullName == "" {
			continue
		}
		owner, repoName := splitName(fullName)
		if owner == "" {
			owner = item.Owner.Login
		}
		avatar := item.Owner.AvatarURL
		if avatar == "" && owner != "" {
			avatar = "https://github.com/" + url.PathEscape(owner) + ".png?size=80"
		}
		link := item.HTMLURL
		if link == "" {
			link = "https://github.com/" + fullName
		}
		topics := item.Topics
		if topics == nil {
			topics = []string{}
		}
		cards = append(cards, Card{
			ID:          fullName,
			FullName:    fullName,
			Owner:       owner,
			RepoName:    repoName,
			URL:         link,
			Description: strings.TrimSpace(item.Description),
			Language:    item.Language,
			Stars:       item.StargazersCount,
			Forks:       item.ForksCount,
			OpenIssues:  item.OpenIssuesCount,
			Topics:      topics,
			CreatedAt:   item.CreatedAt,
			PushedAt:    item.PushedAt,
			UpdatedAt:   item.UpdatedAt,
			OwnerAvatar: avatar,
			IsArchived:  item.Archived,
		})
	}

	resp := DiscoverResponse{
		Window:    req.Window,
		Channel:   req.Channel,
		Language:  normalizedLanguage(req.Language),
		Search:    strings.TrimSpace(req.Search),
		Page:      req.Page,
		Limit:     req.Limit,
		Total:     payload.TotalCount,
		HasMore:   req.Page*req.Limit < payload.TotalCount && req.Page*req.Limit < 1000,
		UpdatedAt: utcTimestamp(now),
		Cards:     cards,
	}

	s.cachePut(key, resp, now)
	return resp, nil
}

func buildSearch(req DiscoverRequest, now time.Time) string {
	parts := make([]string, 0, 3)
	if q := strings.TrimSpace(req.Search); q != "" {
		parts = append(parts, "("+q+")")
	} else if q := channelQualifiers[req.Channel]; q != "" {
		parts = append(parts, q)
	}

	days := windowDays[req.Window]
	since := now.UTC().Add(-time.Duration(days) * 24 * time.Hour)
	parts = append(parts, "created:>"+since.Format("2006-01-02"))

	if lang := strings.TrimSpace(req.Language); lang != "" && !strings.EqualFold(lang, "all") && lang != "全部语言" {
		parts = append(parts, fmt.Sprintf("language:%q", lang))
	}
	return strings.Join(parts, " ")
}

func normalizedLanguage(raw string) string {
	lang := strings.TrimSpace(raw)
	if lang == "" || strings.EqualFold(lang, "all") || lang == "全部语言" {
		return "all"
	}
	return lang
}

func splitName(fullName string) (string, string) {
	if i := strings.IndexByte(fullName, '/'); i > 0 && i < len(fullName)-1 {
		return fullName[:i], fullName[i+1:]
	}
	return "", fullName
}

type searchItem struct {
	FullName        string   `json:"full_name"`
	HTMLURL         string   `json:"html_url"`
	Description     string   `json:"description"`
	Language        string   `json:"language"`
	StargazersCount int      `json:"stargazers_count"`
	ForksCount      int      `json:"forks_count"`
	OpenIssuesCount int      `json:"open_issues_count"`
	Topics          []string `json:"topics"`
	CreatedAt       string   `json:"created_at"`
	PushedAt        string   `json:"pushed_at"`
	UpdatedAt       string   `json:"updated_at"`
	Archived        bool     `json:"archived"`
	Owner           struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	} `json:"owner"`
}

type searchPayload struct {
	TotalCount int          `json:"total_count"`
	Items      []searchItem `json:"items"`
}

func (s *Service) fetch(ctx context.Context, search string, page, limit int) (searchPayload, error) {
	var out searchPayload

	endpoint := s.apiBase + "/search/repositories"
	query := url.Values{}
	query.Set("q", search)
	query.Set("sort", "stars")
	query.Set("order", "desc")
	query.Set("per_page", strconv.Itoa(limit))
	query.Set("page", strconv.Itoa(page))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return out, err
	}
	httpReq.Header.Set("Accept", "application/vnd.github+json")
	httpReq.Header.Set("User-Agent", "redcat/0.1")
	httpReq.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if s.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+s.token)
	}

	res, err := s.client.Do(httpReq)
	if err != nil {
		return out, fmt.Errorf("github request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBody))
	if err != nil {
		return out, fmt.Errorf("github response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		apiErr := &APIError{StatusCode: res.StatusCode}
		var problem struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &problem) == nil {
			apiErr.Message = problem.Message
		}
		apiErr.RateLimited = res.StatusCode == http.StatusTooManyRequests ||
			(res.StatusCode == http.StatusForbidden &&
				(res.Header.Get("X-RateLimit-Remaining") == "0" ||
					strings.Contains(strings.ToLower(apiErr.Message), "rate limit")))
		if apiErr.Message == "" {
			apiErr.Message = "GitHub API: " + res.Status
		}
		return out, apiErr
	}

	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("github response is not JSON: %w", err)
	}
	return out, nil
}

func (s *Service) cacheGet(key string, now time.Time) (DiscoverResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.cache[key]
	if !ok || now.Sub(entry.at) > s.cacheTTL {
		return DiscoverResponse{}, false
	}
	resp := entry.response
	resp.Cards = append([]Card(nil), resp.Cards...)
	resp.Cached = true
	return resp, true
}

func (s *Service) cachePut(key string, response DiscoverResponse, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := response
	entry.Cached = false
	entry.Cards = append([]Card(nil), response.Cards...)
	s.cache[key] = cacheEntry{at: now, response: entry}
}
