package host

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type StartOptions struct {
	Addr   string
	Token  string
	Static fs.FS
	Github Discoverer
}

type Running struct {
	URL   string
	Addr  string
	Token string
	Close func() error
}

// NewToken returns a 192-bit URL-safe secret for the per-launch API token.
func NewToken() string {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("host: crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

// Start binds a loopback listener, serves the API (and the static SPA when
// provided), and returns the URL to open. The caller owns Close.
func Start(opts StartOptions) (*Running, error) {
	if opts.Github == nil {
		opts.Github = gh.New()
	}
	addr := opts.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("host: listen %s: %w", addr, err)
	}

	server := New(Options{Github: opts.Github, Static: opts.Static, Token: opts.Token})
	httpServer := &http.Server{
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	go func() {
		if serveErr := httpServer.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Printf("host: serve: %v", serveErr)
		}
	}()

	base := "http://" + ln.Addr().String()
	openURL := base + "/"
	if opts.Token != "" {
		openURL += "?token=" + url.QueryEscape(opts.Token)
	}

	var once sync.Once
	closeFn := func() error {
		var closeErr error
		once.Do(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			closeErr = httpServer.Shutdown(ctx)
		})
		return closeErr
	}

	return &Running{URL: openURL, Addr: ln.Addr().String(), Token: opts.Token, Close: closeFn}, nil
}
