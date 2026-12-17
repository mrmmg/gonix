package webpanel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/hostedit"
	"github.com/mrmmg/gonix/internal/hosts"
	"github.com/mrmmg/gonix/internal/iplist"
	"github.com/mrmmg/gonix/internal/nginx"
)

func (s *Server) hostRoutes() []writeRoute {
	return []writeRoute{
		{"POST " + api + "/hosts", "", hostCreate},
		{"PATCH " + api + "/hosts/{name}", "", hostUpdate},
		{"POST " + api + "/hosts/{name}/enable", "", hostToggle(true)},
		{"POST " + api + "/hosts/{name}/disable", "", hostToggle(false)},
		{"DELETE " + api + "/hosts/{name}", "", hostDelete},
		{"POST " + api + "/hosts/{name}/locations", "", locationAdd},
		{"DELETE " + api + "/hosts/{name}/locations", "", locationRemove},
		{"PUT " + api + "/hosts/{name}/maintenance", "", maintenanceSet},
	}
}

// findListed looks a host up by domain, file or alias, like the CLI.
func findListed(s *app.Services, name string) (nginx.ListedHost, error) {
	list, err := s.Manager.ListHosts()
	if err != nil {
		return nginx.ListedHost{}, err
	}
	for _, h := range list {
		if h.FileName == name || strings.EqualFold(h.ServerName, name) {
			return h, nil
		}
	}
	return nginx.ListedHost{}, bad(fmt.Sprintf("host %q not found", name))
}

// managed loads a host for editing; a hand-written one must be adopted first.
func managed(s *app.Services, name string) (nginx.ListedHost, nginx.Host, error) {
	lh, err := findListed(s, name)
	if err != nil {
		return lh, nginx.Host{}, err
	}
	if lh.AdoptError != "" {
		return lh, nginx.Host{}, bad("this host cannot be edited: " + lh.AdoptError)
	}
	if !lh.Managed {
		return lh, nginx.Host{}, bad("GoNix did not create this host. Adopt it from the terminal first: gonix adopt " + lh.ServerName)
	}
	h, err := s.Manager.GetHost(lh.FileName)
	return lh, h, err
}

func hostErr(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(hostedit.Error); ok {
		return bad(err.Error())
	}
	return asUser(err)
}

func hostCreate(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in hostedit.Request
	if err := decode(body, &in); err != nil {
		return "", err
	}
	h, err := hostedit.Create(s, in)
	if err != nil {
		return "", hostErr(err)
	}
	if len(h.Presets) > 0 {
		if err := s.Presets.Ensure(ctx, h.Presets); err != nil {
			return "", hostErr(err)
		}
	}
	if _, err := s.HostService.CreateHost(ctx, h); err != nil {
		return "", hostErr(err)
	}
	msg := "Host " + h.ServerName + " created"
	if !in.Disabled {
		if err := s.HostService.EnableHost(ctx, s.Manager.FileFor(h)); err != nil {
			return "", fmt.Errorf("host created but not enabled: %w", err)
		}
		msg += " and enabled"
	}
	return msg + ".", nil
}

func hostUpdate(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in hostedit.Request
	if err := decode(body, &in); err != nil {
		return "", err
	}
	_, h, err := managed(s, pv(ctx, "name"))
	if err != nil {
		return "", hostErr(err)
	}
	h, err = hostedit.Update(s, h, in)
	if err != nil {
		return "", hostErr(err)
	}
	if in.Presets != nil && len(h.Presets) > 0 {
		if err := s.Presets.Ensure(ctx, h.Presets); err != nil {
			return "", hostErr(err)
		}
	}
	if _, err := s.HostService.UpdateHost(ctx, h); err != nil {
		return "", hostErr(err)
	}
	return "Host " + h.ServerName + " updated.", nil
}

func hostToggle(enable bool) writeFunc {
	return func(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
		h, err := findListed(s, pv(ctx, "name"))
		if err != nil {
			return "", hostErr(err)
		}
		if enable {
			err = s.HostService.EnableHost(ctx, h.FileName)
		} else {
			err = s.HostService.DisableHost(ctx, h.FileName)
		}
		if err != nil {
			return "", hostErr(err)
		}
		if enable {
			return "Host " + h.ServerName + " enabled.", nil
		}
		return "Host " + h.ServerName + " disabled.", nil
	}
}

func hostDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	h, err := findListed(s, pv(ctx, "name"))
	if err != nil {
		return "", hostErr(err)
	}
	if err := s.HostService.DeleteHost(ctx, h.FileName); err != nil {
		return "", hostErr(err)
	}
	return "Host " + h.ServerName + " deleted. A backup was kept.", nil
}

func locationAdd(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Path      string `json:"path"`
		Upstream  string `json:"upstream"`
		Group     string `json:"group"`
		WebSocket bool   `json:"websocket"`
		IPList    string `json:"ip_list"`
		RateLimit string `json:"rate_limit"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	if (in.Upstream == "") == (in.Group == "") {
		return "", bad("give exactly one of an upstream address or an upstream group")
	}
	if err := hosts.ValidatePath(in.Path); err != nil {
		return "", bad(err.Error())
	}
	_, h, err := managed(s, pv(ctx, "name"))
	if err != nil {
		return "", hostErr(err)
	}
	for _, l := range h.Locations {
		if l.Path == in.Path {
			return "", bad(fmt.Sprintf("%s already has a location %s", h.ServerName, in.Path))
		}
	}
	p := &nginx.ProxyConfig{UpstreamScheme: "http", HTTPVersion: "1.1", WebSocket: in.WebSocket, BufferingEnabled: true, ForwardHost: true, ForwardFor: true, ForwardProto: true}
	if in.Group != "" {
		if !s.Upstreams.Exists(in.Group) {
			return "", bad(fmt.Sprintf("upstream group %q does not exist", in.Group))
		}
		p.UpstreamGroup = in.Group
	} else {
		scheme, host, port, err := hostedit.ParseUpstream(in.Upstream)
		if err != nil {
			return "", hostErr(err)
		}
		p.UpstreamScheme, p.UpstreamHost, p.UpstreamPort = scheme, host, port
	}
	loc := nginx.Location{Path: in.Path, Proxy: p}
	if in.IPList != "" {
		if !s.IPLists.Store.Exists(in.IPList) {
			return "", bad(fmt.Sprintf("IP list %q does not exist", in.IPList))
		}
		loc.IPListName = in.IPList
	}
	if in.RateLimit != "" {
		if !s.RateLimits.Exists(in.RateLimit) {
			return "", bad(fmt.Sprintf("rate limit %q does not exist", in.RateLimit))
		}
		loc.RateLimit = in.RateLimit
	}
	h.Locations = append(h.Locations, loc)
	if _, err := s.HostService.UpdateHost(ctx, h); err != nil {
		return "", hostErr(err)
	}
	return "Location " + in.Path + " added.", nil
}

func locationRemove(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Path string `json:"path"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	_, h, err := managed(s, pv(ctx, "name"))
	if err != nil {
		return "", hostErr(err)
	}
	var kept []nginx.Location
	for _, l := range h.Locations {
		if l.Path != in.Path {
			kept = append(kept, l)
		}
	}
	if len(kept) == len(h.Locations) {
		return "", bad(fmt.Sprintf("%s has no location %s", h.ServerName, in.Path))
	}
	h.Locations = kept
	if _, err := s.HostService.UpdateHost(ctx, h); err != nil {
		return "", hostErr(err)
	}
	return "Location " + in.Path + " removed.", nil
}

func maintenanceSet(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		On     bool     `json:"on"`
		Bypass []string `json:"bypass"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	lh, _, err := managed(s, pv(ctx, "name"))
	if err != nil {
		return "", hostErr(err)
	}
	if !in.On {
		if err := s.Maintenance.Disable(ctx, lh.FileName); err != nil {
			return "", hostErr(err)
		}
		return "Maintenance mode is off.", nil
	}
	var bypass []string
	if len(in.Bypass) > 0 {
		if bypass, err = iplist.ParseEntries(strings.Join(in.Bypass, " ")); err != nil {
			return "", bad(err.Error())
		}
	}
	if err := s.Maintenance.Enable(ctx, lh.FileName, bypass); err != nil {
		return "", hostErr(err)
	}
	return "Maintenance mode is on.", nil
}
