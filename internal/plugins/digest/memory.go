package digest

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SeenEntry is one previously recommended story derived from an archived brief.
type SeenEntry struct {
	Key    string `json:"key"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url,omitempty"`
	Source string `json:"source,omitempty"`
	SeenAt string `json:"seenAt,omitempty"`
}

// Snapshot records one observed star count so the next run can compute velocity.
type Snapshot struct {
	Stars int    `json:"stars,omitempty"`
	At    string `json:"at,omitempty"`
}

// Memory is the cross-day digest memory persisted under the plugin state dir.
type Memory struct {
	Version   int                  `json:"version"`
	Seen      map[string]SeenEntry `json:"seen"`
	Snapshots map[string]Snapshot  `json:"snapshots"`
}

func emptyMemory() *Memory {
	return &Memory{
		Version:   1,
		Seen:      map[string]SeenEntry{},
		Snapshots: map[string]Snapshot{},
	}
}

func memoryPath(dir string) string { return filepath.Join(dir, "memory.json") }

// LoadMemory reads memory.json; missing or corrupt files degrade to empty.
func LoadMemory(dir string) *Memory {
	mem := emptyMemory()
	if strings.TrimSpace(dir) == "" {
		return mem
	}
	raw, err := os.ReadFile(memoryPath(dir))
	if err != nil {
		return mem
	}
	var stored Memory
	if err := json.Unmarshal(raw, &stored); err != nil {
		return mem
	}
	if stored.Seen != nil {
		mem.Seen = stored.Seen
	}
	if stored.Snapshots != nil {
		mem.Snapshots = stored.Snapshots
	}
	return mem
}

// SaveMemory atomically persists memory under the plugin state dir.
func SaveMemory(dir string, mem *Memory) error {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	if mem == nil {
		mem = emptyMemory()
	}
	if mem.Seen == nil {
		mem.Seen = map[string]SeenEntry{}
	}
	if mem.Snapshots == nil {
		mem.Snapshots = map[string]Snapshot{}
	}
	raw, err := json.MarshalIndent(mem, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(memoryPath(dir), append(raw, '\n'), 0o600)
}

func (m *Memory) MarkSeen(it Item, date string) {
	if m.Seen == nil {
		m.Seen = map[string]SeenEntry{}
	}
	key := cmpOr(it.Key, canonicalKey(it))
	if key == "" {
		return
	}
	m.Seen[key] = SeenEntry{Key: key, Title: it.Title, URL: it.URL, Source: it.Source, SeenAt: date}
}

func (m *Memory) ObserveSnapshot(it Item, now time.Time) {
	if it.Kind != "github" || it.Stars <= 0 {
		return
	}
	key := cmpOr(it.Key, canonicalKey(it))
	if key == "" {
		return
	}
	if m.Snapshots == nil {
		m.Snapshots = map[string]Snapshot{}
	}
	if _, exists := m.Snapshots[key]; exists {
		// Keep the earliest recent baseline so repeated runs on the same day
		// still show velocity instead of resetting it to zero.
		return
	}
	m.Snapshots[key] = Snapshot{Stars: it.Stars, At: now.UTC().Format(time.RFC3339)}
}

func (m *Memory) Prune(now time.Time) {
	if m == nil {
		return
	}
	seenTTL := 30 * 24 * time.Hour
	snapshotTTL := 14 * 24 * time.Hour
	loc := now.Location()
	for key, entry := range m.Seen {
		if seenAt, ok := parseSeenAt(entry.SeenAt, loc); ok && now.Sub(seenAt) > seenTTL {
			delete(m.Seen, key)
		}
	}
	for key, snap := range m.Snapshots {
		if at, ok := parseAnyTime(snap.At); !ok || now.Sub(at) > snapshotTTL {
			delete(m.Snapshots, key)
		}
	}
	if len(m.Seen) > 5000 {
		type aged struct {
			key string
			at  time.Time
		}
		all := make([]aged, 0, len(m.Seen))
		for key, entry := range m.Seen {
			at, ok := parseSeenAt(entry.SeenAt, loc)
			if !ok {
				at = time.Time{}
			}
			all = append(all, aged{key: key, at: at})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].at.Before(all[j].at) })
		for i := 0; i < len(all)-5000; i++ {
			delete(m.Seen, all[i].key)
		}
	}
}

func (m *Memory) velocity(it Item, now time.Time) int {
	if it.Kind != "github" || it.Stars <= 0 {
		return 0
	}
	key := cmpOr(it.Key, canonicalKey(it))
	snap, ok := m.Snapshots[key]
	if !ok {
		return fallbackVelocity(it)
	}
	at, ok := parseAnyTime(snap.At)
	if !ok {
		return fallbackVelocity(it)
	}
	days := now.Sub(at).Hours() / 24
	if days < 0.25 {
		days = 0.25
	}
	delta := max(it.Stars-snap.Stars, 0)
	return int(float64(delta)/days + 0.5)
}

func fallbackVelocity(it Item) int {
	if it.ShapeAgeHours() > 0 {
		return int(float64(it.Stars)/it.ShapeAgeHours()*24 + 0.5)
	}
	return 0
}

// ShapeAgeHours returns the item's known age or zero when unknown.
func (it Item) ShapeAgeHours() float64 {
	if it.ageHours > 0 {
		return it.ageHours
	}
	return 0
}

// BuildSeenIndex derives the cross-day already-recommended index from archive
// files in dir/digests.
func BuildSeenIndex(dir string, now time.Time, days int) map[string]SeenEntry {
	out := map[string]SeenEntry{}
	if strings.TrimSpace(dir) == "" {
		return out
	}
	if days <= 0 {
		days = 7
	}
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	start := today.AddDate(0, 0, -(days - 1))
	entries, err := os.ReadDir(filepath.Join(dir, "digests"))
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		date := strings.TrimSuffix(entry.Name(), ".json")
		if !validDate(date) {
			continue
		}
		day, err := time.ParseInLocation("2006-01-02", date, loc)
		if err != nil || day.Before(start) || day.After(today) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, "digests", entry.Name()))
		if err != nil {
			continue
		}
		var digest Digest
		if json.Unmarshal(raw, &digest) != nil {
			continue
		}
		for _, src := range digest.Sources {
			key := cmpOr(src.Key, canonicalKey(Item{Source: src.Source, Title: src.Title, URL: src.URL}))
			if key == "" {
				continue
			}
			out[key] = SeenEntry{Key: key, Title: src.Title, URL: src.URL, Source: src.Source, SeenAt: date}
		}
		for _, h := range digest.Highlights {
			key := canonicalKey(Item{Source: "GitHub", Title: h.FullName, URL: h.URL})
			if key != "" {
				out[key] = SeenEntry{Key: key, Title: h.FullName, URL: h.URL, Source: "GitHub", SeenAt: date}
			}
		}
	}
	return out
}

func canonicalKey(it Item) string {
	if it.Kind == "github" || strings.Contains(strings.ToLower(it.URL), "github.com/") {
		if repo := strings.TrimSpace(it.Repo); repo != "" {
			return "github:" + strings.ToLower(repo)
		}
		if parts := strings.Split(strings.Trim(strings.TrimPrefix(normalizeURL(it.URL), "https://github.com/"), "/"), "/"); len(parts) >= 2 {
			return "github:" + strings.ToLower(parts[0]+"/"+parts[1])
		}
	}
	if link := normalizeURL(it.URL); link != "" {
		return "url:" + link
	}
	title := strings.ToLower(strings.Join(strings.Fields(it.Title), " "))
	if title == "" {
		return ""
	}
	return "title:" + title
}

func normalizeURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return strings.TrimSpace(raw)
	}
	parsed.Fragment = ""
	query := parsed.Query()
	for key := range query {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "utm_") || lower == "ref" || lower == "source" {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed.String()
}

// filterSeen drops stories already recommended inside the dedupe window and
// collapses duplicates inside the same fetch batch. It returns the kept items
// plus basic duplicate counts for diagnostics.
func filterSeen(items []Item, seen map[string]SeenEntry, now time.Time, windowDays int) ([]Item, int, int) {
	out := make([]Item, 0, len(items))
	exactDup := 0
	nearDup := 0
	batchTitles := map[string]bool{}
	for _, it := range items {
		it.Key = cmpOr(it.Key, canonicalKey(it))
		if it.Key == "" || strings.TrimSpace(it.Title) == "" || strings.TrimSpace(it.URL) == "" {
			continue
		}
		if seen != nil {
			if entry, ok := seen[it.Key]; ok {
				if windowDays <= 0 || seenDaysAgo(entry.SeenAt, now) <= windowDays {
					exactDup++
					continue
				}
			}
		}
		titleKey := strings.ToLower(strings.Join(strings.Fields(it.Title), " "))
		if batchTitles[it.Key] || (titleKey != "" && batchTitles["t:"+titleKey]) {
			exactDup++
			continue
		}
		batchTitles[it.Key] = true
		if titleKey != "" {
			batchTitles["t:"+titleKey] = true
		}
		_ = nearDup
		out = append(out, it)
	}
	return out, exactDup, nearDup
}

func seenDaysAgo(date string, now time.Time) int {
	parsed, ok := parseSeenAt(date, now.Location())
	if !ok {
		return 999
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return int(today.Sub(parsed).Hours() / 24)
}

func parseSeenAt(date string, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = time.Local
	}
	parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(date), loc)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func cmpOr(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func writeFileAtomic(path string, raw []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".digest-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
