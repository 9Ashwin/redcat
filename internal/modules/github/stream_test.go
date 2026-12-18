package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

type fakeStreamer struct {
	chunks []string
}

func (f fakeStreamer) Generate(_ context.Context, _ ai.Request) (ai.Result, error) {
	out := ""
	for _, c := range f.chunks {
		out += c
	}
	return ai.Result{Text: out, Provider: "api", Model: "stream-model"}, nil
}

func (f fakeStreamer) GenerateStream(_ context.Context, _ ai.Request, onDelta func(string)) (ai.Result, error) {
	out := ""
	for _, c := range f.chunks {
		out += c
		if onDelta != nil {
			onDelta(c)
		}
	}
	return ai.Result{Text: out, Provider: "api", Model: "stream-model"}, nil
}

func TestDiscoverStreamEmitsSnapshotThenCovers(t *testing.T) {
	rawSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("![demo](https://raw.githubusercontent.com/acme/demo/HEAD/hero.png)\n"))
	}))
	defer rawSrv.Close()

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_count":1,"items":[{"full_name":"acme/demo","html_url":"https://github.com/acme/demo","description":"Fast tool","language":"Go","stargazers_count":50,"created_at":"2026-12-18T00:00:00Z","owner":{"login":"acme"}}]}`))
	}))
	defer apiSrv.Close()

	svc := New()
	svc.apiBase = apiSrv.URL
	svc.client = apiSrv.Client()
	svc.covers.rawBase = rawSrv.URL
	svc.covers.client = rawSrv.Client()
	svc.now = func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC) }

	var events []DiscoverStreamEvent
	resp, err := svc.DiscoverStream(context.Background(), DiscoverRequest{Mode: ModeHome, Window: "24h"}, func(ev DiscoverStreamEvent) {
		events = append(events, ev)
	})
	if err != nil {
		t.Fatalf("DiscoverStream: %v", err)
	}
	if len(events) < 2 {
		t.Fatalf("expected snapshot + cover events, got %+v", events)
	}
	if events[0].Type != "snapshot" || events[0].Response == nil || len(events[0].Response.Cards) != 1 {
		t.Fatalf("first event = %+v", events[0])
	}
	if events[0].Response.Cards[0].CoverKind != "poster" {
		t.Errorf("initial snapshot should have poster cover before README resolves, got %q", events[0].Response.Cards[0].CoverKind)
	}
	if events[1].Type != "cover" || events[1].CoverKind != "readme" || events[1].CoverURL == "" {
		t.Errorf("second event = %+v", events[1])
	}
	if resp.Cards[0].CoverKind != "readme" {
		t.Errorf("final response should have enriched cover, got %+v", resp.Cards[0])
	}
}

func TestAnalyzeStreamEmitsPartialAndDone(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("# Demo\nA fast tool.\n"))
	}))
	defer apiSrv.Close()

	svc := New()
	svc.apiBase = apiSrv.URL
	svc.client = apiSrv.Client()
	svc.SetAI(fakeStreamer{chunks: []string{
		`{"hookTitle":"超快终端工具"`,
		`,"summary":"一句说明它是干什么的"`,
		`,"intro":"详细介绍了解决什么问题。"`,
		`,"features":["秒开","流式渲染"],"category":"工具","tags":["CLI"]}`,
	}})

	var events []AnalysisStreamEvent
	final, err := svc.AnalyzeStream(context.Background(), "acme/demo", "Fast tool", false, func(ev AnalysisStreamEvent) {
		events = append(events, ev)
	})
	if err != nil {
		t.Fatalf("AnalyzeStream: %v", err)
	}
	if final.HookTitle != "超快终端工具" || final.Engine != "api" || final.Model != "stream-model" {
		t.Fatalf("final = %+v", final)
	}
	partials := 0
	sawDone := false
	for _, ev := range events {
		if ev.Type == "partial" && ev.Partial != nil {
			partials++
		}
		if ev.Type == "done" && ev.Analysis != nil {
			sawDone = true
		}
	}
	if partials < 2 || !sawDone {
		t.Fatalf("expected >=2 partial events and done, got partials=%d sawDone=%v events=%+v", partials, sawDone, events)
	}
}
