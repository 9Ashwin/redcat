package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	defaultRawBase     = "https://raw.githubusercontent.com"
	coverCacheTTL      = 30 * time.Minute
	coverFetchTimeout  = 3 * time.Second
	coverMaxReadmeBody = 512 << 10
	coverWorkers       = 8
)

var (
	markdownImagePattern = regexp.MustCompile(`!\[[^\]]*\]\(\s*([^)\s]+)(?:\s+"[^"]*")?\s*\)`)
	htmlImagePattern     = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc\s*=\s*["']([^"']+)["'][^>]*>`)
)

type coverCacheEntry struct {
	cover string
	at    time.Time
}

// coverResolver finds the first useful README image without spending GitHub
// REST quota (raw.githubusercontent.com is used). A failure simply leaves the
// OG image in place, and the UI falls back to a generated text poster if both
// cover kinds fail to load.
type coverResolver struct {
	rawBase  string
	client   *http.Client
	cacheTTL time.Duration

	mu    sync.Mutex
	cache map[string]coverCacheEntry
}

func newCoverResolver() *coverResolver {
	rawBase := strings.TrimRight(strings.TrimSpace(os.Getenv("REDCAT_GITHUB_RAW_BASE")), "/")
	if rawBase == "" {
		rawBase = defaultRawBase
	}
	return &coverResolver{
		rawBase:  rawBase,
		client:   &http.Client{Timeout: 4 * time.Second},
		cacheTTL: coverCacheTTL,
		cache:    make(map[string]coverCacheEntry),
	}
}

// Enrich sets a README image as the card cover when one is found and allowed;
// otherwise the OG cover set by setDefaultCover stays.
func (r *coverResolver) Enrich(ctx context.Context, cards []Card) {
	r.EnrichStream(ctx, cards, nil)
}

// EnrichStream resolves README covers concurrently and invokes onUpdate (under
// a mutex) for each card whose cover upgrades from the default poster.
func (r *coverResolver) EnrichStream(ctx context.Context, cards []Card, onUpdate func(index int, card Card)) {
	if r == nil || len(cards) == 0 {
		return
	}
	sem := make(chan struct{}, coverWorkers)
	var (
		wg     sync.WaitGroup
		emitMu sync.Mutex
	)

	for i := range cards {
		card := &cards[i]
		owner, repo := card.Owner, card.RepoName
		if owner == "" || repo == "" {
			continue
		}
		idx := i
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()

			key := strings.ToLower(owner + "/" + repo)
			link, ok := r.cacheGet(key)
			if !ok {
				fetchCtx, cancel := context.WithTimeout(ctx, coverFetchTimeout)
				link = r.fetchReadmeCover(fetchCtx, owner, repo)
				cancel()
				r.cachePut(key, link)
			}
			if link != "" {
				cards[idx].CoverKind = "readme"
				cards[idx].CoverURL = link
				if onUpdate != nil {
					snapshot := cards[idx]
					emitMu.Lock()
					onUpdate(idx, snapshot)
					emitMu.Unlock()
				}
			}
		})
	}
	wg.Wait()
}

func (r *coverResolver) fetchReadmeCover(ctx context.Context, owner, repo string) string {
	for _, name := range []string{"README.md", "readme.md"} {
		readme := r.fetchReadme(ctx, owner, repo, name)
		if readme == "" {
			continue
		}
		if link := r.extractFromReadme(readme, owner, repo); link != "" {
			return link
		}
	}
	return ""
}

func (r *coverResolver) fetchReadme(ctx context.Context, owner, repo, name string) string {
	endpoint := fmt.Sprintf("%s/%s/%s/HEAD/%s", r.rawBase, url.PathEscape(owner), url.PathEscape(repo), name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "redcat/0.1")
	req.Header.Set("Accept", "text/plain, text/markdown, */*;q=0.5")
	res, err := r.client.Do(req)
	if err != nil {
		return ""
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, coverMaxReadmeBody))
	if err != nil {
		return ""
	}
	return string(body)
}

func (r *coverResolver) extractFromReadme(readme, owner, repo string) string {
	for _, pattern := range []*regexp.Regexp{markdownImagePattern, htmlImagePattern} {
		matches := pattern.FindAllStringSubmatch(readme, 12)
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}
			ref := strings.TrimSpace(strings.Trim(match[1], "<>"))
			if ref == "" || strings.HasPrefix(strings.ToLower(ref), "data:") {
				continue
			}
			if noisyImageRef(ref) {
				continue
			}
			if resolved := r.resolveImageRef(ref, owner, repo); resolved != "" {
				return resolved
			}
		}
	}
	return ""
}

func noisyImageRef(ref string) bool {
	lower := strings.ToLower(ref)
	if strings.HasSuffix(lower, ".svg") || strings.HasSuffix(lower, ".ico") || strings.HasSuffix(lower, ".gif") {
		return true
	}
	for _, noise := range []string{
		"badge", "shields.io", "star-history", "contributors", "sponsor", "opencollective",
		"ko-fi", "buymeacoffee", "twitter.com/intent", "discord.gg", "actions/workflow",
		"workflows/", "codecov", "travis-ci", "circleci", "github.com/",
	} {
		if strings.Contains(lower, noise) && !strings.Contains(lower, "user-attachments") && !strings.Contains(lower, "raw.githubusercontent.com") {
			return true
		}
	}
	return false
}

func (r *coverResolver) resolveImageRef(ref, owner, repo string) string {
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "//") {
		ref = "https:" + ref
	}
	refURL, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if refURL.Scheme == "http" {
		refURL.Scheme = "https"
	}
	if refURL.Scheme == "" {
		base, baseErr := url.Parse(fmt.Sprintf("%s/%s/%s/HEAD/", r.rawBase, url.PathEscape(owner), url.PathEscape(repo)))
		if baseErr != nil {
			return ""
		}
		if strings.HasPrefix(ref, "/") {
			base, _ = url.Parse(fmt.Sprintf("%s/%s/%s/HEAD/", r.rawBase, url.PathEscape(owner), url.PathEscape(repo)))
			refURL = &url.URL{Path: strings.TrimPrefix(ref, "/")}
		}
		refURL = base.ResolveReference(refURL)
	}
	resolved := refURL.String()
	if !AllowedMediaURL(resolved) {
		return ""
	}
	return resolved
}

func (r *coverResolver) cacheGet(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.cache[key]
	if !ok || time.Since(entry.at) > r.cacheTTL {
		return "", false
	}
	return entry.cover, true
}

func (r *coverResolver) cachePut(key, cover string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.cache) >= 512 {
		for k := range r.cache {
			delete(r.cache, k)
			break
		}
	}
	r.cache[key] = coverCacheEntry{cover: cover, at: time.Now()}
}
