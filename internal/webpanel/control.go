package webpanel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// The control socket is how `gonix web open|close|status|sessions` reach the
// running server. It is a root-only Unix socket (0600): the file mode is the
// authentication, and it has no other listener.
func (s *Server) controlHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.Status()) })
	mux.HandleFunc("POST /open", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Seconds int `json:"seconds"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req)
		res, err := s.Open(time.Duration(req.Seconds) * time.Second)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, res)
	})
	mux.HandleFunc("POST /close", func(w http.ResponseWriter, r *http.Request) {
		s.Close("closed from the terminal")
		writeJSON(w, 200, map[string]any{"ok": true})
		s.stop()
	})
	mux.HandleFunc("POST /kill", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			User string `json:"user"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req)
		writeJSON(w, 200, map[string]any{"ok": s.Kill(req.User)})
	})
	mux.HandleFunc("POST /stop", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true})
		s.stop()
	})
	return mux
}

// Client talks to a running server over the control socket.
type Client struct {
	Socket string
	http   *http.Client
}

// ErrNotRunning means nothing answers on the control socket.
var ErrNotRunning = errors.New("the web panel server is not running")

// NewClient returns a client for the control socket at path.
func NewClient(path string) *Client {
	return &Client{Socket: path, http: &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "unix", path)
		}},
	}}
}

func (c *Client) do(method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = strings.NewReader(string(b))
	}
	req, _ := http.NewRequest(method, "http://control"+path, rdr)
	resp, err := c.http.Do(req)
	if err != nil {
		var op *net.OpError
		if errors.As(err, &op) {
			return ErrNotRunning
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = resp.Status
		}
		return errors.New(e.Error)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *Client) Status() (st Status, err error) { return st, c.do("GET", "/status", nil, &st) }
func (c *Client) Open(d time.Duration) (res OpenResult, err error) {
	return res, c.do("POST", "/open", map[string]int{"seconds": int(d.Seconds())}, &res)
}
func (c *Client) Close() error { return c.do("POST", "/close", nil, nil) }
func (c *Client) Kill(user string) (bool, error) {
	var out struct {
		OK bool `json:"ok"`
	}
	err := c.do("POST", "/kill", map[string]string{"user": user}, &out)
	return out.OK, err
}
func (c *Client) Stop() error { return c.do("POST", "/stop", nil, nil) }

// OpenOrStart opens a login window, first starting `gonix web serve` in the
// background when no server is running. The server exits when the window
// ends or is closed, so every open after that starts a new one.
func (c *Client) OpenOrStart(cfgPath string, d time.Duration) (OpenResult, error) {
	res, err := c.Open(d)
	if !errors.Is(err, ErrNotRunning) {
		return res, err
	}
	if err := StartServer(cfgPath, c); err != nil {
		return res, err
	}
	return c.Open(d)
}

// StartServer runs `gonix web serve` detached from the terminal (its own
// session, so neither Ctrl+C nor a closed SSH connection stops it) and waits
// until its control socket answers.
func StartServer(cfgPath string, c *Client) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{}
	if cfgPath != "" {
		args = append(args, "--config", cfgPath)
	}
	args = append(args, "web", "serve")
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting the panel server: %w", err)
	}
	go cmd.Wait()
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, err := c.Status(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("the panel server did not start; run 'gonix web serve' to see why")
}

var _ = fmt.Sprint
