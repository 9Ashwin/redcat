package host

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// openExternalURL is a variable so tests can capture URLs without launching a
// real browser. Only https URLs and http loopback URLs are accepted.
var openExternalURL = defaultOpenExternalURL

func validateExternalURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 8192 {
		return "", errors.New("empty or oversized URL")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return "", errors.New("invalid URL")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https":
		return parsed.String(), nil
	case "http":
		switch strings.ToLower(parsed.Hostname()) {
		case "127.0.0.1", "localhost", "::1":
			return parsed.String(), nil
		}
	}
	return "", errors.New("only https or http loopback URLs are allowed")
}

func defaultOpenExternalURL(raw string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", raw).Run()
	case "windows":
		return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", raw).Run()
	default:
		return exec.CommandContext(ctx, "xdg-open", raw).Run()
	}
}

func (s *Server) handleOpenExternal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体不是有效的 JSON")
		return
	}
	target, err := validateExternalURL(body.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_url", "链接格式不正确")
		return
	}
	if err := openExternalURL(target); err != nil {
		writeError(w, http.StatusInternalServerError, "open_url_failed", "无法打开系统浏览器")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
