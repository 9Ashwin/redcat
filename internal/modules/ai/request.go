package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Request is the small, feature-agnostic contract used by custom workbench
// features. Callers supply a prompt (and optionally a system instruction,
// locale, task label and JSON flag); the AI module owns provider selection,
// fallback, credentials, protocols and retries/classification.
type Request struct {
	Prompt string
	System string
	Locale string
	Task   string
	JSON   bool
	// Timeout optionally overrides the default per-call provider timeout.
	Timeout time.Duration
}

// Generator is the narrow interface a feature needs to call AI. Plugins and
// workbench modules should depend on this instead of the Manager's config
// surface, which is reserved for the host's provider settings.
type Generator interface {
	Generate(ctx context.Context, req Request) (Result, error)
}

// Streamer is an optional interface implemented by generators that can emit
// incremental text deltas as the model produces output.
type Streamer interface {
	GenerateStream(ctx context.Context, req Request, onDelta func(string)) (Result, error)
}

// JSONCompleter offers structured output on top of Generator. The boolean in
// Request.JSON adds an explicit JSON-only instruction to the provider prompt.
type JSONCompleter interface {
	CompleteJSON(ctx context.Context, req Request, out any) error
}

func buildPrompt(req Request) string {
	prompt := strings.TrimSpace(req.Prompt)
	if system := strings.TrimSpace(req.System); system != "" {
		prompt = system + "\n\n" + prompt
	}
	if req.JSON {
		prompt += "\n\n只返回一个合法的 JSON 值（不要 markdown 代码块或额外解释）。"
	}
	switch strings.ToLower(strings.TrimSpace(req.Locale)) {
	case "en":
		prompt += "\n\nRespond in English."
	case "zh":
		prompt += "\n\n请使用简体中文回答。"
	}
	return prompt
}

// CompleteJSON asks any Generator for JSON and decodes it into out. It is a
// package-level helper so code depending only on Generator can use it too.
func CompleteJSON(ctx context.Context, generator Generator, req Request, out any) error {
	if generator == nil {
		return errors.New("AI 服务未初始化")
	}
	if out == nil {
		return errors.New("CompleteJSON 需要非空的目标指针")
	}
	req.JSON = true
	result, err := generator.Generate(ctx, req)
	if err != nil {
		return err
	}
	raw, ok := extractJSONValue(result.Text)
	if !ok {
		return errors.New("AI 返回的内容不是 JSON")
	}
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		return fmt.Errorf("AI 返回的 JSON 无法解析：%w", err)
	}
	return nil
}

// CompleteJSON on Manager implements JSONCompleter using CompleteJSON.
func (m *Manager) CompleteJSON(ctx context.Context, req Request, out any) error {
	return CompleteJSON(ctx, m, req, out)
}

func extractJSONValue(text string) (string, bool) {
	cleaned := strings.TrimSpace(text)
	object := strings.Index(cleaned, "{")
	array := strings.Index(cleaned, "[")
	var start int
	closeChar := byte('}')
	switch {
	case object >= 0 && (array < 0 || object < array):
		start = object
	case array >= 0:
		start = array
		closeChar = ']'
	default:
		return "", false
	}
	end := strings.LastIndexByte(cleaned[start:], closeChar)
	if end < 0 {
		return "", false
	}
	return cleaned[start : start+end+1], true
}
