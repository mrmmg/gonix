//go:build !web

package webpanel

import "net/http"

// staticHandler is the stub used by Go-only builds (no Node needed): the
// panel answers, but the interface is not built in.
func staticHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Panel not built</title></head><body style="font-family:system-ui,sans-serif;padding:32px"><h1>The web panel is not built into this binary</h1><p>Build it with <code>make build-web</code>. The login API is available.</p></body></html>`))
	})
}
