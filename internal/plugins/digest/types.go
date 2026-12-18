// Package digest is redcat's built-in AI daily digest plugin. It follows a
// rule-first pipeline modelled after a research brief: fetch high-signal AI &
// Agent sources in parallel, dedupe across days, score with a tunable policy,
// optionally review with the LLM, then synthesize a structured Chinese brief.
// Every model step degrades to a deterministic result so a bad model day still
// produces a non-empty, useful digest.
package digest

import (
	"strings"

	"github.com/9Ashwin/redcat/internal/plugins"
)

var Manifest = plugins.Manifest{
	ID:          "ai-digest",
	Name:        "AI 日报",
	Description: "每天聚合 GitHub、Hacker News、arXiv 与 AI 博客，用 AI 整理成可快速扫读的发现日报。",
	Version:     "0.2.0",
	Kind:        "feature",
	Primary:     "digest",
	Icon:        "newspaper",
	BuiltIn:     true,
}

// Item is one normalized candidate story, repo, paper, or blog post.
type Item struct {
	Source    string `json:"source"`
	Kind      string `json:"kind,omitempty"` // github | hn | arxiv | blog | other
	Title     string `json:"title"`
	URL       string `json:"url"`
	Summary   string `json:"summary,omitempty"`
	Meta      string `json:"meta,omitempty"`
	Published string `json:"published,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	Entity    string `json:"entity,omitempty"`
	Key       string `json:"key,omitempty"`
	Repo      string `json:"repo,omitempty"`
	Language  string `json:"language,omitempty"`
	Stars     int    `json:"stars,omitempty"`
	Score     int    `json:"score"`
	heat      int
	ageHours  float64
	velocity  int
}

// Signal is one executive takeaway in the brief.
type Signal struct {
	Lead     string `json:"lead,omitempty"`
	Body     string `json:"body"`
	Takeaway string `json:"takeaway,omitempty"`
}

// GroupItem is one entry in a themed dynamics group.
type GroupItem struct {
	Name     string `json:"name"`
	URL      string `json:"url,omitempty"`
	Meta     string `json:"meta,omitempty"`
	Summary  string `json:"summary"`
	Takeaway string `json:"takeaway,omitempty"`
}

// Group is one themed section of dynamics.
type Group struct {
	Title string      `json:"title"`
	Items []GroupItem `json:"items"`
}

// Project is one selected repo, paper, or post in the project table.
type Project struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Source  string `json:"source"`
	Kind    string `json:"kind,omitempty"`
	Heat    string `json:"heat,omitempty"`
	Summary string `json:"summary"`
	Repo    string `json:"repo,omitempty"`
	Stars   int    `json:"stars,omitempty"`
}

// SourceLink is one entry in the raw source index.
type SourceLink struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Source string `json:"source"`
	Kind   string `json:"kind,omitempty"`
	Meta   string `json:"meta,omitempty"`
	Key    string `json:"key,omitempty"`
}

// Highlight is retained for backwards compatibility with the first digest UI.
type Highlight struct {
	Repo     string `json:"repo"`
	FullName string `json:"fullName"`
	Hook     string `json:"hookTitle"`
	Take     string `json:"summary"`
	Reason   string `json:"reason,omitempty"`
	Language string `json:"language,omitempty"`
	Category string `json:"category,omitempty"`
	URL      string `json:"url"`
	Stars    int    `json:"stars"`
}

// Digest is one archived daily brief.
type Digest struct {
	ID             string       `json:"id"`
	Date           string       `json:"date"`
	Title          string       `json:"title"`
	Summary        string       `json:"summary"`
	Intro          string       `json:"intro,omitempty"`
	Content        string       `json:"content,omitempty"`
	Signals        []Signal     `json:"signals,omitempty"`
	Groups         []Group      `json:"groups,omitempty"`
	Projects       []Project    `json:"projects,omitempty"`
	Sources        []SourceLink `json:"sources,omitempty"`
	Highlights     []Highlight  `json:"highlights,omitempty"`
	Tags           []string     `json:"tags,omitempty"`
	Engine         string       `json:"engine"`
	Model          string       `json:"model,omitempty"`
	ReviewModel    string       `json:"reviewModel,omitempty"`
	Degraded       bool         `json:"degraded,omitzero"`
	DegradedReason string       `json:"degradedReason,omitempty"`
	Cached         bool         `json:"cached,omitzero"`
	GeneratedAt    string       `json:"generatedAt"`
	Version        int          `json:"version"`
	SourceCount    int          `json:"sourceCount,omitempty"`
	RepeatRate     float64      `json:"repeatRate,omitempty"`
	FreshRatio     float64      `json:"freshRatio,omitempty"`
	Warnings       []string     `json:"warnings,omitempty"`
	DurationMs     int64        `json:"durationMs,omitempty"`
}

// ArchiveEntry is one row in the digest archive list.
type ArchiveEntry struct {
	Date           string `json:"date"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	Engine         string `json:"engine"`
	GeneratedAt    string `json:"generatedAt"`
	HighlightCount int    `json:"highlightCount"`
	SourceCount    int    `json:"sourceCount,omitempty"`
}

type WeeklyDay struct {
	Date           string   `json:"date"`
	Title          string   `json:"title"`
	HighlightCount int      `json:"highlightCount"`
	Topics         []string `json:"topics,omitempty"`
}

type WeeklyTopic struct {
	Topic string   `json:"topic"`
	Count int      `json:"count"`
	Dates []string `json:"dates"`
}

type WeeklyResponse struct {
	Days   []WeeklyDay   `json:"days"`
	Topics []WeeklyTopic `json:"topics"`
}

// normalizeLegacy fills the structured sections for digests written by the
// earlier highlights-only schema so old archives still render fully.
func normalizeLegacy(d *Digest) {
	if d == nil || len(d.Signals) > 0 || len(d.Projects) > 0 || len(d.Highlights) == 0 {
		return
	}
	projects := make([]Project, 0, len(d.Highlights))
	sources := make([]SourceLink, 0, len(d.Highlights))
	for _, h := range d.Highlights {
		projects = append(projects, Project{
			Name:    h.FullName,
			URL:     h.URL,
			Source:  "GitHub",
			Kind:    "github",
			Heat:    h.Language,
			Summary: firstNonEmpty(h.Take, h.Hook),
			Repo:    h.FullName,
			Stars:   h.Stars,
		})
		sources = append(sources, SourceLink{
			Title:  h.Hook,
			URL:    h.URL,
			Source: "GitHub",
			Kind:   "github",
			Meta:   h.Language,
		})
	}
	d.Projects = projects
	d.Sources = sources
	d.Signals = []Signal{{Body: firstNonEmpty(d.Summary, "本期要点已整理。")}}
	d.Content = renderMarkdown(*d, sources)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func validKind(kind string) string {
	switch kind {
	case "github", "hn", "arxiv", "blog", "other":
		return kind
	default:
		return "other"
	}
}

func sourceKind(source, url string) string {
	lower := strings.ToLower(source + " " + url)
	switch {
	case strings.Contains(lower, "github"):
		return "github"
	case strings.Contains(lower, "hacker news") || strings.Contains(lower, "ycombinator"):
		return "hn"
	case strings.Contains(lower, "arxiv") || strings.Contains(lower, "huggingface.co/papers") || strings.Contains(lower, "hf daily papers"):
		return "arxiv"
	case strings.Contains(lower, "blog") || strings.Contains(lower, "openai") || strings.Contains(lower, "latent") || strings.Contains(lower, "simon willison") || strings.Contains(lower, "substack"):
		return "blog"
	default:
		return "other"
	}
}
