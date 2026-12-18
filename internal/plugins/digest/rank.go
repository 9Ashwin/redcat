package digest

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// PolicyWeights is the tunable ranking policy for candidate scoring.
type PolicyWeights struct {
	Version         int            `json:"version"`
	SourceWeights   map[string]int `json:"sourceWeights"`
	KeywordBonus    int            `json:"keywordBonus"`
	KeywordCap      int            `json:"keywordCap"`
	Freshness24h    int            `json:"freshness24h"`
	Freshness72h    int            `json:"freshness72h"`
	Freshness7d     int            `json:"freshness7d"`
	VelocityPerStar int            `json:"velocityPerStar"`
	VelocityCap     int            `json:"velocityCap"`
	GitHubMaxShare  float64        `json:"githubMaxShare"`
	MaxPerSource    int            `json:"maxPerSource"`
	MinSources      int            `json:"minSources"`
}

func DefaultPolicy() PolicyWeights {
	return PolicyWeights{
		Version: 1,
		SourceWeights: map[string]int{
			"Hacker News":      30,
			"GitHub":           25,
			"arXiv":            20,
			"HF Daily Papers":  22,
			"Simon Willison":   18,
			"HF Blog":          16,
			"OpenAI News":      16,
			"Latent Space":     16,
			"GitHub New Repos": 22,
		},
		KeywordBonus:    15,
		KeywordCap:      75,
		Freshness24h:    30,
		Freshness72h:    15,
		Freshness7d:     5,
		VelocityPerStar: 1,
		VelocityCap:     40,
		GitHubMaxShare:  0.5,
		MaxPerSource:    4,
		MinSources:      5,
	}
}

func (p PolicyWeights) withDefaults() PolicyWeights {
	def := DefaultPolicy()
	if p.Version <= 0 {
		p.Version = def.Version
	}
	if len(p.SourceWeights) == 0 {
		p.SourceWeights = def.SourceWeights
	}
	if p.KeywordBonus <= 0 {
		p.KeywordBonus = def.KeywordBonus
	}
	if p.KeywordCap <= 0 {
		p.KeywordCap = def.KeywordCap
	}
	if p.Freshness24h <= 0 {
		p.Freshness24h = def.Freshness24h
	}
	if p.Freshness72h <= 0 {
		p.Freshness72h = def.Freshness72h
	}
	if p.Freshness7d <= 0 {
		p.Freshness7d = def.Freshness7d
	}
	if p.VelocityPerStar <= 0 {
		p.VelocityPerStar = def.VelocityPerStar
	}
	if p.VelocityCap <= 0 {
		p.VelocityCap = def.VelocityCap
	}
	if p.GitHubMaxShare <= 0 {
		p.GitHubMaxShare = def.GitHubMaxShare
	}
	if p.MaxPerSource <= 0 {
		p.MaxPerSource = def.MaxPerSource
	}
	if p.MinSources <= 0 {
		p.MinSources = def.MinSources
	}
	return p
}

var interestKeywords = []string{
	"agent", "claude", "codex", "llm", "mcp", "harness", "skill", "memory",
	"eval", "worktree", "hook", "coding", "openai", "gemini", "deepseek",
	"go", "rust", "desktop", "tool", "context", "protocol", "sandbox",
}

func scoreCandidates(items []Item, now time.Time, mem *Memory, policy PolicyWeights) []Item {
	ranked := make([]Item, 0, len(items))
	for _, it := range items {
		it.Kind = validKind(cmpOr(it.Kind, sourceKind(it.Source, it.URL)))
		base := policy.SourceWeights[it.Source]
		if base == 0 {
			base = 10
		}
		keywordHits := 0
		haystack := strings.ToLower(it.Title + " " + it.Summary)
		for _, kw := range interestKeywords {
			if strings.Contains(haystack, kw) {
				keywordHits++
			}
		}
		keywordScore := min(keywordHits*policy.KeywordBonus, policy.KeywordCap)
		freshScore := 0
		switch {
		case it.ageHours >= 0 && it.ageHours <= 24:
			freshScore = policy.Freshness24h
		case it.ageHours > 24 && it.ageHours <= 72:
			freshScore = policy.Freshness72h
		case it.ageHours > 72:
			freshScore = policy.Freshness7d
		}
		velocity := 0
		if mem != nil && it.Kind == "github" {
			velocity = mem.velocity(it, now)
		}
		it.velocity = velocity
		velocityScore := min(velocity*policy.VelocityPerStar, policy.VelocityCap)
		it.Score = base + keywordScore + freshScore + velocityScore
		ranked = append(ranked, it)
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].Score != ranked[j].Score {
			return ranked[i].Score > ranked[j].Score
		}
		if ranked[i].Stars != ranked[j].Stars {
			return ranked[i].Stars > ranked[j].Stars
		}
		return ranked[i].Title < ranked[j].Title
	})
	return ranked
}

type selectionConstraints struct {
	min, max     int
	minSources   int
	maxPerSource int
	githubMax    int
}

func constraintsFor(cfg Config, policy PolicyWeights, ranked []Item) selectionConstraints {
	minSelect := cfg.MinSelect
	if minSelect <= 0 {
		minSelect = 10
	}
	maxSelect := cfg.MaxSelect
	if maxSelect <= 0 {
		maxSelect = 14
	}
	if minSelect > maxSelect {
		minSelect = maxSelect
	}
	if len(ranked) < minSelect {
		minSelect = len(ranked)
	}
	if len(ranked) < maxSelect {
		maxSelect = len(ranked)
	}
	githubMax := int(float64(maxSelect)*policy.GitHubMaxShare + 0.999)
	minSources := min(policy.MinSources, maxSelect)
	if len(distinctSources(ranked)) < minSources {
		minSources = len(distinctSources(ranked))
	}
	return selectionConstraints{
		min:          minSelect,
		max:          maxSelect,
		minSources:   minSources,
		maxPerSource: policy.MaxPerSource,
		githubMax:    githubMax,
	}
}

func distinctSources(items []Item) map[string]bool {
	out := map[string]bool{}
	for _, it := range items {
		out[it.Source] = true
	}
	return out
}

// SelectHeuristic greedily picks a diverse, high-score set under the policy's
// source share, per-source and GitHub share constraints.
func SelectHeuristic(ranked []Item, cfg Config, policy PolicyWeights) []Item {
	cons := constraintsFor(cfg, policy, ranked)
	selected := make([]Item, 0, cons.max)
	perSource := map[string]int{}
	sourceCount := 0
	githubCount := 0
	// First pass: fill under constraints.
	for _, it := range ranked {
		if len(selected) >= cons.max {
			break
		}
		if perSource[it.Source] >= cons.maxPerSource {
			continue
		}
		if it.Kind == "github" && githubCount >= cons.githubMax {
			continue
		}
		selected = append(selected, it)
		if perSource[it.Source] == 0 {
			sourceCount++
		}
		perSource[it.Source]++
		if it.Kind == "github" {
			githubCount++
		}
	}
	// If diversity goal is unmet, relax per-source cap before accepting fewer.
	if sourceCount < cons.minSources {
		picked := map[string]bool{}
		for _, it := range selected {
			picked[it.Key] = true
		}
		for _, it := range ranked {
			if len(selected) >= cons.max || sourceCount >= cons.minSources {
				break
			}
			if picked[it.Key] || perSource[it.Source] > 0 {
				continue
			}
			if it.Kind == "github" && githubCount >= cons.githubMax {
				continue
			}
			selected = append(selected, it)
			picked[it.Key] = true
			perSource[it.Source]++
			sourceCount++
			if it.Kind == "github" {
				githubCount++
			}
		}
	}
	// If still below minimum select count, backfill from remaining ranked items.
	if len(selected) < cons.min {
		picked := map[string]bool{}
		for _, it := range selected {
			picked[it.Key] = true
		}
		for _, it := range ranked {
			if len(selected) >= cons.min {
				break
			}
			if picked[it.Key] {
				continue
			}
			selected = append(selected, it)
			picked[it.Key] = true
		}
	}
	sort.SliceStable(selected, func(i, j int) bool { return selected[i].Score > selected[j].Score })
	return selected
}

// ValidateSelection enforces count, source coverage and share constraints for
// a reviewed selection.
func ValidateSelection(selected, candidates []Item, cfg Config, policy PolicyWeights) error {
	cons := constraintsFor(cfg, policy, candidates)
	if len(selected) < cons.min {
		return fmt.Errorf("评审选中 %d 条，少于下限 %d", len(selected), cons.min)
	}
	if len(selected) > cons.max {
		return fmt.Errorf("评审选中 %d 条，超过上限 %d", len(selected), cons.max)
	}
	perSource := map[string]int{}
	githubCount := 0
	for _, it := range selected {
		perSource[it.Source]++
		if it.Kind == "github" {
			githubCount++
		}
	}
	if githubCount > cons.githubMax {
		return fmt.Errorf("GitHub 条目 %d 条超过上限 %d", githubCount, cons.githubMax)
	}
	if len(perSource) < cons.minSources && len(distinctSources(candidates)) >= cons.minSources {
		return fmt.Errorf("来源覆盖 %d 个，少于下限 %d", len(perSource), cons.minSources)
	}
	for source, count := range perSource {
		if count > cons.maxPerSource {
			return fmt.Errorf("评审单源 %s 条数 %d 超过上限 %d", source, count, cons.maxPerSource)
		}
	}
	return nil
}

func selectionMetrics(selected []Item, seen map[string]SeenEntry) (repeatRate, freshRatio float64, sourceCount int) {
	if len(selected) == 0 {
		return 0, 0, 0
	}
	repeats := 0
	freshKnown := 0
	fresh := 0
	sources := map[string]bool{}
	for _, it := range selected {
		if _, ok := seen[it.Key]; ok && it.Key != "" {
			repeats++
		}
		if it.ageHours >= 0 {
			freshKnown++
			if it.ageHours <= 7*24 {
				fresh++
			}
		}
		sources[it.Source] = true
	}
	repeatRate = math.Round(float64(repeats)/float64(len(selected))*1000) / 1000
	if freshKnown > 0 {
		freshRatio = math.Round(float64(fresh)/float64(freshKnown)*1000) / 1000
	}
	return repeatRate, freshRatio, len(sources)
}

func pastRecommended(seen map[string]SeenEntry, now time.Time, days, limit int) (titles, urls []string) {
	if days <= 0 {
		days = 7
	}
	if limit <= 0 {
		limit = 40
	}
	entries := make([]SeenEntry, 0, len(seen))
	for _, entry := range seen {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].SeenAt > entries[j].SeenAt })
	for _, entry := range entries {
		if seenDaysAgo(entry.SeenAt, now) > days {
			continue
		}
		if len(titles) < limit && strings.TrimSpace(entry.Title) != "" {
			titles = append(titles, entry.Title)
		}
		if len(urls) < limit && strings.TrimSpace(entry.URL) != "" {
			urls = append(urls, entry.URL)
		}
		if len(titles) >= limit && len(urls) >= limit {
			break
		}
	}
	return titles, urls
}
