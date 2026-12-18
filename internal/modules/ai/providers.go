package ai

import (
	"errors"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	ProviderClaude   = "claude"
	ProviderCodex    = "codex"
	ProviderOpenCode = "opencode"
	ProviderAgy      = "agy"
	ProviderAPI      = "api"

	PreferredAuto = "auto"

	invokeTimeout = 55 * time.Second
	secretService = "app.redcat.desktop"
	secretPrefix  = "api-key:"
)

// keyring helpers are variables so tests can use an in-memory secret store.
var (
	keyringGet = keyring.Get
	keyringSet = keyring.Set
)

type providerSpec struct {
	id          string
	label       string
	description string
	binary      string
	kind        string
}

var specs = []providerSpec{
	{
		id:          ProviderClaude,
		label:       "Claude Code",
		description: "本机已登录的 Claude Code CLI（claude -p）。",
		binary:      "claude",
		kind:        "cli",
	},
	{
		id:          ProviderCodex,
		label:       "Codex CLI",
		description: "本机已登录的 Codex CLI（codex exec）。",
		binary:      "codex",
		kind:        "cli",
	},
	{
		id:          ProviderOpenCode,
		label:       "OpenCode",
		description: "本机 OpenCode CLI（opencode run），沿用 opencode.json 里的 provider、模型与 headers。",
		binary:      "opencode",
		kind:        "cli",
	},
	{
		id:          ProviderAgy,
		label:       "Antigravity (agy)",
		description: "本机 Antigravity CLI（agy acp），通过 Agent Client Protocol 的一次性会话调用；沿用 agy 本机登录。",
		binary:      "agy",
		kind:        "cli",
	},
	{
		id:          ProviderAPI,
		label:       "模型 API",
		description: "直连模型 API：支持 OpenAI 兼容 Chat Completions、Anthropic Messages 与 Google Gemini 原生协议；可填 Base URL、模型、API Key 与自定义请求头。",
		kind:        "api",
	},
}

// ProviderConfig is what the user chose for one provider. Enabled defaults to
// true when no saved entry exists, so newly detected CLIs are auto-imported.
type ProviderConfig struct {
	Enabled       bool              `json:"enabled"`
	Binary        string            `json:"binary,omitempty"`
	Model         string            `json:"model,omitempty"`
	BaseURL       string            `json:"baseUrl,omitempty"`
	Protocol      string            `json:"protocol,omitempty"`
	CatalogSource string            `json:"catalogSource,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	HasAPIKey     bool              `json:"hasApiKey,omitempty"`
}

type Config struct {
	Preferred string                    `json:"preferred,omitempty"`
	Providers map[string]ProviderConfig `json:"providers,omitempty"`
}

type ProviderView struct {
	ID            string            `json:"id"`
	Label         string            `json:"label"`
	Description   string            `json:"description"`
	Kind          string            `json:"kind"`
	Detected      bool              `json:"detected"`
	Available     bool              `json:"available"`
	Enabled       bool              `json:"enabled"`
	Binary        string            `json:"binary,omitempty"`
	Override      string            `json:"binaryOverride,omitempty"`
	Version       string            `json:"version,omitempty"`
	Model         string            `json:"model,omitempty"`
	Source        string            `json:"source"`
	BaseURL       string            `json:"baseUrl,omitempty"`
	Protocol      string            `json:"protocol,omitempty"`
	CatalogSource string            `json:"catalogSource,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	HasAPIKey     bool              `json:"hasApiKey,omitempty"`
}

type ProvidersResponse struct {
	Preferred string         `json:"preferred"`
	Providers []ProviderView `json:"providers"`
}

type ProviderUpdate struct {
	ID            string            `json:"id"`
	Enabled       bool              `json:"enabled"`
	Binary        string            `json:"binary,omitempty"`
	Model         string            `json:"model,omitempty"`
	BaseURL       string            `json:"baseUrl,omitempty"`
	Protocol      string            `json:"protocol,omitempty"`
	CatalogSource string            `json:"catalogSource,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	APIKey        string            `json:"apiKey,omitempty"`
}

type UpdateRequest struct {
	Preferred string           `json:"preferred"`
	Providers []ProviderUpdate `json:"providers"`
}

type Result struct {
	Text     string
	Provider string
	Model    string
	Task     string
}

var (
	ErrNoProvider = errors.New("没有可用的 AI CLI 分析工具")
	ErrAuth       = errors.New("AI CLI 登录失效")
	ErrTimeout    = errors.New("AI CLI 响应超时")
)

type Manager struct {
	mu     sync.Mutex
	path   string
	loaded bool
	cfg    Config
}

// NewManager uses path as the persisted provider config. An empty path keeps
// configuration in memory only (tests and throwaway sessions).
func NewManager(path string) *Manager {
	return &Manager{path: path}
}

func normalizeProtocol(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "openai"
	}
	return value
}

var headerNameRe = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func copyHeaders(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	maps.Copy(out, in)
	return out
}

func normalizeHeaders(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > 20 {
		return nil, errors.New("自定义请求头最多 20 个")
	}
	out := make(map[string]string, len(in))
	for name, value := range in {
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if name == "" {
			continue
		}
		if !headerNameRe.MatchString(name) || len(name) > 64 || len(value) > 1024 || strings.ContainsAny(value, "\r\n") {
			return nil, errors.New("自定义请求头名称或值不合法")
		}
		out[http.CanonicalHeaderKey(name)] = value
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func validProtocol(value string) bool {
	switch value {
	case "openai", "anthropic", "gemini":
		return true
	default:
		return false
	}
}
