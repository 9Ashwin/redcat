package modelcatalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

const sampleCatalog = `{
  "anthropic": {
    "id": "anthropic", "name": "Anthropic", "api": "https://api.anthropic.com", "env": ["ANTHROPIC_API_KEY"],
    "models": {
      "claude-a": {"id": "claude-a", "name": "Claude A", "release_date": "2026-01-02", "reasoning": true, "tool_call": true, "limit": {"context": 200000, "output": 8000}, "modalities": {"input": ["text"], "output": ["text"]}},
      "claude-b": {"id": "claude-b", "name": "Claude B", "release_date": "2026-03-02", "limit": {"context": 100000, "output": 4000}}
    }
  },
  "google": {
    "id": "google", "name": "Google", "api": "https://generativelanguage.googleapis.com", "env": ["GEMINI_API_KEY"],
    "models": {
      "gemini-old": {"id": "gemini-old", "name": "Gemini Old", "release_date": "2025-01-01"},
      "gemini-new": {"id": "gemini-new", "name": "Gemini New", "release_date": "2026-05-01", "reasoning": true}
    }
  },
  "openai": {
    "id": "openai", "name": "OpenAI",
    "models": {"gpt-test": {"id": "gpt-test", "name": "GPT Test", "release_date": "2026-02-02"}}
  }
}`

func TestCatalogNormalizesFiltersAndCaches(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/api.json" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleCatalog))
	}))
	defer server.Close()
	service := NewService(t.TempDir())
	service.url = server.URL + "/api.json"

	response, err := service.Provider(context.Background(), "anthropic")
	if err != nil {
		t.Fatalf("Provider: %v", err)
	}
	if response.Stale || len(response.Providers) != 1 || response.Providers[0].ID != "anthropic" {
		t.Fatalf("response = %+v", response)
	}
	models := response.Providers[0].Models
	if len(models) != 2 || models[0].ID != "claude-b" || models[1].Reasoning != true {
		t.Errorf("models = %+v", models)
	}
	if models[0].Context != 100000 || models[0].Output != 4000 {
		t.Errorf("limits = %+v", models[0])
	}

	gemini, err := service.Provider(context.Background(), "gemini")
	if err != nil || len(gemini.Providers) != 1 || gemini.Providers[0].ID != "google" || gemini.Providers[0].Models[0].ID != "gemini-new" {
		t.Fatalf("gemini = %+v err=%v", gemini, err)
	}
	if requests.Load() != 1 {
		t.Errorf("requests = %d, want 1 (served from memory cache)", requests.Load())
	}

	// Force expiry and make the upstream fail: the last snapshot is served stale.
	service.fetched = time.Now().Add(-time.Hour)
	server.Close()
	stale, err := service.Provider(context.Background(), "openai")
	if err != nil {
		t.Fatalf("stale Provider: %v", err)
	}
	if !stale.Stale || len(stale.Providers) != 1 || stale.Providers[0].Models[0].ID != "gpt-test" {
		t.Errorf("stale = %+v", stale)
	}
}

func TestCatalogDiskCacheAndValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(sampleCatalog))
	}))
	url := server.URL + "/api.json"
	dir := t.TempDir()
	first := NewService(dir)
	first.url = url
	if _, err := first.Provider(context.Background(), "anthropic"); err != nil {
		t.Fatalf("first: %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, "models-dev.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("cache file err=%v mode=%v", err, info)
	}

	// A fresh service reads the disk snapshot and serves it stale when offline.
	server.Close()
	second := NewService(dir)
	second.url = url
	response, err := second.Provider(context.Background(), "gemini")
	if err != nil || !response.Stale || len(response.Providers) != 1 {
		t.Fatalf("disk stale = %+v err=%v", response, err)
	}

	if _, err := first.Provider(context.Background(), "bogus"); err == nil {
		t.Error("unsupported protocol should error")
	}
}
