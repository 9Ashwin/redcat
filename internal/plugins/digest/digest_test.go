package digest

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type fakeDiscoverer struct {
	response gh.DiscoverResponse
	err      error
}

func (f fakeDiscoverer) Discover(context.Context, gh.DiscoverRequest) (gh.DiscoverResponse, error) {
	return f.response, f.err
}

type fakeGenerator struct {
	result ai.Result
	err    error
}

func (f fakeGenerator) Generate(context.Context, ai.Request) (ai.Result, error) {
	return f.result, f.err
}

func sampleCards() []gh.Card {
	return []gh.Card{
		{ID: "1", FullName: "acme/one", URL: "https://github.com/acme/one", HookTitle: "一个本地优先的工具", Summary: "演示项目一", Language: "Go", Category: "工具", Stars: 12, StarsPerDay: 5},
		{ID: "2", FullName: "acme/two", URL: "https://github.com/acme/two", HookTitle: "第二个项目", Summary: "演示项目二", Language: "Rust", Category: "后端", Stars: 20},
	}
}

func TestDigestHeuristicRunCacheAndArchive(t *testing.T) {
	dir := t.TempDir()
	github := fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}
	service := NewService(github, nil, dir)
	date := "2026-12-18"

	value, err := service.Run(t.Context(), date, false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if value.Engine != "heuristic" || !value.Degraded || len(value.Highlights) != 2 {
		t.Fatalf("digest = %+v", value)
	}
	if value.Highlights[0].FullName != "acme/one" || value.Highlights[0].Take == "" {
		t.Errorf("highlight = %+v", value.Highlights[0])
	}
	if value.Cached {
		t.Error("fresh digest should not be cached")
	}

	cached, err := service.Run(t.Context(), date, false)
	if err != nil {
		t.Fatalf("Run cached: %v", err)
	}
	if !cached.Cached {
		t.Error("second run should be served from disk cache")
	}

	loaded, ok, err := service.Load(date)
	if err != nil || !ok || loaded.Title != value.Title {
		t.Fatalf("Load = %+v ok=%v err=%v", loaded, ok, err)
	}

	archive, err := service.Archive()
	if err != nil || len(archive) != 1 || archive[0].Date != date || archive[0].HighlightCount != 2 {
		t.Fatalf("Archive = %+v err=%v", archive, err)
	}

	if _, err := service.Run(t.Context(), "2026-99-99", false); err == nil {
		t.Error("invalid date should fail")
	}
	if _, _, err := service.Load("not-a-date"); err == nil {
		t.Error("Load invalid date should fail")
	}
}

func TestDigestFilePermissionsAndManifest(t *testing.T) {
	dir := t.TempDir()
	service := NewService(fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}, nil, dir)
	if _, err := service.Run(t.Context(), "2026-12-18", false); err != nil {
		t.Fatalf("Run: %v", err)
	}
	info, err := os.Stat(service.digestPath("2026-12-18"))
	if err != nil {
		t.Fatalf("stat digest: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("digest file mode = %o, want 600", info.Mode().Perm())
	}
	if Manifest.ID != "ai-digest" || Manifest.Primary != "digest" || !Manifest.BuiltIn {
		t.Errorf("manifest = %+v", Manifest)
	}
	if !strings.Contains(Manifest.Description, "GitHub") {
		t.Errorf("manifest description = %q", Manifest.Description)
	}
}

func TestDigestDegradedRecordsFailureReason(t *testing.T) {
	github := fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}
	service := NewService(github, fakeGenerator{err: errors.New("Claude Code 调用失败")}, t.TempDir())

	value, err := service.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if value.Engine != "heuristic" || !value.Degraded {
		t.Fatalf("digest = %+v", value)
	}
	if !strings.Contains(value.DegradedReason, "Claude Code") {
		t.Errorf("degradedReason = %q", value.DegradedReason)
	}

	noProvider := NewService(github, fakeGenerator{err: ai.ErrNoProvider}, t.TempDir())
	value, err = noProvider.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run no provider: %v", err)
	}
	if value.DegradedReason != "" {
		t.Errorf("unconfigured degradedReason = %q, want empty", value.DegradedReason)
	}
}

func TestDigestAIGenerationClearsDegradedReason(t *testing.T) {
	github := fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}
	preferred := "claude"
	text := `{"title":"AI 日报标题","summary":"摘要","highlights":[{"repo":"acme/one","take":"值得看","reason":"亮点"}],"tags":["工具"]}`
	service := NewService(github, fakeGenerator{result: ai.Result{Text: text, Provider: preferred, Model: "test-model"}}, t.TempDir())

	value, err := service.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if value.Engine != preferred || value.Degraded || value.DegradedReason != "" {
		t.Fatalf("digest = %+v", value)
	}
	if value.Title != "AI 日报标题" || len(value.Highlights) != 1 {
		t.Fatalf("parsed digest = %+v", value)
	}
}

func TestDigestInvalidAINotesParseReason(t *testing.T) {
	github := fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}
	service := NewService(github, fakeGenerator{result: ai.Result{Text: "not json", Provider: "claude"}}, t.TempDir())

	value, err := service.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !value.Degraded || value.DegradedReason == "" {
		t.Fatalf("digest = %+v", value)
	}
}

func TestDigestWeeklyAggregatesTopicsAndDays(t *testing.T) {
	dir := t.TempDir()
	github := fakeDiscoverer{response: gh.DiscoverResponse{Cards: sampleCards()}}
	service := NewService(github, nil, dir)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	for _, date := range []string{"2026-12-16", "2026-12-17", "2026-12-18"} {
		if _, err := service.Run(t.Context(), date, false); err != nil {
			t.Fatalf("Run %s: %v", date, err)
		}
	}
	weekly, err := service.Weekly(7)
	if err != nil {
		t.Fatalf("Weekly: %v", err)
	}
	if len(weekly.Days) != 3 || weekly.Days[0].Date != "2026-12-18" {
		t.Fatalf("days = %+v", weekly.Days)
	}
	if len(weekly.Topics) == 0 {
		t.Fatalf("topics = %+v", weekly.Topics)
	}
	top := weekly.Topics[0]
	if top.Count != 3 || len(top.Dates) != 3 {
		t.Errorf("top topic = %+v", top)
	}
	// Outside the window returns nothing.
	old, err := service.Weekly(1)
	if err != nil {
		t.Fatalf("Weekly 1: %v", err)
	}
	if len(old.Days) != 1 || old.Days[0].Date != "2026-12-18" {
		t.Errorf("old days = %+v", old.Days)
	}
}
