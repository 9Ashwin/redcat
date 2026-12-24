package host

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestStateStorePersistsBookmarksAtomically(t *testing.T) {
	dir := t.TempDir()
	store := NewStateStore(dir)

	initial, err := store.Load()
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if initial.Version != StateVersion {
		t.Fatalf("initial version = %d, want %d", initial.Version, StateVersion)
	}

	state := State{
		Theme:                     "dark",
		Channel:                   "AI",
		Window:                    "7d",
		Language:                  "Go",
		Locale:                    "en",
		AccentColor:               "#4f6ef7",
		TranslationProvider:       "google",
		TranslationTargetLanguage: "ja",
		GitHubClientID:            "Ov23liExampleClientId",
		GitHubDisableGhCli:        true,
		Bookmarks:                 map[string]json.RawMessage{"1": json.RawMessage(`{"id":"1","fullName":"a/b"}`)},
		Notes:                     map[string]string{"a/b": "下次画流程图用这个"},
		PinnedRepos:               []string{"9Ashwin/redcat", "a/b"},
	}
	if err := store.Save(state); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("stat state.json: %v", err)
	}
	if perm := info.Mode().Perm(); runtime.GOOS != "windows" && perm != 0o600 {
		t.Errorf("state.json mode = %o, want 600", perm)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("state dir has %d entries, want 1 (no leftover temp files)", len(entries))
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Theme != "dark" || loaded.Channel != "AI" || loaded.Window != "7d" || loaded.Language != "Go" || loaded.Locale != "en" {
		t.Errorf("loaded state = %+v", loaded)
	}
	if loaded.AccentColor != "#4f6ef7" {
		t.Errorf("accentColor = %q", loaded.AccentColor)
	}
	if loaded.TranslationProvider != "google" || loaded.TranslationTargetLanguage != "ja" {
		t.Errorf("translation prefs = %q / %q", loaded.TranslationProvider, loaded.TranslationTargetLanguage)
	}
	if loaded.GitHubClientID != "Ov23liExampleClientId" {
		t.Errorf("githubClientId = %q", loaded.GitHubClientID)
	}
	if !loaded.GitHubDisableGhCli {
		t.Error("githubDisableGhCli should persist true")
	}
	var bookmark struct {
		ID       string `json:"id"`
		FullName string `json:"fullName"`
	}
	if err := json.Unmarshal(loaded.Bookmarks["1"], &bookmark); err != nil {
		t.Fatalf("decode bookmark: %v", err)
	}
	if bookmark.ID != "1" || bookmark.FullName != "a/b" {
		t.Errorf("bookmark = %+v", bookmark)
	}
	if loaded.Notes["a/b"] != "下次画流程图用这个" {
		t.Errorf("notes = %+v", loaded.Notes)
	}
	if len(loaded.PinnedRepos) != 2 || loaded.PinnedRepos[0] != "9Ashwin/redcat" || loaded.PinnedRepos[1] != "a/b" {
		t.Errorf("pinnedRepos = %+v", loaded.PinnedRepos)
	}
}

func TestStateStoreRejectsInvalidValues(t *testing.T) {
	store := NewStateStore("")
	cases := []State{
		{Theme: "blue"},
		{Window: "month"},
		{Locale: "fr"},
		{AccentColor: "red"},
		{AccentColor: "#12345"},
		{TranslationProvider: "nope"},
		{TranslationTargetLanguage: "zh_CN!"},
		{GitHubClientID: "bad client id"},
		{GitHubClientID: strings.Repeat("x", 81)},
		{Channel: string(make([]byte, 80))},
		{Notes: map[string]string{"": "blank key"}},
		{Notes: map[string]string{"a/b": strings.Repeat("画", 401)}},
		{PinnedRepos: []string{""}},
		{PinnedRepos: make([]string, 25)},
	}
	for i, state := range cases {
		if err := store.Save(state); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
}

func TestStateEndpoints(t *testing.T) {
	h := testServer(t, Options{State: NewStateStore("")})

	put := localRequest(t, "PUT", "/api/state", strings.NewReader(`{"theme":"dark","channel":"推荐","window":"3d","language":"all","githubClientId":"Ov23liExampleClientId","bookmarks":{}}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, put)
	if rec.Code != 200 {
		t.Fatalf("PUT /api/state = %d %s", rec.Code, rec.Body.String())
	}

	get := localRequest(t, "GET", "/api/state", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, get)
	if rec.Code != 200 {
		t.Fatalf("GET /api/state = %d", rec.Code)
	}
	var state State
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if state.Theme != "dark" || state.Window != "3d" {
		t.Errorf("state = %+v", state)
	}
	if state.GitHubClientID != "Ov23liExampleClientId" {
		t.Errorf("githubClientId = %q", state.GitHubClientID)
	}
	if state.Version != StateVersion {
		t.Errorf("version = %d, want %d", state.Version, StateVersion)
	}

	bad := localRequest(t, "PUT", "/api/state", strings.NewReader(`{"theme":"blue"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, bad)
	if rec.Code != 400 {
		t.Errorf("invalid PUT = %d, want 400", rec.Code)
	}
}
