package hosts

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/webvhost"
)

func TestPanelVhostIsProtected(t *testing.T) {
	avail := t.TempDir()
	m := &nginx.Manager{SitesAvailable: avail, SitesEnabled: t.TempDir()}
	if err := os.WriteFile(filepath.Join(avail, "renamed"), []byte(webvhost.Marker+"\nserver {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Service{Manager: m}
	ctx := context.Background()
	for name, err := range map[string]error{
		"enable":  s.EnableHost(ctx, "renamed"),
		"disable": s.DisableHost(ctx, "renamed"),
		"delete":  s.DeleteHost(ctx, "renamed"),
		"release": s.ReleaseHost(ctx, "renamed"),
	} {
		if !errors.Is(err, webvhost.ErrProtected) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := s.AdoptHost(ctx, webvhost.FileName); !errors.Is(err, webvhost.ErrProtected) {
		t.Errorf("adopt: %v", err)
	}
	if _, err := os.Stat(filepath.Join(avail, "renamed")); err != nil {
		t.Fatal("file was touched")
	}
}
