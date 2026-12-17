package webpanel

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/mrmmg/gonix/internal/app"
	"github.com/mrmmg/gonix/internal/lock"
	"github.com/mrmmg/gonix/internal/result"
	"github.com/mrmmg/gonix/internal/snippet"
	"github.com/mrmmg/gonix/internal/webvhost"
)

// userError is a mistake in what the person sent: answered 400 with the
// message, which says what to fix. Everything else a service returns is a
// server-side failure (nginx -t said no, a file could not be written): 422,
// with the service's own words, after it has already rolled back.
type userError string

func (e userError) Error() string { return string(e) }

func bad(msg string) error { return userError(msg) }

// opFailed is a failure of something that is not a configuration change
// (starting the lab's nginx, for example): answered 500, and nothing is said
// about a rollback.
type opFailed string

func (e opFailed) Error() string { return string(e) }

// rawBodies are the write routes that take a file, not JSON, and how large it
// may be. Everything else is limited to maxBody.
var rawBodies = map[string]int64{"POST " + api + "/import": importMax}

// writeFunc performs one change. It works on the services it is given, which
// are either the real ones or a copy that records a plan instead of writing,
// so a dry run and a real run run the same code.
type writeFunc func(ctx context.Context, s *app.Services, body json.RawMessage) (msg string, err error)

// writeRoute is a route that changes something. Every one goes through
// run(): the lock, the safety pipeline and the audit entry are in the
// services, and run adds the dry-run switch and the answer.
type writeRoute struct {
	pattern string // "POST /api/v1/..."
	action  string // audit action name, for the dry-run answer only
	f       writeFunc
}

// WriteAnswer is the body of every successful write.
type WriteAnswer struct {
	result.Result
	DryRun  bool                    `json:"dry_run,omitempty"`
	Changes []snippet.PlannedChange `json:"changes,omitempty"`
}

func (s *Server) writeHandler(wr writeRoute) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b := s.backend(w)
		if b == nil {
			return
		}
		var body json.RawMessage
		if limit, raw := rawBodies[wr.pattern]; raw {
			// A file upload, not JSON. The server-wide 16 KB cap is lifted for
			// exactly this route and replaced by its own.
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/gzip") {
				writeErr(w, http.StatusUnsupportedMediaType, "send the export file as application/gzip")
				return
			}
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
			if err != nil {
				writeErr(w, http.StatusRequestEntityTooLarge, "That file is too large.")
				return
			}
			body = data
		} else if r.ContentLength != 0 {
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				writeErr(w, http.StatusUnsupportedMediaType, "send JSON")
				return
			}
			dec := json.NewDecoder(r.Body)
			if err := dec.Decode(&body); err != nil {
				writeErr(w, http.StatusBadRequest, "bad request")
				return
			}
		}
		// Path values reach the function through the context.
		ctx := r.Context()
		for _, k := range []string{"name", "user", "hash"} {
			if v := r.PathValue(k); v != "" {
				ctx = context.WithValue(ctx, pathKey(k), v)
			}
		}
		if r.URL.Query().Get("overwrite") == "1" {
			ctx = context.WithValue(ctx, pathKey("overwrite"), "1")
		}
		dry := r.URL.Query().Get("dry_run") == "1"
		svc := b
		var plan *snippet.Plan
		if dry {
			plan = &snippet.Plan{}
			svc = b.WithPlan(plan)
		}
		msg, err := wr.f(ctx, svc, body)
		if ans, ok := answerWrite(w, msg, err, dry, plan); ok {
			writeJSON(w, http.StatusOK, ans)
		}
	}
}

// answerWrite turns what a write returned into the HTTP answer. On failure
// it writes the error itself and returns false; on success it returns the
// body for the caller to send (after adding its own fields).
func answerWrite(w http.ResponseWriter, msg string, err error, dry bool, plan *snippet.Plan) (WriteAnswer, bool) {
	switch {
	case err == nil:
	case errors.As(err, new(userError)):
		writeErr(w, http.StatusBadRequest, err.Error())
		return WriteAnswer{}, false
	case errors.Is(err, lock.ErrBusy):
		writeErr(w, http.StatusConflict, "Another change is in progress. Try again in a moment.")
		return WriteAnswer{}, false
	case errors.As(err, new(opFailed)):
		// Not a configuration change, so nothing was rolled back.
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "rolled_back": false})
		return WriteAnswer{}, false
	case errors.Is(err, webvhost.ErrProtected):
		writeErr(w, http.StatusForbidden, "This is the panel's own host; change it from the terminal.")
		return WriteAnswer{}, false
	default:
		// The service has already rolled back what it wrote.
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "rolled_back": true})
		return WriteAnswer{}, false
	}
	ans := WriteAnswer{Result: result.Success(msg)}
	if dry {
		ans.DryRun, ans.Changes = true, plan.Planned()
		ans.Message = "Nothing was changed. This is what would happen."
	}
	return ans, true
}

// decode reads the body of a write into v, rejecting unknown fields.
func decode(body json.RawMessage, v any) error {
	if len(body) == 0 {
		return bad("the request has no body")
	}
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return bad("the request is not valid")
	}
	return nil
}

// noteOnly records a dry-run note for a change whose service has no dry-run
// mode (it writes no nginx file), and reports whether the caller should stop.
func noteOnly(ctx context.Context, s *app.Services, note string) bool {
	if s.Snippets != nil && s.Snippets.DryRun != nil {
		s.Snippets.DryRun.RecordNote(note)
		return true
	}
	return false
}
