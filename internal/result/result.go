// Package result is the structured outcome of a service operation. The TUI
// prints it, the CLI turns it into --json, and the web panel sends it as
// JSON, so none of them has to parse text a service printed.
package result

import "strings"

// Result says what an operation did.
type Result struct {
	OK       bool     `json:"ok"`
	Message  string   `json:"message,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
	// Output is the raw `nginx -t` (or tool) output, when there is any.
	Output string `json:"output,omitempty"`
	// RolledBack is true when a failed change was undone.
	RolledBack bool `json:"rolled_back,omitempty"`
}

// Success returns an OK result.
func Success(msg string, warnings ...string) Result {
	return Result{OK: true, Message: msg, Warnings: warnings}
}

// Failure returns a failed result carrying err's text.
func Failure(err error) Result {
	return Result{Message: err.Error()}
}

// With returns r with extra warnings added (empty ones are dropped).
func (r Result) With(warnings ...string) Result {
	for _, w := range warnings {
		if strings.TrimSpace(w) != "" {
			r.Warnings = append(r.Warnings, w)
		}
	}
	return r
}

// FromError is Success(okMsg) when err is nil, else Failure(err).
func FromError(err error, okMsg string) Result {
	if err != nil {
		return Failure(err)
	}
	return Success(okMsg)
}
