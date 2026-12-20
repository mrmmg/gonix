package webpanel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/errorpages"
	"github.com/mrmmg/gonix/internal/geoblock"
	"github.com/mrmmg/gonix/internal/iplist"
	"github.com/mrmmg/gonix/internal/ratelimit"
	"github.com/mrmmg/gonix/internal/realip"
	"github.com/mrmmg/gonix/internal/streams"
	"github.com/mrmmg/gonix/internal/upstreams"
)

const api = "/api/v1"

// resourceRoutes are the writes of groups 6c to 6f: lists, limits, upstreams,
// streams, error pages. Each calls the same service method the CLI calls.
func (s *Server) resourceRoutes() []writeRoute {
	return []writeRoute{
		// 6c Access lists. Passwords are only ever in the request, never in an answer or the log.
		{"POST " + api + "/access-lists", "", accessListCreate},
		{"DELETE " + api + "/access-lists/{name}", "", accessListDelete},
		{"POST " + api + "/access-lists/{name}/users", "", accessListUser("add")},
		{"PUT " + api + "/access-lists/{name}/users/{user}", "", accessListUser("passwd")},
		{"DELETE " + api + "/access-lists/{name}/users/{user}", "", accessListUser("remove")},
		// 6c IP lists
		{"POST " + api + "/ip-lists", "", ipListSave(true)},
		{"PUT " + api + "/ip-lists/{name}", "", ipListSave(false)},
		{"DELETE " + api + "/ip-lists/{name}", "", ipListDelete},
		// 6d Country blocking, real client IP
		{"POST " + api + "/country-lists/setup", "", countrySetup},
		{"POST " + api + "/country-lists", "", countrySave(true)},
		{"PUT " + api + "/country-lists/{name}", "", countrySave(false)},
		{"DELETE " + api + "/country-lists/{name}", "", countryDelete},
		{"PUT " + api + "/real-ip", "", realIPSave},
		{"DELETE " + api + "/real-ip", "", realIPDisable},
		// 6e Rate limits, upstream groups
		{"POST " + api + "/rate-limits", "", rateLimitSave(true)},
		{"PUT " + api + "/rate-limits/{name}", "", rateLimitSave(false)},
		{"DELETE " + api + "/rate-limits/{name}", "", rateLimitDelete},
		{"POST " + api + "/upstreams", "", upstreamSave(true)},
		{"PUT " + api + "/upstreams/{name}", "", upstreamSave(false)},
		{"DELETE " + api + "/upstreams/{name}", "", upstreamDelete},
		// 6f Stream proxies, error pages
		{"POST " + api + "/streams/setup", "", streamSetup},
		{"POST " + api + "/streams", "", streamSave(true)},
		{"PUT " + api + "/streams/{name}", "", streamSave(false)},
		{"POST " + api + "/streams/{name}/enable", "", streamEnable(true)},
		{"POST " + api + "/streams/{name}/disable", "", streamEnable(false)},
		{"DELETE " + api + "/streams/{name}", "", streamDelete},
		{"POST " + api + "/error-pages", "", errorPagesSave(true)},
		{"PUT " + api + "/error-pages/{name}", "", errorPagesSave(false)},
		{"DELETE " + api + "/error-pages/{name}", "", errorPagesDelete},
	}
}

// A writeFunc gets the route's path values through the context.
type pathKey string

func pv(ctx context.Context, k string) string { v, _ := ctx.Value(pathKey(k)).(string); return v }

// --- 6c access lists ---

func accessListCreate(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	if in.Name == "" {
		return "", bad("give the list a name")
	}
	if noteOnly(ctx, s, "create access list "+in.Name) {
		return "", nil
	}
	if err := s.AccessLists.Create(ctx, in.Name); err != nil {
		return "", asUser(err)
	}
	return "Access list " + in.Name + " created.", nil
}

func accessListDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if noteOnly(ctx, s, "delete access list "+name) {
		return "", nil
	}
	if err := s.AccessLists.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Access list " + name + " deleted.", nil
}

func accessListUser(op string) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		list := pv(ctx, "name")
		user := pv(ctx, "user")
		var in struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if op != "remove" {
			if err := decode(body, &in); err != nil {
				return "", err
			}
			if op == "add" {
				user = in.Username
			}
			if len(in.Password) < 4 {
				return "", bad("the password must be at least 4 characters")
			}
		}
		if user == "" {
			return "", bad("give a user name")
		}
		if noteOnly(ctx, s, fmt.Sprintf("%s user %s on access list %s", op, user, list)) {
			return "", nil
		}
		var err error
		var msg string
		switch op {
		case "add":
			err = s.AccessLists.AddUser(ctx, list, user, in.Password)
			msg = fmt.Sprintf("User %s added to %s.", user, list)
		case "passwd":
			err = s.AccessLists.SetPassword(ctx, list, user, in.Password)
			msg = fmt.Sprintf("Password of %s changed.", user)
		default:
			err = s.AccessLists.RemoveUser(ctx, list, user)
			msg = fmt.Sprintf("User %s removed from %s.", user, list)
		}
		if err != nil {
			return "", asUser(err)
		}
		return msg, nil
	}
}

// asUser marks the errors a service returns for input it refuses (a name
// that exists, a value out of range) as the person's mistake. nginx -t and
// file errors stay server-side: they carry the output the person must read.
func asUser(err error) error {
	if err == nil {
		return nil
	}
	m := err.Error()
	for _, k := range []string{"already exists", "does not exist", "is still used", "may only contain", "must be", "not a valid", "is not valid", "invalid", "is not in the list", "last entry", "cannot be empty", "must not be empty", "at least", "set up GeoIP", "no such"} {
		if strings.Contains(m, k) {
			return bad(m)
		}
	}
	return err
}

// --- 6c IP lists ---

func ipListSave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name    string   `json:"name"`
			Mode    string   `json:"mode"`
			Entries []string `json:"entries"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		entries, err := iplist.ParseEntries(strings.Join(in.Entries, " "))
		if err != nil {
			return "", bad(err.Error())
		}
		l := iplist.List{Name: in.Name, Mode: iplist.Mode(in.Mode), Entries: entries}
		if err := l.Validate(); err != nil {
			return "", bad(err.Error())
		}
		if create {
			err = s.IPLists.Create(ctx, l)
		} else {
			err = s.IPLists.Update(ctx, l)
		}
		if err != nil {
			return "", asUser(err)
		}
		return "IP list " + l.Name + " saved.", nil
	}
}

func ipListDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if err := s.IPLists.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "IP list " + name + " deleted.", nil
}

// --- 6d country lists, real client IP ---

func countrySetup(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	if err := s.GeoBlock.SetUp(ctx); err != nil {
		return "", asUser(err)
	}
	return "GeoIP lookups are set up.", nil
}

func countrySave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name      string   `json:"name"`
			Mode      string   `json:"mode"`
			Countries []string `json:"countries"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		codes, err := geoblock.ParseCountries(strings.Join(in.Countries, " "))
		if err != nil {
			return "", bad(err.Error())
		}
		l := geoblock.List{Name: in.Name, Mode: geoblock.Mode(in.Mode), Countries: codes}
		if err := l.Validate(); err != nil {
			return "", bad(err.Error())
		}
		if err := s.GeoBlock.Save(ctx, l, create); err != nil {
			return "", asUser(err)
		}
		return "Country list " + l.Name + " saved.", nil
	}
}

func countryDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if err := s.GeoBlock.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Country list " + name + " deleted.", nil
}

func realIPSave(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
	var in struct {
		Cloudflare bool     `json:"cloudflare"`
		Header     string   `json:"header"`
		Proxies    []string `json:"proxies"`
	}
	if err := decode(body, &in); err != nil {
		return "", err
	}
	set := realip.Settings{Cloudflare: in.Cloudflare, Header: in.Header, Proxies: in.Proxies}
	if err := set.Validate(); err != nil {
		return "", bad(err.Error())
	}
	if err := s.RealIP.Save(ctx, set); err != nil {
		return "", asUser(err)
	}
	return "Real client IP handling saved.", nil
}

func realIPDisable(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	if err := s.RealIP.Disable(ctx); err != nil {
		return "", asUser(err)
	}
	return "Real client IP handling is off.", nil
}

// --- 6e rate limits, upstream groups ---

func rateLimitSave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name    string `json:"name"`
			Rate    int    `json:"rate"`
			Per     string `json:"per"`
			Burst   int    `json:"burst"`
			NoDelay bool   `json:"no_delay"`
			Conn    int    `json:"conn"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		l := ratelimit.Limit{Name: in.Name, Rate: in.Rate, Per: in.Per, Burst: in.Burst, NoDelay: in.NoDelay, Conn: in.Conn}
		if err := l.Validate(); err != nil {
			return "", bad(err.Error())
		}
		var err error
		if create {
			err = s.RateLimits.Create(ctx, l)
		} else {
			err = s.RateLimits.Update(ctx, l)
		}
		if err != nil {
			return "", asUser(err)
		}
		return "Rate limit " + l.Name + " saved.", nil
	}
}

func rateLimitDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if err := s.RateLimits.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Rate limit " + name + " deleted.", nil
}

func upstreamSave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name        string `json:"name"`
			Method      string `json:"method"`
			Servers     string `json:"servers"`
			MaxFails    int    `json:"max_fails"`
			FailTimeout string `json:"fail_timeout"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		servers, err := upstreams.ParseServers(in.Servers)
		if err != nil {
			return "", bad(err.Error())
		}
		if in.Method == "" {
			in.Method = upstreams.RoundRobin
		}
		g := upstreams.Group{Name: in.Name, Method: in.Method, Servers: servers, MaxFails: in.MaxFails, FailTimeout: in.FailTimeout}
		if err := g.Validate(); err != nil {
			return "", bad(err.Error())
		}
		if create {
			err = s.Upstreams.Create(ctx, g)
		} else {
			err = s.Upstreams.Update(ctx, g)
		}
		if err != nil {
			return "", asUser(err)
		}
		return "Upstream group " + g.Name + " saved.", nil
	}
}

func upstreamDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if err := s.Upstreams.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Upstream group " + name + " deleted.", nil
}

// --- 6f streams, error pages ---

func streamSetup(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	if err := s.Streams.SetUp(ctx); err != nil {
		return "", asUser(err)
	}
	return "Stream support is set up.", nil
}

func streamSave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name           string `json:"name"`
			Port           int    `json:"port"`
			UDP            bool   `json:"udp"`
			Backend        string `json:"backend"`
			ConnectTimeout string `json:"connect_timeout"`
			Timeout        string `json:"timeout"`
			IPList         string `json:"ip_list"`
			Enabled        *bool  `json:"enabled"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		enabled := true
		if in.Enabled != nil {
			enabled = *in.Enabled
		}
		p := streams.Proxy{Name: in.Name, Port: in.Port, UDP: in.UDP, Upstream: in.Backend, ConnectTimeout: in.ConnectTimeout,
			Timeout: in.Timeout, IPListName: in.IPList, Enabled: enabled}
		if err := p.Validate(); err != nil {
			return "", bad(err.Error())
		}
		if in.IPList != "" && !s.IPLists.Store.Exists(in.IPList) {
			return "", bad(fmt.Sprintf("IP list %q does not exist", in.IPList))
		}
		if err := s.Streams.Save(ctx, p, create); err != nil {
			return "", asUser(err)
		}
		return "Stream proxy " + p.Name + " saved.", nil
	}
}

func streamEnable(on bool) writeFunc {
	return func(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
		name := pv(ctx, "name")
		if err := s.Streams.SetEnabled(ctx, name, on); err != nil {
			return "", asUser(err)
		}
		if on {
			return "Stream proxy " + name + " enabled.", nil
		}
		return "Stream proxy " + name + " disabled.", nil
	}
}

func streamDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if err := s.Streams.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Stream proxy " + name + " deleted.", nil
}

func errorPagesSave(create bool) writeFunc {
	return func(ctx context.Context, s *app.Services, body json.RawMessage) (string, error) {
		var in struct {
			Name        string `json:"name"`
			Directory   string `json:"directory"`
			Codes       string `json:"codes"`
			Template    string `json:"template"`
			Placeholder string `json:"placeholder"`
		}
		if err := decode(body, &in); err != nil {
			return "", err
		}
		if !create {
			in.Name = pv(ctx, "name")
		}
		codes, err := errorpages.ParseCodes(in.Codes)
		if err != nil {
			return "", bad(err.Error())
		}
		sn := errorpages.Snippet{Name: in.Name, Directory: strings.TrimSuffix(in.Directory, "/"), Codes: codes}
		if in.Template != "" {
			sn.Template, sn.Placeholder = in.Template, in.Placeholder
			if sn.Placeholder == "" {
				sn.Placeholder = errorpages.DefaultPlaceholder
			}
		}
		if err := sn.Validate(); err != nil {
			return "", bad(err.Error())
		}
		if s.Snippets.DryRun != nil {
			content, err := s.ErrorPages.Store.Render(sn)
			if err != nil {
				return "", err
			}
			s.Snippets.DryRun.RecordFile(s.ErrorPages.Store.Path(sn.Name), &content)
			return "", nil
		}
		if create {
			err = s.ErrorPages.Create(ctx, sn)
		} else {
			err = s.ErrorPages.Update(ctx, sn)
		}
		if err != nil {
			return "", asUser(err)
		}
		return "Error pages " + sn.Name + " saved.", nil
	}
}

func errorPagesDelete(ctx context.Context, s *app.Services, _ json.RawMessage) (string, error) {
	name := pv(ctx, "name")
	if noteOnly(ctx, s, "delete error pages "+name) {
		return "", nil
	}
	if err := s.ErrorPages.Delete(ctx, name); err != nil {
		return "", asUser(err)
	}
	return "Error pages " + name + " deleted.", nil
}
