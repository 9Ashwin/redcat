package ai

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// TestAgyACPGenerateLive exercises the real `agy acp` JSON-RPC flow. It is
// opt-in because it consumes a model request and requires a logged-in agy CLI.
func TestAgyACPGenerateLive(t *testing.T) {
	if os.Getenv("REDCAT_LIVE_AGY") != "1" {
		t.Skip("set REDCAT_LIVE_AGY=1 to run the live agy ACP check")
	}
	binary := lookPath("agy")
	if binary == "" {
		t.Skip("agy is not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	text, model, err := invokeAgyACP(ctx, ProviderView{ID: ProviderAgy, Binary: binary}, "只回复两个字：你好")
	if err != nil {
		t.Fatalf("invokeAgyACP: %v", err)
	}
	if strings.TrimSpace(text) == "" || model != "agy" {
		t.Fatalf("text=%q model=%q", text, model)
	}
	t.Logf("agy ACP replied: %q", text)
}
