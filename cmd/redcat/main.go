// redcat is a desktop GitHub workbench. Without flags it starts the MyGo
// window; --serve runs only the loopback host for browser debugging.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/9Ashwin/redcat/internal/host"
	"github.com/9Ashwin/redcat/internal/shell"
	webdist "github.com/9Ashwin/redcat/web"
)

func main() {
	serve := flag.Bool("serve", false, "run only the loopback host and print its URL")
	addr := flag.String("addr", "", "listen address with --serve (default 127.0.0.1:7788)")
	withToken := flag.Bool("token", true, "require an API token with --serve")
	flag.Parse()

	if *serve {
		if err := serveOnly(*addr, *withToken); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := shell.Run(); err != nil {
		log.Fatal(err)
	}
}

func serveOnly(addr string, withToken bool) error {
	if addr == "" {
		addr = "127.0.0.1:7788"
	}
	token := ""
	if withToken {
		token = host.NewToken()
	}
	running, err := host.Start(host.StartOptions{
		Addr:   addr,
		Token:  token,
		Static: webdist.Dist(),
	})
	if err != nil {
		return err
	}
	defer func() { _ = running.Close() }()

	fmt.Printf("redcat host listening on %s\n", running.URL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	<-ctx.Done()

	// give the listener's Shutdown a moment before process exit.
	time.Sleep(20 * time.Millisecond)
	return nil
}
