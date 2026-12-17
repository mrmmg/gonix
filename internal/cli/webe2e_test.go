package cli

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/webpanel"
)

// The whole path in one process: enable, open, the live server answers on
// its sockets, sessions and close work through the control socket.
func TestWebServeOpenCloseOverRealSockets(t *testing.T) {
	h, cfgFile := webCLI(t)
	stdin = strings.NewReader("a-long-test-password\n")
	h.ok("--config", cfgFile, "web", "user", "add", "alice", "--role", "admin")
	h.ok("--config", cfgFile, "web", "enable", "--no-vhost", "--hostname", "panel.lan")

	cfg, err := config.Load(cfgFile)
	if err != nil {
		t.Fatal(err)
	}
	ctl := webpanel.NewClient(cfg.Web.ControlSocket)
	if _, err := ctl.Status(); err != webpanel.ErrNotRunning {
		t.Fatalf("nothing should run yet: %v", err)
	}

	srv, err := newWebServer(cfg, cfgFile, false)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGUSR2)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()
	for i := 0; i < 100; i++ {
		if _, err := ctl.Status(); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if out := h.ok("--config", cfgFile, "web", "status"); !strings.Contains(out, "closed") {
		t.Fatalf("status:\n%s", out)
	}
	out := h.ok("--config", cfgFile, "web", "open", "--for", "20m")
	if !strings.Contains(out, "Panel is open until") || !strings.Contains(out, "https://panel.lan/") {
		t.Fatalf("open:\n%s", out)
	}
	if out := h.ok("--config", cfgFile, "--json", "web", "status"); !strings.Contains(out, `"state": "open"`) {
		t.Fatalf("status after open:\n%s", out)
	}
	if out := h.ok("--config", cfgFile, "web", "sessions"); !strings.Contains(out, "No live sessions") {
		t.Fatalf("sessions:\n%s", out)
	}
	h.fails(1, "--config", cfgFile, "web", "sessions", "kill", "alice")
	h.ok("--config", cfgFile, "web", "close")
	if out := h.ok("--config", cfgFile, "--json", "web", "status"); !strings.Contains(out, `"state": "closed"`) {
		t.Fatalf("status after close:\n%s", out)
	}
	// disable stops the running server and removes both sockets
	h.ok("--config", cfgFile, "web", "disable")
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("disable did not stop the server")
	}
	if _, err := os.Stat(cfg.Web.ControlSocket); !os.IsNotExist(err) {
		t.Fatal("control socket left behind")
	}
}
