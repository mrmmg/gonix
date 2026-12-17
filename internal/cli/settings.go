package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/mrmmg/gonix/internal/audit"
)

func init() {
	register(
		command{path: "settings show", summary: "Show the settings that can be changed here (update checks)", run: settingsShow},
		command{path: "settings set", args: "[--update-check=BOOL] [--restart-exporter=BOOL]",
			summary: "Change the update options in the configuration file", write: true, run: settingsSet},
	)
}

func settingsShow(e *env, args []string) error {
	if _, err := parseFlags(flag.NewFlagSet("settings show", flag.ContinueOnError), args); err != nil {
		return err
	}
	u := e.svc.UpdateSettings()
	return e.show(map[string]any{"update_check": u.Check, "restart_exporter": u.RestartExporter, "file": e.svc.ConfigPath}, func(w io.Writer) {
		fmt.Fprintf(w, "Check for updates:                    %s\n", switchWord(u.Check))
		fmt.Fprintf(w, "Restart the exporter after an update: %s\n", switchWord(u.RestartExporter))
		fmt.Fprintf(w, "Configuration file:                   %s\n", e.svc.ConfigPath)
	})
}

// switchWord names a switch's state.
func switchWord(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func settingsSet(e *env, args []string) error {
	fs := flag.NewFlagSet("settings set", flag.ContinueOnError)
	check := fs.Bool("update-check", false, "ask GitHub once a day whether a newer release exists")
	restart := fs.Bool("restart-exporter", false, "restart the monitoring exporter after an update")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if err := exactArgs(pos, 0); err != nil {
		return err
	}
	set := setFlags(fs)
	if !set["update-check"] && !set["restart-exporter"] {
		return usageErr("nothing to change: give --update-check and/or --restart-exporter")
	}
	u := e.svc.UpdateSettings()
	if set["update-check"] {
		u.Check = *check
	}
	if set["restart-exporter"] {
		u.RestartExporter = *restart
	}
	if e.DryRun {
		e.plan.RecordNote(fmt.Sprintf("set update.check=%v, update.restart_exporter=%v in %s", u.Check, u.RestartExporter, e.svc.ConfigPath))
		return e.printPlan()
	}
	if err := e.svc.SaveUpdateSettings(u); err != nil {
		return err
	}
	_ = e.svc.Audit.Log(audit.NewEntry(context.Background(), "settings_changed", fmt.Sprintf("update.check=%v restart_exporter=%v", u.Check, u.RestartExporter), audit.ResultSuccess, nil))
	return e.done("Saved to " + e.svc.ConfigPath + ".")
}
