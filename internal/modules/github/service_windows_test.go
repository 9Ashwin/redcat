package github

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func init() {
	if os.Getenv("REDCAT_TEST_GH") == "1" && filepath.Base(os.Args[0]) == "gh.exe" {
		if slices.Equal(os.Args[1:], []string{"auth", "token"}) {
			fmt.Println("gho_fake_token")
			os.Exit(0)
		}
		os.Exit(1)
	}
}
