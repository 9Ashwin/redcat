package github

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type receivedEvent struct {
	Type  string `json:"type"`
	Actor struct {
		Login string `json:"login"`
	} `json:"actor"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	CreatedAt string `json:"created_at"`
}

// discoverFollowing reads public events received by the signed-in viewer and
// promotes repos that followed developers starred, released or created.
// Without a token it is an honest sign-in prompt, not an error.
func (s *Service) discoverFollowing(ctx context.Context, req DiscoverRequest, now time.Time) (DiscoverResponse, error) {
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
		return resp, nil
	}

	var viewer struct {
		Login string `json:"login"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, "/user", nil, &viewer); err != nil {
		resp.AuthRequired = isUnauthorized(err)
		resp.Note = friendlyError(err)
		return resp, nil
	}
	login := strings.TrimSpace(viewer.Login)
	if login == "" {
		resp.AuthRequired = true
		resp.Note = "无法读取当前 GitHub 账户。"
		return resp, nil
	}

	var events []receivedEvent
	path := "/users/" + url.PathEscape(login) + "/received_events?per_page=50"
	if _, err := s.apiRequest(ctx, http.MethodGet, path, nil, &events); err != nil {
		resp.AuthRequired = isUnauthorized(err)
		resp.Note = "读取关注动态失败：" + friendlyError(err)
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
		return resp, nil
	}

	items := make([]*searchItem, len(candidates))
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for i := range candidates {
		sem <- struct{}{}
		fullName := candidates[i].repo
		wg.Go(func() {
			defer func() { <-sem }()
			owner, repo := splitName(fullName)
			if owner == "" || repo == "" {
				return
			}
			var item searchItem
			repoPath := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
			if _, err := s.apiRequest(ctx, http.MethodGet, repoPath, nil, &item); err == nil {
				items[i] = &item
			}
		})
	}
	wg.Wait()

	wantLang := normalizedLanguage(req.Language)
	cards := make([]Card, 0, len(candidates))
	for i, candidate := range candidates {
		item := items[i]
		if item == nil {
			continue
		}
		card, ok := cardFromSearchItem(*item)
		if !ok || !cardMatches(card, req.Search) {
			continue
		}
		if wantLang != "all" && !strings.EqualFold(strings.TrimSpace(card.Language), wantLang) {
			continue
		}
		card.Reason = candidate.reason
		card.Group = "rising"
		cards = append(cards, card)
	}
	s.enrichCards(ctx, cards)
	resp.Cards = cards
	resp.Total = len(cards)
	if len(cards) == 0 && len(candidates) > 0 {
		resp.Note = "关注动态里暂时没有可读取的仓库。"
	}
	return resp, nil
}
