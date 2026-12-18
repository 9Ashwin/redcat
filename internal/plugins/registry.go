// Package plugins defines the small built-in plugin manifest contract.
// Built-in plugins are compiled into the desktop binary; external plugin
// loading is intentionally out of scope until the v1 plugin runtime lands.
package plugins

// Manifest describes one plugin page exposed to the shell and command palette.
type Manifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Kind        string `json:"kind"`
	Primary     string `json:"primary"`
	Icon        string `json:"icon"`
	BuiltIn     bool   `json:"builtIn"`
}
