package webpanel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"time"

	"github.com/mrmmg/gonix/internal/config"
)

// Run listens and serves until ctx ends or the control socket asks to stop.
// It re-checks the listen address here: the hard rule about where the panel
// may listen holds even if a Server was built some other way.
func (s *Server) Run(ctx context.Context) error {
	network, addr, err := config.ParseWebListen(s.cfg.Listen)
	if err != nil {
		return err
	}
	if s.Dev && network != "tcp" {
		return errors.New("--dev needs a TCP listen address such as 127.0.0.1:7777")
	}
	if s.Dev {
		if host, _, _ := net.SplitHostPort(addr); !net.ParseIP(host).IsLoopback() {
			return errors.New("--dev only listens on loopback")
		}
	}
	ln, err := listen(network, addr, s.cfg.SocketGroup)
	if err != nil {
		return err
	}
	ctl, err := listenControl(s.cfg.ControlSocket)
	if err != nil {
		ln.Close()
		return err
	}

	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      0, // SSE streams need a long write; handlers set their own deadlines
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ctlSrv := &http.Server{Handler: s.controlHandler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}

	errc := make(chan error, 2)
	go func() { errc <- srv.Serve(ln) }()
	go func() { errc <- ctlSrv.Serve(ctl) }()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	var runErr error
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-s.shutdownCh:
			break loop
		case err := <-errc:
			if !errors.Is(err, http.ErrServerClosed) {
				runErr = err
			}
			break loop
		case <-tick.C:
			s.Tick()
		}
	}
	s.Close("the server stopped")
	// Close the listeners first: a Unix listener removes its socket file as
	// it closes, so a server started right after this one (web close, then
	// web open) never has its fresh socket removed by this one's cleanup.
	ln.Close()
	ctl.Close()
	sc, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(sc)
	_ = ctlSrv.Shutdown(sc)
	return runErr
}

// listen opens the panel listener. A Unix socket is 0600 root, or 0660 with
// the configured group so the nginx workers can reach it.
func listen(network, addr, group string) (net.Listener, error) {
	if network == "tcp" {
		return net.Listen("tcp", addr)
	}
	mode := os.FileMode(0o600)
	gid := -1
	if group != "" {
		g, err := user.LookupGroup(group)
		if err != nil {
			return nil, fmt.Errorf("web.socket_group: %w", err)
		}
		gid, _ = strconv.Atoi(g.Gid)
		mode = 0o660
	}
	return listenUnix(addr, mode, gid)
}

func listenControl(path string) (net.Listener, error) { return listenUnix(path, 0o600, -1) }

// listenUnix replaces a stale socket, but refuses to remove anything else
// and to listen where another instance is answering.
func listenUnix(path string, mode os.FileMode, gid int) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("%s exists and is not a socket", path)
		}
		if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
			c.Close()
			return nil, fmt.Errorf("another gonix web server is already listening on %s", path)
		}
		os.Remove(path)
	}
	old := setUmask(0o177)
	ln, err := net.Listen("unix", path)
	setUmask(old)
	if err != nil {
		return nil, err
	}
	if gid >= 0 {
		if err := os.Chown(path, 0, gid); err != nil {
			ln.Close()
			return nil, err
		}
	}
	if err := os.Chmod(path, mode); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}
