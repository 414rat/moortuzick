// Package version embeds the identity of the source used to build the game.
package version

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var versionText string

func Current() string { return strings.TrimSpace(versionText) }

func Label() string { return strings.Replace(Current(), "+build.", " · билд ", 1) }
