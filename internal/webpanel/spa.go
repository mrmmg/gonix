package webpanel

import (
	"bytes"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

// staticExt are the extensions that mean "a file was asked for". Any other
// path is a client-side route, even one that ends like a domain name
// (/hosts/example.com).
var staticExt = map[string]bool{
	".js": true, ".mjs": true, ".css": true, ".map": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".svg": true, ".ico": true, ".woff": true, ".woff2": true, ".ttf": true, ".txt": true,
	".json": true, ".xml": true, ".webmanifest": true, ".br": true, ".gz": true,
}

// spa serves a built Vue app from an fs.FS: hashed assets are cached for a
// year, index.html is never cached, an unknown non-API path falls back to
// index.html, and a pre-compressed .br or .gz file is sent when the browser
// accepts it.
type spa struct{ fsys fs.FS }

func newSPA(fsys fs.FS) http.Handler { return &spa{fsys: fsys} }

func (s *spa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	asset := strings.HasPrefix(name, "assets/")
	if info, err := fs.Stat(s.fsys, name); err != nil || info.IsDir() {
		if asset || staticExt[strings.ToLower(path.Ext(name))] {
			http.NotFound(w, r) // a missing file is a 404, not the app
			return
		}
		name, asset = "index.html", false // client-side route
	}
	if asset {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	s.serve(w, r, name)
}

func (s *spa) serve(w http.ResponseWriter, r *http.Request, name string) {
	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Vary", "Accept-Encoding")
	file, encoding := name, ""
	ae := r.Header.Get("Accept-Encoding")
	for _, c := range []struct{ token, ext string }{{"br", ".br"}, {"gzip", ".gz"}} {
		if acceptsEncoding(ae, c.token) {
			if _, err := fs.Stat(s.fsys, name+c.ext); err == nil {
				file, encoding = name+c.ext, c.token
				break
			}
		}
	}
	f, err := s.fsys.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", ctype)
	if encoding != "" {
		w.Header().Set("Content-Encoding", encoding)
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

// acceptsEncoding reports whether the Accept-Encoding header lists token
// with a non-zero quality.
func acceptsEncoding(header, token string) bool {
	for _, part := range strings.Split(header, ",") {
		p := strings.TrimSpace(part)
		name, q, _ := strings.Cut(p, ";")
		if strings.TrimSpace(name) != token {
			continue
		}
		return !strings.Contains(strings.ReplaceAll(q, " ", ""), "q=0") || strings.Contains(strings.ReplaceAll(q, " ", ""), "q=0.")
	}
	return false
}
