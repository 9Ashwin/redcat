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
	"path/filepath"
	"sync"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
	gh "github.com/9Ashwin/redcat/internal/modules/github"
	"github.com/9Ashwin/redcat/internal/modules/modelcatalog"
	"github.com/9Ashwin/redcat/internal/modules/translate"
	"github.com/9Ashwin/redcat/internal/plugins/digest"
	"github.com/9Ashwin/redcat/internal/updater"
)

type StartOptions struct {
	Addr       string
	Token      string
	Static     fs.FS
	Github     Discoverer
	Personal   Personal
	Media      MediaFetcher
	Auth       Authenticator
	Analyst    Analyst
	AI         *ai.Manager
	Digest     *digest.Service
	Catalog    *modelcatalog.Service
	Updates    *updater.Service
	Translator *translate.Service
	State      *StateStore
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
	if opts.AI == nil {
		opts.AI = ai.NewManager(filepath.Join(DefaultStateDir(), "ai-providers.json"))
	}
	if opts.Github == nil && opts.Personal == nil {
		service := gh.New()
		service.SetAI(opts.AI)
		service.SetCacheDir(filepath.Join(DefaultStateDir(), "cache", "github"))
		opts.Github = service
		opts.Personal = service
		opts.Auth = service
		opts.Analyst = service
	}
	if opts.State == nil {
		opts.State = NewStateStore(DefaultStateDir())
	}
	if opts.Digest == nil {
		opts.Digest = digest.NewService(opts.AI, filepath.Join(DefaultStateDir(), "plugins", "digest"))
		if tokener, ok := opts.Github.(interface{ Token() string }); ok {
			opts.Digest.SetGitHubToken(tokener.Token)
		}
	}
	if opts.Catalog == nil {
		opts.Catalog = modelcatalog.NewService(filepath.Join(DefaultStateDir(), "cache"))
	}
	if opts.Updates == nil {
		opts.Updates = updater.NewService(Version)
	}
	if opts.Translator == nil {
		opts.Translator = translate.NewService(translate.Config{
			AI:       opts.AI,
			CacheDir: filepath.Join(DefaultStateDir(), "cache", "translate"),
		})
	}
	addr := opts.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}

	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("host: listen %s: %w", addr, err)
	}

	server := New(Options{
		Github:       opts.Github,
		Personal:     opts.Personal,
		Media:        opts.Media,
		Auth:         opts.Auth,
		Analyst:      opts.Analyst,
		AI:           opts.AI,
		Digest:       opts.Digest,
		Catalog:      opts.Catalog,
		Updates:      opts.Updates,
		Translator:   opts.Translator,
		State:        opts.State,
		Static:       opts.Static,
		Token:        opts.Token,
		CallbackBase: "http://" + ln.Addr().String(),
	})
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
