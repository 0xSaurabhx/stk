package main

import (
	"github.com/0xsaurabhx/stk/internal/cli"
)

// These variables are set at build time via -ldflags
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cli.Execute(version, commit, date)
}
