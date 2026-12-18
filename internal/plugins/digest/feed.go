package digest

import (
	"cmp"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Window controls the per-source freshness horizon applied after fetching.
type Window struct {
	HNHours           int `json:"hnHours"`
	GitHubCreatedDays int `json:"githubCreatedDays"`
	GitHubPushedDays  int `json:"githubPushedDays"`
	ArxivHours        int `json:"arxivHours"`
	FeedHours         int `json:"feedHours"`
}

func DefaultWindow() Window {
	return Window{
		HNHours:           48,
		GitHubCreatedDays: 7,
		GitHubPushedDays:  7,
		ArxivHours:        72,
		FeedHours:         72,
	}
}

func (w Window) withDefaults() Window {
	def := DefaultWindow()
	if w.HNHours <= 0 {
		w.HNHours = def.HNHours
	}
	if w.GitHubCreatedDays <= 0 {
		w.GitHubCreatedDays = def.GitHubCreatedDays
	}
	if w.GitHubPushedDays <= 0 {
		w.GitHubPushedDays = def.GitHubPushedDays
	}
	if w.ArxivHours <= 0 {
		w.ArxivHours = def.ArxivHours
	}
	if w.FeedHours <= 0 {
		w.FeedHours = def.FeedHours
	}
	return w
}

// Endpoints holds the upstream feed URLs.
type Endpoints struct {
	HackerNews        string
	GitHubTrending    string
	GitHubNewRepos    string
	HuggingFacePapers string
	SimonWillisonAtom string
	HuggingFaceBlog   string
	OpenAINews        string
	LatentSpace       string
	ArxivAgent        string
}

func defaultEndpoints(now time.Time, win Window) Endpoints {
	win = win.withDefaults()
	loc := now.Location()
	hnSince := now.Add(-time.Duration(win.HNHours) * time.Hour).Unix()
	pushedSince := now.In(loc).AddDate(0, 0, -win.GitHubPushedDays).Format("2006-01-02")
	createdSince := now.In(loc).AddDate(0, 0, -win.GitHubCreatedDays).Format("2006-01-02")
	arxivStart := now.UTC().Add(-time.Duration(win.ArxivHours) * time.Hour).Format("200601021504")
	arxivEnd := now.UTC().Format("200601021504")
	arxivQuery := "(cat:cs.AI OR cat:cs.CL) AND (abs:agent OR abs:harness) AND submittedDate:[" + arxivStart + " TO " + arxivEnd + "]"
	return Endpoints{
		HackerNews:        fmt.Sprintf("https://hn.algolia.com/api/v1/search_by_date?query=agent+OR+claude+OR+codex+OR+llm+OR+harness+OR+mcp&tags=story&numericFilters=points%%3E20%%2Ccreated_at_i%%3E%d&hitsPerPage=18", hnSince),
		GitHubTrending:    "https://api.github.com/search/repositories?q=(agent+OR+claude+OR+codex+OR+harness+OR+mcp)+pushed:%3E" + pushedSince + "&sort=stars&order=desc&per_page=15",
		GitHubNewRepos:    "https://api.github.com/search/repositories?q=(agent+OR+claude+OR+codex+OR+harness+OR+mcp)+created:%3E" + createdSince + "+stars:%3E%3D20&sort=stars&order=desc&per_page=10",
		HuggingFacePapers: "https://huggingface.co/api/daily_papers",
		SimonWillisonAtom: "https://simonwillison.net/atom/everything/",
		HuggingFaceBlog:   "https://huggingface.co/blog/feed.xml",
		OpenAINews:        "https://openai.com/news/rss.xml",
		LatentSpace:       "https://www.latent.space/feed",
		ArxivAgent:        "https://export.arxiv.org/api/query?search_query=" + url.QueryEscape(arxivQuery) + "&sortBy=submittedDate&sortOrder=descending&max_results=10",
	}
}

func mergeEndpoints(base, override Endpoints) Endpoints {
	base.HackerNews = cmp.Or(override.HackerNews, base.HackerNews)
	base.GitHubTrending = cmp.Or(override.GitHubTrending, base.GitHubTrending)
	base.GitHubNewRepos = cmp.Or(override.GitHubNewRepos, base.GitHubNewRepos)
	base.HuggingFacePapers = cmp.Or(override.HuggingFacePapers, base.HuggingFacePapers)
	base.SimonWillisonAtom = cmp.Or(override.SimonWillisonAtom, base.SimonWillisonAtom)
	base.HuggingFaceBlog = cmp.Or(override.HuggingFaceBlog, base.HuggingFaceBlog)
	base.OpenAINews = cmp.Or(override.OpenAINews, base.OpenAINews)
	base.LatentSpace = cmp.Or(override.LatentSpace, base.LatentSpace)
	base.ArxivAgent = cmp.Or(override.ArxivAgent, base.ArxivAgent)
	return base
}

func fetchAllSources(ctx context.Context, client *http.Client, ep Endpoints, now time.Time, win Window, githubToken ...string) ([]Item, []string) {
	token := ""
	if len(githubToken) > 0 {
		token = strings.TrimSpace(githubToken[0])
	}
	type res struct {
		items []Item
		warn  string
	}
	fetchers := []struct {
		name string
		fn   func(context.Context, *http.Client, string) ([]Item, error)
		url  string
	}{
		{"HackerNews", fetchHackerNews, ep.HackerNews},
		{"GitHub", func(ctx context.Context, client *http.Client, link string) ([]Item, error) {
			return fetchGitHubSearchToken(ctx, client, link, token, "GitHub")
		}, ep.GitHubTrending},
		{"GitHubNewRepos", func(ctx context.Context, client *http.Client, link string) ([]Item, error) {
			return fetchGitHubSearchToken(ctx, client, link, token, "GitHub New Repos")
		}, ep.GitHubNewRepos},
		{"HFPapers", fetchHFPapers, ep.HuggingFacePapers},
		{"SimonWillison", fetchAtomFeed("Simon Willison"), ep.SimonWillisonAtom},
		{"HFBlog", fetchRSSFeed("HF Blog"), ep.HuggingFaceBlog},
		{"OpenAI", fetchRSSFeed("OpenAI News"), ep.OpenAINews},
		{"LatentSpace", fetchRSSFeed("Latent Space"), ep.LatentSpace},
		{"Arxiv", fetchArxiv, ep.ArxivAgent},
	}

	results := make([]res, len(fetchers))
	var wg sync.WaitGroup
	for i, f := range fetchers {
		if strings.TrimSpace(f.url) == "" {
			continue
		}
		wg.Add(1)
		go func(idx int, name, link string, fn func(context.Context, *http.Client, string) ([]Item, error)) {
			defer wg.Done()
			tctx, cancel := context.WithTimeout(ctx, 14*time.Second)
			defer cancel()
			items, err := fn(tctx, client, link)
			if err != nil {
				results[idx] = res{warn: fmt.Sprintf("%s: %v", name, err)}
				return
			}
			results[idx] = res{items: filterByWindow(items, now, win)}
		}(i, f.name, f.url, f.fn)
	}
	wg.Wait()

	var all []Item
	var warnings []string
	for _, r := range results {
		all = append(all, r.items...)
		if r.warn != "" {
			warnings = append(warnings, r.warn)
		}
	}
	return all, warnings
}

func filterByWindow(items []Item, now time.Time, win Window) []Item {
	win = win.withDefaults()
	out := make([]Item, 0, len(items))
	for _, it := range items {
		it.Kind = validKind(cmp.Or(it.Kind, sourceKind(it.Source, it.URL)))
		horizon := time.Duration(win.FeedHours) * time.Hour
		lower := strings.ToLower(it.Source)
		switch {
		case strings.Contains(lower, "hacker"):
			horizon = time.Duration(win.HNHours) * time.Hour
		case strings.Contains(lower, "github"):
			horizon = time.Duration(max(win.GitHubPushedDays, win.GitHubCreatedDays)) * 24 * time.Hour
		case strings.Contains(lower, "arxiv"):
			horizon = time.Duration(win.ArxivHours) * time.Hour
		}
		var ts time.Time
		var ok bool
		switch {
		case strings.Contains(lower, "github"):
			ts, ok = parseAnyTime(it.Published)
		case it.CreatedAt != "":
			ts, ok = parseAnyTime(it.CreatedAt)
		default:
			ts, ok = parseAnyTime(it.Published)
		}
		if ok {
			if now.Sub(ts) > horizon {
				continue
			}
			it.ageHours = max(now.Sub(ts).Hours(), 0)
		} else {
			it.ageHours = -1
		}
		out = append(out, it)
	}
	return out
}

func githubAuthHeaders(link, token string) map[string]string {
	if token == "" {
		return nil
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return nil
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "api.github.com" && host != "github.com" {
		return nil
	}
	return map[string]string{
		"Authorization":        "Bearer " + token,
		"X-GitHub-Api-Version": "2022-11-28",
	}
}

func httpGetBytesWithHeaders(ctx context.Context, client *http.Client, link string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "redcat-digest/1.0")
	req.Header.Set("Accept", "application/json, application/xml, application/atom+xml, text/xml;q=0.9")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func httpGetBytes(ctx context.Context, client *http.Client, link string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "redcat-digest/1.0")
	req.Header.Set("Accept", "application/json, application/xml, application/atom+xml, text/xml;q=0.9")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func fetchHackerNews(ctx context.Context, client *http.Client, link string) ([]Item, error) {
	raw, err := httpGetBytes(ctx, client, link)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Hits []struct {
			ObjectID    string `json:"objectID"`
			Title       string `json:"title"`
			URL         string `json:"url"`
			Points      int    `json:"points"`
			NumComments int    `json:"num_comments"`
			CreatedAt   string `json:"created_at"`
			CreatedAtI  int64  `json:"created_at_i"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(payload.Hits))
	for _, h := range payload.Hits {
		itemURL := strings.TrimSpace(h.URL)
		if itemURL == "" && h.ObjectID != "" {
			itemURL = "https://news.ycombinator.com/item?id=" + h.ObjectID
		}
		if strings.TrimSpace(h.Title) == "" || itemURL == "" {
			continue
		}
		createdAt := strings.TrimSpace(h.CreatedAt)
		if createdAt == "" && h.CreatedAtI > 0 {
			createdAt = time.Unix(h.CreatedAtI, 0).UTC().Format(time.RFC3339)
		}
		out = append(out, Item{
			Source:    "Hacker News",
			Kind:      "hn",
			Title:     strings.TrimSpace(h.Title),
			URL:       itemURL,
			Meta:      fmt.Sprintf("%d pts · %d comments", h.Points, h.NumComments),
			Published: createdAt,
			CreatedAt: createdAt,
			Entity:    h.ObjectID,
			heat:      h.Points,
		})
	}
	return out, nil
}

func fetchGitHubSearchToken(ctx context.Context, client *http.Client, link, token, sourceName string) ([]Item, error) {
	if strings.TrimSpace(sourceName) == "" {
		sourceName = "GitHub"
	}
	raw, err := httpGetBytesWithHeaders(ctx, client, link, githubAuthHeaders(link, token))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Items []struct {
			FullName    string `json:"full_name"`
			HTMLURL     string `json:"html_url"`
			Description string `json:"description"`
			Stars       int    `json:"stargazers_count"`
			Language    string `json:"language"`
			PushedAt    string `json:"pushed_at"`
			CreatedAt   string `json:"created_at"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(payload.Items))
	for _, r := range payload.Items {
		if r.FullName == "" || r.HTMLURL == "" {
			continue
		}
		meta := fmt.Sprintf("%d★", r.Stars)
		if r.Language != "" {
			meta += " · " + r.Language
		}
		out = append(out, Item{
			Source:    sourceName,
			Kind:      "github",
			Title:     r.FullName,
			URL:       r.HTMLURL,
			Summary:   truncateText(r.Description, 220),
			Meta:      meta,
			Published: strings.TrimSpace(r.PushedAt),
			CreatedAt: strings.TrimSpace(r.CreatedAt),
			Entity:    r.FullName,
			Repo:      r.FullName,
			Language:  r.Language,
			Stars:     r.Stars,
			heat:      r.Stars,
		})
	}
	return out, nil
}

func fetchHFPapers(ctx context.Context, client *http.Client, link string) ([]Item, error) {
	raw, err := httpGetBytes(ctx, client, link)
	if err != nil {
		return nil, err
	}
	var payload []struct {
		Title string `json:"title"`
		Paper struct {
			ID         string `json:"id"`
			Title      string `json:"title"`
			Summary    string `json:"summary"`
			Upvotes    int    `json:"upvotes"`
			GitHubRepo string `json:"githubRepo"`
		} `json:"paper"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	out := make([]Item, 0, min(len(payload), 12))
	for i, entry := range payload {
		if i >= 12 {
			break
		}
		title := cmp.Or(strings.TrimSpace(entry.Paper.Title), strings.TrimSpace(entry.Title))
		if title == "" || entry.Paper.ID == "" {
			continue
		}
		meta := fmt.Sprintf("%d upvotes", entry.Paper.Upvotes)
		if entry.Paper.GitHubRepo != "" {
			meta += " · code: " + entry.Paper.GitHubRepo
		}
		out = append(out, Item{
			Source:  "HF Daily Papers",
			Kind:    "arxiv",
			Title:   title,
			URL:     "https://huggingface.co/papers/" + entry.Paper.ID,
			Summary: truncateText(entry.Paper.Summary, 240),
			Meta:    meta,
			Entity:  entry.Paper.ID,
			heat:    entry.Paper.Upvotes,
		})
	}
	return out, nil
}

func fetchArxiv(ctx context.Context, client *http.Client, link string) ([]Item, error) {
	raw, err := httpGetBytes(ctx, client, link)
	if err != nil {
		return nil, err
	}
	var feed struct {
		Entries []struct {
			ID      string `xml:"id"`
			Title   string `xml:"title"`
			Summary string `xml:"summary"`
			Pub     string `xml:"published"`
			Authors []struct {
				Name string `xml:"name"`
			} `xml:"author"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, err
	}
	out := make([]Item, 0, min(len(feed.Entries), 10))
	for i, e := range feed.Entries {
		if i >= 10 {
			break
		}
		title := truncateText(e.Title, 180)
		itemURL := strings.TrimSpace(e.ID)
		if title == "" || itemURL == "" {
			continue
		}
		itemURL = strings.Replace(itemURL, "http://arxiv.org/abs/", "https://arxiv.org/abs/", 1)
		meta := "arXiv"
		if len(e.Authors) > 0 && strings.TrimSpace(e.Authors[0].Name) != "" {
			meta += " · " + e.Authors[0].Name
			if len(e.Authors) > 1 {
				meta += " et al."
			}
		}
		published := strings.TrimSpace(e.Pub)
		out = append(out, Item{
			Source:    "arXiv",
			Kind:      "arxiv",
			Title:     title,
			URL:       itemURL,
			Summary:   truncateText(e.Summary, 240),
			Meta:      meta,
			Published: published,
			CreatedAt: published,
		})
	}
	return out, nil
}

func fetchAtomFeed(sourceName string) func(context.Context, *http.Client, string) ([]Item, error) {
	return func(ctx context.Context, client *http.Client, link string) ([]Item, error) {
		raw, err := httpGetBytes(ctx, client, link)
		if err != nil {
			return nil, err
		}
		var feed struct {
			Entries []struct {
				Title string `xml:"title"`
				Link  struct {
					Href string `xml:"href,attr"`
				} `xml:"link"`
				Updated string `xml:"updated"`
				Summary string `xml:"summary"`
			} `xml:"entry"`
		}
		if err := xml.Unmarshal(raw, &feed); err != nil {
			return nil, err
		}
		out := make([]Item, 0, min(len(feed.Entries), 10))
		for i, e := range feed.Entries {
			if i >= 10 {
				break
			}
			title := strings.TrimSpace(e.Title)
			itemURL := strings.TrimSpace(e.Link.Href)
			if title == "" || itemURL == "" {
				continue
			}
			updated := strings.TrimSpace(e.Updated)
			out = append(out, Item{
				Source:    sourceName,
				Kind:      "blog",
				Title:     title,
				URL:       itemURL,
				Summary:   truncateText(stripXMLTags(e.Summary), 200),
				Published: updated,
				CreatedAt: updated,
			})
		}
		return out, nil
	}
}

func fetchRSSFeed(sourceName string) func(context.Context, *http.Client, string) ([]Item, error) {
	return func(ctx context.Context, client *http.Client, link string) ([]Item, error) {
		raw, err := httpGetBytes(ctx, client, link)
		if err != nil {
			return nil, err
		}
		var feed struct {
			Channel struct {
				Items []struct {
					Title       string `xml:"title"`
					Link        string `xml:"link"`
					Description string `xml:"description"`
					PubDate     string `xml:"pubDate"`
				} `xml:"item"`
			} `xml:"channel"`
		}
		if err := xml.Unmarshal(raw, &feed); err != nil {
			return nil, err
		}
		out := make([]Item, 0, min(len(feed.Channel.Items), 8))
		for i, it := range feed.Channel.Items {
			if i >= 8 {
				break
			}
			title := strings.TrimSpace(it.Title)
			itemURL := strings.TrimSpace(it.Link)
			if title == "" || itemURL == "" {
				continue
			}
			pubDate := strings.TrimSpace(it.PubDate)
			out = append(out, Item{
				Source:    sourceName,
				Kind:      "blog",
				Title:     title,
				URL:       itemURL,
				Summary:   truncateText(stripXMLTags(it.Description), 200),
				Published: pubDate,
				CreatedAt: pubDate,
			})
		}
		return out, nil
	}
}

func parseAnyTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func stripXMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
			b.WriteByte(' ')
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func truncateText(s string, maxLen int) string {
	cleaned := strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	runes := []rune(cleaned)
	if len(runes) <= maxLen {
		return cleaned
	}
	if maxLen <= 1 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-1]) + "…"
}
