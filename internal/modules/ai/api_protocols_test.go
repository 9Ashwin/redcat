package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func disableOtherProviders() []ProviderUpdate {
	return []ProviderUpdate{
		{ID: ProviderClaude, Enabled: false},
		{ID: ProviderCodex, Enabled: false, Binary: "/nonexistent/codex"},
		{ID: ProviderOpenCode, Enabled: false, Binary: "/nonexistent/opencode"},
		{ID: ProviderAgy, Enabled: false, Binary: "/nonexistent/agy"},
	}
}

func TestAnthropicMessagesProtocol(t *testing.T) {
	stubSecrets(t)
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Header.Get("x-api-key") != "sk-ant-test" {
			t.Errorf("x-api-key = %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Errorf("anthropic-version = %q", r.Header.Get("anthropic-version"))
		}
		if r.Header.Get("X-Custom") != "yes" {
			t.Errorf("custom header = %q", r.Header.Get("X-Custom"))
		}
		var body struct {
			Model     string `json:"model"`
			MaxTokens int    `json:"max_tokens"`
			Messages  []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Model != "claude-test" || body.MaxTokens != 4096 || len(body.Messages) != 1 {
			t.Errorf("body = %+v", body)
		}
		prompt := body.Messages[0].Content
		if !strings.Contains(prompt, "system instruction") || !strings.Contains(prompt, "hello") || !strings.Contains(prompt, "Respond in English.") {
			t.Errorf("prompt = %q", prompt)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"claude-test-2026","content":[{"type":"text","text":"answer"},{"type":"text","text":" two"}],"stop_reason":"end_turn"}`))
	}))
	defer server.Close()
	manager := NewManager(t.TempDir() + "/ai.json")
	providers := append(disableOtherProviders(), ProviderUpdate{
		ID: ProviderAPI, Enabled: true, Protocol: "anthropic", BaseURL: server.URL,
		Model: "claude-test", Headers: map[string]string{"X-Custom": "yes"}, APIKey: "sk-ant-test",
	})
	if _, err := manager.Update(context.Background(), UpdateRequest{Preferred: ProviderAPI, Providers: providers}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	result, err := manager.Generate(context.Background(), Request{
		System: "system instruction", Prompt: "hello", Locale: "en", Task: "unit-test",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if gotPath != "/v1/messages" {
		t.Errorf("path = %q", gotPath)
	}
	if result.Text != "answer two" || result.Provider != ProviderAPI || result.Model != "claude-test-2026" || result.Task != "unit-test" {
		t.Errorf("result = %+v", result)
	}
}

func TestGeminiGenerateContentProtocol(t *testing.T) {
	stubSecrets(t)
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Header.Get("x-goog-api-key") != "AIza-test" {
			t.Errorf("x-goog-api-key = %q", r.Header.Get("x-goog-api-key"))
		}
		var body struct {
			Contents []struct {
				Role  string `json:"role"`
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"contents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if len(body.Contents) != 1 || body.Contents[0].Role != "user" || body.Contents[0].Parts[0].Text == "" {
			t.Errorf("body = %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"modelVersion":"gemini-test-001","candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"hidden","thought":true},{"text":"gemini "},{"text":"answer"}]}}]}`))
	}))
	defer server.Close()
	manager := NewManager(t.TempDir() + "/ai.json")
	providers := append(disableOtherProviders(), ProviderUpdate{
		ID: ProviderAPI, Enabled: true, Protocol: "gemini", BaseURL: server.URL + "/v1beta",
		Model: "models/gemini-test", APIKey: "AIza-test",
	})
	if _, err := manager.Update(context.Background(), UpdateRequest{Preferred: ProviderAPI, Providers: providers}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	result, err := manager.Generate(context.Background(), Request{Prompt: "hello", Task: "gemini-test"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if gotPath != "/v1beta/models/gemini-test:generateContent" {
		t.Errorf("path = %q", gotPath)
	}
	if result.Text != "gemini answer" || result.Model != "gemini-test-001" || result.Task != "gemini-test" {
		t.Errorf("result = %+v", result)
	}
}

func TestInvalidProtocolRejected(t *testing.T) {
	stubSecrets(t)
	manager := NewManager(t.TempDir() + "/ai.json")
	_, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: ProviderAPI,
		Providers: []ProviderUpdate{{ID: ProviderAPI, Enabled: true, Protocol: "unknown", BaseURL: "https://example.test", Model: "x"}},
	})
	if err == nil {
		t.Fatal("unknown protocol should be rejected")
	}
}

type fakeGenerator struct {
	result Result
	err    error
	req    Request
}

func (f *fakeGenerator) Generate(_ context.Context, req Request) (Result, error) {
	f.req = req
	return f.result, f.err
}

func TestCompleteJSONGenericIntegration(t *testing.T) {
	fake := &fakeGenerator{result: Result{Text: "prefix\n```json\n{\"title\":\"日报\",\"count\":2}\n```\nsuffix"}}
	var out struct {
		Title string `json:"title"`
		Count int    `json:"count"`
	}
	if err := CompleteJSON(context.Background(), fake, Request{Prompt: "summarize", Locale: "zh", Task: "custom.feature"}, &out); err != nil {
		t.Fatalf("CompleteJSON: %v", err)
	}
	if out.Title != "日报" || out.Count != 2 {
		t.Errorf("out = %+v", out)
	}
	if !fake.req.JSON || fake.req.Locale != "zh" || fake.req.Task != "custom.feature" {
		t.Errorf("request = %+v", fake.req)
	}
	if err := CompleteJSON(context.Background(), &fakeGenerator{result: Result{Text: "not json"}}, Request{Prompt: "x"}, &out); err == nil {
		t.Error("non-JSON should error")
	}
	if err := CompleteJSON(context.Background(), nil, Request{Prompt: "x"}, &out); err == nil {
		t.Error("nil generator should error")
	}
}
