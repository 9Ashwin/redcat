package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// apiHTTPClient relies on the per-request context deadline set by
// invokeWithTimeout so callers can opt into longer timeouts (e.g. 120s).
var apiHTTPClient = &http.Client{}

func invokeAPI(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	protocol := normalizeProtocol(provider.Protocol)
	if !validProtocol(protocol) {
		return "", "", fmt.Errorf("不支持的模型 API 协议：%s", protocol)
	}
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	model := strings.TrimSpace(provider.Model)
	if baseURL == "" || model == "" {
		return "", "", errors.New("api provider 缺少 Base URL 或模型")
	}
	if !strings.HasPrefix(baseURL, "https://") && !strings.HasPrefix(baseURL, "http://") {
		return "", "", errors.New("API Base URL 需以 https:// 或 http:// 开头")
	}
	if protocol == "openai" {
		return invokeOpenAICompatible(ctx, provider, prompt)
	}
	secret, err := keyringGet(secretService, secretPrefix+provider.ID)
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", "", fmt.Errorf("api provider：%w（请先在设置中保存 API Key）", ErrAuth)
	}
	secret = strings.TrimSpace(secret)
	switch protocol {
	case "anthropic":
		return invokeAnthropic(ctx, provider, prompt, secret)
	default:
		return invokeGemini(ctx, provider, prompt, secret)
	}
}

func applyAPIHeaders(req *http.Request, provider ProviderView) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for name, value := range provider.Headers {
		req.Header.Set(name, value)
	}
}

func apiStatusError(status int) error {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("api provider：%w（HTTP %d）", ErrAuth, status)
	}
	return fmt.Errorf("api provider 返回 HTTP %d", status)
}

func invokeAnthropic(ctx context.Context, provider ProviderView, prompt, secret string) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	endpoint := baseURL
	switch {
	case strings.HasSuffix(endpoint, "/messages"):
	case strings.HasSuffix(endpoint, "/v1"):
		endpoint += "/messages"
	default:
		endpoint += "/v1/messages"
	}
	payload := struct {
		Model     string `json:"model"`
		MaxTokens int    `json:"max_tokens"`
		Messages  []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model:     provider.Model,
		MaxTokens: 4096,
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{{Role: "user", Content: prompt}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("x-api-key", secret)
	req.Header.Set("anthropic-version", "2023-06-01")
	applyAPIHeaders(req, provider)
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("anthropic API 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return "", "", fmt.Errorf("anthropic API 读取响应失败: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return "", "", apiStatusError(res.StatusCode)
	}
	var response struct {
		Model   string `json:"model"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return "", "", errors.New("anthropic API 返回的不是有效 JSON")
	}
	var text strings.Builder
	for _, block := range response.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "", errors.New("anthropic API 没有返回可用文本")
	}
	model := strings.TrimSpace(response.Model)
	if model == "" {
		model = provider.Model
	}
	return text.String(), model, nil
}

var geminiModelRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func invokeGemini(ctx context.Context, provider ProviderView, prompt, secret string) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	modelID := strings.TrimPrefix(strings.TrimSpace(provider.Model), "models/")
	if !geminiModelRe.MatchString(modelID) {
		return "", "", errors.New("gemini 模型 ID 不合法")
	}
	endpoint := baseURL + "/models/" + modelID + ":generateContent"
	payload := struct {
		Contents         []map[string]any `json:"contents"`
		GenerationConfig map[string]any   `json:"generationConfig,omitempty"`
	}{
		Contents: []map[string]any{{
			"role":  "user",
			"parts": []map[string]string{{"text": prompt}},
		}},
		GenerationConfig: map[string]any{"temperature": 0.2},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("x-goog-api-key", secret)
	applyAPIHeaders(req, provider)
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("gemini API 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return "", "", fmt.Errorf("gemini API 读取响应失败: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return "", "", apiStatusError(res.StatusCode)
	}
	var response struct {
		ModelVersion   string `json:"modelVersion"`
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
		Candidates []struct {
			FinishReason string `json:"finishReason"`
			Content      struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought,omitempty"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return "", "", errors.New("gemini API 返回的不是有效 JSON")
	}
	if response.PromptFeedback.BlockReason != "" {
		return "", "", fmt.Errorf("gemini API 拒绝了这个请求（%s）", response.PromptFeedback.BlockReason)
	}
	if len(response.Candidates) == 0 {
		return "", "", errors.New("gemini API 没有返回候选内容")
	}
	var text strings.Builder
	for _, part := range response.Candidates[0].Content.Parts {
		if !part.Thought {
			text.WriteString(part.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "", errors.New("gemini API 没有返回可用文本")
	}
	model := strings.TrimSpace(response.ModelVersion)
	if model == "" {
		model = provider.Model
	}
	return text.String(), model, nil
}

func invokeOpenAICompatible(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	if baseURL == "" || strings.TrimSpace(provider.Model) == "" {
		return "", "", errors.New("api provider 缺少 Base URL 或模型")
	}
	endpoint := baseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	secret, err := keyringGet(secretService, secretPrefix+provider.ID)
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", "", fmt.Errorf("api provider：%w（请先在设置中保存 API Key）", ErrAuth)
	}
	payload := struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model: provider.Model,
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{{Role: "user", Content: prompt}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(secret))
	for name, value := range provider.Headers {
		req.Header.Set(name, value)
	}
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("api provider 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return "", "", fmt.Errorf("api provider 读取响应失败: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
			return "", "", fmt.Errorf("api provider：%w（HTTP %d）", ErrAuth, res.StatusCode)
		}
		return "", "", fmt.Errorf("api provider 返回 HTTP %d", res.StatusCode)
	}
	var response struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return "", "", errors.New("api provider 返回的不是有效 JSON")
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return "", "", errors.New("api provider 没有返回可用内容")
	}
	model := response.Model
	if strings.TrimSpace(model) == "" {
		model = provider.Model
	}
	return response.Choices[0].Message.Content, model, nil
}
