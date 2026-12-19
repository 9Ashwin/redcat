package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// agy ACP (Agent Client Protocol) is a stdio JSON-RPC server. redcat only needs
// a single, tool-free advisory turn, so this small client performs the minimal
// initialize -> session/new -> optional session/set_model -> session/prompt flow
// and collects streamed text chunks. It intentionally does not advertise fs or
// terminal client capabilities, so agy cannot ask redcat to edit files.
type acpMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type acpClient struct {
	scanner *bufio.Scanner
	writer  *bufio.Writer
	chunks  []string
	onDelta func(string)
}

func (c *acpClient) send(value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if _, err := c.writer.Write(append(raw, '\n')); err != nil {
		return err
	}
	return c.writer.Flush()
}

func (c *acpClient) request(id int, method string, params any) error {
	return c.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
}

func (c *acpClient) rejectAgentRequest(id json.RawMessage, method string) {
	code, message := -32601, "method not supported by redcat"
	// Permission prompts must be answered so the agent can finish the turn.
	if method == "session/request_permission" {
		_ = c.send(map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"result":  map[string]any{"outcome": map[string]any{"outcome": "cancelled"}},
		})
		return
	}
	_ = c.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": message},
	})
}

func (c *acpClient) readUntil(ctx context.Context, expectedID int) (json.RawMessage, error) {
	want := strconv.Itoa(expectedID)
	for c.scanner.Scan() {
		var message acpMessage
		if err := json.Unmarshal(c.scanner.Bytes(), &message); err != nil {
			continue // tolerate unexpected log lines on stdout
		}
		if message.Method != "" {
			if len(message.ID) > 0 && string(message.ID) != "null" {
				c.rejectAgentRequest(message.ID, message.Method)
				continue
			}
			if message.Method == "session/update" {
				c.collectChunks(message.Params)
			}
			continue
		}
		if strings.Trim(string(message.ID), `"`) != want {
			continue
		}
		if message.Error != nil {
			return nil, fmt.Errorf("antigravity ACP 错误 %d：%s", message.Error.Code, message.Error.Message)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return message.Result, nil
	}
	if err := c.scanner.Err(); err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, errors.New("antigravity ACP 提前关闭了输出")
}

func (c *acpClient) collectChunks(params json.RawMessage) {
	var update struct {
		SessionID string `json:"sessionId"`
		Update    struct {
			SessionUpdate string `json:"sessionUpdate"`
			Content       struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"update"`
	}
	if json.Unmarshal(params, &update) != nil {
		return
	}
	if update.Update.SessionUpdate == "agent_message_chunk" &&
		update.Update.Content.Type == "text" &&
		update.Update.Content.Text != "" {
		c.chunks = append(c.chunks, update.Update.Content.Text)
		if c.onDelta != nil {
			c.onDelta(update.Update.Content.Text)
		}
	}
}

func invokeAgyACP(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	return invokeAgyACPStream(ctx, provider, prompt, nil)
}

func invokeAgyACPStream(ctx context.Context, provider ProviderView, prompt string, onDelta func(string)) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-agy-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	cmd := exec.CommandContext(ctx, provider.Binary, "acp")
	hideCLIConsole(cmd)
	cmd.Dir = workDir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", "", err
	}
	var stderr lockedBuffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", "", err
	}
	defer func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	client := &acpClient{
		scanner: bufio.NewScanner(stdout),
		writer:  bufio.NewWriter(stdin),
		onDelta: onDelta,
	}
	client.scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)

	if err := client.request(1, "initialize", map[string]any{
		"protocolVersion": 1,
		"clientCapabilities": map[string]any{
			"fs":       map[string]any{"readTextFile": false, "writeTextFile": false},
			"terminal": false,
		},
		"clientInfo": map[string]any{"name": "redcat", "version": "0.1.0"},
	}); err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}
	if _, err := client.readUntil(ctx, 1); err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}

	if err := client.request(2, "session/new", map[string]any{
		"cwd":        workDir,
		"mcpServers": []any{},
	}); err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}
	rawSession, err := client.readUntil(ctx, 2)
	if err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}
	var session struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(rawSession, &session); err != nil || session.SessionID == "" {
		return "", "", errors.New("antigravity ACP 没有返回会话 ID")
	}

	model := strings.TrimSpace(provider.Model)
	nextID := 3
	if model != "" {
		if err := client.request(nextID, "session/set_model", map[string]any{
			"sessionId": session.SessionID,
			"modelId":   model,
		}); err != nil {
			return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
		}
		if _, err := client.readUntil(ctx, nextID); err != nil {
			return "", "", fmt.Errorf("设置 Antigravity 模型失败：%w", err)
		}
		nextID++
	}

	if err := client.request(nextID, "session/prompt", map[string]any{
		"sessionId": session.SessionID,
		"prompt":    []map[string]any{{"type": "text", "text": prompt}},
	}); err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}
	rawResult, err := client.readUntil(ctx, nextID)
	if err != nil {
		return "", "", classifyInvokeError(ctx, "Antigravity", stderr.String(), err)
	}
	text := strings.TrimSpace(strings.Join(client.chunks, ""))
	if text == "" {
		var result struct {
			StopReason string `json:"stopReason"`
		}
		if json.Unmarshal(rawResult, &result) == nil && result.StopReason != "" && result.StopReason != "end_turn" {
			return "", "", fmt.Errorf("antigravity 结束了会话但未返回文本（%s）", result.StopReason)
		}
		return "", "", errors.New("antigravity 返回了空结果")
	}
	if model == "" {
		model = "agy"
	}
	return text, model, nil
}
