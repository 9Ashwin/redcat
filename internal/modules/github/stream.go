package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

// DiscoverStreamEvent is one incremental update emitted by DiscoverStream.
type DiscoverStreamEvent struct {
	Type      string            `json:"type"` // snapshot | card | cover | done
	Response  *DiscoverResponse `json:"response,omitempty"`
	Card      *Card             `json:"card,omitempty"`
	CardID    string            `json:"cardId,omitempty"`
	CoverKind string            `json:"coverKind,omitempty"`
	CoverURL  string            `json:"coverUrl,omitempty"`
}

// AnalysisStreamEvent is one incremental update emitted by AnalyzeStream.
type AnalysisStreamEvent struct {
	Type     string            `json:"type"`            // status | partial | done
	Stage    string            `json:"stage,omitempty"` // readme | analyzing
	Partial  *TrendingAnalysis `json:"partial,omitempty"`
	Analysis *TrendingAnalysis `json:"analysis,omitempty"`
}

func normalizeDiscoverRequest(req DiscoverRequest) (DiscoverRequest, error) {
	if req.Window == "" {
		req.Window = "24h"
	}
	if req.Mode == "" {
		req.Mode = ModeHome
	}
	if !ValidWindow(req.Window) {
		return DiscoverRequest{}, fmt.Errorf("invalid window %q", req.Window)
	}
	if !ValidMode(req.Mode) {
		return DiscoverRequest{}, fmt.Errorf("invalid mode %q", req.Mode)
	}
	if req.Mode == ModeHome {
		if req.Channel == "" {
			req.Channel = "推荐"
		}
		if !ValidChannel(req.Channel) {
			return DiscoverRequest{}, fmt.Errorf("invalid channel %q", req.Channel)
		}
	} else {
		req.Channel = ""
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
	return req, nil
}

func discoverCacheKey(req DiscoverRequest) string {
	return strings.Join([]string{
		req.Mode, req.Window, req.Channel, strings.ToLower(strings.TrimSpace(req.Language)),
		strings.TrimSpace(req.Search), strconv.Itoa(req.Page), strconv.Itoa(req.Limit),
	}, "|")
}

// DiscoverStream delivers discover cards as soon as GitHub search returns, then
// streams README cover upgrades as they resolve in parallel.
func (s *Service) DiscoverStream(ctx context.Context, req DiscoverRequest, emit func(DiscoverStreamEvent)) (DiscoverResponse, error) {
	req, err := normalizeDiscoverRequest(req)
	if err != nil {
		return DiscoverResponse{}, err
	}
	now := s.now()
	key := discoverCacheKey(req)
	send := func(event DiscoverStreamEvent) {
		if emit != nil {
			emit(event)
		}
	}

	if !req.Refresh {
		if hit, ok := s.cacheGet(key, now); ok {
			send(DiscoverStreamEvent{Type: "snapshot", Response: &hit})
			return hit, nil
		}
		if stale, ok := s.cacheGetStale(key, now); ok {
			if s.beginRefresh(key) {
				refreshCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				go func() {
					defer cancel()
					s.refreshDiscover(refreshCtx, key, req)
				}()
			}
			send(DiscoverStreamEvent{Type: "snapshot", Response: &stale})
			return stale, nil
		}
	}

	var resp DiscoverResponse
	if req.Mode == ModeFollowing {
		resp, err = s.discoverFollowingStream(ctx, req, now, send)
	} else {
		resp, err = s.discoverSearchStream(ctx, req, now, send)
	}
	if err != nil {
		if stale, ok := s.cacheGetStale(key, now); ok {
			send(DiscoverStreamEvent{Type: "snapshot", Response: &stale})
			return stale, nil
		}
		return DiscoverResponse{}, err
	}

	if shouldCacheDiscover(resp) {
		s.cachePut(key, resp, now)
	}
	return resp, nil
}

func (s *Service) discoverSearchStream(ctx context.Context, req DiscoverRequest, now time.Time, send func(DiscoverStreamEvent)) (DiscoverResponse, error) {
	sortKey, order := "stars", "desc"
	search := buildSearch(req, now)
	if req.Mode == ModeLatest {
		sortKey = "updated"
		search = buildLatestSearch(req, now)
	}
	payload, err := s.fetch(ctx, search, req.Page, req.Limit, sortKey, order)
	if err != nil {
		return DiscoverResponse{}, err
	}

	cards := make([]Card, 0, len(payload.Items))
	for _, item := range payload.Items {
		if card, ok := cardFromSearchItem(item); ok {
			decorateCard(&card, now)
			setDefaultCover(&card)
			cards = append(cards, card)
		}
	}
	hasMore := req.Page*req.Limit < payload.TotalCount && req.Page*req.Limit < 1000
	resp := DiscoverResponse{
		Mode:      req.Mode,
		Window:    req.Window,
		Channel:   req.Channel,
		Language:  normalizedLanguage(req.Language),
		Search:    strings.TrimSpace(req.Search),
		Page:      req.Page,
		Limit:     req.Limit,
		Total:     payload.TotalCount,
		HasMore:   hasMore,
		UpdatedAt: utcTimestamp(now),
		Cards:     cards,
	}
	initial := resp
	initial.Cards = slices.Clone(cards)
	send(DiscoverStreamEvent{Type: "snapshot", Response: &initial})

	if s.covers != nil && len(cards) > 0 {
		s.covers.EnrichStream(ctx, cards, func(_ int, card Card) {
			send(DiscoverStreamEvent{
				Type:      "cover",
				CardID:    card.ID,
				CoverKind: card.CoverKind,
				CoverURL:  card.CoverURL,
			})
		})
	}
	resp.Cards = cards
	return resp, nil
}

func (s *Service) discoverFollowingStream(ctx context.Context, req DiscoverRequest, now time.Time, send func(DiscoverStreamEvent)) (DiscoverResponse, error) {
	resp := DiscoverResponse{
		Mode:      ModeFollowing,
		Window:    req.Window,
		Language:  normalizedLanguage(req.Language),
		Search:    strings.TrimSpace(req.Search),
		Page:      1,
		Limit:     req.Limit,
		UpdatedAt: utcTimestamp(now),
		Cards:     []Card{},
	}
	if s.authToken() == "" {
		resp.AuthRequired = true
		resp.Note = "登录 GitHub 后可以查看关注动态：设置 GITHUB_TOKEN，或先运行 gh auth login。"
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
		return resp, nil
	}

	var viewer struct {
		Login string `json:"login"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, "/user", nil, &viewer); err != nil {
		resp.AuthRequired = isUnauthorized(err)
		resp.Note = friendlyError(err)
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
		return resp, nil
	}
	login := strings.TrimSpace(viewer.Login)
	if login == "" {
		resp.AuthRequired = true
		resp.Note = "无法读取当前 GitHub 账户。"
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
		return resp, nil
	}

	var events []receivedEvent
	path := "/users/" + url.PathEscape(login) + "/received_events?per_page=50"
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &events); err != nil {
		resp.AuthRequired = isUnauthorized(err)
		resp.Note = "读取关注动态失败：" + friendlyError(err)
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
		return resp, nil
	}

	cutoff := now.Add(-time.Duration(windowDays[req.Window]) * 24 * time.Hour)
	type candidate struct {
		repo   string
		reason string
	}
	seen := make(map[string]bool)
	candidates := make([]candidate, 0, req.Limit)
	for _, event := range events {
		fullName := strings.TrimSpace(event.Repo.Name)
		if fullName == "" || seen[strings.ToLower(fullName)] {
			continue
		}
		if event.CreatedAt != "" {
			if at, err := time.Parse(time.RFC3339, event.CreatedAt); err == nil && at.Before(cutoff) {
				continue
			}
		}
		actor := strings.TrimSpace(event.Actor.Login)
		if actor == "" {
			actor = "你关注的人"
		} else {
			actor = "@" + actor
		}
		var reason string
		switch event.Type {
		case "WatchEvent":
			reason = actor + " Star 了它"
		case "ReleaseEvent":
			reason = actor + " 发布了新版本"
		case "CreateEvent":
			reason = actor + " 新建了仓库"
		default:
			continue
		}
		seen[strings.ToLower(fullName)] = true
		candidates = append(candidates, candidate{repo: fullName, reason: reason})
		if len(candidates) >= req.Limit {
			break
		}
	}
	if len(candidates) == 0 {
		resp.Note = "你关注的人在这段时间里还没有新的 Star、Release 或新建仓库。"
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
		return resp, nil
	}

	wantLang := normalizedLanguage(req.Language)
	initial := resp
	send(DiscoverStreamEvent{Type: "snapshot", Response: &initial})

	var (
		cardsMu sync.Mutex
		cards   = make([]Card, 0, len(candidates))
		sem     = make(chan struct{}, 6)
		wg      sync.WaitGroup
	)
	for _, cand := range candidates {
		c := cand
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			owner, repo := splitName(c.repo)
			if owner == "" || repo == "" {
				return
			}
			var item searchItem
			repoPath := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
			if _, err := s.apiRequest(ctx, http.MethodGet, repoPath, nil, &item); err != nil {
				return
			}
			card, ok := cardFromSearchItem(item)
			if !ok || !cardMatches(card, req.Search) {
				return
			}
			if wantLang != "all" && !strings.EqualFold(strings.TrimSpace(card.Language), wantLang) {
				return
			}
			card.Reason = c.reason
			card.Group = "rising"
			decorateCard(&card, now)
			setDefaultCover(&card)

			cardsMu.Lock()
			cards = append(cards, card)
			copyCard := card
			send(DiscoverStreamEvent{Type: "card", Card: &copyCard})
			cardsMu.Unlock()
		})
	}
	wg.Wait()

	if s.covers != nil && len(cards) > 0 {
		s.covers.EnrichStream(ctx, cards, func(_ int, card Card) {
			send(DiscoverStreamEvent{
				Type:      "cover",
				CardID:    card.ID,
				CoverKind: card.CoverKind,
				CoverURL:  card.CoverURL,
			})
		})
	}
	resp.Cards = cards
	resp.Total = len(cards)
	if len(cards) == 0 {
		resp.Note = "关注动态里暂时没有可读取的仓库。"
		send(DiscoverStreamEvent{Type: "snapshot", Response: &resp})
	}
	return resp, nil
}

// AnalyzeStream runs repository AI analysis while emitting status updates and
// partial structured fields as tokens arrive from streaming providers.
func (s *Service) AnalyzeStream(ctx context.Context, fullName, description string, refresh bool, emit func(AnalysisStreamEvent)) (TrendingAnalysis, error) {
	owner, repo, ok := validRepoFullName(fullName)
	if !ok {
		return TrendingAnalysis{}, &APIError{StatusCode: 400, Message: "仓库名格式应为 owner/repo"}
	}
	fullName = owner + "/" + repo
	key := strings.ToLower(fullName)
	description = truncateRunes(strings.Join(strings.Fields(description), " "), 500)
	send := func(event AnalysisStreamEvent) {
		if emit != nil {
			emit(event)
		}
	}

	if !refresh {
		s.analysisMu.Lock()
		s.loadAnalysisDiskLocked()
		if entry, found := s.analysisCache[key]; found {
			ttl := analysisTTL
			if entry.value.Degraded && entry.value.Engine == "heuristic" {
				ttl = degradedAnalysisTTL
			}
			if s.now().Sub(entry.at) < ttl {
				value := entry.value
				value.Cached = true
				s.analysisMu.Unlock()
				send(AnalysisStreamEvent{Type: "done", Analysis: &value})
				return value, nil
			}
		}
		s.analysisMu.Unlock()
	}

	send(AnalysisStreamEvent{Type: "status", Stage: "readme"})
	readmeText := ""
	if readme, err := s.Readme(ctx, fullName, false); err == nil {
		readmeText = readme.Text
	}

	result := heuristicAnalysis(fullName, description, readmeText)
	if s.ai != nil && s.isAIEnabled() {
		send(AnalysisStreamEvent{Type: "status", Stage: "analyzing"})
		prompt := analysisPrompt(fullName, description, readmeText)
		req := ai.Request{
			Prompt:  prompt,
			Task:    "github.analysis",
			Timeout: 120 * time.Second,
		}
		var (
			response ai.Result
			err      error
		)
		if streamer, ok := s.ai.(ai.Streamer); ok && emit != nil {
			var raw strings.Builder
			var lastSig string
			response, err = streamer.GenerateStream(ctx, req, func(delta string) {
				raw.WriteString(delta)
				if partial, ok := extractPartialAnalysis(fullName, raw.String()); ok {
					sig := partial.HookTitle + "\x00" + partial.Summary + "\x00" + partial.Intro + "\x00" + strings.Join(partial.Features, "\x1f")
					if sig != lastSig {
						lastSig = sig
						copyPartial := partial
						send(AnalysisStreamEvent{Type: "partial", Partial: &copyPartial})
					}
				}
			})
		} else {
			response, err = s.ai.Generate(ctx, req)
		}
		if err == nil {
			if parsed, parseErr := parseAnalysis(fullName, response.Text); parseErr == nil {
				parsed.Engine = response.Provider
				parsed.Model = response.Model
				if strings.TrimSpace(parsed.HookTitle) == "" {
					parsed.HookTitle = result.HookTitle
				}
				result = parsed
			} else {
				result.Degraded = true
				result.DegradedReason = parseErr.Error()
			}
		} else {
			result.Degraded = true
			if !errors.Is(err, ai.ErrNoProvider) {
				result.DegradedReason = truncateRunes(err.Error(), 180)
			}
		}
	}

	result.Repo = fullName
	result.GeneratedAt = s.now().Format(time.RFC3339)
	result.Version = analysisVersion
	result.Cached = false

	s.analysisMu.Lock()
	s.loadAnalysisDiskLocked()
	if s.analysisCache == nil {
		s.analysisCache = make(map[string]analysisCacheEntry)
	}
	if len(s.analysisCache) >= 64 {
		clear(s.analysisCache)
	}
	s.analysisCache[key] = analysisCacheEntry{at: s.now(), value: result}
	s.writeAnalysisDiskLocked()
	s.analysisMu.Unlock()

	send(AnalysisStreamEvent{Type: "done", Analysis: &result})
	return result, nil
}

// extractPartialAnalysis pulls readable string/array fields out of an
// in-progress JSON object so the detail dialog can render text progressively
// before the closing brace arrives.
func extractPartialAnalysis(repo, raw string) (TrendingAnalysis, bool) {
	start := strings.Index(raw, "{")
	if start < 0 {
		return TrendingAnalysis{}, false
	}
	body := raw[start:]
	partial := TrendingAnalysis{
		Repo:      repo,
		HookTitle: extractPartialJSONString(body, "hookTitle"),
		Summary:   extractPartialJSONString(body, "summary"),
		Intro:     extractPartialJSONString(body, "intro"),
		Features:  extractPartialJSONStringArray(body, "features"),
		Category:  extractPartialJSONString(body, "category"),
		Tags:      extractPartialJSONStringArray(body, "tags"),
	}
	if partial.HookTitle == "" && partial.Summary == "" && partial.Intro == "" && len(partial.Features) == 0 {
		return TrendingAnalysis{}, false
	}
	return partial, true
}

func findJSONFieldValue(body, field string) int {
	needle := `"` + field + `"`
	offset := 0
	for {
		idx := strings.Index(body[offset:], needle)
		if idx < 0 {
			return -1
		}
		pos := offset + idx + len(needle)
		for pos < len(body) && (body[pos] == ' ' || body[pos] == '\t' || body[pos] == '\n' || body[pos] == '\r') {
			pos++
		}
		if pos < len(body) && body[pos] == ':' {
			pos++
			for pos < len(body) && (body[pos] == ' ' || body[pos] == '\t' || body[pos] == '\n' || body[pos] == '\r') {
				pos++
			}
			return pos
		}
		offset += idx + len(needle)
	}
}

func readPartialJSONString(body string, start int) (string, int) {
	if start < 0 || start >= len(body) || body[start] != '"' {
		return "", -1
	}
	var out strings.Builder
	i := start + 1
	for i < len(body) {
		ch := body[i]
		if ch == '"' {
			return strings.TrimSpace(out.String()), i + 1
		}
		if ch == '\\' {
			if i+1 >= len(body) {
				break // incomplete escape at stream tail
			}
			next := body[i+1]
			switch next {
			case '"', '\\', '/':
				out.WriteByte(next)
				i += 2
			case 'n':
				out.WriteByte('\n')
				i += 2
			case 'r':
				i += 2
			case 't':
				out.WriteByte('\t')
				i += 2
			case 'u':
				if i+6 > len(body) {
					return strings.TrimSpace(out.String()), len(body)
				}
				var decoded string
				if json.Unmarshal([]byte(`"`+body[i:i+6]+`"`), &decoded) == nil {
					out.WriteString(decoded)
				}
				i += 6
			default:
				out.WriteByte(next)
				i += 2
			}
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return strings.TrimSpace(out.String()), len(body)
}

func extractPartialJSONString(body, field string) string {
	pos := findJSONFieldValue(body, field)
	if pos < 0 || pos >= len(body) || body[pos] != '"' {
		return ""
	}
	val, _ := readPartialJSONString(body, pos)
	return val
}

func extractPartialJSONStringArray(body, field string) []string {
	pos := findJSONFieldValue(body, field)
	if pos < 0 || pos >= len(body) || body[pos] != '[' {
		return nil
	}
	pos++
	var items []string
	for pos < len(body) && len(items) < 5 {
		for pos < len(body) && (body[pos] == ' ' || body[pos] == '\t' || body[pos] == '\n' || body[pos] == '\r' || body[pos] == ',') {
			pos++
		}
		if pos >= len(body) || body[pos] == ']' {
			break
		}
		if body[pos] != '"' {
			break
		}
		val, next := readPartialJSONString(body, pos)
		if val != "" {
			items = append(items, val)
		}
		if next <= pos {
			break
		}
		pos = next
	}
	return items
}
