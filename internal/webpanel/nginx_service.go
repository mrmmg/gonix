package webpanel

import (
	"context"
	"encoding/json"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/system"
)

// nginxProcesses adds what the terminal's Nginx Status screen shows about the
// running processes. Missing facts are left out, not guessed.
func nginxProcesses(out map[string]any) {
	info, err := system.FindProcesses("/proc")
	if err != nil || info.MasterPID <= 0 {
		return
	}
	out["master_pid"], out["workers"], out["processes"] = info.MasterPID, info.WorkerCount, info.TotalCount
	if mem, err := system.MemoryUsage("/proc", info.MasterPID); err == nil {
		out["memory_bytes"] = mem
	}
	if up, err := system.Uptime("/proc", info.MasterPID); err == nil {
		out["uptime_seconds"] = int64(up.Seconds())
	}
	if ports, _ := system.ListeningPorts("/proc", append([]int{info.MasterPID}, info.WorkerPIDs...)); len(ports) > 0 {
		out["ports"] = ports
	}
}

// nginxAction is Start, Stop, Restart, Reload and Test Configuration, as in
// the terminal. A restart or reload is refused when `nginx -t` fails, so a
// broken configuration never takes the site down.
func (s *Server) nginxAction(op string) writeFunc {
	done := map[string]string{"start": "Nginx started.", "stop": "Nginx stopped.", "restart": "Nginx restarted.",
		"reload": "Nginx reloaded.", "test": "Configuration test passed."}[op]
	return func(ctx context.Context, svc *app.Services, _ json.RawMessage) (string, error) {
		sys := svc.SystemSvc
		test := func() error {
			res, err := nginx.NewValidator(sys.BinaryPath).Test(ctx)
			if err != nil {
				return opFailed(err.Error())
			}
			if !res.OK {
				return opFailed("Configuration test failed:\n" + res.Output)
			}
			return nil
		}
		if op == "test" {
			if err := test(); err != nil {
				return "", err
			}
			return done, nil
		}
		if noteOnly(ctx, svc, op+" nginx") {
			return "", nil
		}
		var err error
		switch op {
		case "start":
			err = sys.Start(ctx)
		case "stop":
			err = sys.Stop(ctx)
		case "restart", "reload":
			if err = test(); err == nil {
				if op == "restart" {
					err = sys.Restart(ctx)
				} else {
					err = sys.Reload(ctx)
				}
			}
		}
		if err != nil {
			s.auditEvent(ctx, "nginx_"+op, "nginx", audit.ResultFailure, err)
			return "", opFailed(err.Error())
		}
		s.auditEvent(ctx, "nginx_"+op, "nginx", audit.ResultSuccess, nil)
		return done, nil
	}
}
