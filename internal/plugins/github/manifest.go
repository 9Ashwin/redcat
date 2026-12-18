// Package github is the manifest for redcat's first built-in source plugin.
package github

import "github.com/9Ashwin/redcat/internal/plugins"

var Manifest = plugins.Manifest{
	ID:          "github",
	Name:        "GitHub",
	Description: "GitHub 发现流、个人通知 / PR / Issue / 仓库与 README AI 速读。",
	Version:     "0.1.0",
	Kind:        "source",
	Primary:     "home",
	Icon:        "github",
	BuiltIn:     true,
}
