package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func invokeAPIStream(ctx context.Context, provider ProviderView, prompt string, onDelta func(string)) (string, string, error) {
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
	secret, err := keyringGet(secretService, secretPrefix+provider.ID)
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", "", fmt.Errorf("api provider：%w（请先在设置中保存 API Key）", ErrAuth)
	}
	secret = strings.TrimSpace(secret)
	switch protocol {
	case "anthropic":
		return invokeAnthropicStream(ctx, provider, prompt, secret, onDelta)
	case "gemini":
		return invokeGeminiStream(ctx, provider, prompt, secret, onDelta)
	default:
		return invokeOpenAICompatibleStream(ctx, provider, prompt, secret, onDelta)
	}
}

func isEventStream(res *http.Response) bool {
	ct := strings.ToLower(strings.TrimSpace(res.Header.Get("Content-Type")))
	return strings.Contains(ct, "text/event-stream")
}

func scanSSEData(body io.Reader, handle func(data string) (done bool)) error {
	scanner := bufio.NewScanner(io.LimitReader(body, 8<<20))
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if handle(data) {
			return nil
		}
	}
	return scanner.Err()
}

func invokeOpenAICompatibleStream(ctx context.Context, provider ProviderView, prompt, secret string, onDelta func(string)) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	endpoint := baseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	payload := struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model:  provider.Model,
		Stream: true,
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
	req.Header.Set("Accept", "text/event-stream, application/json")
	req.Header.Set("Authorization", "Bearer "+secret)
	for name, value := range provider.Headers {
		req.Header.Set(name, value)
	}
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("api provider 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return "", "", apiStatusError(res.StatusCode)
	}
	if !isEventStream(res) {
		raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
		if err != nil {
			return "", "", fmt.Errorf("api provider 读取响应失败: %w", err)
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
		text := response.Choices[0].Message.Content
		if onDelta != nil {
			onDelta(text)
		}
		model := strings.TrimSpace(response.Model)
		if model == "" {
			model = provider.Model
		}
		return text, model, nil
	}

	var text strings.Builder
	model := ""
	err = scanSSEData(res.Body, func(data string) bool {
		if data == "[DONE]" {
			return true
		}
		var chunk struct {
			Model   string `json:"model"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			return false
		}
		if model == "" && strings.TrimSpace(chunk.Model) != "" {
			model = strings.TrimSpace(chunk.Model)
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				text.WriteString(choice.Delta.Content)
				if onDelta != nil {
					onDelta(choice.Delta.Content)
				}
			}
		}
		return false
	})
	if err != nil && text.Len() == 0 {
		return "", "", fmt.Errorf("api provider 流式读取失败: %w", err)
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "", errors.New("api provider 没有返回可用内容")
	}
	if model == "" {
		model = provider.Model
	}
	return text.String(), model, nil
}

func invokeAnthropicStream(ctx context.Context, provider ProviderView, prompt, secret string, onDelta func(string)) (string, string, error) {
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
		Stream    bool   `json:"stream"`
		Messages  []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model:     provider.Model,
		MaxTokens: 4096,
		Stream:    true,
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
	req.Header.Set("Accept", "text/event-stream, application/json")
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("anthropic API 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return "", "", apiStatusError(res.StatusCode)
	}
	if !isEventStream(res) {
		raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
		if err != nil {
			return "", "", fmt.Errorf("anthropic API 读取响应失败: %w", err)
		}
		var response struct {
			Model   string `json:"model"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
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
		if onDelta != nil {
			onDelta(text.String())
		}
		model := strings.TrimSpace(response.Model)
		if model == "" {
			model = provider.Model
		}
		return text.String(), model, nil
	}

	var text strings.Builder
	model := ""
	err = scanSSEData(res.Body, func(data string) bool {
		var event struct {
			Type    string `json:"type"`
			Message struct {
				Model string `json:"model"`
			} `json:"message"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
		}
		if json.Unmarshal([]byte(data), &event) != nil {
			return false
		}
		switch event.Type {
		case "message_start":
			if strings.TrimSpace(event.Message.Model) != "" {
				model = strings.TrimSpace(event.Message.Model)
			}
		case "content_block_delta":
			if event.Delta.Type == "text_delta" && event.Delta.Text != "" {
				text.WriteString(event.Delta.Text)
				if onDelta != nil {
					onDelta(event.Delta.Text)
				}
			}
		case "message_stop":
			return true
		}
		return false
	})
	if err != nil && text.Len() == 0 {
		return "", "", fmt.Errorf("anthropic API 流式读取失败: %w", err)
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "", errors.New("anthropic API 没有返回可用文本")
	}
	if model == "" {
		model = provider.Model
	}
	return text.String(), model, nil
}

func invokeGeminiStream(ctx context.Context, provider ProviderView, prompt, secret string, onDelta func(string)) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	modelID := strings.TrimPrefix(strings.TrimSpace(provider.Model), "models/")
	if !geminiModelRe.MatchString(modelID) {
		return "", "", errors.New("gemini 模型 ID 不合法")
	}
	endpoint := baseURL + "/models/" + modelID + ":streamGenerateContent?alt=sse"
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
	req.Header.Set("Accept", "text/event-stream, application/json")
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("gemini API 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return "", "", apiStatusError(res.StatusCode)
	}

	var text strings.Builder
	model := ""
	blockReason := ""
	err = scanSSEData(res.Body, func(data string) bool {
		var chunk struct {
			ModelVersion   string `json:"modelVersion"`
			PromptFeedback struct {
				BlockReason string `json:"blockReason"`
			} `json:"promptFeedback"`
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text    string `json:"text"`
						Thought bool   `json:"thought,omitempty"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			return false
		}
		if chunk.PromptFeedback.BlockReason != "" {
			blockReason = chunk.PromptFeedback.BlockReason
			return true
		}
		if model == "" && strings.TrimSpace(chunk.ModelVersion) != "" {
			model = strings.TrimSpace(chunk.ModelVersion)
		}
		if len(chunk.Candidates) > 0 {
			for _, part := range chunk.Candidates[0].Content.Parts {
				if !part.Thought && part.Text != "" {
					text.WriteString(part.Text)
					if onDelta != nil {
						onDelta(part.Text)
					}
				}
			}
		}
		return false
	})
	if blockReason != "" {
		return "", "", fmt.Errorf("gemini API 拒绝了这个请求（%s）", blockReason)
	}
	if err != nil && text.Len() == 0 {
		return "", "", fmt.Errorf("gemini API 流式读取失败: %w", err)
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "", errors.New("gemini API 没有返回可用文本")
	}
	if model == "" {
		model = provider.Model
	}
	return text.String(), model, nil
}
