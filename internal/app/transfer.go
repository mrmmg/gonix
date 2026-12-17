package app

import (
	"sync"

	"github.com/mrmmg/gonix/internal/accesslist"
	"github.com/mrmmg/gonix/internal/config"
	"github.com/mrmmg/gonix/internal/transfer"
)

// TransferDirs locates every section of an export on this server.
func (s *Services) TransferDirs() transfer.Dirs {
	c := s.Config
	return transfer.Dirs{
		SitesAvailable: c.Nginx.SitesAvailable, SitesEnabled: c.Nginx.SitesEnabled, Snippets: c.ErrorPages.SnippetsDirectory,
		HTTP: c.Nginx.HTTPSnippetsDir, AccessLists: c.AccessLists.Directory, Streams: c.Nginx.StreamsDir, Main: c.Nginx.MainIncludeDir,
	}
}

// Importer applies an export through the shared write pipeline (and, in a
// dry run, only records what it would do).
func (s *Services) Importer() *transfer.Importer {
	return &transfer.Importer{Dirs: s.TransferDirs(), Manager: s.Manager, Writer: s.Snippets,
		AfterWrite: func() error {
			_, err := accesslist.NewStore(s.Config.AccessLists.Directory, s.Config.AccessLists.Group)
			return err
		}}
}

// updateMu guards Config.Update: the web panel reads it while a change is saved.
var updateMu sync.RWMutex

// UpdateSettings returns the update options.
func (s *Services) UpdateSettings() config.UpdateConfig {
	updateMu.RLock()
	defer updateMu.RUnlock()
	return s.Config.Update
}

// SaveUpdateSettings writes the update options to the configuration file
// (keeping the rest of it as it was) and uses them from now on.
func (s *Services) SaveUpdateSettings(u config.UpdateConfig) error {
	updateMu.Lock()
	defer updateMu.Unlock()
	if s.ConfigPath != "" {
		if err := config.SaveUpdate(s.ConfigPath, u); err != nil {
			return err
		}
	}
	s.Config.Update = u
	return nil
}
