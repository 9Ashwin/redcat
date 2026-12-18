// Package modelcatalog fetches and caches public models.dev metadata on the
// host. The browser never talks to models.dev directly and client requests
// cannot choose the upstream URL.
package modelcatalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	DefaultURL  = "https://models.dev/api.json"
	maxBytes    = 32 << 20
	maxModels   = 120
	snapVersion = 2
)

// ErrProviderNotFound reports an unknown models.dev provider ID.
var ErrProviderNotFound = errors.New("未找到模型供应商")

type Model struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	Family           string             `json:"family,omitempty"`
	ReleaseDate      string             `json:"releaseDate,omitempty"`
	Reasoning        bool               `json:"reasoning,omitempty"`
	ToolCall         bool               `json:"toolCall,omitempty"`
	Attachment       bool               `json:"attachment,omitempty"`
	Context          int                `json:"context,omitempty"`
	Output           int                `json:"output,omitempty"`
	InputModalities  []string           `json:"inputModalities,omitempty"`
	OutputModalities []string           `json:"outputModalities,omitempty"`
	Cost             map[string]float64 `json:"cost,omitempty"`
}

// Provider is one selectable model vendor from models.dev. Protocol is one of
// redcat's API protocols (openai, anthropic, gemini) inferred from the
// upstream SDK metadata; API is the default Base URL for that vendor.
type Provider struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Protocol string   `json:"protocol"`
	API      string   `json:"api,omitempty"`
	Doc      string   `json:"doc,omitempty"`
	Env      []string `json:"env,omitempty"`
	Models   []Model  `json:"models,omitempty"`
	Total    int      `json:"total"`
}

type Response struct {
	Source    string     `json:"source"`
	FetchedAt string     `json:"fetchedAt"`
	Stale     bool       `json:"stale,omitempty"`
	Providers []Provider `json:"providers"`
}

// vendorDefaults fills in protocol and base URL metadata that models.dev omits
// for providers whose official SDK carries a built-in endpoint.
var vendorDefaults = map[string]struct {
	protocol string
	baseURL  string
}{
	"anthropic":  {protocol: "anthropic", baseURL: "https://api.anthropic.com/v1"},
	"openai":     {protocol: "openai", baseURL: "https://api.openai.com/v1"},
	"google":     {protocol: "gemini", baseURL: "https://generativelanguage.googleapis.com/v1beta"},
	"groq":       {protocol: "openai", baseURL: "https://api.groq.com/openai/v1"},
	"xai":        {protocol: "openai", baseURL: "https://api.x.ai/v1"},
	"mistral":    {protocol: "openai", baseURL: "https://api.mistral.ai/v1"},
	"cerebras":   {protocol: "openai", baseURL: "https://api.cerebras.ai/v1"},
	"deepinfra":  {protocol: "openai", baseURL: "https://api.deepinfra.com/v1/openai"},
	"togetherai": {protocol: "openai", baseURL: "https://api.together.xyz/v1"},
	"perplexity": {protocol: "openai", baseURL: "https://api.perplexity.ai"},
	"venice":     {protocol: "openai", baseURL: "https://api.venice.ai/api/v1"},
	"vercel":     {protocol: "openai", baseURL: "https://ai-gateway.vercel.sh/v1"},
	"aihubmix":   {protocol: "openai", baseURL: "https://aihubmix.com/v1"},
}

func inferProtocol(npm string) string {
	switch strings.TrimSpace(npm) {
	case "@ai-sdk/anthropic":
		return "anthropic"
	case "@ai-sdk/google":
		return "gemini"
	case "@ai-sdk/openai", "@ai-sdk/openai-compatible", "@openrouter/ai-sdk-provider":
		return "openai"
	default:
		return ""
	}
}

func normalizeBaseURL(value string) string {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "https://") && !strings.HasPrefix(value, "http://") {
		return ""
	}
	if strings.ContainsAny(value, "<>{} $") {
		return ""
	}
	return strings.TrimRight(value, "/")
}

var embeddingRe = regexp.MustCompile(`(?i)(?:^|[^a-z])embed|(?:^|[/_.:-])(?:bge|gte|e5|m3e|voyage|jina-clip)(?:[-_.:]|$)`)

type rawModel struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Family      string                     `json:"family"`
	ReleaseDate string                     `json:"release_date"`
	Status      string                     `json:"status"`
	Type        string                     `json:"type"`
	Attachment  bool                       `json:"attachment"`
	Reasoning   bool                       `json:"reasoning"`
	ToolCall    bool                       `json:"tool_call"`
	Cost        map[string]json.RawMessage `json:"cost"`
	Limit       struct {
		Context int `json:"context"`
		Output  int `json:"output"`
	} `json:"limit"`
	Modalities struct {
		Input  []string `json:"input"`
		Output []string `json:"output"`
	} `json:"modalities"`
}

type rawProvider struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	NPM    string              `json:"npm"`
	API    string              `json:"api"`
	Doc    string              `json:"doc"`
	Env    []string            `json:"env"`
	Models map[string]rawModel `json:"models"`
}

type snapshot struct {
	Version   int                 `json:"version"`
	SourceURL string              `json:"sourceUrl"`
	FetchedAt string              `json:"fetchedAt"`
	ETag      string              `json:"etag,omitempty"`
	Providers map[string]Provider `json:"providers"`
}

type Service struct {
	url       string
	cachePath string
	client    *http.Client
	ttl       time.Duration
	now       func() time.Time

	mu       sync.Mutex
	snapshot *snapshot
	fetched  time.Time
}

func NewService(stateDir string) *Service {
	cachePath := ""
	if stateDir != "" {
		cachePath = filepath.Join(stateDir, "models-dev.json")
	}
	return &Service{
		url:       DefaultURL,
		cachePath: cachePath,
		client:    &http.Client{Timeout: 15 * time.Second},
		ttl:       30 * time.Minute,
		now:       time.Now,
	}
}

// Providers lists every vendor redcat can call with a built-in API protocol,
// without model arrays (summary form for the provider picker).
func (s *Service) Providers(ctx context.Context) (Response, error) {
	snap, stale, err := s.load(ctx)
	if err != nil {
		return Response{}, err
	}
	response := Response{Source: s.url, FetchedAt: snap.FetchedAt, Stale: stale}
	ids := make([]string, 0, len(snap.Providers))
	for id := range snap.Providers {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		left, right := snap.Providers[ids[i]], snap.Providers[ids[j]]
		a, b := strings.ToLower(left.Name), strings.ToLower(right.Name)
		if a != b {
			return a < b
		}
		return ids[i] < ids[j]
	})
	for _, id := range ids {
		provider := snap.Providers[id]
		provider.Models = nil
		response.Providers = append(response.Providers, provider)
	}
	return response, nil
}

// Provider returns one vendor with its model list. Unknown IDs are rejected
// before any map lookup or network address handling.
func (s *Service) Provider(ctx context.Context, source string) (Response, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return Response{}, errors.New("缺少模型供应商 ID")
	}
	snap, stale, err := s.load(ctx)
	if err != nil {
		return Response{}, err
	}
	provider, ok := snap.Providers[source]
	if !ok {
		return Response{}, fmt.Errorf("%w：%s", ErrProviderNotFound, source)
	}
	provider.Models = slices.Clone(provider.Models)
	return Response{
		Source:    s.url,
		FetchedAt: snap.FetchedAt,
		Stale:     stale,
		Providers: []Provider{provider},
	}, nil
}

func (s *Service) load(ctx context.Context) (*snapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.snapshot != nil && now.Sub(s.fetched) < s.ttl {
		return s.snapshot, false, nil
	}
	if s.snapshot == nil {
		s.readDiskLocked()
	}
	staleFallback := func(err error) (*snapshot, bool, error) {
		if s.snapshot != nil {
			return s.snapshot, true, nil
		}
		return nil, false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return staleFallback(err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "redcat/0.1")
	if s.snapshot != nil && s.snapshot.ETag != "" {
		req.Header.Set("If-None-Match", s.snapshot.ETag)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return staleFallback(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotModified && s.snapshot != nil {
		s.fetched = now
		updated := *s.snapshot
		updated.FetchedAt = now.UTC().Format(time.RFC3339)
		s.snapshot = &updated
		s.writeDiskLocked()
		return s.snapshot, false, nil
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return staleFallback(fmt.Errorf("models.dev 返回 HTTP %d", res.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return staleFallback(err)
	}
	if len(raw) > maxBytes {
		return staleFallback(errors.New("models.dev 响应超过 32 MiB 上限"))
	}
	var upstream map[string]rawProvider
	if err := json.Unmarshal(raw, &upstream); err != nil {
		return staleFallback(errors.New("models.dev 返回的不是有效 JSON"))
	}
	providers := map[string]Provider{}
	for id, item := range upstream {
		if provider, ok := normalizeProvider(id, item); ok {
			providers[id] = provider
		}
	}
	s.snapshot = &snapshot{
		Version:   snapVersion,
		SourceURL: s.url,
		FetchedAt: now.UTC().Format(time.RFC3339),
		ETag:      strings.TrimSpace(res.Header.Get("ETag")),
		Providers: providers,
	}
	s.fetched = now
	s.writeDiskLocked()
	return s.snapshot, false, nil
}

func normalizeProvider(id string, item rawProvider) (Provider, bool) {
	protocol := inferProtocol(item.NPM)
	baseURL := normalizeBaseURL(item.API)
	if def, ok := vendorDefaults[id]; ok {
		if protocol == "" {
			protocol = def.protocol
		}
		if baseURL == "" {
			baseURL = def.baseURL
		}
	}
	if protocol == "" || baseURL == "" {
		return Provider{}, false
	}
	models := make([]Model, 0, len(item.Models))
	for key, model := range item.Models {
		modelID := strings.TrimSpace(model.ID)
		if modelID == "" {
			modelID = key
		}
		if modelID == "" || strings.EqualFold(model.Status, "deprecated") || (model.Type != "" && model.Type != "chat") || embeddingRe.MatchString(modelID) {
			continue
		}
		cost := map[string]float64{}
		for name, rawValue := range model.Cost {
			var numeric float64
			if json.Unmarshal(rawValue, &numeric) == nil {
				cost[name] = numeric
			}
		}
		if len(cost) == 0 {
			cost = nil
		}
		name := strings.TrimSpace(model.Name)
		if name == "" {
			name = modelID
		}
		models = append(models, Model{
			ID:               modelID,
			Name:             name,
			Family:           model.Family,
			ReleaseDate:      model.ReleaseDate,
			Reasoning:        model.Reasoning,
			ToolCall:         model.ToolCall,
			Attachment:       model.Attachment,
			Context:          model.Limit.Context,
			Output:           model.Limit.Output,
			InputModalities:  model.Modalities.Input,
			OutputModalities: model.Modalities.Output,
			Cost:             cost,
		})
	}
	sort.SliceStable(models, func(i, j int) bool {
		if models[i].ReleaseDate != models[j].ReleaseDate {
			return models[i].ReleaseDate > models[j].ReleaseDate
		}
		return models[i].ID < models[j].ID
	})
	total := len(models)
	if len(models) > maxModels {
		models = models[:maxModels]
	}
	name := strings.TrimSpace(item.Name)
	if name == "" {
		name = id
	}
	return Provider{
		ID:       id,
		Name:     name,
		Protocol: protocol,
		API:      baseURL,
		Doc:      strings.TrimSpace(item.Doc),
		Env:      slices.Clone(item.Env),
		Models:   models,
		Total:    total,
	}, true
}

func (s *Service) readDiskLocked() {
	if s.cachePath == "" {
		return
	}
	raw, err := os.ReadFile(s.cachePath)
	if err != nil {
		return
	}
	var snap snapshot
	if json.Unmarshal(raw, &snap) != nil || snap.Version != snapVersion || snap.SourceURL != s.url || snap.Providers == nil {
		return
	}
	s.snapshot = &snap
}

func (s *Service) writeDiskLocked() {
	if s.cachePath == "" || s.snapshot == nil {
		return
	}
	dir := filepath.Dir(s.cachePath)
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	raw, err := json.Marshal(s.snapshot)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".models-dev-*.tmp")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	_ = tmp.Chmod(0o600)
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return
	}
	if tmp.Close() != nil {
		return
	}
	_ = os.Rename(tmpName, s.cachePath)
}
