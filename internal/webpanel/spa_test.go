package webpanel

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func spaFS() http.Handler {
	return newSPA(fstest.MapFS{
		"index.html":            {Data: []byte("<html>app</html>")},
		"assets/app-3f9a.js":    {Data: []byte("console.log(1)")},
		"assets/app-3f9a.js.br": {Data: []byte("BR")},
		"assets/app-3f9a.js.gz": {Data: []byte("GZ")},
		"assets/style-aa11.css": {Data: []byte("body{}")},
		"secret/../outside.txt": {Data: []byte("x")},
	})
}

func get(h http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSPAFallbackAndCaching(t *testing.T) {
	h := spaFS()
	for _, p := range []string{"/", "/hosts", "/hosts/example.com", "/settings"} {
		w := get(h, p, nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "app") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %q %q", p, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
	}
	w := get(h, "/assets/style-aa11.css", nil)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") {
		t.Errorf("hashed asset: %d %v", w.Code, w.Header())
	}
	// a missing file is a 404, never the app
	for _, p := range []string{"/assets/missing.js", "/favicon.ico", "/robots.txt"} {
		if w := get(h, p, nil); w.Code != 404 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

func TestSPAPrecompressed(t *testing.T) {
	h := spaFS()
	for ae, want := range map[string]string{"br, gzip": "br", "gzip": "gzip", "gzip, br;q=0": "gzip", "identity": "", "": ""} {
		w := get(h, "/assets/app-3f9a.js", map[string]string{"Accept-Encoding": ae})
		if got := w.Header().Get("Content-Encoding"); got != want {
			t.Errorf("Accept-Encoding %q: Content-Encoding %q, want %q", ae, got, want)
		}
		wantBody := map[string]string{"br": "BR", "gzip": "GZ", "": "console.log(1)"}[want]
		if w.Body.String() != wantBody {
			t.Errorf("Accept-Encoding %q: body %q", ae, w.Body)
		}
		if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/javascript") {
			t.Errorf("content type %q", w.Header().Get("Content-Type"))
		}
		if w.Header().Get("Vary") != "Accept-Encoding" {
			t.Error("Vary missing")
		}
	}
}

func TestSPAPathTraversalStaysInsideTheFS(t *testing.T) {
	h := spaFS()
	for _, p := range []string{"/../../etc/passwd", "/assets/../../etc/passwd", "/%2e%2e/%2e%2e/etc/passwd", "/assets/..%2f..%2fetc/passwd", "//etc/passwd"} {
		w := get(h, p, nil)
		if strings.Contains(w.Body.String(), "root:") {
			t.Fatalf("%s leaked a host file", p)
		}
	}
}

func TestSPAOnlyReads(t *testing.T) {
	h := spaFS()
	for _, m := range []string{"POST", "PUT", "DELETE"} {
		r := httptest.NewRequest(m, "/", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 405 {
			t.Errorf("%s: %d", m, w.Code)
		}
	}
}
