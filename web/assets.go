// Package web embeds openresourcebuild's static assets and HTML templates so the
// server binary is self-contained and needs no separate web/ directory
// on the deploy target.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var staticFS embed.FS

//go:embed template
var templateFS embed.FS

// Static returns the embedded static assets, rooted so a path like
// "css/main.css" resolves directly (i.e. without the "static/" prefix).
func Static() fs.FS {
	sub, _ := fs.Sub(staticFS, "static") // static/ is embedded above; this cannot fail
	return sub
}

// Templates returns the embedded HTML templates, rooted so a file like
// "index.html" resolves directly (i.e. without the "template/" prefix).
func Templates() fs.FS {
	sub, _ := fs.Sub(templateFS, "template") // template/ is embedded above; this cannot fail
	return sub
}
