// Package translate provides machine translation for redcat's reading surfaces.
// It follows DSH's thinking-translation plugin: explicit provider and target
// language, bounded fragments that preserve whitespace, original text always
// retained by the caller, no provider fallback, and reusable cached results.
package translate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

const (
	ProviderBing   = "bing"
	ProviderGoogle = "google"
	ProviderModel  = "model"

	DefaultProvider         = ProviderBing
	DefaultMaxTextChars     = 4000
	DefaultTimeout          = 10 * time.Second
	DefaultModelTimeout     = 60 * time.Second
	maxInputUTF16           = 200_000
	maxResponseBytes        = 1 << 20
	cacheTTL                = 7 * 24 * time.Hour
	maxCacheEntries         = 2048
	maxTranslateConcurrency = 4
)

const (
	CodeInvalidProvider = "translation_invalid_provider"
	CodeInvalidLanguage = "translation_invalid_language"
	CodeTextTooLong     = "translation_text_too_long"
	CodeFailed          = "translation_failed"
	CodeTimeout         = "translation_timeout"
	CodeUnavailable     = "translation_unavailable"
)

// Error is a provider-independent, text-free translation failure.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

var languageRe = regexp.MustCompile(`^(?:auto|[a-zA-Z]{2,8}(?:-[a-zA-Z0-9]{1,8})*)$`)

// ValidProvider reports whether value is a selectable translation service.
// An empty value is accepted as the default for persisted preferences.
func ValidProvider(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", ProviderBing, ProviderGoogle, ProviderModel:
		return true
	default:
		return false
	}
}

// ValidLanguagePreference accepts empty/auto or a BCP 47-like language tag.
func ValidLanguagePreference(value string) bool {
	value = strings.TrimSpace(value)
	return value == "" || languageRe.MatchString(value)
}

func validConcreteLanguage(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && !strings.EqualFold(value, "auto") && languageRe.MatchString(value)
}

// Config makes endpoints, timeouts and the model generator injectable for
// tests while keeping redcat's defaults zero-config.
type Config struct {
	Provider       string
	GoogleEndpoint string
	BingEndpoint   string
	Timeout        time.Duration
	ModelTimeout   time.Duration
	MaxTextChars   int
	AI             ai.Generator
	CacheDir       string
	Now            func() time.Time
	Client         *http.Client
}

// Request is one bounded translation request. TargetLanguage must be an
// explicit language tag (for example zh-CN or en), not auto.
type Request struct {
	Text           string `json:"text"`
	TargetLanguage string `json:"targetLanguage"`
	SourceLanguage string `json:"sourceLanguage,omitempty"`
	Provider       string `json:"provider,omitempty"`
}

// Result keeps the translated text and the routing actually used.
type Result struct {
	Text           string `json:"text"`
	Provider       string `json:"provider"`
	TargetLanguage string `json:"targetLanguage"`
	SourceLanguage string `json:"sourceLanguage,omitempty"`
	Fragments      int    `json:"fragments"`
	Cached         bool   `json:"cached,omitempty"`
}

// Service translates text through Bing, Google or redcat's configured models.
type Service struct {
	provider       string
	googleEndpoint *url.URL
	bingEndpoint   *url.URL
	timeout        time.Duration
	modelTimeout   time.Duration
	maxTextChars   int
	ai             ai.Generator
	client         *http.Client
	now            func() time.Time

	cacheMu     sync.Mutex
	cacheDir    string
	cache       map[string]cacheEntry
	cacheLoaded bool
}

// NewService builds a translator. An empty CacheDir keeps results in memory
// only; the host passes a directory under DefaultStateDir().
func NewService(cfg Config) *Service {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" || !ValidProvider(provider) {
		provider = DefaultProvider
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	modelTimeout := cfg.ModelTimeout
	if modelTimeout <= 0 {
		modelTimeout = DefaultModelTimeout
	}
	maxTextChars := cfg.MaxTextChars
	if maxTextChars < 2 {
		maxTextChars = DefaultMaxTextChars
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &Service{
		provider:       provider,
		googleEndpoint: parseEndpoint(cfg.GoogleEndpoint, defaultGoogleEndpoint),
		bingEndpoint:   parseEndpoint(cfg.BingEndpoint, defaultBingEndpoint),
		timeout:        timeout,
		modelTimeout:   modelTimeout,
		maxTextChars:   maxTextChars,
		ai:             cfg.AI,
		client:         client,
		now:            now,
		cacheDir:       cfg.CacheDir,
	}
}

// Translate splits text into paragraph-sized fragments, translates uncached
// fragments with bounded concurrency, preserves exact separators and returns
// the reassembled translation. Successful fragments stay cached even if a
// later fragment fails.
func (s *Service) Translate(ctx context.Context, req Request) (Result, error) {
	if s == nil {
		return Result{}, &Error{Code: CodeUnavailable, Message: "翻译服务未初始化"}
	}
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = s.provider
	}
	if !ValidProvider(provider) || provider == "" {
		return Result{}, &Error{Code: CodeInvalidProvider, Message: "不支持的翻译服务"}
	}
	target := strings.TrimSpace(req.TargetLanguage)
	if !validConcreteLanguage(target) {
		return Result{}, &Error{Code: CodeInvalidLanguage, Message: "目标语言格式无效"}
	}
	source := strings.TrimSpace(req.SourceLanguage)
	if source == "" {
		source = "auto"
	}
	if !strings.EqualFold(source, "auto") && !validConcreteLanguage(source) {
		return Result{}, &Error{Code: CodeInvalidLanguage, Message: "源语言格式无效"}
	}
	text := req.Text
	if text == "" {
		return Result{Text: "", Provider: provider, TargetLanguage: target, SourceLanguage: source}, nil
	}
	if utf16Length(text) > maxInputUTF16 {
		return Result{}, &Error{Code: CodeTextTooLong, Message: "待翻译文本过长"}
	}

	parts := fragments(text, s.maxTextChars)
	unique := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		if part.plain {
			continue
		}
		if _, ok := seen[part.text]; ok {
			continue
		}
		seen[part.text] = struct{}{}
		unique = append(unique, part.text)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		mu          sync.Mutex
		translated  = make(map[string]string, len(unique))
		cachedCount int
		firstErr    error
		errOnce     sync.Once
		wg          sync.WaitGroup
	)
	sem := make(chan struct{}, maxTranslateConcurrency)
	for _, fragmentText := range unique {
		wg.Add(1)
		go func(text string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-runCtx.Done():
				return
			}
			defer func() { <-sem }()
			if runCtx.Err() != nil {
				return
			}
			value, cached, err := s.translateFragment(runCtx, provider, source, target, text)
			if err != nil {
				errOnce.Do(func() {
					firstErr = err
				})
				return
			}
			mu.Lock()
			translated[text] = value
			if cached {
				cachedCount++
			}
			mu.Unlock()
		}(fragmentText)
	}
	wg.Wait()
	if firstErr != nil {
		return Result{}, firstErr
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	var out strings.Builder
	out.Grow(len(text) + len(text)/4)
	for _, part := range parts {
		if part.plain {
			out.WriteString(part.text)
		} else if value, ok := translated[part.text]; ok {
			out.WriteString(value)
		} else {
			out.WriteString(part.text)
		}
		out.WriteString(part.suffix)
	}
	result := Result{
		Text:           out.String(),
		Provider:       provider,
		TargetLanguage: target,
		SourceLanguage: source,
		Fragments:      len(parts),
	}
	if len(unique) > 0 && cachedCount == len(unique) {
		result.Cached = true
	}
	return result, nil
}

func (s *Service) recipe(provider string) string {
	switch provider {
	case ProviderGoogle:
		return "google-form-v1|" + s.googleEndpoint.String()
	case ProviderBing:
		return "bing-edge-v1|" + s.bingEndpoint.String()
	case ProviderModel:
		return "model-v1"
	default:
		return provider
	}
}

func (s *Service) cacheKey(provider, source, target, text string) string {
	material := strings.Join([]string{
		provider,
		strings.ToLower(strings.TrimSpace(source)),
		strings.ToLower(strings.TrimSpace(target)),
		s.recipe(provider),
		text,
	}, "\x00")
	sum := sha256.Sum256([]byte(material))
	return hex.EncodeToString(sum[:])
}
