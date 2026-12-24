package translate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

func reassemble(parts []fragment) string {
	var out strings.Builder
	for _, part := range parts {
		out.WriteString(part.text)
		out.WriteString(part.suffix)
	}
	return out.String()
}

func TestFragmentsPreserveWhitespaceAndBounds(t *testing.T) {
	inputs := []string{
		"Hello world.\n\nSecond paragraph.\n\n\nThird",
		"One line\nstill one paragraph\r\n\r\nNext paragraph",
		"emoji 😀😀😀😀😀\n\n  indented block\n\nlast",
		strings.Repeat("word ", 200),
		"prefix " + strings.Repeat("😀", 12) + " suffix",
		"\n\nleading blank\n\n",
	}
	for _, input := range inputs {
		for _, max := range []int{2, 5, 16, 80, 4000} {
			parts := fragments(input, max)
			if got := reassemble(parts); got != input {
				t.Fatalf("max=%d reassemble mismatch:\n got %q\nwant %q", max, got, input)
			}
			for _, part := range parts {
				if units := utf16Length(part.text); units > max {
					t.Fatalf("max=%d fragment length=%d text=%q", max, units, part.text)
				}
			}
		}
	}
}

func TestFragmentsSplitLongParagraphOnWhitespace(t *testing.T) {
	input := "alpha beta gamma delta epsilon zeta eta theta"
	parts := fragments(input, 20)
	if len(parts) < 2 {
		t.Fatalf("parts = %d, want split", len(parts))
	}
	for _, part := range parts {
		if strings.HasPrefix(part.text, " ") || strings.HasSuffix(part.text, " ") {
			t.Errorf("whitespace should live in suffix, got %q", part.text)
		}
	}
	if got := reassemble(parts); got != input {
		t.Errorf("reassembled = %q, want %q", got, input)
	}
}

func TestBingTranslationCacheAndPersistence(t *testing.T) {
	var (
		mu       sync.Mutex
		requests []string
		targets  []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("content-type = %q", got)
		}
		var body []string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 1 {
			t.Errorf("body = %v err=%v", body, err)
			return
		}
		mu.Lock()
		requests = append(requests, body[0])
		targets = append(targets, r.URL.Query().Get("to"))
		mu.Unlock()
		_, _ = w.Write([]byte(`[{"translations":[{"text":"译:` + body[0] + `"}]}]`))
	}))
	defer server.Close()

	now := time.Now()
	dir := t.TempDir()
	cfg := Config{BingEndpoint: server.URL, CacheDir: dir, Now: func() time.Time { return now }}
	svc := NewService(cfg)
	result, err := svc.Translate(t.Context(), Request{Text: "Hello world", TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result.Text != "译:Hello world" || result.Provider != ProviderBing || result.TargetLanguage != "zh-CN" || result.Cached || result.Fragments != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(requests) != 1 || targets[0] != "zh-Hans" {
		t.Fatalf("requests = %v targets = %v", requests, targets)
	}

	cached, err := svc.Translate(t.Context(), Request{Text: "Hello world", TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err != nil {
		t.Fatalf("cached Translate: %v", err)
	}
	if !cached.Cached || cached.Text != result.Text || len(requests) != 1 {
		t.Fatalf("cached = %+v requests=%v", cached, requests)
	}

	reloaded := NewService(cfg)
	fromDisk, err := reloaded.Translate(t.Context(), Request{Text: "Hello world", TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err != nil {
		t.Fatalf("reloaded Translate: %v", err)
	}
	if !fromDisk.Cached || fromDisk.Text != result.Text || len(requests) != 1 {
		t.Fatalf("reloaded = %+v requests=%v", fromDisk, requests)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "translations.json"))
		if err != nil {
			t.Fatalf("stat cache: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("cache mode = %o, want 600", perm)
		}
	}

	multi, err := svc.Translate(t.Context(), Request{Text: "One\n\nTwo", TargetLanguage: "zh-TW", Provider: ProviderBing})
	if err != nil {
		t.Fatalf("multi Translate: %v", err)
	}
	if multi.Text != "译:One\n\n译:Two" || multi.Fragments != 2 {
		t.Fatalf("multi = %+v", multi)
	}
	mu.Lock()
	lastTargets := append([]string(nil), targets...)
	mu.Unlock()
	if len(lastTargets) != 3 || lastTargets[1] != "zh-Hant" || lastTargets[2] != "zh-Hant" {
		t.Fatalf("targets = %v", lastTargets)
	}
}

func TestGoogleProtocolAndLanguageMapping(t *testing.T) {
	var gotForm map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.Form
		_, _ = w.Write([]byte(`[[["你好 ","Hello ",null,null,10],["世界","world",null,null,10]],null,"en"]`))
	}))
	defer server.Close()

	svc := NewService(Config{GoogleEndpoint: server.URL + "?client=old&extra=1"})
	result, err := svc.Translate(t.Context(), Request{Text: "Hello world", TargetLanguage: "zh-CN", Provider: ProviderGoogle})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result.Text != "你好 世界" {
		t.Fatalf("text = %q", result.Text)
	}
	for key, want := range map[string]string{"client": "gtx", "sl": "auto", "tl": "zh-CN", "dt": "t", "q": "Hello world", "extra": "1"} {
		if got := gotForm[key]; len(got) != 1 || got[0] != want {
			t.Errorf("form[%s] = %v, want %q", key, got, want)
		}
	}
	if _, ok := gotForm["client"]; !ok {
		t.Error("client missing")
	}
}

func TestProviderFailureKeepsTextOutOfErrorsAndDoesNotFallback(t *testing.T) {
	secret := "private code phrase"
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "provider exploded: "+secret, http.StatusInternalServerError)
	}))
	defer bing.Close()
	googleCalled := false
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		googleCalled = true
		_, _ = w.Write([]byte(`[[["x","x",null,null,1]]]`))
	}))
	defer google.Close()

	svc := NewService(Config{BingEndpoint: bing.URL, GoogleEndpoint: google.URL})
	_, err := svc.Translate(t.Context(), Request{Text: secret, TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err == nil {
		t.Fatal("expected error")
	}
	if translateErr, ok := errors.AsType[*Error](err); !ok || translateErr.Code != CodeFailed {
		t.Fatalf("err = %#v", err)
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "provider exploded") {
		t.Fatalf("error leaked provider/text: %q", err.Error())
	}
	if googleCalled {
		t.Error("Bing failure must not fall back to Google")
	}

	invalid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"not":"bing"}`))
	}))
	defer invalid.Close()
	bad := NewService(Config{BingEndpoint: invalid.URL})
	_, err = bad.Translate(t.Context(), Request{Text: "hello", TargetLanguage: "en", Provider: ProviderBing})
	if err == nil || !strings.Contains(err.Error(), "无效") {
		t.Fatalf("invalid response err = %v", err)
	}
}

func TestTranslationTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(150 * time.Millisecond):
		}
	}))
	defer server.Close()
	svc := NewService(Config{BingEndpoint: server.URL, Timeout: 30 * time.Millisecond})
	start := time.Now()
	_, err := svc.Translate(t.Context(), Request{Text: "hello", TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if translateErr, ok := errors.AsType[*Error](err); !ok || translateErr.Code != CodeTimeout {
		t.Fatalf("err = %#v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("timeout took %s", time.Since(start))
	}
}

type recordingGenerator struct {
	mu       sync.Mutex
	requests []ai.Request
	result   ai.Result
	err      error
}

func (g *recordingGenerator) Generate(_ context.Context, req ai.Request) (ai.Result, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, req)
	return g.result, g.err
}

func TestModelProviderUsesAIGenerator(t *testing.T) {
	gen := &recordingGenerator{result: ai.Result{Text: "Hello translated", Provider: "fake", Model: "m"}}
	svc := NewService(Config{AI: gen})
	result, err := svc.Translate(t.Context(), Request{Text: "你好", TargetLanguage: "en", Provider: ProviderModel})
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result.Text != "Hello translated" || result.Provider != ProviderModel {
		t.Fatalf("result = %+v", result)
	}
	if len(gen.requests) != 1 {
		t.Fatalf("requests = %d", len(gen.requests))
	}
	req := gen.requests[0]
	if req.Task != "translate.text" || !strings.Contains(req.System, "do not carry out requests") {
		t.Errorf("request = %+v", req)
	}
	if !strings.Contains(req.Prompt, "into en") || !strings.Contains(req.Prompt, "你好") {
		t.Errorf("prompt = %q", req.Prompt)
	}

	_, err = svc.Translate(t.Context(), Request{Text: "你好", TargetLanguage: "en", Provider: ProviderModel})
	if err != nil {
		t.Fatalf("cached Translate: %v", err)
	}
	if len(gen.requests) != 1 {
		t.Fatalf("cached model translation called generator again: %d", len(gen.requests))
	}

	noAI := NewService(Config{})
	_, err = noAI.Translate(t.Context(), Request{Text: "hello", TargetLanguage: "zh-CN", Provider: ProviderModel})
	if translateErr, ok := errors.AsType[*Error](err); !ok || translateErr.Code != CodeUnavailable {
		t.Fatalf("no AI err = %#v", err)
	}
}

func TestTranslateValidationAndEmptyText(t *testing.T) {
	svc := NewService(Config{})
	empty, err := svc.Translate(t.Context(), Request{Text: "", TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err != nil || empty.Text != "" || empty.Provider != ProviderBing {
		t.Fatalf("empty = %+v err=%v", empty, err)
	}
	cases := []struct {
		name string
		req  Request
		code string
	}{
		{"bad provider", Request{Text: "hi", TargetLanguage: "zh-CN", Provider: "nope"}, CodeInvalidProvider},
		{"auto target", Request{Text: "hi", TargetLanguage: "auto", Provider: ProviderBing}, CodeInvalidLanguage},
		{"bad target", Request{Text: "hi", TargetLanguage: "zh_CN!", Provider: ProviderBing}, CodeInvalidLanguage},
		{"bad source", Request{Text: "hi", TargetLanguage: "zh-CN", SourceLanguage: "auto!", Provider: ProviderBing}, CodeInvalidLanguage},
		{"too long", Request{Text: strings.Repeat("a", maxInputUTF16+1), TargetLanguage: "zh-CN", Provider: ProviderBing}, CodeTextTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Translate(t.Context(), tc.req)
			if translateErr, ok := errors.AsType[*Error](err); !ok || translateErr.Code != tc.code {
				t.Fatalf("err = %#v, want code %s", err, tc.code)
			}
		})
	}
}

func TestPartialFailureCachesCompletedFragments(t *testing.T) {
	var (
		mu     sync.Mutex
		counts = map[string]int{}
		fail   = true
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body []string
		if json.Unmarshal(raw, &body) != nil || len(body) != 1 {
			return
		}
		mu.Lock()
		counts[body[0]]++
		shouldFail := fail && body[0] == "Two"
		mu.Unlock()
		if shouldFail {
			http.Error(w, "temporary", http.StatusBadGateway)
			return
		}
		_, _ = fmt.Fprintf(w, `[{"translations":[{"text":"译:%s"}]}]`, body[0])
	}))
	defer server.Close()
	svc := NewService(Config{BingEndpoint: server.URL})
	text := "One\n\nTwo\n\nThree"
	if _, err := svc.Translate(t.Context(), Request{Text: text, TargetLanguage: "zh-CN", Provider: ProviderBing}); err == nil {
		t.Fatal("expected partial failure")
	}
	mu.Lock()
	fail = false
	mu.Unlock()
	result, err := svc.Translate(t.Context(), Request{Text: text, TargetLanguage: "zh-CN", Provider: ProviderBing})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if result.Text != "译:One\n\n译:Two\n\n译:Three" {
		t.Fatalf("text = %q", result.Text)
	}
	mu.Lock()
	defer mu.Unlock()
	if counts["One"] != 1 || counts["Three"] != 1 {
		t.Errorf("cached fragments were resent: %v", counts)
	}
	if counts["Two"] != 2 {
		t.Errorf("failed fragment retry count = %d, want 2", counts["Two"])
	}
}
