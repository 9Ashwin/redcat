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
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	DefaultURL = "https://models.dev/api.json"
	maxBytes   = 32 << 20
)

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

type Provider struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	API    string   `json:"api,omitempty"`
	Doc    string   `json:"doc,omitempty"`
	Env    []string `json:"env,omitempty"`
	Models []Model  `json:"models"`
	Total  int      `json:"total"`
}

type Response struct {
	Source    string     `json:"source"`
	FetchedAt string     `json:"fetchedAt"`
	Stale     bool       `json:"stale,omitempty"`
	Providers []Provider `json:"providers"`
}

// ProtocolProviders maps redcat's API protocol choices to models.dev provider
// IDs. Only these providers are normalized and exposed.
var ProtocolProviders = map[string][]string{
	"anthropic": {"anthropic"},
	"gemini":    {"google"},
	"openai":    {"openai"},
	"opencode":  {"opencode"},
}

type rawModel struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Family      string                     `json:"family"`
	ReleaseDate string                     `json:"release_date"`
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

func (s *Service) Provider(ctx context.Context, protocol string) (Response, error) {
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	ids, ok := ProtocolProviders[protocol]
	if !ok {
		return Response{}, fmt.Errorf("不支持的模型目录协议：%s", protocol)
	}
	snap, stale, err := s.load(ctx)
	if err != nil {
		return Response{}, err
	}
	response := Response{Source: s.url, FetchedAt: snap.FetchedAt, Stale: stale}
	for _, id := range ids {
		if provider, ok := snap.Providers[id]; ok {
			provider.Models = slices.Clone(provider.Models)
			response.Providers = append(response.Providers, provider)
		}
	}
	return response, nil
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
		s.snapshot.FetchedAt = now.UTC().Format(time.RFC3339)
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
	for protocol, ids := range ProtocolProviders {
		_ = protocol
		for _, id := range ids {
			item, ok := upstream[id]
			if !ok {
				continue
			}
			models := make([]Model, 0, len(item.Models))
			for key, model := range item.Models {
				if model.ID == "" {
					model.ID = key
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
				models = append(models, Model{
					ID:               model.ID,
					Name:             model.Name,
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
			if len(models) > 120 {
				models = models[:120]
			}
			name := item.Name
			if name == "" {
				name = id
			}
			providers[id] = Provider{
				ID: id, Name: name, API: item.API, Doc: item.Doc,
				Env: slices.Clone(item.Env), Models: models, Total: total,
			}
		}
	}
	s.snapshot = &snapshot{
		Version:   1,
		SourceURL: s.url,
		FetchedAt: now.UTC().Format(time.RFC3339),
		ETag:      strings.TrimSpace(res.Header.Get("ETag")),
		Providers: providers,
	}
	s.fetched = now
	s.writeDiskLocked()
	return s.snapshot, false, nil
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
	if json.Unmarshal(raw, &snap) != nil || snap.Version != 1 || snap.SourceURL != s.url || snap.Providers == nil {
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
