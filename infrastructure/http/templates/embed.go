package templates

import "embed"

// FS contains the HTML templates compiled into the binary.
//
//go:embed *.html
var FS embed.FS
