//go:build web

package webpanel

import (
	"embed"
	"io/fs"
	"net/http"
)

// The built frontend, copied here by `make build-web`. It is the only
// source of static files: no request path ever reaches the disk.
//
//go:embed all:dist
var distFS embed.FS

func staticHandler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return newSPA(sub)
}
