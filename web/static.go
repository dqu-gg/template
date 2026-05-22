package web

import "embed"

// FS holds the compiled React app. Build with `make build/frontend` before
// running or compiling the Go server.
//
//go:embed all:dist
var FS embed.FS
