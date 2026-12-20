package webpanel

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webauth"
)

func sockCfg(t *testing.T) (config.WebConfig, string) {
	dir, err := os.MkdirTemp("/tmp", "gxw")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	c := config.Default().Web
	c.Enabled, c.Hostname = true, host
	c.Listen = "unix:" + filepath.Join(dir, "web.sock")
	c.ControlSocket = filepath.Join(dir, "ctl.sock")
	c.Dir = filepath.Join(dir, "web")
	return c, dir
}

func startServer(t *testing.T, c config.WebConfig, dir string) (*Server, *Client, func()) {
	t.Helper()
	store := webauth.Open(c.Dir, true)
	al, _ := audit.NewLogger(filepath.Join(dir, "audit.log"))
	s, err := New(c, store, al)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	cl := NewClient(c.ControlSocket)
	for i := 0; i < 100; i++ {
		if _, err := cl.Status(); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	return s, cl, func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the server did not stop")
		}
	}
}

func TestSocketModesAndControlLifecycle(t *testing.T) {
	c, dir := sockCfg(t)
	webauth.Open(c.Dir, false).Add("alice", webauth.RoleAdmin, pass, true)
	_, cl, stop := startServer(t, c, dir)

	for _, p := range []string{strings.TrimPrefix(c.Listen, "unix:"), c.ControlSocket} {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != 0o600 || fi.Mode()&os.ModeSocket == 0 {
			t.Fatalf("%s: %v %v", p, fi, err)
		}
	}
	st, err := cl.Status()
	if err != nil || st.State != "closed" {
		t.Fatalf("a fresh server must be closed: %+v %v", st, err)
	}

	// closed: the panel socket answers with the closed page only
	hc := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return net.Dial("unix", strings.TrimPrefix(c.Listen, "unix:"))
	}}}
	get := func() int {
		req, _ := http.NewRequest("GET", "http://"+host+"/", nil)
		req.Header.Set("X-Forwarded-For", "192.168.1.5")
		resp, err := hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := get(); code != 503 {
		t.Fatalf("closed: %d", code)
	}
	if _, err := cl.Open(61 * time.Minute); err == nil {
		t.Fatal("open over 60 minutes must be refused")
	}
	res, err := cl.Open(5 * time.Minute)
	if err != nil || time.Until(res.Until) < 4*time.Minute {
		t.Fatalf("open: %+v %v", res, err)
	}
	if code := get(); code != 200 {
		t.Fatalf("open: %d", code)
	}
	if err := cl.Close(); err != nil {
		t.Fatal(err)
	}
	if code := get(); code != 503 {
		t.Fatalf("after close: %d", code)
	}
	if ok, _ := cl.Kill("nobody"); ok {
		t.Fatal("kill of a missing session must say so")
	}

	if err := cl.Stop(); err != nil {
		t.Fatal(err)
	}
	stop()
	if _, err := cl.Status(); err != ErrNotRunning {
		t.Fatalf("after stop: %v", err)
	}
	for _, p := range []string{strings.TrimPrefix(c.Listen, "unix:"), c.ControlSocket} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s was left behind", p)
		}
	}
}

func TestSecondServerRefusesToStart(t *testing.T) {
	c, dir := sockCfg(t)
	_, _, stop := startServer(t, c, dir)
	defer stop()
	s2, err := New(c, webauth.Open(c.Dir, true), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "already listening") {
		t.Fatalf("a second server on the same socket: %v", err)
	}
}

func TestStaleSocketIsReplacedButAFileIsNot(t *testing.T) {
	c, dir := sockCfg(t)
	sock := strings.TrimPrefix(c.Listen, "unix:")
	ln, _ := net.Listen("unix", sock) // leave a dead socket behind
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	ln.Close()
	_, _, stop := startServer(t, c, dir)
	stop()

	if err := os.WriteFile(sock, []byte("precious"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := New(c, webauth.Open(c.Dir, true), nil)
	if err := s.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "not a socket") {
		t.Fatalf("a regular file must never be removed: %v", err)
	}
	if b, _ := os.ReadFile(sock); string(b) != "precious" {
		t.Fatal("the file was touched")
	}
}

func TestRunRefusesPublicAddresses(t *testing.T) {
	c, _ := sockCfg(t)
	for _, l := range []string{"0.0.0.0:7777", "[::]:7777", "8.8.8.8:7777"} {
		c.Listen = l
		if _, err := New(c, webauth.Open(c.Dir, true), nil); err == nil {
			t.Errorf("New accepted %s", l)
		}
		// even a Server built around the check must not start
		s := &Server{cfg: c}
		if err := s.Run(context.Background()); err == nil {
			t.Errorf("Run accepted %s", l)
		}
	}
}

func TestDevServerIsLoopbackOnly(t *testing.T) {
	c, dir := sockCfg(t)
	c.Listen = "192.168.1.5:7777"
	s, err := New(c, webauth.Open(c.Dir, true), nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Dev = true
	if err := s.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("--dev on a private address: %v", err)
	}
	c.Listen = "unix:" + filepath.Join(dir, "x.sock")
	s, _ = New(c, webauth.Open(c.Dir, true), nil)
	s.Dev = true
	if err := s.Run(context.Background()); err == nil {
		t.Fatal("--dev needs TCP")
	}
}

func TestGroupSocketMode(t *testing.T) {
	c, dir := sockCfg(t)
	c.SocketGroup = "no-such-group-xyz"
	s, _ := New(c, webauth.Open(c.Dir, true), nil)
	if err := s.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "socket_group") {
		t.Fatalf("unknown group: %v", err)
	}
	_ = dir
}
