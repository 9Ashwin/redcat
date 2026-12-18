package ai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubSecrets(t *testing.T) {
	t.Helper()
	oldGet, oldSet := keyringGet, keyringSet
	store := map[string]string{}
	keyringGet = func(service, user string) (string, error) {
		value, ok := store[service+"|"+user]
		if !ok {
			return "", errors.New("not found")
		}
		return value, nil
	}
	keyringSet = func(service, user, value string) error {
		store[service+"|"+user] = value
		return nil
	}
	t.Cleanup(func() {
		keyringGet, keyringSet = oldGet, oldSet
	})
}

func TestAPIProviderUsesKeychainAndCustomHeaders(t *testing.T) {
	stubSecrets(t)
	requests := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test-secret" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("X-Custom-Header"); got != "redcat" {
			t.Errorf("X-Custom-Header = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"fake-model","choices":[{"message":{"content":"{\"hookTitle\":\"api result\"}"}}]}`))
	}))
	defer api.Close()

	configPath := filepath.Join(t.TempDir(), "ai-providers.json")
	manager := NewManager(configPath)
	if _, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: ProviderAPI,
		Providers: []ProviderUpdate{
			{ID: ProviderAPI, Enabled: true, Model: "fake-model", BaseURL: api.URL + "/v1/", Protocol: "openai", CatalogSource: "deepseek", Headers: map[string]string{"x-custom-header": "redcat"}, APIKey: "sk-test-secret"},
			{ID: ProviderClaude, Enabled: false},
			{ID: ProviderCodex, Enabled: false},
			{ID: ProviderOpenCode, Enabled: false},
		},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "sk-test-secret") {
		t.Fatal("API key must never be written to the config file")
	}

	result, err := manager.Analyze(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if result.Provider != ProviderAPI || !strings.Contains(result.Text, "api result") || result.Model != "fake-model" {
		t.Errorf("result = %+v", result)
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}

	view := manager.Discover(context.Background())
	apiView := findProvider(t, view, ProviderAPI)
	if !apiView.HasAPIKey || !apiView.Available || apiView.BaseURL != api.URL+"/v1" || apiView.CatalogSource != "deepseek" {
		t.Errorf("api view = %+v", apiView)
	}
	for _, provider := range view.Providers {
		if strings.Contains(provider.ID+provider.Model+provider.BaseURL, "sk-test-secret") {
			t.Fatal("secret leaked into provider view")
		}
	}

	// Invalid header names are rejected before any config is stored.
	if _, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: ProviderAPI,
		Providers: []ProviderUpdate{{ID: ProviderAPI, Enabled: true, Model: "x", BaseURL: api.URL, Headers: map[string]string{"Bad Header": "x"}}},
	}); err == nil {
		t.Error("invalid header should be rejected")
	}
}
