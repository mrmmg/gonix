package result

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestResult(t *testing.T) {
	r := Success("done", "careful").With("", "  ", "second")
	if !r.OK || r.Message != "done" || len(r.Warnings) != 2 {
		t.Fatalf("unexpected result %+v", r)
	}
	f := FromError(errors.New("boom"), "ok")
	if f.OK || f.Message != "boom" {
		t.Fatalf("unexpected failure %+v", f)
	}
	if !FromError(nil, "fine").OK {
		t.Fatal("nil error should succeed")
	}
	b, _ := json.Marshal(Success("x"))
	if string(b) != `{"ok":true,"message":"x"}` {
		t.Fatalf("json = %s", b)
	}
}
