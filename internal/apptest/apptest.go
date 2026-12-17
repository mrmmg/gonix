// Package apptest wires the services against temporary directories with a
// fake nginx -t, so front ends can be tested without root or a real nginx.
package apptest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mrmmg/gonix/internal/accesslist"
	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/backup"
	"github.com/mrmmg/gonix/internal/certops"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/errorpages"
	"github.com/mrmmg/gonix/internal/exporter"
	"github.com/mrmmg/gonix/internal/geoblock"
	"github.com/mrmmg/gonix/internal/hosts"
	"github.com/mrmmg/gonix/internal/iplist"
	"github.com/mrmmg/gonix/internal/lock"
	"github.com/mrmmg/gonix/internal/maintenance"
	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/presets"
	"github.com/mrmmg/gonix/internal/ratelimit"
	"github.com/mrmmg/gonix/internal/realip"
	"github.com/mrmmg/gonix/internal/snippet"
	"github.com/mrmmg/gonix/internal/streams"
	"github.com/mrmmg/gonix/internal/system"
	"github.com/mrmmg/gonix/internal/upstreams"
)

// OKTester is an nginx -t that always passes.
type OKTester struct{}

func (OKTester) Test(context.Context) (nginx.Result, error) {
	return nginx.Result{OK: true, Output: "test is successful"}, nil
}

// NewServices wires every service against temporary directories with a
// fake nginx -t, like the real app.Build does against /etc.
func NewServices(t *testing.T) *app.Services {
	t.Helper()
	root := t.TempDir()
	cfg := config.Default()
	dir := func(name string) string {
		d := filepath.Join(root, name)
		os.MkdirAll(d, 0o755)
		return d
	}
	cfg.Nginx.ConfigDir = dir("nginx")
	cfg.Nginx.SitesAvailable, cfg.Nginx.SitesEnabled = dir("nginx/sites-available"), dir("nginx/sites-enabled")
	cfg.Nginx.HTTPSnippetsDir, cfg.Nginx.StreamsDir = dir("nginx/conf.d"), dir("nginx/streams")
	cfg.Nginx.MainIncludeDir, cfg.Nginx.CacheDir = dir("nginx/modules"), dir("cache")
	cfg.ErrorPages.SnippetsDirectory, cfg.AccessLists.Directory = dir("nginx/snippets"), dir("accesslists")
	cfg.Certificates.Directory, cfg.Logs.NginxDirectory = dir("certs"), dir("log")
	os.WriteFile(filepath.Join(cfg.Nginx.ConfigDir, "nginx.conf"), []byte("http { include "+cfg.Nginx.HTTPSnippetsDir+"/*.conf; }\n"), 0o644)

	r, err := nginx.NewRenderer(cfg.Logs.NginxDirectory, cfg.Logs.NginxDirectory, cfg.AccessLists.Directory, cfg.ErrorPages.SnippetsDirectory)
	if err != nil {
		t.Fatal(err)
	}
	mgr := nginx.NewManager(cfg.Nginx.SitesAvailable, cfg.Nginx.SitesEnabled, r)
	auditLog, _ := audit.NewLogger(filepath.Join(root, "audit.log"))
	// One write lock for everything, as app.Build does, so a test can hold it.
	wl := lock.New(filepath.Join(root, "write.lock"), time.Second)
	writer := &snippet.Writer{Tester: OKTester{}, Audit: auditLog, Lock: wl}
	hostSvc := &hosts.Service{Manager: mgr, Tester: OKTester{}, Backups: backup.New(dir("backups"), 5), Audit: auditLog, Lock: wl}
	ipStore, _ := iplist.NewStore(cfg.ErrorPages.SnippetsDirectory)
	epStore, _ := errorpages.NewStore(cfg.ErrorPages.SnippetsDirectory)
	alStore, _ := accesslist.NewStore(cfg.AccessLists.Directory, "")
	streamSvc := &streams.Service{Dir: cfg.Nginx.StreamsDir, MainIncludeDir: cfg.Nginx.MainIncludeDir, ConfigDir: cfg.Nginx.ConfigDir,
		SnippetsDir: cfg.ErrorPages.SnippetsDirectory, Writer: writer}
	ex := exporter.New(cfg, filepath.Join(root, "gonix.yaml"), writer)
	ex.UnitDir = t.TempDir()
	ex.Systemctl = func(context.Context, ...string) (string, error) { return "inactive", nil }
	return &app.Services{
		ConfigPath: filepath.Join(root, "gonix.yaml"),
		Exporter:   ex,
		Config:     cfg, Manager: mgr, HostService: hostSvc, AccessLists: &accesslist.Service{Store: alStore, Lock: wl, Audit: auditLog},
		ErrorPages:  &errorpages.Service{Store: epStore, Manager: mgr, Tester: OKTester{}, Audit: auditLog, Lock: wl},
		IPLists:     &iplist.Service{Store: ipStore, Manager: mgr, Writer: writer, OtherUsers: streamSvc.UsingIPList},
		RealIP:      &realip.Service{Dir: cfg.Nginx.HTTPSnippetsDir, Writer: writer},
		Presets:     &presets.Service{SnippetsDir: cfg.ErrorPages.SnippetsDirectory, HTTPDir: cfg.Nginx.HTTPSnippetsDir, CacheDir: cfg.Nginx.CacheDir, Writer: writer},
		Maintenance: &maintenance.Service{HTTPDir: cfg.Nginx.HTTPSnippetsDir, Hosts: hostSvc, Writer: writer},
		Upstreams:   &upstreams.Service{Dir: cfg.Nginx.HTTPSnippetsDir, Manager: mgr, Writer: writer},
		Streams:     streamSvc,
		GeoBlock: &geoblock.Service{HTTPDir: cfg.Nginx.HTTPSnippetsDir, SnippetsDir: cfg.ErrorPages.SnippetsDirectory,
			Database: cfg.GeoIP.Database, Manager: mgr, Writer: writer},
		RateLimits: &ratelimit.Service{SnippetsDir: cfg.ErrorPages.SnippetsDirectory, HTTPDir: cfg.Nginx.HTTPSnippetsDir, Manager: mgr, Writer: writer},
		SystemSvc:  system.NewService("nginx"),
		Audit:      auditLog,
		CertOps:    &certops.Service{CertDir: cfg.Certificates.Directory, LetsEncryptDir: cfg.Certificates.LetsEncryptDir, Tester: OKTester{}, Audit: auditLog, Lock: wl},
		Snippets:   writer,
	}
}
