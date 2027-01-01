package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
)

// TestCheckSince_AcceptsOldAuthorizeCommits: `aiwf check --since` over a range
// holding the commits an older release's `aiwf authorize` wrote, one for each
// thing it could do to a scope, reports none of them as an unknown verb. A verb
// no release had is reported in the same run.
func TestCheckSince_AcceptsOldAuthorizeCommits(t *testing.T) {
	t.Parallel()
	binDir := filepath.Dir(testutil.AiwfBinary(t))
	root := testutil.SetupGitRepoWithUpstream(t, "peter@example.com")
	for _, args := range [][]string{{"init"}, {"add", "epic", "--title", "Engine"}} {
		if out, err := testutil.RunBin(t, root, binDir, nil, args...); err != nil {
			t.Fatalf("aiwf %v: %v\n%s", args, err, out)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := testutil.RunGit(root, args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	base := git("rev-parse", "HEAD")
	opened := commitOldAuthorize(t, root, "E-0001", "aiwf-to: ai/claude", "aiwf-scope: opened", "aiwf-branch: epic/E-0001-engine")
	old := []string{
		opened,
		commitOldAuthorize(t, root, "E-0001", "aiwf-scope: paused", "aiwf-reason: hold"),
		commitOldAuthorize(t, root, "E-0001", "aiwf-scope: resumed", "aiwf-reason: go"),
		commitOldAuthorize(t, root, "E-0001", "aiwf-scope-ends: "+opened, "aiwf-reason: over"),
	}
	git("commit", "--no-verify", "--allow-empty", "-m", "delegate\n\naiwf-verb: delegate\naiwf-entity: E-0001\naiwf-actor: human/peter")
	stray := git("rev-parse", "HEAD")

	out, _ := testutil.RunBin(t, root, binDir, nil, "check", "--since", base)
	if got := strings.Count(out, check.CodeTrailerVerbUnknown); got != 1 || !strings.Contains(out, stray[:7]) {
		t.Errorf("want one %s, on %s; got:\n%s", check.CodeTrailerVerbUnknown, stray[:7], out)
	}
	for _, sha := range old {
		if strings.Contains(out, sha[:7]) {
			t.Errorf("old authorize commit %s is reported:\n%s", sha[:7], out)
		}
	}
}
