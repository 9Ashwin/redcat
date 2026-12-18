package github

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	cacheFileVersion       = 1
	discoverStaleTTL       = 24 * time.Hour
	profileCacheTTL        = 3 * time.Minute
	maxDiscoverCache       = 32
	maxDiskReadmeEntries   = 24
	maxDiskAnalysisEntries = 32
)

// SetCacheDir enables persistent caching under dir (normally
// DefaultStateDir/cache/github). An empty dir keeps caches in memory only.
func (s *Service) SetCacheDir(dir string) {
	s.cacheDir = dir
}

// SetAIEnabled gates model-backed GitHub features (README analysis). Turning
// AI back on invalidates cached heuristic analyses so details regenerate.
func (s *Service) SetAIEnabled(enabled bool) {
	s.aiMu.Lock()
	previous := !s.aiDisabled
	s.aiDisabled = !enabled
	s.aiMu.Unlock()
	if previous != enabled {
		s.clearAnalysisCache()
	}
}

func (s *Service) isAIEnabled() bool {
	s.aiMu.Lock()
	defer s.aiMu.Unlock()
	return !s.aiDisabled
}

func (s *Service) clearAnalysisCache() {
	s.analysisMu.Lock()
	clear(s.analysisCache)
	s.analysisDiskLoaded = true
	s.writeAnalysisDiskLocked()
	s.analysisMu.Unlock()
}

func (s *Service) clearProfileCache() {
	s.profileMu.Lock()
	s.profileCache = Profile{}
	s.profileAt = time.Time{}
	s.profileLoaded = true
	if s.cacheDir != "" {
		_ = os.Remove(filepath.Join(s.cacheDir, "profile.json"))
	}
	s.profileMu.Unlock()
}

func (s *Service) clearFollowingDiscoverCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadDiscoverDiskLocked()
	changed := false
	for key := range s.cache {
		if strings.HasPrefix(key, ModeFollowing+"|") {
			delete(s.cache, key)
			changed = true
		}
	}
	if changed {
		s.writeDiscoverDiskLocked()
	}
}

func cacheFilePath(dir, name string) string {
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, name)
}

func readCacheFile(path string, out any) bool {
	if path == "" {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return json.Unmarshal(raw, out) == nil
}

func writeCacheFile(path string, value any) {
	if path == "" {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".github-cache-*.tmp")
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
	_ = os.Rename(tmpName, path)
}

type discoverDiskEntry struct {
	At       time.Time        `json:"at"`
	Response DiscoverResponse `json:"response"`
}

type discoverDiskFile struct {
	Version int                          `json:"version"`
	Entries map[string]discoverDiskEntry `json:"entries"`
}

func (s *Service) loadDiscoverDiskLocked() {
	if s.cacheDiskLoaded {
		return
	}
	s.cacheDiskLoaded = true
	var file discoverDiskFile
	if !readCacheFile(cacheFilePath(s.cacheDir, "discover.json"), &file) || file.Version != cacheFileVersion || file.Entries == nil {
		return
	}
	if s.cache == nil {
		s.cache = make(map[string]cacheEntry)
	}
	for key, entry := range file.Entries {
		if _, exists := s.cache[key]; !exists {
			s.cache[key] = cacheEntry{at: entry.At, response: entry.Response}
		}
	}
}

func (s *Service) writeDiscoverDiskLocked() {
	if s.cacheDir == "" {
		return
	}
	entries := make(map[string]discoverDiskEntry, len(s.cache))
	for key, entry := range s.cache {
		entries[key] = discoverDiskEntry{At: entry.at, Response: entry.response}
	}
	writeCacheFile(cacheFilePath(s.cacheDir, "discover.json"), discoverDiskFile{Version: cacheFileVersion, Entries: entries})
}

type readmeDiskEntry struct {
	At       time.Time      `json:"at"`
	Response ReadmeResponse `json:"response"`
}

type readmeDiskFile struct {
	Version int                        `json:"version"`
	Entries map[string]readmeDiskEntry `json:"entries"`
}

func (s *Service) loadReadmeDiskLocked() {
	if s.readmeDiskLoaded {
		return
	}
	s.readmeDiskLoaded = true
	var file readmeDiskFile
	if !readCacheFile(cacheFilePath(s.cacheDir, "readme.json"), &file) || file.Version != cacheFileVersion || file.Entries == nil {
		return
	}
	if s.readmeCache == nil {
		s.readmeCache = make(map[string]readmeCacheEntry)
	}
	for key, entry := range file.Entries {
		if _, exists := s.readmeCache[key]; !exists {
			s.readmeCache[key] = readmeCacheEntry{at: entry.At, response: entry.Response}
		}
	}
}

func (s *Service) writeReadmeDiskLocked() {
	if s.cacheDir == "" {
		return
	}
	type pair struct {
		key   string
		entry readmeCacheEntry
	}
	pairs := make([]pair, 0, len(s.readmeCache))
	for key, entry := range s.readmeCache {
		pairs = append(pairs, pair{key: key, entry: entry})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].entry.at.After(pairs[j].entry.at) })
	if len(pairs) > maxDiskReadmeEntries {
		pairs = pairs[:maxDiskReadmeEntries]
	}
	entries := make(map[string]readmeDiskEntry, len(pairs))
	for _, item := range pairs {
		entries[item.key] = readmeDiskEntry{At: item.entry.at, Response: item.entry.response}
	}
	writeCacheFile(cacheFilePath(s.cacheDir, "readme.json"), readmeDiskFile{Version: cacheFileVersion, Entries: entries})
}

type analysisDiskEntry struct {
	At    time.Time        `json:"at"`
	Value TrendingAnalysis `json:"value"`
}

type analysisDiskFile struct {
	Version int                          `json:"version"`
	Entries map[string]analysisDiskEntry `json:"entries"`
}

func (s *Service) loadAnalysisDiskLocked() {
	if s.analysisDiskLoaded {
		return
	}
	s.analysisDiskLoaded = true
	var file analysisDiskFile
	if !readCacheFile(cacheFilePath(s.cacheDir, "analysis.json"), &file) || file.Version != cacheFileVersion || file.Entries == nil {
		return
	}
	if s.analysisCache == nil {
		s.analysisCache = make(map[string]analysisCacheEntry)
	}
	for key, entry := range file.Entries {
		if _, exists := s.analysisCache[key]; !exists {
			s.analysisCache[key] = analysisCacheEntry{at: entry.At, value: entry.Value}
		}
	}
}

func (s *Service) writeAnalysisDiskLocked() {
	if s.cacheDir == "" {
		return
	}
	type pair struct {
		key   string
		entry analysisCacheEntry
	}
	pairs := make([]pair, 0, len(s.analysisCache))
	for key, entry := range s.analysisCache {
		pairs = append(pairs, pair{key: key, entry: entry})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].entry.at.After(pairs[j].entry.at) })
	if len(pairs) > maxDiskAnalysisEntries {
		pairs = pairs[:maxDiskAnalysisEntries]
	}
	entries := make(map[string]analysisDiskEntry, len(pairs))
	for _, item := range pairs {
		entries[item.key] = analysisDiskEntry{At: item.entry.at, Value: item.entry.value}
	}
	writeCacheFile(cacheFilePath(s.cacheDir, "analysis.json"), analysisDiskFile{Version: cacheFileVersion, Entries: entries})
}

type profileDiskFile struct {
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	Profile Profile   `json:"profile"`
}

func (s *Service) cachedProfile(now time.Time) (Profile, bool) {
	s.profileMu.Lock()
	defer s.profileMu.Unlock()
	if !s.profileLoaded {
		s.profileLoaded = true
		var file profileDiskFile
		if readCacheFile(cacheFilePath(s.cacheDir, "profile.json"), &file) && file.Version == cacheFileVersion && file.Profile.Authenticated {
			s.profileAt = file.At
			s.profileCache = file.Profile
		}
	}
	if !s.profileCache.Authenticated || s.profileAt.IsZero() || now.Sub(s.profileAt) > profileCacheTTL {
		return Profile{}, false
	}
	return s.profileCache, true
}

func (s *Service) staleProfile(now time.Time) (Profile, bool) {
	s.profileMu.Lock()
	defer s.profileMu.Unlock()
	if !s.profileCache.Authenticated || s.profileAt.IsZero() || now.Sub(s.profileAt) > discoverStaleTTL {
		return Profile{}, false
	}
	return s.profileCache, true
}

func (s *Service) storeProfile(profile Profile, now time.Time) {
	if !profile.Authenticated {
		return
	}
	s.profileMu.Lock()
	s.profileCache = profile
	s.profileAt = now
	s.profileLoaded = true
	dir := s.cacheDir
	s.profileMu.Unlock()
	if dir != "" {
		writeCacheFile(cacheFilePath(dir, "profile.json"), profileDiskFile{Version: cacheFileVersion, At: now, Profile: profile})
	}
}

// refreshDiscover revalidates a stale discover cache entry in the background.
func (s *Service) refreshDiscover(ctx context.Context, key string, req DiscoverRequest) {
	defer func() {
		s.mu.Lock()
		delete(s.refreshing, key)
		s.mu.Unlock()
	}()
	now := s.now()
	resp, err := s.fetchDiscover(ctx, req, now)
	if err != nil {
		return
	}
	if shouldCacheDiscover(resp) {
		s.cachePut(key, resp, now)
	}
}

func (s *Service) beginRefresh(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refreshing == nil {
		s.refreshing = make(map[string]bool)
	}
	if s.refreshing[key] {
		return false
	}
	s.refreshing[key] = true
	return true
}
