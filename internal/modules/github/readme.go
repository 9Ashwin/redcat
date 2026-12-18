package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	readmeTTL       = 15 * time.Minute
	readmeRawLimit  = 512 << 10
	readmeMaxRunes  = 60000
	repoNamePattern = `^[A-Za-z0-9_.-]+$`
)

var repoPartRe = regexp.MustCompile(repoNamePattern)

type ReadmeResponse struct {
	Repo       string `json:"repo"`
	Text       string `json:"text"`
	Characters int    `json:"characters"`
	Truncated  bool   `json:"truncated,omitzero"`
	Cached     bool   `json:"cached,omitzero"`
}

type readmeCacheEntry struct {
	at       time.Time
	response ReadmeResponse
}

func validRepoFullName(fullName string) (owner, repo string, ok bool) {
	parts := strings.Split(strings.TrimSpace(fullName), "/")
	if len(parts) != 2 {
		return "", "", false
	}
	owner, repo = parts[0], parts[1]
	if owner == "" || repo == "" || owner == "." || owner == ".." || repo == "." || repo == ".." {
		return "", "", false
	}
	if len(owner) > 100 || len(repo) > 100 || !repoPartRe.MatchString(owner) || !repoPartRe.MatchString(repo) {
		return "", "", false
	}
	return owner, repo, true
}

// Readme returns the repository README, cached briefly in memory. A repo
// without a README is a normal empty response rather than an error.
func (s *Service) Readme(ctx context.Context, fullName string, refresh bool) (ReadmeResponse, error) {
	owner, repo, ok := validRepoFullName(fullName)
	if !ok {
		return ReadmeResponse{}, &APIError{StatusCode: http.StatusBadRequest, Message: "仓库名格式应为 owner/repo"}
	}
	fullName = owner + "/" + repo
	key := strings.ToLower(fullName)

	if !refresh {
		s.readmeMu.Lock()
		s.loadReadmeDiskLocked()
		if entry, found := s.readmeCache[key]; found && s.now().Sub(entry.at) < readmeTTL {
			response := entry.response
			response.Cached = true
			s.readmeMu.Unlock()
			return response, nil
		}
		s.readmeMu.Unlock()
	}

	text, totalRunes, truncated, err := s.fetchReadme(ctx, owner, repo)
	if err != nil {
		s.readmeMu.Lock()
		s.loadReadmeDiskLocked()
		if entry, found := s.readmeCache[key]; found {
			response := entry.response
			response.Cached = true
			s.readmeMu.Unlock()
			return response, nil
		}
		s.readmeMu.Unlock()
		return ReadmeResponse{}, err
	}
	response := ReadmeResponse{
		Repo:       fullName,
		Text:       text,
		Characters: totalRunes,
		Truncated:  truncated,
	}
	s.readmeMu.Lock()
	s.loadReadmeDiskLocked()
	if s.readmeCache == nil {
		s.readmeCache = make(map[string]readmeCacheEntry)
	}
	if len(s.readmeCache) >= 128 {
		clear(s.readmeCache)
	}
	s.readmeCache[key] = readmeCacheEntry{at: s.now(), response: response}
	s.writeReadmeDiskLocked()
	s.readmeMu.Unlock()
	return response, nil
}

func (s *Service) fetchReadme(ctx context.Context, owner, repo string) (string, int, bool, error) {
	endpoint := s.apiBase + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + "/readme"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", 0, false, err
	}
	req.Header.Set("Accept", "application/vnd.github.raw")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "redcat/0.1")
	if token := s.authToken(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := s.client.Do(req)
	if err != nil {
		return "", 0, false, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == http.StatusNotFound {
		// Drain a little so the connection can be reused, then report empty.
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return "", 0, false, nil
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 32<<10))
		apiErr := &APIError{
			StatusCode:  res.StatusCode,
			Message:     apiErrorMessage(raw, res.StatusCode),
			RateLimited: apiErrorRateLimited(res),
		}
		return "", 0, false, apiErr
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, readmeRawLimit))
	if err != nil {
		return "", 0, false, err
	}
	text := strings.TrimPrefix(string(raw), "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimRight(text, "\n") + "\n"
	if strings.TrimSpace(text) == "" {
		return "", 0, false, nil
	}
	runes := []rune(text)
	total := len(runes)
	truncated := false
	if total > readmeMaxRunes {
		truncated = true
		text = string(runes[:readmeMaxRunes])
	}
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "\uFFFD")
	}
	return text, total, truncated, nil
}

func apiErrorMessage(raw []byte, status int) string {
	var payload struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &payload) == nil {
		if message := strings.TrimSpace(payload.Message); message != "" {
			return scrubSecret(message)
		}
	}
	text := http.StatusText(status)
	if text == "" {
		text = "请求失败"
	}
	return "GitHub API：" + text
}

func apiErrorRateLimited(res *http.Response) bool {
	if res.StatusCode == http.StatusTooManyRequests {
		return true
	}
	if res.StatusCode != http.StatusForbidden {
		return false
	}
	return res.Header.Get("X-RateLimit-Remaining") == "0" || res.Header.Get("Retry-After") != ""
}
