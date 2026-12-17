package app_test

import (
	"context"
	"testing"

	"github.com/mrmmg/gonix/internal/apptest"
	"github.com/mrmmg/gonix/internal/ratelimit"
	"github.com/mrmmg/gonix/internal/snippet"
)

func TestWithPlanRecordsAndDoesNotTouchTheOriginal(t *testing.T) {
	s := apptest.NewServices(t)
	plan := &snippet.Plan{}
	c := s.WithPlan(plan)
	if err := c.RateLimits.Create(context.Background(), ratelimit.Limit{Name: "api", Rate: 10, Per: "s"}); err != nil {
		t.Fatal(err)
	}
	if len(plan.Changes) == 0 {
		t.Fatal("nothing was recorded")
	}
	if l, _ := s.RateLimits.List(); len(l) != 0 {
		t.Fatalf("a dry run wrote: %v", l)
	}
	if s.Snippets.DryRun != nil || s.HostService.DryRun != nil || s.RateLimits.Writer.DryRun != nil {
		t.Fatal("the original services were switched to dry-run")
	}
	// a real write through the original still works
	if err := s.RateLimits.Create(context.Background(), ratelimit.Limit{Name: "api", Rate: 10, Per: "s"}); err != nil {
		t.Fatal(err)
	}
}
