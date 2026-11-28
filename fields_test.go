package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/mozership/probe/sdk"
)

func manifests(t *testing.T) map[string]*sdk.Manifest {
	t.Helper()
	out := map[string]*sdk.Manifest{}
	for _, path := range []string{"action.yml", "e2e/action/action.yml"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m, err := sdk.ParseManifest(b)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		out[path] = m
	}
	return out
}

// TestManifestsDeclare checks that action.yml, and the one the e2e workflow
// uses, declare the params, the fields of res and the guard the action has,
// so that probe check and the guard of a run take it as it is.
func TestManifestsDeclare(t *testing.T) {
	server, _, _ := startServer(t, false)
	ret, err := (&Action{log: hclog.NewNullLogger()}).Run(map[string]any{"name": "example.test", "server": server})
	if err != nil {
		t.Fatal(err)
	}
	resFields := slices.Sorted(maps.Keys(res(t, ret)))

	for path, m := range manifests(t) {
		if want := sdk.ParamNames(Req{}); !slices.Equal(m.Params, want) {
			t.Errorf("%s declares params %v, want %v", path, m.Params, want)
		}
		if !slices.Equal(m.Res, resFields) {
			t.Errorf("%s declares res %v, want %v", path, m.Res, resFields)
		}
		if !slices.Equal(m.Guard, keeps) {
			t.Errorf("%s declares guard %v, want %v", path, m.Guard, keeps)
		}
	}
}

// TestChoicesAreTaken checks that every value action.yml declares for a key,
// in upper case too when it is taken in any case, is one normalize takes,
// so that probe check reports no value the action runs with.
func TestChoicesAreTaken(t *testing.T) {
	for path, m := range manifests(t) {
		for key, c := range m.Choices {
			if key != "protocol" {
				t.Fatalf("%s: a check of %s is missing", path, key)
			}
			for _, v := range c.Values {
				given := []string{v}
				if c.IgnoreCase {
					given = append(given, strings.ToUpper(v))
				}
				for _, g := range given {
					r := &Req{Name: "example.com", Protocol: g}
					if _, _, err := r.normalize(); err != nil {
						t.Errorf("%s: protocol %q: %v", path, g, err)
					}
				}
			}
		}
	}
}

func TestRequired(t *testing.T) {
	a := &Action{log: hclog.NewNullLogger()}
	if _, err := a.Run(map[string]any{"server": "127.0.0.1:1", "timeout": "1s"}); err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("Run() without name = %v, want an error naming it", err)
	}
}

func TestRunStepUnderAGuard(t *testing.T) {
	server, _, _ := startServer(t, false)
	a := &Action{log: hclog.NewNullLogger()}
	with := map[string]any{"name": "example.test", "server": server}

	if _, _, err := a.RunStep(sdk.Call{With: with, Guard: sdk.Guard{ReadOnly: true, AllowHosts: []string{server}}}); err != nil {
		t.Fatalf("RunStep() on an allowed server = %v", err)
	}
	_, _, err := a.RunStep(sdk.Call{With: with, Guard: sdk.Guard{AllowHosts: []string{"198.51.100.1"}}})
	if !sdk.IsRefused(err) {
		t.Fatalf("RunStep() on a server not allowed = %v, want a refusal", err)
	}
}
