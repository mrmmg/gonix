package webpanel

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type spec struct {
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

func loadSpec(t *testing.T) spec {
	t.Helper()
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var s spec
	if err := yaml.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// The router and the spec list the same routes: a route nobody documented,
// or a documented route nobody serves, fails here.
func TestRouterAndSpecListTheSameRoutes(t *testing.T) {
	s := loadSpec(t)
	want := map[string]bool{}
	for p, ops := range s.Paths {
		for m := range ops {
			want[strings.ToUpper(m)+" /api/v1"+p] = true
		}
	}
	got := map[string]bool{
		"POST /api/v1/auth/login": true, "POST /api/v1/auth/logout": true,
		"GET /api/v1/auth/me": true, "POST /api/v1/auth/password": true,
	}
	e := newEnv(t, nil)
	for _, r := range e.s.apiRoutes() {
		got[r.pattern] = true
	}
	var diff []string
	for k := range want {
		if !got[k] {
			diff = append(diff, "in the spec, not served: "+k)
		}
	}
	for k := range got {
		if !want[k] {
			diff = append(diff, "served, not in the spec: "+k)
		}
	}
	sort.Strings(diff)
	if len(diff) > 0 {
		t.Fatal(strings.Join(diff, "\n"))
	}
}

// check validates v against an OpenAPI schema (the subset the spec uses).
// Unknown properties are errors too, so the spec stays complete.
func (s spec) check(schema any, v any, path string) error {
	m, _ := schema.(map[string]any)
	if r, ok := m["$ref"].(string); ok {
		return s.check(s.Components.Schemas[strings.TrimPrefix(r, "#/components/schemas/")], v, path)
	}
	if enum, ok := m["enum"].([]any); ok {
		for _, e := range enum {
			if e == v {
				return nil
			}
		}
		return fmt.Errorf("%s: %v is not one of %v", path, v, enum)
	}
	switch m["type"] {
	case "string":
		if _, ok := v.(string); !ok {
			return fmt.Errorf("%s: want a string, got %T", path, v)
		}
	case "integer", "number":
		if _, ok := v.(float64); !ok {
			return fmt.Errorf("%s: want a number, got %T", path, v)
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%s: want a boolean, got %T", path, v)
		}
	case "array":
		a, ok := v.([]any)
		if !ok {
			return fmt.Errorf("%s: want an array, got %T (null?)", path, v)
		}
		for i, x := range a {
			if err := s.check(m["items"], x, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	case "object":
		o, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: want an object, got %T", path, v)
		}
		props, _ := m["properties"].(map[string]any)
		if props == nil {
			return nil // a free-form object
		}
		if req, ok := m["required"].([]any); ok {
			for _, r := range req {
				if _, has := o[r.(string)]; !has {
					return fmt.Errorf("%s: missing %q", path, r)
				}
			}
		}
		for k, x := range o {
			p, known := props[k]
			if !known {
				return fmt.Errorf("%s: %q is not in the spec", path, k)
			}
			if err := s.check(p, x, path+"."+k); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("%s: the spec has no type", path)
	}
	return nil
}

// Every GET answer matches its schema, with real data in every list.
func TestResponsesMatchTheSpec(t *testing.T) {
	e, b := apiEnv(t)
	addHost(t, b, "example.com")
	tok := e.loginOK("alice", opts{})
	s := loadSpec(t)
	for _, r := range e.s.readRoutes() {
		pattern := strings.TrimPrefix(r.pattern, "GET ")
		if strings.HasSuffix(pattern, "/logs/stream") || strings.Contains(pattern, "{hash}") {
			continue
		}
		path := strings.ReplaceAll(pattern, "{name}", "example.com")
		w := e.do("GET", path, nil, opts{cookie: tok})
		if w.Code != 200 {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
			continue
		}
		var body any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		op := s.Paths[strings.TrimPrefix(pattern, "/api/v1")]["get"].(map[string]any)
		schema := op["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"]
		if err := s.check(schema, body, path); err != nil {
			t.Errorf("%v\n%s", err, w.Body)
		}
	}
}

// A schema that is wrong must fail the check: the validator is not a rubber stamp.
func TestContractCheckCatchesDrift(t *testing.T) {
	s := loadSpec(t)
	ref := map[string]any{"$ref": "#/components/schemas/Me"}
	good := map[string]any{"username": "a", "role": "admin", "expires_at": "x", "server_time": "x", "seconds_left": 1.0, "must_change_password": false, "two_factor": false}
	if err := s.check(ref, good, "me"); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(map[string]any){
		"missing":  func(m map[string]any) { delete(m, "role") },
		"extra":    func(m map[string]any) { m["token"] = "x" },
		"wrong":    func(m map[string]any) { m["seconds_left"] = "1" },
		"bad enum": func(m map[string]any) { m["role"] = "root" },
	} {
		m := map[string]any{}
		for k, v := range good {
			m[k] = v
		}
		mut(m)
		if s.check(ref, m, "me") == nil {
			t.Errorf("%s: drift not caught", name)
		}
	}
}
