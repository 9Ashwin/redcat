package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/9Ashwin/redcat/internal/modules/translate"
)

const StateVersion = 1

// State is the small amount of user-owned state redcat remembers between
// launches. Bookmarks are kept as raw JSON so future data sources can add
// their own item shape without changing the host store.
type State struct {
	Version     int    `json:"version"`
	Theme       string `json:"theme,omitempty"`
	Channel     string `json:"channel,omitempty"`
	Window      string `json:"window,omitempty"`
	Language    string `json:"language,omitempty"`
	Locale      string `json:"locale,omitempty"`
	AccentColor string `json:"accentColor,omitempty"`
	// TranslationProvider selects Bing, Google or the configured AI provider.
	// TranslationTargetLanguage is auto (follow UI locale) or a language tag.
	TranslationProvider       string `json:"translationProvider,omitempty"`
	TranslationTargetLanguage string `json:"translationTargetLanguage,omitempty"`
	// GitHubClientID is the public OAuth App Client ID used for Device Flow.
	// It is not a secret; blank falls back to REDCAT_GITHUB_CLIENT_ID.
	GitHubClientID string `json:"githubClientId,omitempty"`
	// GitHubDisableGhCli suppresses borrowing the local gh CLI token after an
	// explicit GitHub sign-out. False/absent keeps the default gh fallback.
	GitHubDisableGhCli bool `json:"githubDisableGhCli,omitempty"`
	// GitHubDisableAI turns off model-backed GitHub features (detail analysis)
	// while leaving CLI/API providers configured for other plugins.
	GitHubDisableAI bool                       `json:"githubDisableAI,omitempty"`
	Bookmarks       map[string]json.RawMessage `json:"bookmarks,omitempty"`
	// Notes stores short user-written one-line reminders keyed by repository
	// ID (owner/repo) so starred or bookmarked repos can be searched by intent.
	Notes map[string]string `json:"notes,omitempty"`
	// PinnedRepos keeps up to 24 user-pinned repositories (owner/repo) surfaced
	// at the top of Saved/Starred/Repos lists and in Overview when non-empty.
	PinnedRepos []string `json:"pinnedRepos,omitempty"`
}

// DefaultStateDir resolves REDCAT_STATE_DIR, then the OS user config dir.
func DefaultStateDir() string {
	if dir := os.Getenv("REDCAT_STATE_DIR"); dir != "" {
		return dir
	}
	configDir, err := os.UserConfigDir()
	if err != nil || configDir == "" {
		return filepath.Join(os.TempDir(), "redcat-state")
	}
	return filepath.Join(configDir, "redcat")
}

// StateStore persists state.json with an atomic write. An empty dir keeps
// state in memory only (useful for tests and headless probes).
type StateStore struct {
	dir string

	mu       sync.Mutex
	memory   State
	hasState bool
}

func NewStateStore(dir string) *StateStore {
	return &StateStore{dir: dir}
}

func (s *StateStore) filePath() string {
	return filepath.Join(s.dir, "state.json")
}

func (s *StateStore) Load() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dir == "" {
		if s.hasState {
			return s.memory, nil
		}
		return State{Version: StateVersion}, nil
	}
	raw, err := os.ReadFile(s.filePath())
	if errors.Is(err, os.ErrNotExist) {
		return State{Version: StateVersion}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read state: %w", err)
	}
	var state State
	if err := json.Unmarshal(raw, &state); err != nil {
		return State{}, fmt.Errorf("decode state: %w", err)
	}
	if state.Version == 0 {
		state.Version = StateVersion
	}
	return state, nil
}

func (s *StateStore) Save(state State) error {
	if err := validateState(state); err != nil {
		return err
	}
	state.Version = StateVersion

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dir == "" {
		s.memory = state
		s.hasState = true
		return nil
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp state: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp state: %w", err)
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp state: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp state: %w", err)
	}
	if err := os.Rename(tmpName, s.filePath()); err != nil {
		return fmt.Errorf("rename state: %w", err)
	}
	return nil
}

func validateState(state State) error {
	switch state.Theme {
	case "", "light", "dark":
	default:
		return errors.New("theme must be light or dark")
	}
	switch state.Window {
	case "", "24h", "3d", "7d":
	default:
		return errors.New("window must be 24h, 3d or 7d")
	}
	if len(state.Channel) > 64 {
		return errors.New("channel is too long")
	}
	if len(state.Language) > 64 {
		return errors.New("language is too long")
	}
	switch state.Locale {
	case "", "zh", "en":
	default:
		return errors.New("locale must be zh or en")
	}
	if state.AccentColor != "" && !accentColorRe.MatchString(state.AccentColor) {
		return errors.New("accentColor must be a #rrggbb hex color")
	}
	if !translate.ValidProvider(state.TranslationProvider) {
		return errors.New("translationProvider must be bing, google or model")
	}
	if !translate.ValidLanguagePreference(state.TranslationTargetLanguage) {
		return errors.New("translationTargetLanguage must be auto or a language code")
	}
	if state.GitHubClientID != "" && !githubClientIDRe.MatchString(state.GitHubClientID) {
		return errors.New("githubClientId may only contain letters, digits, dots, dashes and underscores")
	}
	if len(state.Bookmarks) > 500 {
		return errors.New("too many bookmarks")
	}
	if len(state.Notes) > 1000 {
		return errors.New("too many notes")
	}
	for repo, note := range state.Notes {
		if strings.TrimSpace(repo) == "" || len(repo) > 160 {
			return errors.New("invalid note repository key")
		}
		if utf8.RuneCountInString(note) > 400 {
			return errors.New("note is too long")
		}
	}
	if len(state.PinnedRepos) > 24 {
		return errors.New("too many pinned repositories")
	}
	for _, repo := range state.PinnedRepos {
		if strings.TrimSpace(repo) == "" || len(repo) > 160 {
			return errors.New("invalid pinned repository")
		}
	}
	return nil
}

var accentColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

var githubClientIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,80}$`)
