package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
)

// TestProvenanceCheck_CleanRepoSilent: after `aiwf init` + a couple
// of normal verb invocations, `aiwf check` produces no provenance
// findings. Every commit names its human actor, and the upstream-aware audit
// pass scans an empty unpushed range without firing the
// scope-undefined advisory.
func TestProvenanceCheck_CleanRepoSilent(t *testing.T) {
	t.Parallel()
	bin := testutil.AiwfBinary(t)
	binDir := filepath.Dir(bin)
	root := testutil.SetupGitRepoWithUpstream(t, "peter@example.com")
	if out, err := testutil.RunBin(t, root, binDir, nil, "init"); err != nil {
		t.Fatalf("aiwf init: %v\n%s", err, out)
	}
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "epic", "--title", "Engine refactor"); err != nil {
		t.Fatalf("aiwf add epic: %v\n%s", err, out)
	}
	out, err := testutil.RunBin(t, root, binDir, nil, "check")
	if err != nil {
		t.Fatalf("aiwf check: %v\n%s", err, out)
	}
	if strings.Contains(out, "provenance-") {
		t.Errorf("clean repo produced provenance findings:\n%s", out)
	}
}

// TestProvenanceCheck_ActorRule pins which commits `aiwf check` reports for
// their actor: an agent's with no human principal, and a forced one with no
// actor, here reachable from HEAD only through a merge. The history an older
// release wrote for an agent working in a scope passes, whatever its scope's
// state was.
func TestProvenanceCheck_ActorRule(t *testing.T) {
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
	commit := func(subject string, trailers ...string) string {
		t.Helper()
		git("commit", "--allow-empty", "-m", subject+"\n\naiwf-entity: E-0001\n"+strings.Join(trailers, "\n"))
		return git("rev-parse", "HEAD")
	}

	// A scope opened, ended by its epic's promote, and used once more after it.
	opened := commit("open a scope", "aiwf-verb: authorize", "aiwf-actor: human/peter", "aiwf-to: ai/claude", "aiwf-scope: opened")
	agent := []string{"aiwf-actor: ai/claude", "aiwf-principal: human/peter", "aiwf-on-behalf-of: human/peter", "aiwf-authorized-by: " + opened}
	ended := commit("end it", append([]string{"aiwf-verb: promote", "aiwf-to: done", "aiwf-scope-ends: " + opened}, agent...)...)
	after := commit("act after it ended", append([]string{"aiwf-verb: edit-body"}, agent...)...)

	mainline := git("rev-parse", "--abbrev-ref", "HEAD")
	git("checkout", "-q", "-b", "side")
	reported := []string{
		commit("no human", "aiwf-verb: promote", "aiwf-actor: ai/claude"),
		commit("no actor", "aiwf-force: by hand"),
	}
	// Git reads a trailer with a space before its colon like any other.
	git("commit", "--allow-empty", "-m", "no actor\n\naiwf-force : by hand")
	reported = append(reported, git("rev-parse", "HEAD"))
	git("checkout", "-q", mainline)
	git("merge", "-q", "--no-ff", "-m", "merge side", "side")

	out, _ := testutil.RunBin(t, root, binDir, nil, "check")
	for _, sha := range reported {
		if want := check.CodeProvenanceNoHumanActor + ": commit " + sha[:7]; strings.Count(out, want) != 1 {
			t.Errorf("want one %q; got:\n%s", want, out)
		}
	}
	for _, sha := range []string{opened, ended, after} {
		if strings.Contains(out, sha[:7]) {
			t.Errorf("commit %s is reported; got:\n%s", sha[:7], out)
		}
	}
}

// TestProvenanceCheck_UntrailedEntityCommit covers step 7b: a manual
// `git commit` lands on an entity file without an aiwf-verb: trailer.
// `aiwf check` fires the warning and points at `--audit-only`.
func TestProvenanceCheck_UntrailedEntityCommit(t *testing.T) {
	t.Parallel()
	bin := testutil.AiwfBinary(t)
	binDir := filepath.Dir(bin)
	root := testutil.SetupGitRepoWithUpstream(t, "peter@example.com")
	if out, err := testutil.RunBin(t, root, binDir, nil, "init"); err != nil {
		t.Fatalf("aiwf init: %v\n%s", err, out)
	}
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "gap", "--body", "## What's missing\n\nFixture prose for test setup; not the subject under test.\n\n## Why it matters\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Validators leak temp files"); err != nil {
		t.Fatalf("aiwf add gap: %v\n%s", err, out)
	}

	// Manually edit the gap file and commit without aiwf trailers —
	// the audit-trail hole G24 cares about.
	gapRel := mustFindFile(t, root, "G-0001-")
	manualFlipStatus(t, filepath.Join(root, gapRel), "open", "wontfix")
	if out, err := testutil.RunGit(root, "add", gapRel); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	if out, err := testutil.RunGit(root, "commit", "-m", "manually mark G-001 wontfix"); err != nil {
		t.Fatalf("manual commit: %v\n%s", err, out)
	}

	out, _ := testutil.RunBin(t, root, binDir, nil, "check")
	if !strings.Contains(out, "provenance-untrailered-entity-commit") {
		t.Fatalf("expected provenance-untrailered-entity-commit; got:\n%s", out)
	}
	// Severity is error since G-0231 item 3 (was warning before the
	// merge-commit carveout + audit-only backfill of the 5 direct-edit
	// findings cleared the historical noise). Errors render
	// per-instance with the severity as a prefix word:
	// `error <code>: <detail>` — distinct from the collapsed warning
	// shape `<code> (warning) × N — <detail>`. Assert the prefix form
	// so the check is structural, not a substring that could match
	// either shape.
	if !strings.Contains(out, "error provenance-untrailered-entity-commit:") {
		t.Errorf("expected error severity; got:\n%s", out)
	}
}
