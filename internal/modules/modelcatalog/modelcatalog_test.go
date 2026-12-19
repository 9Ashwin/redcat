package modelcatalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

const sampleCatalog = `{
  "anthropic": {
    "id": "anthropic", "name": "Anthropic", "npm": "@ai-sdk/anthropic", "env": ["ANTHROPIC_API_KEY"],
    "models": {
      "claude-a": {"id": "claude-a", "name": "Claude A", "release_date": "2026-01-02", "reasoning": true, "tool_call": true, "limit": {"context": 200000, "output": 8000}, "modalities": {"input": ["text"], "output": ["text"]}},
      "claude-b": {"id": "claude-b", "name": "Claude B", "release_date": "2026-03-02", "limit": {"context": 100000, "output": 4000}}
    }
  },
  "google": {
    "id": "google", "name": "Google", "npm": "@ai-sdk/google", "env": ["GEMINI_API_KEY"],
    "models": {
      "gemini-old": {"id": "gemini-old", "name": "Gemini Old", "release_date": "2025-01-01"},
      "gemini-new": {"id": "gemini-new", "name": "Gemini New", "release_date": "2026-05-01", "reasoning": true}
    }
  },
  "openai": {
    "id": "openai", "name": "OpenAI", "npm": "@ai-sdk/openai",
    "models": {"gpt-test": {"id": "gpt-test", "name": "GPT Test", "release_date": "2026-02-02"}}
  },
  "deepseek": {
    "id": "deepseek", "name": "DeepSeek", "npm": "@ai-sdk/openai-compatible", "api": "https://api.deepseek.com/", "env": ["DEEPSEEK_API_KEY"],
    "models": {
      "deepseek-chat": {"id": "deepseek-chat", "name": "DeepSeek Chat", "release_date": "2026-04-01", "tool_call": true},
      "deepseek-old": {"id": "deepseek-old", "name": "DeepSeek Old", "release_date": "2024-01-01", "status": "deprecated"},
      "deepseek-embed": {"id": "deepseek-embed", "name": "DeepSeek Embed", "release_date": "2026-05-01"},
      "deepseek-image": {"id": "deepseek-image", "name": "DeepSeek Image", "release_date": "2026-05-02", "type": "image"}
    }
  },
  "groq": {
    "id": "groq", "name": "Groq", "npm": "@ai-sdk/groq",
    "models": {"llama-test": {"id": "llama-test", "name": "Llama Test", "release_date": "2026-01-01"}}
  },
  "openrouter": {
    "id": "openrouter", "name": "OpenRouter", "npm": "@openrouter/ai-sdk-provider", "api": "https://openrouter.ai/api/v1",
    "models": {"router-model": {"id": "router-model", "name": "Router Model", "release_date": "2026-01-01"}}
  },
  "azure": {
    "id": "azure", "name": "Azure", "npm": "@ai-sdk/azure", "api": "https://<resource>.openai.azure.com/openai/v1",
    "models": {"gpt-azure": {"id": "gpt-azure", "name": "GPT Azure", "release_date": "2026-01-01"}}
  },
  "custom-no-url": {
    "id": "custom-no-url", "name": "No URL", "npm": "@ai-sdk/openai-compatible",
    "models": {"m": {"id": "m", "name": "M", "release_date": "2026-01-01"}}
  }
}`

func newCatalogServer(t *testing.T, requests *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests != nil {
			requests.Add(1)
		}
		if r.URL.Path != "/api.json" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleCatalog))
	}))
}

func findProvider(t *testing.T, response Response, id string) Provider {
	t.Helper()
	for _, provider := range response.Providers {
		if provider.ID == id {
			return provider
		}
	}
	t.Fatalf("provider %s not found in %+v", id, response.Providers)
	return Provider{}
}

func TestCatalogProvidersAndModels(t *testing.T) {
	var requests atomic.Int32
	server := newCatalogServer(t, &requests)
	defer server.Close()
	service := NewService(t.TempDir())
	service.url = server.URL + "/api.json"

	list, err := service.Providers(context.Background())
	if err != nil {
		t.Fatalf("Providers: %v", err)
	}
	if list.Stale || len(list.Providers) != 6 {
		t.Fatalf("providers = %+v", list)
	}
	anthropic := findProvider(t, list, "anthropic")
	if anthropic.Protocol != "anthropic" || anthropic.API != "https://api.anthropic.com/v1" || anthropic.Models != nil || anthropic.Total != 2 {
		t.Errorf("anthropic summary = %+v", anthropic)
	}
	deepseek := findProvider(t, list, "deepseek")
	if deepseek.Protocol != "openai" || deepseek.API != "https://api.deepseek.com" || deepseek.Models != nil || deepseek.Total != 1 {
		t.Errorf("deepseek summary = %+v", deepseek)
	}
	groq := findProvider(t, list, "groq")
	if groq.Protocol != "openai" || groq.API != "https://api.groq.com/openai/v1" {
		t.Errorf("groq summary = %+v", groq)
	}
	for _, excluded := range []string{"azure", "custom-no-url"} {
		for _, provider := range list.Providers {
			if provider.ID == excluded {
				t.Errorf("%s should be excluded: %+v", excluded, provider)
			}
		}
	}

	deepseekDetail, err := service.Provider(context.Background(), "deepseek")
	if err != nil {
		t.Fatalf("Provider deepseek: %v", err)
	}
	if len(deepseekDetail.Providers) != 1 || deepseekDetail.Providers[0].Models[0].ID != "deepseek-chat" || len(deepseekDetail.Providers[0].Models) != 1 {
		t.Fatalf("deepseek models = %+v", deepseekDetail)
	}
	anthropicDetail, err := service.Provider(context.Background(), "anthropic")
	if err != nil {
		t.Fatalf("Provider anthropic: %v", err)
	}
	models := anthropicDetail.Providers[0].Models
	if len(models) != 2 || models[0].ID != "claude-b" || models[1].Reasoning != true {
		t.Errorf("models = %+v", models)
	}
	if models[0].Context != 100000 || models[0].Output != 4000 {
		t.Errorf("limits = %+v", models[0])
	}
	if requests.Load() != 1 {
		t.Errorf("requests = %d, want 1 (served from memory cache)", requests.Load())
	}

	if _, err := service.Provider(context.Background(), "bogus"); !errors.Is(err, ErrProviderNotFound) {
		t.Errorf("unknown provider err = %v, want ErrProviderNotFound", err)
	}

	// Force expiry and make the upstream fail: the last snapshot is served stale.
	service.fetched = time.Now().Add(-time.Hour)
	server.Close()
	stale, err := service.Providers(context.Background())
	if err != nil {
		t.Fatalf("stale Providers: %v", err)
	}
	if !stale.Stale || len(stale.Providers) != 6 {
		t.Errorf("stale = %+v", stale)
	}
}

func TestCatalogDiskCacheAndValidation(t *testing.T) {
	server := newCatalogServer(t, nil)
	url := server.URL + "/api.json"
	dir := t.TempDir()
	first := NewService(dir)
	first.url = url
	if _, err := first.Provider(context.Background(), "anthropic"); err != nil {
		t.Fatalf("first: %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, "models-dev.json"))
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("cache file err=%v mode=%v", err, info)
	}

	// A fresh service reads the disk snapshot and serves it stale when offline.
	server.Close()
	second := NewService(dir)
	second.url = url
	response, err := second.Provider(context.Background(), "google")
	if err != nil || !response.Stale || len(response.Providers) != 1 || response.Providers[0].ID != "google" {
		t.Fatalf("disk stale = %+v err=%v", response, err)
	}

	// Old snapshot versions are discarded instead of trusted.
	if err := os.WriteFile(filepath.Join(dir, "models-dev.json"), []byte(`{"version":1,"sourceUrl":"`+url+`","providers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	third := NewService(dir)
	third.url = url
	if _, err := third.Providers(context.Background()); err == nil {
		t.Error("stale disk snapshot without upstream should fail")
	}
}
