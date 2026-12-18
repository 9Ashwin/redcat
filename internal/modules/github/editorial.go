package github

import (
	"context"
	"math"
	"strings"
	"time"
)

// enrichCards adds the derived editorial fields the Xiaohongshu-style cards
// need. Network-backed cover lookup is best-effort and cached by coverResolver.
func (s *Service) enrichCards(ctx context.Context, cards []Card) {
	now := s.now()
	for i := range cards {
		decorateCard(&cards[i], now)
		setDefaultCover(&cards[i])
	}
	if s.covers != nil && len(cards) > 0 {
		s.covers.Enrich(ctx, cards)
	}
}

func decorateCard(card *Card, now time.Time) {
	description := strings.TrimSpace(card.Description)
	card.Description = description
	card.Summary = description
	if card.HookTitle == "" {
		card.HookTitle = hookTitle(description, card.RepoName, card.FullName)
	}
	if card.Category == "" {
		card.Category = classifyCard(card)
	}
	if card.Topics == nil {
		card.Topics = []string{}
	}
	if card.CreatedAt != "" && card.Stars > 0 {
		if created, err := time.Parse(time.RFC3339, card.CreatedAt); err == nil {
			days := now.Sub(created).Hours() / 24
			if days < 0.25 {
				days = 0.25
			}
			card.StarsPerDay = math.Round(float64(card.Stars)/days*10) / 10
		}
	}
}

func hookTitle(description, repoName, fullName string) string {
	text := strings.Join(strings.Fields(strings.TrimSpace(description)), " ")
	if text == "" {
		if repoName != "" {
			return repoName
		}
		return fullName
	}
	const maxRunes = 64
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return strings.TrimSpace(string(runes[:maxRunes])) + "…"
}

func classifyCard(card *Card) string {
	corpus := strings.ToLower(strings.Join(append([]string{
		card.FullName, card.Description, card.Language,
	}, card.Topics...), " "))
	groups := []struct {
		name string
		keys []string
	}{
		{"AI", []string{" ai ", "topic:ai", " llm", "agent", "mcp", "gpt", "prompt", "machine learning", "deep learning", "neural", "chatbot"}},
		{"效率", []string{"productivity", "automation", "workflow", "todo", "notes", "note-taking", "calendar", "rss"}},
		{"桌面", []string{"desktop", "macos", "windows", "electron", "tauri", "terminal", "tui", "linux"}},
		{"前端", []string{"frontend", "react", "vue", "svelte", "typescript", "javascript", "css", "tailwind", "ui"}},
		{"后端", []string{"backend", "database", "server", "api", "golang", " rust", "postgres", "sqlite", "kafka"}},
		{"工具", []string{"cli", "devtool", "tool", "shell", "terminal", "utility", "git"}},
	}
	padded := " " + corpus + " "
	for _, group := range groups {
		for _, key := range group.keys {
			if strings.Contains(padded, key) {
				return group.name
			}
		}
	}
	if len(card.Topics) > 0 {
		return card.Topics[0]
	}
	return "开源"
}

func setDefaultCover(card *Card) {
	if card.CoverKind != "" && card.CoverURL != "" {
		return
	}
	// No README image -> generated editorial poster. The host still allowlists
	// GitHub's OG host, but a default social card is usually just a screenshot
	// of the repo header, which reads worse in the visual feed than a poster.
	card.CoverKind = "poster"
	card.CoverURL = ""
}

func cardMatches(card Card, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	haystack := strings.ToLower(strings.Join(append([]string{
		card.FullName, card.Description, card.HookTitle, card.Language, card.Category,
	}, card.Topics...), " "))
	return strings.Contains(haystack, q)
}
