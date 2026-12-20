package view

import (
	"strings"
	"time"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/certificates"
	"github.com/mrmmg/gonix/internal/lint"
	"github.com/mrmmg/gonix/internal/upstreams"
)

// These builders give the read-only JSON of each feature. They hold no
// secrets: no password hashes, no private keys, no account data.

type IPList struct {
	Name    string   `json:"name"`
	Mode    string   `json:"mode"`
	Entries []string `json:"entries"`
	UsedBy  []string `json:"used_by"`
}

type RateLimit struct {
	Name        string   `json:"Name"`
	Rate        int      `json:"Rate"`
	Per         string   `json:"Per"`
	Burst       int      `json:"Burst"`
	NoDelay     bool     `json:"NoDelay"`
	Conn        int      `json:"Conn"`
	Description string   `json:"description"`
	UsedBy      []string `json:"used_by"`
}

type Group struct {
	Name        string   `json:"name"`
	Method      string   `json:"method"`
	Servers     string   `json:"servers"`
	MaxFails    int      `json:"max_fails"`
	FailTimeout string   `json:"fail_timeout"`
	UsedBy      []string `json:"used_by"`
}

type StreamProxy struct {
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Port     int    `json:"port"`
	Backend  string `json:"backend"`
	IPList   string `json:"ip_list,omitempty"`
	Enabled  bool   `json:"enabled"`
}

type Streams struct {
	Ready   bool          `json:"ready"`
	Setup   string        `json:"setup,omitempty"`
	Proxies []StreamProxy `json:"proxies"`
}

type CountryList struct {
	Name      string   `json:"name"`
	Mode      string   `json:"mode"`
	Countries []string `json:"countries"`
	UsedBy    []string `json:"used_by"`
}

type Countries struct {
	Ready    bool          `json:"geoip_ready"`
	Database string        `json:"database,omitempty"`
	Lists    []CountryList `json:"lists"`
}

type AccessList struct {
	Name   string   `json:"name"`
	Users  []string `json:"users"`
	UsedBy []string `json:"used_by"`
}

type ErrorPages struct {
	Name      string `json:"name"`
	Directory string `json:"directory"`
	Codes     []int  `json:"codes"`
	Template  string `json:"template,omitempty"`
}

type Cert struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	NotAfter  time.Time `json:"not_after"`
	Remaining string    `json:"remaining"`
	Names     []string  `json:"names"`
	Issuer    string    `json:"issuer"`
	KeyType   string    `json:"key_type"`
	KeyOK     bool      `json:"key_matches"`
	Error     string    `json:"error,omitempty"`
	Source    string    `json:"source"`
	Path      string    `json:"path"`

	Subject     string    `json:"subject"`
	NotBefore   time.Time `json:"not_before"`
	Fingerprint string    `json:"fingerprint"`
	KeyPath     string    `json:"key_path"`
	RenewedBy   string    `json:"renewed_by"`
	Chain       string    `json:"chain"` // "ok", or why verification failed
}

type Finding struct {
	Severity string `json:"severity"`
	Target   string `json:"target"`
	Message  string `json:"message"`
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func IPLists(s *app.Services) ([]IPList, error) {
	lists, err := s.IPLists.Store.List()
	if err != nil {
		return nil, err
	}
	out := []IPList{}
	for _, l := range lists {
		users, _ := s.IPLists.UsedBy(l.Name)
		out = append(out, IPList{l.Name, string(l.Mode), nonNil(l.Entries), nonNil(users)})
	}
	return out, nil
}

func RateLimits(s *app.Services) ([]RateLimit, error) {
	limits, err := s.RateLimits.List()
	if err != nil {
		return nil, err
	}
	out := []RateLimit{}
	for _, l := range limits {
		users, _ := s.RateLimits.UsedBy(l.Name)
		out = append(out, RateLimit{l.Name, l.Rate, l.Per, l.Burst, l.NoDelay, l.Conn, l.Describe(), nonNil(users)})
	}
	return out, nil
}

func Upstreams(s *app.Services) ([]Group, error) {
	groups, err := s.Upstreams.List()
	if err != nil {
		return nil, err
	}
	out := []Group{}
	for _, g := range groups {
		users, _ := s.Upstreams.UsedBy(g.Name)
		out = append(out, Group{g.Name, g.Method, upstreams.FormatServers(g.Servers), g.MaxFails, g.FailTimeout, nonNil(users)})
	}
	return out, nil
}

func StreamProxies(s *app.Services) (Streams, error) {
	proxies, err := s.Streams.List()
	if err != nil {
		return Streams{}, err
	}
	ready, why := s.Streams.Ready()
	out := Streams{Ready: ready, Setup: why, Proxies: []StreamProxy{}}
	for _, p := range proxies {
		out.Proxies = append(out.Proxies, StreamProxy{p.Name, p.Protocol(), p.Port, p.Upstream, p.IPListName, p.Enabled})
	}
	return out, nil
}

func CountryLists(s *app.Services) (Countries, error) {
	ready, db := s.GeoBlock.Status()
	lists, err := s.GeoBlock.List()
	if err != nil {
		return Countries{}, err
	}
	out := Countries{Ready: ready, Database: db, Lists: []CountryList{}}
	for _, l := range lists {
		users, _ := s.GeoBlock.UsedBy(l.Name)
		out.Lists = append(out.Lists, CountryList{l.Name, string(l.Mode), nonNil(l.Countries), nonNil(users)})
	}
	return out, nil
}

// AccessLists lists names and user names only; password hashes stay in the
// htpasswd files.
func AccessLists(s *app.Services) ([]AccessList, error) {
	lists, err := s.AccessLists.List()
	if err != nil {
		return nil, err
	}
	// Which hosts (and locations) use each list, like the TUI's "View Hosts Using This List".
	used := map[string][]string{}
	if s.Manager != nil {
		if hs, err := s.Manager.ListHosts(); err == nil {
			for _, h := range hs {
				if h.AccessListName != "" {
					used[h.AccessListName] = append(used[h.AccessListName], h.ServerName)
				}
				for _, loc := range h.Locations {
					if loc.AccessListName != "" {
						used[loc.AccessListName] = append(used[loc.AccessListName], h.ServerName+" "+loc.Path)
					}
				}
			}
		}
	}
	out := []AccessList{}
	for _, l := range lists {
		out = append(out, AccessList{l.Name, nonNil(l.Users), nonNil(used[l.Name])})
	}
	return out, nil
}

func ErrorPageSets(s *app.Services) ([]ErrorPages, error) {
	snippets, err := s.ErrorPages.Store.List()
	if err != nil {
		return nil, err
	}
	out := []ErrorPages{}
	for _, sn := range snippets {
		out = append(out, ErrorPages{sn.Name, sn.Directory, sn.Codes, sn.Template})
	}
	return out, nil
}

// Certs lists certificates. It never reads or returns a private key.
func Certs(s *app.Services) ([]Cert, error) {
	certs, err := certificates.Scan(s.Config.Certificates.Directory)
	if err != nil {
		return nil, err
	}
	if dir := s.Config.Certificates.LetsEncryptDir; dir != "" {
		certs = append(certs, certificates.ScanCertbot(dir)...)
	}
	out := []Cert{}
	for _, c := range certs {
		out = append(out, Cert{
			Name: c.Domain, Status: string(c.Status), NotAfter: c.NotAfter, Remaining: c.RemainingHuman(),
			Names: nonNil(c.SANs), Issuer: c.Issuer, KeyType: string(c.KeyType), KeyOK: c.KeyMatches,
			Error: c.ParseError, Source: c.Source, Path: c.CertPath,
			Subject: c.Subject, NotBefore: c.NotBefore, Fingerprint: c.Fingerprint, KeyPath: c.KeyPath,
			RenewedBy: renewedBy(c), Chain: chainState(c),
		})
	}
	return out, nil
}

func Findings(fs []lint.Finding) []Finding {
	out := []Finding{}
	for _, f := range fs {
		out = append(out, Finding{strings.ToLower(f.Severity.String()), f.Target, f.Message})
	}
	return out
}

func renewedBy(c certificates.Certificate) string {
	if c.Source != certificates.SourceCertbot {
		return "GoNix (certbot + Cloudflare DNS-01)"
	}
	l, ok := certificates.CertbotLineage(c.CertPath)
	if !ok {
		return "certbot"
	}
	auth := l.Authenticator
	if auth == "" {
		auth = "unknown"
	}
	return "certbot (authenticator: " + auth + ")"
}

func chainState(c certificates.Certificate) string {
	if c.ParseError != "" {
		return "unknown"
	}
	if err := certificates.VerifyChain(c.CertPath); err != nil {
		return err.Error()
	}
	return "ok"
}
