package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

var repoSegmentRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// ValidRepo checks an "owner/name" repository identifier before it is placed
// into a GitHub API path.
func ValidRepo(repo string) bool {
	owner, name, ok := strings.Cut(strings.TrimSpace(repo), "/")
	if !ok || strings.Contains(name, "/") {
		return false
	}
	if owner == "." || owner == ".." || name == "." || name == ".." {
		return false
	}
	return repoSegmentRe.MatchString(owner) && repoSegmentRe.MatchString(name)
}

// SetStar stars or unstars a repository for the signed-in GitHub user.
func (s *Service) SetStar(ctx context.Context, repo string, starred bool) error {
	repo = strings.TrimSpace(repo)
	if !ValidRepo(repo) {
		return fmt.Errorf("invalid repo %q", repo)
	}
	method := http.MethodPut
	if !starred {
		method = http.MethodDelete
	}
	_, err := s.apiRequest(ctx, method, "/user/starred/"+repo, nil, nil)
	return err
}

const noAuthMessage = "尚未登录 GitHub：设置 GITHUB_TOKEN，或先运行 gh auth login。"

type notificationAPIItem struct {
	ID      string `json:"id"`
	Unread  bool   `json:"unread"`
	Reason  string `json:"reason"`
	Subject struct {
		Title string `json:"title"`
		Type  string `json:"type"`
		URL   string `json:"url"`
	} `json:"subject"`
	Repository struct {
		FullName string `json:"full_name"`
		HTMLURL  string `json:"html_url"`
	} `json:"repository"`
	UpdatedAt string `json:"updated_at"`
}

type searchIssueItem struct {
	Number        int    `json:"number"`
	Title         string `json:"title"`
	HTMLURL       string `json:"html_url"`
	UpdatedAt     string `json:"updated_at"`
	Draft         bool   `json:"draft"`
	RepositoryURL string `json:"repository_url"`
	User          struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (s *Service) apiRequest(ctx context.Context, method, path string, body any, out any) (http.Header, error) {
	token := s.authToken()
	if token == "" {
		return nil, &APIError{StatusCode: http.StatusUnauthorized, Message: noAuthMessage}
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.apiBase+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "redcat/0.1")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github request: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBody))
	if err != nil {
		return res.Header, fmt.Errorf("github response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return res.Header, apiErrorFromResponse(res, raw)
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return res.Header, fmt.Errorf("github response is not JSON: %w", err)
		}
	}
	return res.Header, nil
}

func (s *Service) Profile(ctx context.Context, refresh bool) Profile {
	if s.authToken() == "" {
		return Profile{Error: noAuthMessage, AuthSource: "none"}
	}
	now := s.now()
	if !refresh {
		if cached, ok := s.cachedProfile(now); ok {
			return cached
		}
	}
	source := s.AuthSource()
	var (
		viewer struct {
			Login     string `json:"login"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		}
		viewerErr     error
		notifications []notificationAPIItem
		notifErr      error
		wg            sync.WaitGroup
	)
	wg.Go(func() {
		_, viewerErr = s.apiRequest(ctx, http.MethodGet, "/user", nil, &viewer)
	})
	wg.Go(func() {
		_, notifErr = s.apiRequest(ctx, http.MethodGet, "/notifications?all=false&per_page=100", nil, &notifications)
	})
	wg.Wait()

	if viewerErr != nil {
		if !isUnauthorized(viewerErr) {
			if stale, ok := s.staleProfile(now); ok {
				return stale
			}
		}
		return Profile{Error: friendlyError(viewerErr)}
	}
	profile := Profile{
		Authenticated: true,
		AuthSource:    source,
		Login:         strings.TrimSpace(viewer.Login),
		Name:          strings.TrimSpace(viewer.Name),
		AvatarURL:     strings.TrimSpace(viewer.AvatarURL),
	}
	if notifErr == nil {
		for _, item := range notifications {
			if !item.Unread {
				continue
			}
			profile.UnreadCount++
			if item.Reason != "ci_activity" {
				profile.ActionableUnread++
			}
		}
	}
	s.storeProfile(profile, now)
	return profile
}

func clampNotificationLimit(limit int) int {
	if limit <= 0 {
		return NotificationLimitDefault
	}
	if limit > NotificationLimitMax {
		return NotificationLimitMax
	}
	return limit
}

func (s *Service) Notifications(ctx context.Context, limit int, _ bool) NotificationsResponse {
	limit = clampNotificationLimit(limit)
	if s.authToken() == "" {
		return NotificationsResponse{Items: []Notification{}, Error: noAuthMessage}
	}
	var rows []notificationAPIItem
	path := fmt.Sprintf("/notifications?all=false&participating=false&per_page=%d", limit)
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &rows); err != nil {
		return NotificationsResponse{
			Items:         []Notification{},
			Authenticated: !isUnauthorized(err),
			Error:         friendlyError(err),
		}
	}
	items := make([]Notification, 0, len(rows))
	for _, row := range rows {
		title := strings.TrimSpace(row.Subject.Title)
		if title == "" {
			title = strings.TrimSpace(row.Subject.Type)
		}
		if title == "" {
			title = "GitHub 通知"
		}
		items = append(items, Notification{
			ID:        row.ID,
			Unread:    row.Unread,
			Reason:    row.Reason,
			Title:     title,
			Repo:      row.Repository.FullName,
			Type:      row.Subject.Type,
			URL:       notificationHTMLURL(row.Subject.URL, row.Repository.HTMLURL),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return NotificationsResponse{Items: items, Authenticated: true}
}

func (s *Service) MarkRead(ctx context.Context, threadID string) error {
	threadID = strings.TrimSpace(threadID)
	if threadID == "" {
		return &APIError{StatusCode: http.StatusBadRequest, Message: "缺少通知 ID"}
	}
	_, err := s.apiRequest(ctx, http.MethodPatch, "/notifications/threads/"+url.PathEscape(threadID), nil, nil)
	if err != nil {
		return err
	}
	s.clearProfileCache()
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context) error {
	_, err := s.apiRequest(ctx, http.MethodPut, "/notifications", nil, nil)
	if err != nil {
		return err
	}
	s.clearProfileCache()
	return nil
}

func notificationHTMLURL(subjectURL, fallback string) string {
	subjectURL = strings.TrimSpace(subjectURL)
	fallback = strings.TrimSpace(fallback)
	if subjectURL == "" {
		return fallback
	}
	if rest, ok := strings.CutPrefix(subjectURL, "https://api.github.com/repos/"); ok {
		web := "https://github.com/" + rest
		web = strings.Replace(web, "/pulls/", "/pull/", 1)
		web = strings.Replace(web, "/commits/", "/commit/", 1)
		return web
	}
	return subjectURL
}

func repoFromAPIURL(raw string) string {
	raw = strings.TrimSpace(raw)
	rest, ok := strings.CutPrefix(raw, "https://api.github.com/repos/")
	if !ok {
		return ""
	}
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

func pullQuery(filter string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "", "review":
		return "is:pr is:open review-requested:@me", true
	case "authored":
		return "is:pr is:open author:@me", true
	case "assigned":
		return "is:pr is:open assignee:@me", true
	default:
		return "", false
	}
}

func issueQuery(filter string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "", "assigned":
		return "is:issue is:open assignee:@me", true
	default:
		return "", false
	}
}

func (s *Service) Pulls(ctx context.Context, filter string, _ bool) PullsResponse {
	query, ok := pullQuery(filter)
	if !ok {
		return PullsResponse{Items: []Pull{}, Authenticated: true, Error: "未知的 PR 过滤条件：" + filter}
	}
	if s.authToken() == "" {
		return PullsResponse{Items: []Pull{}, Error: noAuthMessage}
	}
	path := "/search/issues?q=" + url.QueryEscape(query) + "&sort=updated&order=desc&per_page=30"
	var payload struct {
		Items []searchIssueItem `json:"items"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &payload); err != nil {
		return PullsResponse{Items: []Pull{}, Authenticated: !isUnauthorized(err), Error: friendlyError(err)}
	}
	items := make([]Pull, 0, len(payload.Items))
	for _, row := range payload.Items {
		items = append(items, Pull{
			Number:    row.Number,
			Title:     row.Title,
			Repo:      repoFromAPIURL(row.RepositoryURL),
			URL:       row.HTMLURL,
			Draft:     row.Draft,
			UpdatedAt: row.UpdatedAt,
			Author:    row.User.Login,
		})
	}
	return PullsResponse{Items: items, Authenticated: true}
}

func (s *Service) Issues(ctx context.Context, filter string, _ bool) IssuesResponse {
	query, ok := issueQuery(filter)
	if !ok {
		return IssuesResponse{Items: []Issue{}, Authenticated: true, Error: "未知的 Issue 过滤条件：" + filter}
	}
	if s.authToken() == "" {
		return IssuesResponse{Items: []Issue{}, Error: noAuthMessage}
	}
	path := "/search/issues?q=" + url.QueryEscape(query) + "&sort=updated&order=desc&per_page=30"
	var payload struct {
		Items []searchIssueItem `json:"items"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &payload); err != nil {
		return IssuesResponse{Items: []Issue{}, Authenticated: !isUnauthorized(err), Error: friendlyError(err)}
	}
	items := make([]Issue, 0, len(payload.Items))
	for _, row := range payload.Items {
		items = append(items, Issue{
			Number:    row.Number,
			Title:     row.Title,
			Repo:      repoFromAPIURL(row.RepositoryURL),
			URL:       row.HTMLURL,
			UpdatedAt: row.UpdatedAt,
			Author:    row.User.Login,
		})
	}
	return IssuesResponse{Items: items, Authenticated: true}
}

func (s *Service) Repos(ctx context.Context, _ bool) ReposResponse {
	if s.authToken() == "" {
		return ReposResponse{Items: []Repo{}, Error: noAuthMessage}
	}
	path := "/user/repos?sort=updated&direction=desc&per_page=30&affiliation=owner,collaborator,organization_member"
	var payload []struct {
		FullName    string `json:"full_name"`
		Description string `json:"description"`
		UpdatedAt   string `json:"updated_at"`
		PushedAt    string `json:"pushed_at"`
		Private     bool   `json:"private"`
		HTMLURL     string `json:"html_url"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &payload); err != nil {
		return ReposResponse{Items: []Repo{}, Authenticated: !isUnauthorized(err), Error: friendlyError(err)}
	}
	items := make([]Repo, 0, len(payload))
	for _, row := range payload {
		items = append(items, Repo{
			NameWithOwner: row.FullName,
			Description:   strings.TrimSpace(row.Description),
			UpdatedAt:     row.UpdatedAt,
			PushedAt:      row.PushedAt,
			IsPrivate:     row.Private,
			URL:           row.HTMLURL,
		})
	}
	return ReposResponse{Items: items, Authenticated: true}
}

func (s *Service) Starred(ctx context.Context, page, limit int, _ bool) StarredResponse {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	if s.authToken() == "" {
		return StarredResponse{Items: []Card{}, Page: page, Limit: limit, Error: noAuthMessage}
	}
	path := fmt.Sprintf("/user/starred?sort=created&direction=desc&per_page=%d&page=%d", limit, page)
	var rows []searchItem
	headers, err := s.apiRequest(ctx, http.MethodGet, path, nil, &rows)
	if err != nil {
		return StarredResponse{
			Items:         []Card{},
			Page:          page,
			Limit:         limit,
			Authenticated: !isUnauthorized(err),
			Error:         friendlyError(err),
		}
	}
	cards := make([]Card, 0, len(rows))
	for _, row := range rows {
		card, ok := cardFromSearchItem(row)
		if !ok {
			continue
		}
		cards = append(cards, card)
	}
	s.enrichCards(ctx, cards)
	hasMore := strings.Contains(headers.Get("Link"), `rel="next"`)
	if !hasMore && headers.Get("Link") == "" {
		hasMore = len(rows) == limit
	}
	return StarredResponse{
		Items:         cards,
		Page:          page,
		Limit:         limit,
		HasMore:       hasMore,
		Authenticated: true,
	}
}
