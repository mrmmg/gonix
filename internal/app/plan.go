package app

import (
	"github.com/mrmmg/gonix/internal/snippet"
)

// WithPlan returns a copy of the services in which every write is recorded
// in plan instead of being made (a dry run). The copy shares the stores and
// the write lock with s, and changes nothing in s, so concurrent requests
// can each have their own plan.
//
// Services that never touch nginx (access lists, certificate actions) have
// no dry-run mode; callers record a note for them.
func (s *Services) WithPlan(plan *snippet.Plan) *Services {
	c := *s
	w := *s.Snippets
	w.DryRun = plan
	c.Snippets = &w

	hs := *s.HostService
	hs.DryRun = plan
	c.HostService = &hs

	ip := *s.IPLists
	ip.Writer = &w
	c.IPLists = &ip

	ri := *s.RealIP
	ri.Writer = &w
	c.RealIP = &ri

	ps := *s.Presets
	ps.Writer = &w
	c.Presets = &ps

	m := *s.Maintenance
	m.Hosts, m.Writer = &hs, &w
	c.Maintenance = &m

	up := *s.Upstreams
	up.Writer = &w
	c.Upstreams = &up

	st := *s.Streams
	st.Writer = &w
	c.Streams = &st

	gb := *s.GeoBlock
	gb.Writer = &w
	c.GeoBlock = &gb

	rl := *s.RateLimits
	rl.Writer = &w
	c.RateLimits = &rl
	return &c
}
