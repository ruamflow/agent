// Package web holds the example pages, which cmd/agent-demo serves.
package web

import "embed"

//go:embed *.html *.js *.css
var Files embed.FS
