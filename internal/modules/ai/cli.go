package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

func invokeWithTimeout(ctx context.Context, timeout time.Duration, provider ProviderView, prompt string) (string, string, error) {
	if timeout <= 0 {
		timeout = invokeTimeout
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if provider.Kind == "api" {
		return invokeAPI(tctx, provider, prompt)
	}
	if provider.ID == ProviderClaude {
		return invokeClaude(tctx, provider, prompt)
	}
	if provider.ID == ProviderOpenCode {
		return invokeOpenCode(tctx, provider, prompt)
	}
	if provider.ID == ProviderAgy {
		return invokeAgyACP(tctx, provider, prompt)
	}
	return invokeCodex(tctx, provider, prompt)
}

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func invokeOpenCode(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-opencode-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()
	args := []string{"run"}
	if strings.TrimSpace(provider.Model) != "" {
		args = append(args, "--model", strings.TrimSpace(provider.Model))
	}
	args = append(args, prompt)
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "OpenCode", stderr.String()+stdout.String(), err)
	}
	text := strings.TrimSpace(ansiEscapeRe.ReplaceAllString(stdout.String(), ""))
	if text == "" {
		return "", "", errors.New("opencode CLI 返回了空结果")
	}
	model := provider.Model
	if model == "" {
		model = "opencode"
	}
	return text, model, nil
}
func invokeClaude(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-claude-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	args := []string{"-p", "--tools", "", "--no-session-persistence", "--output-format", "json"}
	if provider.Model != "" {
		args = append(args, "--model", provider.Model)
	}
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "Claude Code", stderr.String()+stdout.String(), err)
	}
	var payload struct {
		Result string `json:"result"`
		Model  string `json:"model"`
	}
	raw := stdout.String()
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start || json.Unmarshal([]byte(raw[start:end+1]), &payload) != nil {
		return "", "", errors.New("claude CLI 返回的不是有效的 JSON")
	}
	model := provider.Model
	if payload.Model != "" {
		model = payload.Model
	}
	return payload.Result, model, nil
}

func invokeCodex(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-codex-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()
	outFile, err := os.CreateTemp("", "redcat-codex-out-*.txt")
	if err != nil {
		return "", "", err
	}
	outPath := outFile.Name()
	_ = outFile.Close()
	defer func() { _ = os.Remove(outPath) }()

	args := []string{
		"exec",
		"--skip-git-repo-check",
		"--ephemeral",
		"--sandbox", "read-only",
		"--color", "never",
		"--output-last-message", outPath,
	}
	if provider.Model != "" {
		args = append(args, "--model", provider.Model)
	}
	args = append(args, "-")
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Stdout = io.Discard
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "Codex CLI", stderr.String(), err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		return "", "", errors.New("codex CLI 没有返回最终消息")
	}
	if len(raw) > 1<<20 {
		raw = raw[:1<<20]
	}
	model := provider.Model
	if model == "" {
		model = "codex"
	}
	return strings.TrimSpace(string(raw)), model, nil
}

func classifyInvokeError(ctx context.Context, label, output string, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s：%w", label, ErrTimeout)
	}
	lower := strings.ToLower(output + " " + err.Error())
	for _, hint := range []string{"http 401", "http 403", "unauthorized", "invalid api key", "not logged in", "login", "authentication", "permission_error"} {
		if strings.Contains(lower, hint) {
			return fmt.Errorf("%s：%w（请先在终端登录对应 CLI）", label, ErrAuth)
		}
	}
	return fmt.Errorf("%s 调用失败", label)
}
