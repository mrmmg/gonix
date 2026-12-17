// Package view holds the read-only JSON shapes of GoNix's data. The CLI's
// --json output and the web panel's API both build their answers here, so
// one thing never has two shapes.
package view

import (
	"strings"

	"github.com/mrmmg/gonix/internal/certificates"
	"github.com/mrmmg/gonix/internal/nginx"
)

type Proxy struct {
	Upstream       string `json:"upstream,omitempty"`
	Group          string `json:"group,omitempty"`
	WebSocket      bool   `json:"websocket"`
	ConnectTimeout string `json:"connect_timeout,omitempty"`
	ReadTimeout    string `json:"read_timeout,omitempty"`
	SendTimeout    string `json:"send_timeout,omitempty"`
	MaxBodySize    string `json:"max_body_size,omitempty"`
}

type Location struct {
	Path       string `json:"path"`
	Custom     string `json:"custom,omitempty"`
	Proxy      *Proxy `json:"proxy,omitempty"`
	AccessList string `json:"access_list,omitempty"`
	IPList     string `json:"ip_list,omitempty"`
	RateLimit  string `json:"rate_limit,omitempty"`
}

type Host struct {
	Name        string     `json:"name"`
	File        string     `json:"file"`
	Aliases     []string   `json:"aliases,omitempty"`
	Managed     bool       `json:"managed"`
	Enabled     bool       `json:"enabled"`
	Mode        string     `json:"mode,omitempty"`
	Root        string     `json:"root,omitempty"`
	Redirect    *Redirect  `json:"redirect,omitempty"`
	SSL         *SSL       `json:"ssl,omitempty"`
	Locations   []Location `json:"locations,omitempty"`
	AccessList  string     `json:"access_list,omitempty"`
	IPList      string     `json:"ip_list,omitempty"`
	SatisfyAny  bool       `json:"satisfy_any,omitempty"`
	RateLimit   string     `json:"rate_limit,omitempty"`
	CountryList string     `json:"country_list,omitempty"`
	ErrorPages  string     `json:"error_pages,omitempty"`
	Presets     []string   `json:"presets,omitempty"`
	Maintenance bool       `json:"maintenance"`
	AccessLog   bool       `json:"access_log"`
	ErrorLog    bool       `json:"error_log"`
	Broken      bool       `json:"broken_symlink,omitempty"`
	Adopted     bool       `json:"adopted,omitempty"`
	AdoptError  string     `json:"adopt_error,omitempty"`
	Certbot     *Certbot   `json:"certbot,omitempty"`
}

type Redirect struct {
	Target       string `json:"target"`
	Code         int    `json:"code"`
	PreservePath bool   `json:"preserve_path"`
}

type SSL struct {
	Certificate string `json:"certificate"`
	Key         string `json:"key"`
	HTTP2       bool   `json:"http2"`
	HTTP3       bool   `json:"http3"`
	ForceHTTPS  bool   `json:"force_https"`
}

type Certbot struct {
	Name          string   `json:"name"`
	RenewalFile   string   `json:"renewal_file"`
	Authenticator string   `json:"authenticator,omitempty"`
	Installer     string   `json:"installer,omitempty"`
	Notes         []string `json:"notes,omitempty"`
}

func ToCertbot(certPath string) *Certbot {
	if certPath == "" {
		return nil
	}
	l, ok := certificates.CertbotLineage(certPath)
	if !ok {
		return nil
	}
	return &Certbot{l.Name, l.RenewalFile, l.Authenticator, l.Installer, l.Notes()}
}

func ToHost(h nginx.ListedHost) Host {
	j := Host{Name: h.ServerName, File: h.FileName, Aliases: h.ServerAlias, Managed: h.Managed, Enabled: h.Enabled, Broken: h.BrokenSymlink,
		Adopted: h.Adopted != nil, AdoptError: h.AdoptError}
	if !h.Managed {
		return j
	}
	j.Mode, j.AccessList, j.IPList, j.SatisfyAny = string(h.Mode), h.AccessListName, h.IPListName, h.SatisfyAny
	j.RateLimit, j.CountryList, j.ErrorPages, j.Presets = h.RateLimit, h.CountryList, h.ErrorPagesSnippet, h.Presets
	j.Maintenance, j.AccessLog, j.ErrorLog = h.Maintenance, h.AccessLog, h.ErrorLog
	switch h.Mode {
	case nginx.ModeStatic:
		j.Root = h.Root
	case nginx.ModeRedirect:
		j.Redirect = &Redirect{h.Redirect.Target, h.Redirect.Code, h.Redirect.PreservePath}
	}
	if h.SSL.Enabled {
		j.SSL = &SSL{h.SSL.CertFile, h.SSL.KeyFile, h.SSL.HTTP2, h.SSL.HTTP3, h.SSL.ForceHTTPS}
		j.Certbot = ToCertbot(h.SSL.CertFile)
	}
	for _, l := range h.Locations {
		lj := Location{Path: l.Path, AccessList: l.AccessListName, IPList: l.IPListName, RateLimit: l.RateLimit}
		if l.IsCustom {
			lj.Custom = strings.TrimSpace(l.CustomConfig)
		} else if p := l.Proxy; p != nil {
			lj.Proxy = &Proxy{Group: p.UpstreamGroup, WebSocket: p.WebSocket, ConnectTimeout: p.ConnectTimeout,
				ReadTimeout: p.ReadTimeout, SendTimeout: p.SendTimeout, MaxBodySize: p.MaxBodySize}
			if p.UpstreamGroup == "" {
				lj.Proxy.Upstream = p.UpstreamURL()
			}
		}
		j.Locations = append(j.Locations, lj)
	}
	return j
}
