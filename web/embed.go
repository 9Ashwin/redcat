// Package web exposes the built Vite SPA to the Go host's static handler.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist returns the built SPA root. A fresh checkout only has dist/.gitkeep;
// run `pnpm build:web` before building the desktop binary.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
