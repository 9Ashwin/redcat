package host

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/9Ashwin/redcat/internal/modules/translate"
)

func TestTranslateEndpointAndCache(t *testing.T) {
	var (
		mu   sync.Mutex
		hits int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		if r.URL.Query().Get("to") != "zh-Hans" {
			t.Errorf("to = %q", r.URL.Query().Get("to"))
		}
		_, _ = w.Write([]byte(`[{"translations":[{"text":"你好"}]}]`))
	}))
	defer server.Close()

	h := testServer(t, Options{Translator: translate.NewService(translate.Config{
		BingEndpoint: server.URL,
		CacheDir:     t.TempDir(),
	})})
	body := `{"text":"Hello","targetLanguage":"zh-CN","provider":"bing"}`
	for i := range 2 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(t, "POST", "/api/translate", strings.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("call %d status = %d body=%s", i, rec.Code, rec.Body.String())
		}
		var result translate.Result
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if result.Text != "你好" || result.Provider != translate.ProviderBing || result.TargetLanguage != "zh-CN" {
			t.Errorf("call %d result = %+v", i, result)
		}
		if (i == 0 && result.Cached) || (i == 1 && !result.Cached) {
			t.Errorf("call %d cached = %v", i, result.Cached)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Errorf("upstream hits = %d, want 1", hits)
	}
}

func TestTranslateEndpointRejectsInvalidRequestAndMapsProviderFailure(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer upstream.Close()
	h := testServer(t, Options{Translator: translate.NewService(translate.Config{BingEndpoint: upstream.URL})})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/translate", strings.NewReader(`{`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad JSON status = %d", rec.Code)
	}
	if code, _ := decodeError(t, rec.Body.String()); code != "invalid_translate_request" {
		t.Errorf("bad JSON code = %q", code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/translate", strings.NewReader(`{"text":"hi","targetLanguage":"zh-CN","provider":"nope"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad provider status = %d", rec.Code)
	}
	if code, _ := decodeError(t, rec.Body.String()); code != translate.CodeInvalidProvider {
		t.Errorf("bad provider code = %q", code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/translate", strings.NewReader(`{"text":"hi","targetLanguage":"zh-CN","provider":"bing"}`)))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("upstream failure status = %d body=%s", rec.Code, rec.Body.String())
	}
	if code, _ := decodeError(t, rec.Body.String()); code != translate.CodeFailed {
		t.Errorf("upstream failure code = %q", code)
	}
}
