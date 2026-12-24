package translate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type cacheEntry struct {
	Text string `json:"text"`
	At   int64  `json:"at"`
}

type cacheFile struct {
	Version int                   `json:"version"`
	Entries map[string]cacheEntry `json:"entries"`
}

func (s *Service) loadCacheLocked() {
	if s.cacheLoaded {
		return
	}
	s.cacheLoaded = true
	s.cache = map[string]cacheEntry{}
	if s.cacheDir == "" {
		return
	}
	raw, err := os.ReadFile(filepath.Join(s.cacheDir, "translations.json"))
	if err != nil {
		return
	}
	var payload cacheFile
	if json.Unmarshal(raw, &payload) != nil {
		return
	}
	now := s.now()
	for key, entry := range payload.Entries {
		if strings.TrimSpace(entry.Text) == "" {
			continue
		}
		if now.Sub(time.Unix(entry.At, 0)) > cacheTTL {
			continue
		}
		s.cache[key] = entry
	}
}

func (s *Service) getCache(key string) (string, bool) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.loadCacheLocked()
	entry, ok := s.cache[key]
	if !ok || strings.TrimSpace(entry.Text) == "" {
		return "", false
	}
	if s.now().Sub(time.Unix(entry.At, 0)) > cacheTTL {
		delete(s.cache, key)
		return "", false
	}
	return entry.Text, true
}

func (s *Service) putCache(key, text string) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.loadCacheLocked()
	now := s.now()
	s.cache[key] = cacheEntry{Text: text, At: now.Unix()}
	for cacheKey, entry := range s.cache {
		if now.Sub(time.Unix(entry.At, 0)) > cacheTTL {
			delete(s.cache, cacheKey)
		}
	}
	for len(s.cache) > maxCacheEntries {
		var oldestKey string
		var oldestAt int64
		first := true
		for cacheKey, entry := range s.cache {
			if first || entry.At < oldestAt {
				oldestKey, oldestAt, first = cacheKey, entry.At, false
			}
		}
		if oldestKey == "" {
			break
		}
		delete(s.cache, oldestKey)
	}
	s.writeCacheLocked()
}

func (s *Service) writeCacheLocked() {
	if s.cacheDir == "" {
		return
	}
	if err := os.MkdirAll(s.cacheDir, 0o700); err != nil {
		return
	}
	raw, err := json.Marshal(cacheFile{Version: 1, Entries: s.cache})
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(s.cacheDir, ".translations-*.tmp")
	if err != nil {
		return
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	_ = os.Rename(tmpPath, filepath.Join(s.cacheDir, "translations.json"))
}
