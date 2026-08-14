// Package static serves the files for embed
package static

import (
	"embed"
)

//go:embed templates/* static/*
var FS embed.FS
