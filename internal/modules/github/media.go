package github

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	mediaMaxBytes  = 8 << 20
	mediaCacheTTL  = 24 * time.Hour
	mediaMaxCached = 128
)

// MediaResult is one allowlisted image fetched by the local media proxy.
type MediaResult struct {
	Data        []byte
	ContentType string
	Cached      bool
}

type mediaCacheEntry struct {
	data        []byte
	contentType string
	at          time.Time
}

// MediaProxy fetches README/avatar/OG images only from GitHub's image hosts.
// The host exposes it to the SPA so a page never needs to load arbitrary URLs.
type MediaProxy struct {
	client     *http.Client
	mu         sync.Mutex
	cache      map[string]mediaCacheEntry
	cacheTTL   time.Duration
	maxEntries int
}

func NewMediaProxy() *MediaProxy {
	proxy := &MediaProxy{
		cache:      make(map[string]mediaCacheEntry),
		cacheTTL:   mediaCacheTTL,
		maxEntries: mediaMaxCached,
	}
	proxy.client = &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("media: too many redirects")
			}
			if !AllowedMediaURL(req.URL.String()) {
				return errors.New("media: redirect to a non-allowlisted host")
			}
			return nil
		},
	}
	return proxy
}

// AllowedMediaURL is the SSRF boundary: HTTPS only, no custom port/userinfo,
// and GitHub's image/attachment hosts.
func AllowedMediaURL(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	switch host {
	case "raw.githubusercontent.com",
		"media.githubusercontent.com",
		"user-images.githubusercontent.com",
		"private-user-images.githubusercontent.com",
		"repository-images.githubusercontent.com",
		"camo.githubusercontent.com",
		"opengraph.githubassets.com",
		"avatars.githubusercontent.com":
		return true
	case "github.com":
		path := parsed.EscapedPath()
		return strings.HasPrefix(path, "/user-attachments/") ||
			strings.Contains(path, "/raw/") ||
			strings.HasPrefix(path, "/assets/")
	default:
		return false
	}
}

// FetchMedia downloads one image with size/type limits and an in-memory cache.
func (p *MediaProxy) FetchMedia(ctx context.Context, rawURL string) (MediaResult, error) {
	rawURL = strings.TrimSpace(rawURL)
	if !AllowedMediaURL(rawURL) {
		return MediaResult{}, errors.New("media: URL is not allowlisted")
	}
	if cached, ok := p.cacheGet(rawURL); ok {
		return MediaResult{Data: cached.data, ContentType: cached.contentType, Cached: true}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return MediaResult{}, err
	}
	req.Header.Set("User-Agent", "redcat/0.1")
	req.Header.Set("Accept", "image/png, image/jpeg, image/webp, image/gif, image/avif, image/*;q=0.8")

	res, err := p.client.Do(req)
	if err != nil {
		return MediaResult{}, fmt.Errorf("media: upstream request failed: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return MediaResult{}, fmt.Errorf("media: upstream returned HTTP %d", res.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, mediaMaxBytes+1))
	if err != nil {
		return MediaResult{}, fmt.Errorf("media: read upstream: %w", err)
	}
	if len(data) == 0 || len(data) > mediaMaxBytes {
		return MediaResult{}, errors.New("media: empty image or larger than 8 MiB")
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(res.Header.Get("Content-Type"), ";")[0]))
	if mediaType == "" || mediaType == "application/octet-stream" {
		mediaType = http.DetectContentType(data)
	}
	if !allowedImageType(mediaType) {
		return MediaResult{}, fmt.Errorf("media: unsupported content type %q", mediaType)
	}

	p.cachePut(rawURL, mediaCacheEntry{data: data, contentType: mediaType, at: time.Now()})
	return MediaResult{Data: data, ContentType: mediaType}, nil
}

func allowedImageType(mediaType string) bool {
	switch mediaType {
	case "image/png", "image/jpeg", "image/jpg", "image/webp", "image/gif", "image/avif":
		return true
	default:
		return false
	}
}

func (p *MediaProxy) cacheGet(rawURL string) (mediaCacheEntry, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	entry, ok := p.cache[rawURL]
	if !ok || time.Since(entry.at) > p.cacheTTL {
		return mediaCacheEntry{}, false
	}
	return entry, true
}

func (p *MediaProxy) cachePut(rawURL string, entry mediaCacheEntry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.cache) >= p.maxEntries {
		for key := range p.cache {
			delete(p.cache, key)
			break
		}
	}
	p.cache[rawURL] = entry
}
