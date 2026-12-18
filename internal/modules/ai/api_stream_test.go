package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIStreamingProtocols(t *testing.T) {
	store := map[string]string{}
	prevGet, prevSet := keyringGet, keyringSet
	keyringGet = func(service, user string) (string, error) { return store[service+"/"+user], nil }
	keyringSet = func(service, user, secret string) error { store[service+"/"+user] = secret; return nil }
	t.Cleanup(func() {
		keyringGet, keyringSet = prevGet, prevSet
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		switch {
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			_, _ = fmt.Fprint(w, "data: {\"model\":\"gpt-4.1-mini\",\"choices\":[{\"delta\":{\"content\":\"Hello \"}}]}\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"world\"}}]}\n\n")
			_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		case strings.HasSuffix(r.URL.Path, "/v1/messages"):
			_, _ = fmt.Fprint(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"model\":\"claude-sonnet\"}}\n\n")
			_, _ = fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"Hi \"}}\n\n")
			_, _ = fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"Claude\"}}\n\n")
			_, _ = fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			_, _ = fmt.Fprint(w, "data: {\"modelVersion\":\"gemini-2.5\",\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"think\",\"thought\":true},{\"text\":\"Hey \"}]}}]}\n\n")
			_, _ = fmt.Fprint(w, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"Gemini\"}]}}]}\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	prevClient := apiHTTPClient
	apiHTTPClient = srv.Client()
	t.Cleanup(func() { apiHTTPClient = prevClient })

	cases := []struct {
		protocol string
		model    string
		wantText string
		wantMod  string
	}{
		{"openai", "gpt-4.1-mini", "Hello world", "gpt-4.1-mini"},
		{"anthropic", "claude-sonnet", "Hi Claude", "claude-sonnet"},
		{"gemini", "gemini-2.5", "Hey Gemini", "gemini-2.5"},
	}

	for _, tc := range cases {
		t.Run(tc.protocol, func(t *testing.T) {
			mgr := NewManager("")
			if _, err := mgr.Update(context.Background(), UpdateRequest{
				Preferred: ProviderAPI,
				Providers: []ProviderUpdate{{
					ID:       ProviderAPI,
					Enabled:  true,
					Protocol: tc.protocol,
					BaseURL:  srv.URL,
					Model:    tc.model,
					APIKey:   "sk-test",
				}},
			}); err != nil {
				t.Fatalf("Update: %v", err)
			}
			var deltas []string
			res, err := mgr.GenerateStream(context.Background(), Request{Prompt: "ping"}, func(chunk string) {
				deltas = append(deltas, chunk)
			})
			if err != nil {
				t.Fatalf("GenerateStream: %v", err)
			}
			if res.Text != tc.wantText || res.Model != tc.wantMod {
				t.Fatalf("got text=%q model=%q, want text=%q model=%q", res.Text, res.Model, tc.wantText, tc.wantMod)
			}
			if len(deltas) != 2 || strings.Join(deltas, "") != tc.wantText {
				t.Fatalf("deltas = %#v, want 2 chunks joining to %q", deltas, tc.wantText)
			}
		})
	}
}
