package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/mrmmg/gonix/internal/lab"
)

func init() {
	register(
		command{path: "lab status", summary: "Show the lab (a second, throw-away Nginx for trying GoNix)", run: labStatus},
		command{path: "lab setup", args: "[--dir D] [--http-port N] [--https-port N] [--include all|conf|multi] [--no-samples] [--yes]",
			summary: "Create (or reset) the lab and start its Nginx", run: labSetup},
		command{path: "lab start", summary: "Start the lab's Nginx", run: labPower(true)},
		command{path: "lab stop", summary: "Stop the lab's Nginx", run: labPower(false)},
		command{path: "lab add-host", args: "<scenario> [domain]", summary: "Add a hand-written test host (see 'lab status' for scenarios)", run: labAddHost},
		command{path: "lab remove", args: "--yes", summary: "Stop the lab and delete everything it created", run: labRemove},
	)
}

// newLab is replaced by tests.
var newLab = lab.New

// labGate refuses lab commands unless the lab was switched on, as the TUI does.
func labGate() error {
	if !lab.Enabled() {
		return fmt.Errorf("the lab is off; set %s=1 to use it", lab.EnvVar)
	}
	return nil
}

func labStatus(e *env, args []string) error {
	if _, err := parseFlags(flag.NewFlagSet("lab status", flag.ContinueOnError), args); err != nil {
		return err
	}
	if err := labGate(); err != nil {
		return err
	}
	st, err := newLab().Status(context.Background())
	if err != nil {
		return err
	}
	return e.show(map[string]any{"lab": st, "scenarios": labScenarios()}, func(w io.Writer) {
		if !st.Exists {
			fmt.Fprintln(w, "There is no lab yet. Create one with: gonix lab setup")
			return
		}
		state := "stopped"
		if st.Active {
			state = "running"
		}
		fmt.Fprintf(w, "%s · Nginx %s on %d/%d · %d test host(s)\n", st.Dir, state, st.HTTPPort, st.HTTPSPort, len(st.Hosts))
		for _, h := range st.Hosts {
			fmt.Fprintf(w, "  %s  (%s)\n", h.File, h.Scenario)
		}
		fmt.Fprintln(w, "\nScenarios for 'lab add-host':")
		for _, s := range labScenarios() {
			fmt.Fprintf(w, "  %-14s %s\n", s.ID, s.Title)
		}
	})
}

type labScenario struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	DefaultDomain string `json:"default_domain"`
	NeedsDomain   bool   `json:"needs_domain"`
	Adopt         string `json:"adopt"`
}

func labScenarios() []labScenario {
	out := make([]labScenario, 0, len(lab.Scenarios))
	for _, s := range lab.Scenarios {
		out = append(out, labScenario{s.ID, s.Title, s.DefaultDomain, s.NeedsDomain(), s.Adopt})
	}
	return out
}

func labSetup(e *env, args []string) error {
	fs := flag.NewFlagSet("lab setup", flag.ContinueOnError)
	dir := fs.String("dir", lab.DefaultDir, "the lab's directory (new or empty)")
	httpPort := fs.Int("http-port", lab.DefaultHTTPPort, "HTTP port of the lab's Nginx")
	httpsPort := fs.Int("https-port", lab.DefaultHTTPSPort, "HTTPS port of the lab's Nginx")
	include := fs.String("include", lab.IncludeAll, "how nginx.conf includes sites-enabled: all, conf or multi")
	noSamples := fs.Bool("no-samples", false, "do not add one test host of every kind")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 0); err != nil {
		return err
	}
	if err := labGate(); err != nil {
		return err
	}
	l := newLab()
	opts := lab.Options{Dir: *dir, HTTPPort: *httpPort, HTTPSPort: *httpsPort, Samples: !*noSamples, Include: *include}
	if err := opts.Validate(); err != nil {
		return usageErr("%v", err)
	}
	if st, err := l.Load(); err == nil && st != nil {
		if err := e.confirm("resetting the lab (everything in " + st.Dir + " is deleted)"); err != nil {
			return err
		}
	}
	st, err := l.Setup(context.Background(), opts)
	if err != nil {
		return err
	}
	return e.done(fmt.Sprintf("The lab is running in %s on ports %d/%d with %d test host(s).", st.Dir, st.HTTPPort, st.HTTPSPort, len(st.Hosts)))
}

func labPower(start bool) func(*env, []string) error {
	name := map[bool]string{true: "start", false: "stop"}[start]
	return func(e *env, args []string) error {
		pos, err := parseFlags(flag.NewFlagSet("lab "+name, flag.ContinueOnError), args)
		if err != nil {
			return err
		}
		if err := exactArgs(pos, 0); err != nil {
			return err
		}
		if err := labGate(); err != nil {
			return err
		}
		l := newLab()
		if st, err := l.Load(); err != nil || st == nil {
			return fmt.Errorf("there is no lab; create one with: gonix lab setup")
		}
		if start {
			err = l.Start(context.Background())
		} else {
			err = l.Stop(context.Background())
		}
		if err != nil {
			return err
		}
		return e.done("The lab's Nginx was " + map[bool]string{true: "started", false: "stopped"}[start] + ".")
	}
}

func labAddHost(e *env, args []string) error {
	pos, err := parseFlags(flag.NewFlagSet("lab add-host", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if len(pos) < 1 || len(pos) > 2 {
		return usageErr("expected a scenario and, for most of them, a domain")
	}
	if err := labGate(); err != nil {
		return err
	}
	sc, ok := lab.ScenarioByID(pos[0])
	if !ok {
		var ids []string
		for _, s := range lab.Scenarios {
			ids = append(ids, s.ID)
		}
		return usageErr("unknown scenario %q (use %s)", pos[0], strings.Join(ids, ", "))
	}
	domain := sc.DefaultDomain
	if len(pos) == 2 {
		domain = pos[1]
	}
	l := newLab()
	st, err := l.Load()
	if err != nil {
		return err
	}
	if st == nil {
		return fmt.Errorf("there is no lab; create one with: gonix lab setup")
	}
	h, err := l.AddHost(context.Background(), st, sc.ID, domain)
	if err != nil {
		return err
	}
	return e.done(fmt.Sprintf("Wrote and enabled %s (%s). When adopted: %s.", h.File, sc.Title, sc.Adopt))
}

func labRemove(e *env, args []string) error {
	pos, err := parseFlags(flag.NewFlagSet("lab remove", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 0); err != nil {
		return err
	}
	if err := labGate(); err != nil {
		return err
	}
	if err := e.confirm("removing the lab"); err != nil {
		return err
	}
	if err := newLab().Remove(context.Background()); err != nil {
		return err
	}
	return e.done("The lab was removed.")
}
