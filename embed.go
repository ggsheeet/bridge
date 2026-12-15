package main

import "embed"

// publicFS holds the static assets. Served under /static/ from the "public" subtree.
//
//go:embed public
var publicFS embed.FS
