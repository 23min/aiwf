package integration

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/render"
)

// TestCheck_SaysWhenAShallowCloneHidesHistory pins that `aiwf check` warns when
// commits lie beyond a shallow clone's boundary. The cloned history holds an
// agent commit below its tip: a full clone reports it, and a clone of depth 1
// cannot, so it says that history is missing. The warning fails nothing by
// itself, and stands beside whatever the clone does report.
func TestCheck_SaysWhenAShallowCloneHidesHistory(t *testing.T) {
	// Serial: CaptureStdout replaces the process's stdout.
	git := func(dir string, args ...string) string {
		t.Helper()
		out, err := testutil.RunGit(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	agentCommit := func(dir string) {
		git(dir, "commit", "-q", "--allow-empty", "-m", "by an agent\n\naiwf-verb: promote\naiwf-actor: ai/claude")
	}

	source := testutil.SetupGitRepoWithUpstream(t, "peter@example.com")
	mustRun(t, "init", "--root", source, "--skip-hook")
	git(source, "add", "-A")
	git(source, "commit", "-q", "-m", "set up aiwf")
	agentCommit(source)
	git(source, "commit", "-q", "--allow-empty", "-m", "the tip")
	git(source, "push", "-q", "origin", "HEAD:main")
	upstream := "file://" + git(source, "remote", "get-url", "origin")

	const (
		noHuman = "error " + check.CodeProvenanceNoHumanActor
		shallow = "warning " + check.CodeShallowHistory
	)
	tests := []struct {
		name      string
		cloneArgs []string
		ownCommit bool
		want      []string
		exit      int
	}{
		{"full clone", nil, false, []string{noHuman}, cliutil.ExitFindings},
		{"shallow clone", []string{"--depth", "1"}, false, []string{shallow}, cliutil.ExitOK},
		{"shallow clone with a finding of its own", []string{"--depth", "1"}, true, []string{noHuman, shallow}, cliutil.ExitFindings},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "clone")
			git(t.TempDir(), append(append([]string{"clone", "-q", "--branch", "main"}, tt.cloneArgs...), upstream, root)...)
			if tt.ownCommit {
				agentCommit(root)
			}

			var exit int
			raw := testutil.CaptureStdout(t, func() {
				exit = cli.Execute([]string{"check", "--root", root, "--format=json"})
			})
			if exit != tt.exit {
				t.Errorf("aiwf check exited %d, want %d\n%s", exit, tt.exit, raw)
			}
			var env render.Envelope
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatalf("parsing the envelope: %v\n%s", err, raw)
			}
			var got []string
			for i := range env.Findings {
				f := &env.Findings[i]
				if f.Severity == check.SeverityError || f.Code == check.CodeShallowHistory {
					got = append(got, string(f.Severity)+" "+f.Code)
				}
				if f.Code != check.CodeShallowHistory {
					continue
				}
				for _, remedy := range []string{"git fetch --unshallow", "fetch-depth: 0"} {
					if !strings.Contains(f.Hint, remedy) {
						t.Errorf("hint %q does not offer %q", f.Hint, remedy)
					}
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("findings = %v, want %v\n%s", got, tt.want, raw)
			}
		})
	}
}
