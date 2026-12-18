package digest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

// Config controls digest generation. Defaults favour a high-signal full brief.
type Config struct {
	ReviewEnabled    bool `json:"reviewEnabled"`
	ReviewCandidates int  `json:"reviewCandidates"`
	MinSelect        int  `json:"minSelect"`
	MaxSelect        int  `json:"maxSelect"`
}

func DefaultConfig() Config {
	return Config{ReviewEnabled: true, ReviewCandidates: 40, MinSelect: 10, MaxSelect: 14}
}

// Fetcher gathers normalized candidate items and non-fatal source warnings.
type Fetcher interface {
	Fetch(ctx context.Context, now time.Time, win Window) ([]Item, []string)
}

type feedFetcher struct {
	client      *http.Client
	endpoints   Endpoints
	window      Window
	githubToken func() string
}

func (f *feedFetcher) Fetch(ctx context.Context, now time.Time, win Window) ([]Item, []string) {
	win = win.withDefaults()
	if f.window != (Window{}) {
		win = f.window.withDefaults()
	}
	client := f.client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	ep := mergeEndpoints(defaultEndpoints(now, win), f.endpoints)
	token := ""
	if f.githubToken != nil {
		token = f.githubToken()
	}
	return fetchAllSources(ctx, client, ep, now, win, token)
}

type Service struct {
	ai      ai.Generator
	dir     string
	now     func() time.Time
	fetcher Fetcher
	config  Config
	policy  PolicyWeights
	window  Window

	mu    sync.Mutex
	runMu sync.Mutex
}

func NewService(generator ai.Generator, dir string) *Service {
	return &Service{
		ai:      generator,
		dir:     dir,
		now:     time.Now,
		fetcher: &feedFetcher{client: &http.Client{Timeout: 15 * time.Second}},
		config:  DefaultConfig(),
		policy:  DefaultPolicy(),
	}
}

// SetGitHubToken lets the host share its read-only GitHub credential with the
// feed fetcher so authenticated GitHub searches don't hit anonymous 403 limits.
func (s *Service) SetGitHubToken(provider func() string) {
	if s.fetcher == nil {
		return
	}
	if ff, ok := s.fetcher.(*feedFetcher); ok {
		ff.githubToken = provider
	}
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func validDate(date string) bool {
	if !dateRe.MatchString(date) {
		return false
	}
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

func (s *Service) Today() string { return s.now().Format("2006-01-02") }

func (s *Service) digestPath(date string) string {
	return filepath.Join(s.dir, "digests", date+".json")
}

func (s *Service) Load(date string) (Digest, bool, error) {
	if date == "" {
		date = s.Today()
	}
	if !validDate(date) {
		return Digest{}, false, errors.New("日期格式应为 YYYY-MM-DD")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked(date)
}

func (s *Service) loadLocked(date string) (Digest, bool, error) {
	path := s.digestPath(date)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Digest{}, false, nil
	}
	if err != nil {
		return Digest{}, false, err
	}
	var digest Digest
	if err := json.Unmarshal(raw, &digest); err != nil {
		return Digest{}, false, err
	}
	if digest.Date == "" {
		digest.Date = date
	}
	normalizeLegacy(&digest)
	for i := range digest.Signals {
		digest.Signals[i].Takeaway = cleanTakeaway(digest.Signals[i].Takeaway)
	}
	for gi := range digest.Groups {
		for ii := range digest.Groups[gi].Items {
			digest.Groups[gi].Items[ii].Takeaway = cleanTakeaway(digest.Groups[gi].Items[ii].Takeaway)
		}
	}
	digest.Content = renderMarkdown(digest, digest.Sources)
	digest.Cached = true
	return digest, true, nil
}

// Run fetches multi-source candidates, dedupes and ranks them, reviews with
// the model, synthesizes a structured brief, and archives it atomically.
func (s *Service) Run(ctx context.Context, date string, force bool) (Digest, error) {
	if date == "" {
		date = s.Today()
	}
	if !validDate(date) {
		return Digest{}, errors.New("日期格式应为 YYYY-MM-DD")
	}
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if !force {
		s.mu.Lock()
		digest, ok, err := s.loadLocked(date)
		s.mu.Unlock()
		if err != nil {
			return Digest{}, err
		}
		if ok {
			return digest, nil
		}
	}

	started := time.Now()
	now := s.now()
	cfg := s.config
	if cfg == (Config{}) {
		cfg = DefaultConfig()
	}
	policy := s.policy
	if policy.Version <= 0 && len(policy.SourceWeights) == 0 {
		policy = DefaultPolicy()
	}
	policy = policy.withDefaults()
	win := s.window.withDefaults()
	fetcher := s.fetcher
	if fetcher == nil {
		fetcher = &feedFetcher{client: &http.Client{Timeout: 15 * time.Second}}
	}
	items, warnings := fetcher.Fetch(ctx, now, win)
	if len(items) == 0 {
		if len(warnings) > 0 {
			return Digest{}, fmt.Errorf("没有可用的日报候选来源（%s）", strings.Join(warnings, "; "))
		}
		return Digest{}, errors.New("没有可用的日报候选来源")
	}
	for i := range items {
		items[i].Kind = validKind(cmpOr(items[i].Kind, sourceKind(items[i].Source, items[i].URL)))
		items[i].Key = cmpOr(items[i].Key, canonicalKey(items[i]))
	}

	s.mu.Lock()
	seen := BuildSeenIndex(s.dir, now, 7)
	mem := LoadMemory(s.dir)
	s.mu.Unlock()
	// When regenerating the same date (e.g. after configuring AI on a degraded
	// brief), do not treat items from that date's previous run as already seen.
	for key, entry := range seen {
		if entry.SeenAt == date {
			delete(seen, key)
		}
	}
	for key, entry := range mem.Seen {
		if entry.SeenAt == date || seenDaysAgo(entry.SeenAt, now) > 7 {
			continue
		}
		if _, ok := seen[key]; !ok {
			seen[key] = entry
		}
	}
	kept, _, _ := filterSeen(items, seen, now, 1)
	if len(kept) < 3 {
		retry, _, _ := filterSeen(items, nil, now, 0)
		if len(retry) > len(kept) {
			kept = retry
			warnings = append(warnings, "候选不足，已放宽跨日去重")
		}
	}
	if len(kept) == 0 {
		return Digest{}, errors.New("去重后没有可用的日报候选")
	}
	ranked := scoreCandidates(kept, now, mem, policy)

	noProvider := s.ai == nil
	reviewModel := "heuristic"
	review := reviewOutcome{model: "heuristic"}
	var reviewErr error
	var selected []Item
	if noProvider {
		selected = SelectHeuristic(ranked, cfg, policy)
	} else {
		selected, review, reviewErr = selectForDigest(ctx, s.ai, cfg, policy, ranked, seen, now)
		if reviewErr != nil {
			if errors.Is(reviewErr, ai.ErrNoProvider) {
				noProvider = true
			} else if !errors.Is(ctx.Err(), context.Canceled) {
				warnings = append(warnings, "评审回退："+truncateText(reviewErr.Error(), 180))
			}
		}
	}
	if len(selected) == 0 {
		selected = SelectHeuristic(ranked, cfg, policy)
	}
	if review.model != "" {
		reviewModel = review.model
	}

	degraded := false
	degradedReason := ""
	var result Digest
	if !noProvider {
		res, synthErr := s.ai.Generate(ctx, ai.Request{
			Prompt:  buildSynthesisPrompt(date, selected),
			Task:    "digest",
			JSON:    true,
			Timeout: 120 * time.Second,
		})
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			return Digest{}, fmt.Errorf("合成日报已取消: %w", ctx.Err())
		case synthErr != nil:
			if errors.Is(synthErr, ai.ErrNoProvider) {
				degraded = true
			} else {
				degraded = true
				degradedReason = truncateText(synthErr.Error(), 240)
				warnings = append(warnings, "合成失败，已生成降级日报："+degradedReason)
			}
		default:
			parsed, parseErr := parseSynthesis(date, res.Text, selected)
			if parseErr != nil {
				degraded = true
				degradedReason = truncateText(parseErr.Error(), 240)
				warnings = append(warnings, "合成结果无法解析，已生成降级日报："+degradedReason)
			} else {
				result = parsed
				result.Engine = cmpOr(res.Provider, "api")
				result.Model = res.Model
			}
		}
	} else {
		degraded = true
	}
	if degraded {
		result = degradedDigest(date, selected, degradedReason)
	}

	repeatRate, freshRatio, sourceCount := selectionMetrics(selected, seen)
	result.ID = Manifest.ID + ":" + date
	result.Date = date
	result.ReviewModel = reviewModel
	result.Degraded = degraded
	result.DegradedReason = degradedReason
	result.GeneratedAt = now.Format(time.RFC3339)
	result.Version = 2
	result.Cached = false
	result.SourceCount = sourceCount
	result.RepeatRate = repeatRate
	result.FreshRatio = freshRatio
	result.Warnings = warnings
	result.DurationMs = time.Since(started).Milliseconds()
	s.mu.Lock()
	if s.dir != "" {
		if err := s.writeLocked(result); err != nil {
			s.mu.Unlock()
			return Digest{}, err
		}
	}

	for _, it := range selected {
		mem.MarkSeen(it, date)
	}
	for _, it := range ranked {
		mem.ObserveSnapshot(it, now)
	}
	mem.Prune(now)
	if err := SaveMemory(s.dir, mem); err != nil {
		result.Warnings = append(result.Warnings, "记忆写入失败："+err.Error())
	}
	s.mu.Unlock()
	return result, nil
}

func (s *Service) writeLocked(digest Digest) error {
	path := s.digestPath(digest.Date)
	raw, err := json.MarshalIndent(digest, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(raw, '\n'), 0o600)
}

func (s *Service) Archive() ([]ArchiveEntry, error) {
	dir := filepath.Join(s.dir, "digests")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []ArchiveEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]ArchiveEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		date := strings.TrimSuffix(entry.Name(), ".json")
		if !validDate(date) {
			continue
		}
		raw, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
		if readErr != nil {
			continue
		}
		var digest Digest
		if json.Unmarshal(raw, &digest) != nil {
			continue
		}
		if digest.Date == "" {
			digest.Date = date
		}
		itemCount := len(digest.Projects)
		if itemCount == 0 {
			itemCount = len(digest.Highlights)
		}
		out = append(out, ArchiveEntry{
			Date:           digest.Date,
			Title:          digest.Title,
			Summary:        digest.Summary,
			Engine:         digest.Engine,
			GeneratedAt:    digest.GeneratedAt,
			HighlightCount: itemCount,
			SourceCount:    len(digest.Sources),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date > out[j].Date })
	if len(out) > 120 {
		out = out[:120]
	}
	return out, nil
}

// Weekly aggregates the trailing days' archived digests into day summaries and
// recurring themes, providing weekly context above a daily issue.
func (s *Service) Weekly(days int) (WeeklyResponse, error) {
	if days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	response := WeeklyResponse{Days: []WeeklyDay{}, Topics: []WeeklyTopic{}}
	dir := filepath.Join(s.dir, "digests")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return response, nil
	}
	if err != nil {
		return WeeklyResponse{}, err
	}
	now := s.now()
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	start := today.AddDate(0, 0, -(days - 1))
	type topicAgg struct {
		label string
		count int
		dates []string
	}
	topics := map[string]*topicAgg{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		date := strings.TrimSuffix(entry.Name(), ".json")
		if !validDate(date) {
			continue
		}
		parsed, err := time.ParseInLocation("2006-01-02", date, loc)
		if err != nil || parsed.Before(start) || parsed.After(today) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var digest Digest
		if json.Unmarshal(raw, &digest) != nil {
			continue
		}
		tags := digest.Tags
		if len(tags) == 0 {
			for _, group := range digest.Groups {
				if title := strings.TrimSpace(group.Title); title != "" {
					tags = append(tags, title)
				}
			}
		}
		if len(tags) == 0 {
			for _, highlight := range digest.Highlights {
				if category := strings.TrimSpace(highlight.Category); category != "" {
					tags = append(tags, category)
				}
			}
		}
		seenForDay := map[string]bool{}
		cleaned := cleanTags(tags, 8)
		for _, tag := range cleaned {
			key := strings.ToLower(tag)
			if seenForDay[key] {
				continue
			}
			seenForDay[key] = true
			agg, ok := topics[key]
			if !ok {
				agg = &topicAgg{label: tag}
				topics[key] = agg
			}
			agg.count++
			agg.dates = append(agg.dates, date)
		}
		itemCount := len(digest.Projects)
		if itemCount == 0 {
			itemCount = len(digest.Highlights)
		}
		response.Days = append(response.Days, WeeklyDay{
			Date:           date,
			Title:          digest.Title,
			HighlightCount: itemCount,
			Topics:         cleaned,
		})
	}
	sort.Slice(response.Days, func(i, j int) bool { return response.Days[i].Date > response.Days[j].Date })
	for _, agg := range topics {
		sort.Sort(sort.Reverse(sort.StringSlice(agg.dates)))
		response.Topics = append(response.Topics, WeeklyTopic{Topic: agg.label, Count: agg.count, Dates: agg.dates})
	}
	sort.Slice(response.Topics, func(i, j int) bool {
		if response.Topics[i].Count != response.Topics[j].Count {
			return response.Topics[i].Count > response.Topics[j].Count
		}
		return response.Topics[i].Topic < response.Topics[j].Topic
	})
	if len(response.Topics) > 12 {
		response.Topics = response.Topics[:12]
	}
	return response, nil
}
