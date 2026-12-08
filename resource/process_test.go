package resource

import (
	"context"
	"testing"

	"github.com/goss-org/goss/system"
	"github.com/goss-org/goss/util"
	"go.yaml.in/yaml/v3"
)

// fakeSysProcess is a minimal system.Process implementation used to drive
// Process.Validate without reading the real process table.
type fakeSysProcess struct {
	running bool
	users   []string
}

func (f *fakeSysProcess) Executable() string       { return "app" }
func (f *fakeSysProcess) Exists() (bool, error)    { return f.running, nil }
func (f *fakeSysProcess) Running() (bool, error)   { return f.running, nil }
func (f *fakeSysProcess) Pids() ([]int, error)     { return []int{42}, nil }
func (f *fakeSysProcess) Users() ([]string, error) { return f.users, nil }

func validateProcess(t *testing.T, gossYAML string, sysProc *fakeSysProcess) []TestResult {
	t.Helper()
	p := &Process{}
	if err := yaml.Unmarshal([]byte(gossYAML), p); err != nil {
		t.Fatalf("yaml.Unmarshal returned error: %v", err)
	}
	p.SetID("app")
	sys := &system.System{
		NewProcess: func(context.Context, string, *system.System, util.Config) system.Process {
			return sysProc
		},
	}
	return p.Validate(t.Context(), sys)
}

func usersResult(t *testing.T, results []TestResult) TestResult {
	t.Helper()
	for _, r := range results {
		if r.Property == "users" {
			return r
		}
	}
	t.Fatalf("no users result in %d results", len(results))
	return TestResult{}
}

func TestProcessUsers(t *testing.T) {
	tests := []struct {
		name  string
		goss  string
		users []string
		want  int
	}{
		{"list matches", "running: true\nusers: [www-data]\n", []string{"www-data"}, SUCCESS},
		{"list missing a user", "running: true\nusers: [www-data]\n", []string{"root"}, FAIL},
		{"consist-of extra user", "running: true\nusers:\n  consist-of: [www-data]\n", []string{"root", "www-data"}, FAIL},
		{"not root passes", "running: true\nusers:\n  not:\n    contain-element: root\n", []string{"nobody"}, SUCCESS},
		{"not root fails", "running: true\nusers:\n  not:\n    contain-element: root\n", []string{"nobody", "root"}, FAIL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := usersResult(t, validateProcess(t, tt.goss, &fakeSysProcess{running: true, users: tt.users}))
			if r.Result != tt.want {
				t.Errorf("users result = %d, want %d (%+v)", r.Result, tt.want, r.MatcherResult)
			}
		})
	}
}

// A process that isn't running has no users to check, so the users test is
// skipped like port.ip is when the port isn't listening.
func TestProcessUsersSkippedWhenNotRunning(t *testing.T) {
	r := usersResult(t, validateProcess(t, "running: true\nusers: [root]\n", &fakeSysProcess{running: false}))
	if r.Result != SKIP {
		t.Errorf("users result = %d, want SKIP", r.Result)
	}
}

func TestProcessWithoutUsersHasNoUsersResult(t *testing.T) {
	for _, r := range validateProcess(t, "running: true\n", &fakeSysProcess{running: true, users: []string{"root"}}) {
		if r.Property == "users" {
			t.Errorf("got a users result without a users attribute: %+v", r)
		}
	}
}
