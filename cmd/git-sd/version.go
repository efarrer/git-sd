package main

import (
	"runtime/debug"
	"strings"
)

// version is set by the release build (-ldflags "-X main.version=..."), without
// the tag's leading "v". A build without it reports the version Go records in
// the binary (the module version for `go install`; a tag-derived pseudo-version
// in a git checkout), or "dev" when there is none (`go run`).
var version = "dev"

func versionString() string {
	v := version
	if v == "dev" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			v = bi.Main.Version
		}
	}
	return "git-sd " + strings.TrimPrefix(v, "v")
}
