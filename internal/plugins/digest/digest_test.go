package digest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

type fakeFetcher struct {
	items []Item
	warn  []string
}

func (f fakeFetcher) Fetch(context.Context, time.Time, Window) ([]Item, []string) {
	return f.items, f.warn
}

type funcGenerator func(context.Context, ai.Request) (ai.Result, error)

func (f funcGenerator) Generate(ctx context.Context, req ai.Request) (ai.Result, error) {
	return f(ctx, req)
}

func sampleItems() []Item {
	now := time.Now().UTC()
	makeItem := func(source, kind, title, link, summary string) Item {
		return Item{
			Source:    source,
			Kind:      kind,
			Title:     title,
			URL:       link,
			Summary:   summary,
			Meta:      source + " · hot",
			Published: now.Add(-2 * time.Hour).Format(time.RFC3339),
			CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339),
		}
	}
	return []Item{
		{Source: "GitHub", Kind: "github", Title: "acme/one", URL: "https://github.com/acme/one", Repo: "acme/one", Stars: 1200, Meta: "1200★ · Go", Summary: "local agent harness", Published: now.Add(-2 * time.Hour).Format(time.RFC3339)},
		{Source: "GitHub", Kind: "github", Title: "acme/two", URL: "https://github.com/acme/two", Repo: "acme/two", Stars: 800, Meta: "800★ · Rust", Summary: "coding agent cli", Published: now.Add(-3 * time.Hour).Format(time.RFC3339)},
		makeItem("Hacker News", "hn", "Show HN: Agent memory engine", "https://news.ycombinator.com/item?id=1", "memory for coding agents"),
		makeItem("Hacker News", "hn", "MCP is eating developer tools", "https://news.ycombinator.com/item?id=2", "mcp protocol discussion"),
		makeItem("arXiv", "arxiv", "Agent Harness Evaluation", "https://arxiv.org/abs/2601.00001", "agent eval benchmark"),
		makeItem("arXiv", "arxiv", "Sandboxed Context Protocols", "https://arxiv.org/abs/2601.00002", "sandbox context protocol"),
		makeItem("HF Daily Papers", "arxiv", "Worktree Agents at Scale", "https://huggingface.co/papers/2601.00003", "worktree coding agents"),
		makeItem("HF Daily Papers", "arxiv", "Skill Memory for LLMs", "https://huggingface.co/papers/2601.00004", "skill memory"),
		makeItem("Simon Willison", "blog", "Claude Code hooks in practice", "https://simonwillison.net/2026/hooks/", "hooks tips"),
		makeItem("Simon Willison", "blog", "Notes on local agent eval", "https://simonwillison.net/2026/eval/", "eval notes"),
		makeItem("OpenAI News", "blog", "New agent toolkit", "https://openai.com/news/agent-toolkit", "agent toolkit release"),
		makeItem("OpenAI News", "blog", "Desktop coding agents", "https://openai.com/news/desktop-agents", "desktop coding agent"),
	}
}

func TestDigestFullPipelineAndArchive(t *testing.T) {
	dir := t.TempDir()
	items := sampleItems()
	var reviewCalls, synthCalls int
	generator := funcGenerator(func(_ context.Context, req ai.Request) (ai.Result, error) {
		switch req.Task {
		case "digest-review":
			reviewCalls++
			selected := make([]map[string]any, 0, len(items))
			for i, it := range items {
				selected = append(selected, map[string]any{"url": it.URL, "rank": i + 1, "reason": "new signal"})
			}
			// Include a hallucinated URL and a duplicate? No: keep valid selection.
			raw := fmt.Sprintf(`{"selected":%s}`, mustJSON(t, selected))
			return ai.Result{Text: raw, Provider: "claude", Model: "review-model"}, nil
		case "digest":
			synthCalls++
			if !strings.Contains(req.Prompt, "acme/one") || !strings.Contains(req.Prompt, "Hacker News") {
				t.Errorf("synthesis prompt missing selected items")
			}
			return ai.Result{Text: `{
				"title":"Agent Harness 走向工程化",
				"summary":"今天的主线是 Agent Harness 的可观测与评测。",
				"tags":["Agent","Harness","评测"],
				"signals":[
					{"lead":"Harness 评测升温","body":"多篇论文与开源项目聚焦 eval。","takeaway":"先给工作流加可重复 eval。"},
					{"lead":"桌面 Agent 普及","body":"本地 CLI 与桌面工具持续更新。"}
				],
				"groups":[{"title":"工具与 Harness","items":[{"name":"acme/one","url":"https://github.com/acme/one","meta":"GitHub · 1200★","summary":"本地优先 harness","takeaway":"可借鉴其插件模型"}]}],
				"projects":[
					{"name":"acme/one","url":"https://github.com/acme/one","source":"GitHub","heat":"1200★ · Go","summary":"本地优先 harness"},
					{"name":"Invented repo","url":"https://github.com/fake/invented","source":"GitHub","heat":"9999★","summary":"hallucinated"}
				]
			}`, Provider: "claude", Model: "claude-test"}, nil
		default:
			t.Fatalf("unexpected task %q", req.Task)
			return ai.Result{}, nil
		}
	})
	service := NewService(generator, dir)
	service.fetcher = fakeFetcher{items: items}
	date := "2026-12-18"
	value, err := service.Run(t.Context(), date, false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if reviewCalls != 1 || synthCalls != 1 {
		t.Fatalf("calls review=%d synth=%d", reviewCalls, synthCalls)
	}
	if value.Engine != "claude" || value.Model != "claude-test" || value.ReviewModel != "review-model" {
		t.Errorf("engine/model = %+v", value)
	}
	if value.Degraded || value.DegradedReason != "" {
		t.Errorf("degraded = %v reason=%q", value.Degraded, value.DegradedReason)
	}
	if value.Title != "Agent Harness 走向工程化" || len(value.Signals) != 2 || len(value.Groups) != 1 {
		t.Errorf("structured fields = %+v", value)
	}
	if len(value.Projects) != len(items) {
		t.Errorf("projects = %d, want all %d selected items", len(value.Projects), len(items))
	}
	for _, project := range value.Projects {
		if project.URL == "https://github.com/fake/invented" {
			t.Errorf("hallucinated project URL was kept")
		}
	}
	if len(value.Sources) != len(items) || value.SourceCount != 6 {
		t.Errorf("sources = %d sourceCount=%d", len(value.Sources), value.SourceCount)
	}
	if !strings.Contains(value.Content, "## 今日核心信号") || !strings.Contains(value.Content, "## 原始信息源索引") || !strings.Contains(value.Content, "## 分领域动态") {
		t.Errorf("content markdown incomplete: %q", value.Content)
	}
	if len(value.Highlights) != 2 || value.Highlights[0].Repo != "acme/one" {
		t.Errorf("github highlights = %+v", value.Highlights)
	}
	if value.Cached {
		t.Error("fresh digest should not be cached")
	}
	info, err := os.Stat(service.digestPath(date))
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("digest file stat=%v err=%v", info, err)
	}
	if _, err := os.Stat(memoryPath(dir)); err != nil {
		t.Errorf("memory not persisted: %v", err)
	}
	cached, err := service.Run(t.Context(), date, false)
	if err != nil || !cached.Cached || cached.Title != value.Title {
		t.Fatalf("cached = %+v err=%v", cached, err)
	}
	loaded, ok, err := service.Load(date)
	if err != nil || !ok || loaded.Title != value.Title || loaded.Content == "" {
		t.Fatalf("Load = %+v ok=%v err=%v", loaded, ok, err)
	}
	archive, err := service.Archive()
	if err != nil || len(archive) != 1 || archive[0].Date != date || archive[0].HighlightCount != len(items) {
		t.Fatalf("Archive = %+v err=%v", archive, err)
	}
}

func TestDigestHeuristicDegradedCacheAndWeekly(t *testing.T) {
	dir := t.TempDir()
	service := NewService(nil, dir)
	service.fetcher = fakeFetcher{items: sampleItems()}
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	for _, date := range []string{"2026-12-16", "2026-12-17", "2026-12-18"} {
		value, err := service.Run(t.Context(), date, false)
		if err != nil {
			t.Fatalf("Run %s: %v", date, err)
		}
		if value.Engine != "heuristic" || !value.Degraded || value.DegradedReason != "" {
			t.Fatalf("digest %s = %+v", date, value)
		}
		if len(value.Projects) == 0 || len(value.Signals) == 0 || len(value.Groups) == 0 || value.Content == "" {
			t.Fatalf("degraded digest missing sections: %+v", value)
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
	if _, err := service.Run(t.Context(), "2026-99-99", false); err == nil {
		t.Error("invalid date should fail")
	}
	if _, _, err := service.Load("not-a-date"); err == nil {
		t.Error("Load invalid date should fail")
	}
}

func TestDigestNoProviderDegradesWithoutCallingSynthesis(t *testing.T) {
	var synthCalls int
	generator := funcGenerator(func(_ context.Context, req ai.Request) (ai.Result, error) {
		if req.Task == "digest" {
			synthCalls++
		}
		return ai.Result{}, ai.ErrNoProvider
	})
	service := NewService(generator, t.TempDir())
	service.fetcher = fakeFetcher{items: sampleItems()}
	value, err := service.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if synthCalls != 0 {
		t.Errorf("synthesis called %d times after ErrNoProvider", synthCalls)
	}
	if !value.Degraded || value.DegradedReason != "" || value.Engine != "heuristic" {
		t.Errorf("digest = %+v", value)
	}
}

func TestDigestReviewAndSynthesisFailuresRecordReasons(t *testing.T) {
	service := NewService(funcGenerator(func(_ context.Context, req ai.Request) (ai.Result, error) {
		if req.Task == "digest-review" {
			return ai.Result{Text: "not json"}, nil
		}
		return ai.Result{}, errors.New("Claude Code 调用失败")
	}), t.TempDir())
	service.fetcher = fakeFetcher{items: sampleItems()}
	value, err := service.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !value.Degraded || !strings.Contains(value.DegradedReason, "Claude Code") {
		t.Fatalf("digest = %+v", value)
	}
	if len(value.Warnings) == 0 || !strings.Contains(strings.Join(value.Warnings, " "), "评审回退") {
		t.Errorf("warnings = %+v", value.Warnings)
	}
	service2 := NewService(funcGenerator(func(context.Context, ai.Request) (ai.Result, error) {
		return ai.Result{Text: "not json"}, nil
	}), t.TempDir())
	service2.fetcher = fakeFetcher{items: sampleItems()}
	service2.config.ReviewEnabled = false
	value2, err := service2.Run(t.Context(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("Run2: %v", err)
	}
	if !value2.Degraded || !strings.Contains(value2.DegradedReason, "JSON") {
		t.Errorf("parse-failure digest = %+v", value2)
	}
}

func TestDigestDedupesAcrossDays(t *testing.T) {
	seen := map[string]SeenEntry{
		canonicalKey(sampleItems()[0]): {Key: canonicalKey(sampleItems()[0]), SeenAt: "2026-12-17"},
	}
	kept, exact, _ := filterSeen(sampleItems(), seen, time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC), 1)
	if len(kept) != len(sampleItems())-1 || exact != 1 {
		t.Fatalf("kept=%d exact=%d", len(kept), exact)
	}
	// Same-batch duplicate collapses too.
	items := sampleItems()
	items = append(items, items[0])
	kept, exact, _ = filterSeen(items, nil, time.Now(), 0)
	if len(kept) != len(sampleItems()) || exact != 1 {
		t.Fatalf("batch kept=%d exact=%d", len(kept), exact)
	}
}

func TestReviewParseAndSelectionConstraints(t *testing.T) {
	items := sampleItems()
	selected, outcome, err := selectForDigest(t.Context(), funcGenerator(func(context.Context, ai.Request) (ai.Result, error) {
		return ai.Result{Text: `{"selected":[{"url":"https://github.com/acme/one","rank":1},{"url":"https://github.com/fake/other","rank":2}]}`}, nil
	}), DefaultConfig(), DefaultPolicy(), items, nil, time.Now())
	if err == nil || outcome.applied {
		t.Fatalf("out-of-pool URL should fall back: err=%v outcome=%+v", err, outcome)
	}
	if len(selected) == 0 {
		t.Error("fallback selection empty")
	}
	if _, err := parseReviewJSON("not json", 10, 14); err == nil {
		t.Error("invalid review JSON should fail")
	}
	if err := ValidateSelection(items, items, DefaultConfig(), DefaultPolicy()); err != nil {
		t.Errorf("valid selection rejected: %v", err)
	}
}

func TestFeedParsers(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	mux := http.NewServeMux()
	mux.HandleFunc("/hn", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"hits":[{"objectID":"1","title":"Agent HN","url":"https://example.com/a","points":42,"num_comments":7,"created_at":"2026-12-18T08:00:00Z"}]}`))
	})
	mux.HandleFunc("/gh", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"full_name":"acme/agent","html_url":"https://github.com/acme/agent","description":"agent tool","stargazers_count":120,"language":"Go","pushed_at":"2026-12-18T07:00:00Z","created_at":"2026-12-17T07:00:00Z"}]}`))
	})
	mux.HandleFunc("/hf", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"title":"Paper","paper":{"id":"2601.1","title":"Agent Paper","summary":"summary","upvotes":9}}]`))
	})
	mux.HandleFunc("/arxiv", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><entry><id>http://arxiv.org/abs/2601.2</id><title>Arxiv Agent</title><summary>ab</summary><published>2026-12-18T06:00:00Z</published><author><name>Ada</name></author></entry></feed>`))
	})
	mux.HandleFunc("/atom", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>Atom Post</title><link href="https://example.com/post"/><updated>2026-12-18T05:00:00Z</updated><summary>hi</summary></entry></feed>`))
	})
	mux.HandleFunc("/rss", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<rss><channel><item><title>RSS Post</title><link>https://example.com/rss</link><description><![CDATA[<p>body</p>]]></description><pubDate>Thu, 18 Dec 2026 05:00:00 GMT</pubDate></item></channel></rss>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()
	ep := Endpoints{
		HackerNews:        srv.URL + "/hn",
		GitHubTrending:    srv.URL + "/gh",
		GitHubNewRepos:    "",
		HuggingFacePapers: srv.URL + "/hf",
		SimonWillisonAtom: srv.URL + "/atom",
		HuggingFaceBlog:   srv.URL + "/rss",
		OpenAINews:        "",
		LatentSpace:       "",
		ArxivAgent:        srv.URL + "/arxiv",
	}
	items, warnings := fetchAllSources(t.Context(), client, ep, now, DefaultWindow())
	if len(warnings) != 0 {
		t.Fatalf("warnings = %+v", warnings)
	}
	sources := map[string]int{}
	for _, it := range items {
		sources[it.Source]++
		if it.Title == "" || it.URL == "" || it.Kind == "" {
			t.Errorf("unparsed item = %+v", it)
		}
	}
	for _, want := range []string{"Hacker News", "GitHub", "HF Daily Papers", "arXiv", "Simon Willison", "HF Blog"} {
		if sources[want] == 0 {
			t.Errorf("missing source %s in %+v", want, sources)
		}
	}
	// Old items are filtered by the freshness window.
	old := filterByWindow([]Item{{Source: "Hacker News", Title: "old", URL: "https://example.com/old", CreatedAt: "2020-01-01T00:00:00Z"}}, now, DefaultWindow())
	if len(old) != 0 {
		t.Errorf("old item not filtered: %+v", old)
	}
}

func TestManifest(t *testing.T) {
	if Manifest.ID != "ai-digest" || Manifest.Primary != "digest" || !Manifest.BuiltIn {
		t.Errorf("manifest = %+v", Manifest)
	}
	if !strings.Contains(Manifest.Description, "Hacker News") {
		t.Errorf("manifest description = %q", Manifest.Description)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	// Tiny helper avoiding repeated formatting in tests.
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}

func TestGitHubAuthHeadersStayOnGitHubHosts(t *testing.T) {
	headers := githubAuthHeaders("https://api.github.com/search/repositories?q=agent", "secret-token")
	if headers["Authorization"] != "Bearer secret-token" {
		t.Fatalf("github headers = %+v", headers)
	}
	if got := githubAuthHeaders("https://evil.example/api.github.com", "secret-token"); got != nil {
		t.Fatalf("token leaked to non-GitHub host: %+v", got)
	}
	if got := githubAuthHeaders("https://api.github.com.example/", "secret-token"); got != nil {
		t.Fatalf("token leaked to lookalike host: %+v", got)
	}
}

func TestForceRegenerateDoesNotDedupeSameDay(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	svc := NewService(nil, dir)
	svc.now = func() time.Time { return now }
	svc.fetcher = fakeFetcher{items: sampleItems()}
	svc.config = Config{ReviewEnabled: false, MinSelect: 4, MaxSelect: 4}

	first, err := svc.Run(context.Background(), "2026-12-18", false)
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if len(first.Projects) != 4 {
		t.Fatalf("first projects = %d", len(first.Projects))
	}

	second, err := svc.Run(context.Background(), "2026-12-18", true)
	if err != nil {
		t.Fatalf("force Run: %v", err)
	}
	if len(second.Projects) != 4 {
		t.Fatalf("second projects = %d", len(second.Projects))
	}
	if second.Projects[0].URL != first.Projects[0].URL {
		t.Errorf("force regenerate dropped same-day top item: got %q, want %q", second.Projects[0].URL, first.Projects[0].URL)
	}
}
