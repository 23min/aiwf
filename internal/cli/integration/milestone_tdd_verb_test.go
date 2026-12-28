package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/repolock"
)

// E-0071 / M-0277: `aiwf milestone tdd <M-id> --policy
// none|advisory|required` is the post-creation mutator for a
// milestone's TDD policy — the `tdd:` slice of G-0168's
// verb-chokepoint hole. Tests in this file pin the verb's contract
// end-to-end through the in-process dispatcher.

// milestoneTDDSetup gives every test in this file a freshly-init'd repo
// with one epic and one milestone (M-0001, created `tdd: none`) so the
// post-creation tdd verb has a referent to flip.
func milestoneTDDSetup(t *testing.T) string {
	t.Helper()
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"add", "epic", "--title", "Foundations", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add epic: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "milestone", "--epic", "E-0001", "--tdd", "none", "--title", "First", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add milestone: %d", rc)
	}
	return root
}

// milestoneOnePath is the on-disk path of the M-0001 fixture milestone.
func milestoneOnePath(root string) string {
	return filepath.Join(root, "work", "epics", "E-0001-foundations", "M-0001-first.md")
}

// TestMilestoneTDD_SetsPolicy_OneTrailered pins AC-1: the verb writes
// the milestone's `tdd:` field, produces exactly one commit, and stamps
// the standard aiwf-verb / aiwf-entity / aiwf-actor trailers.
func TestMilestoneTDD_SetsPolicy_OneTrailered(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	before := commitCountSafe(t, root)
	rc := cli.Execute([]string{
		"milestone", "tdd", "M-0001",
		"--policy", "required",
		"--actor", "human/test",
		"--root", root,
	})
	if rc != cliutil.ExitOK {
		t.Fatalf("milestone tdd M-0001 --policy required = %d, want %d", rc, cliutil.ExitOK)
	}

	// Frontmatter reflects the new policy.
	body, err := os.ReadFile(milestoneOnePath(root))
	if err != nil {
		t.Fatalf("read milestone: %v", err)
	}
	if !strings.Contains(string(body), "tdd: required") {
		t.Errorf("frontmatter missing `tdd: required`:\n%s", body)
	}

	// Exactly one commit landed (per-mutation atomicity).
	if after := commitCountSafe(t, root); after != before+1 {
		t.Errorf("commit count = %d, want %d (exactly one commit)", after, before+1)
	}

	// The commit carries the standard trailers.
	tr, err := gitops.HeadTrailers(context.Background(), root)
	if err != nil {
		t.Fatalf("HeadTrailers: %v", err)
	}
	want := map[string]string{
		gitops.TrailerVerb:   "milestone-tdd",
		gitops.TrailerEntity: "M-0001",
		gitops.TrailerActor:  "human/test",
	}
	got := map[string]string{}
	for _, e := range tr {
		if _, ok := want[e.Key]; ok {
			got[e.Key] = e.Value
		}
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("trailer %s = %q, want %q (all trailers: %+v)", k, got[k], v, tr)
		}
	}
}

// TestMilestoneTDD_PolicyValidation pins AC-2: --policy is validated
// against the closed set {none, advisory, required}. An unknown value
// is a usage error that makes no mutation; each valid value succeeds.
func TestMilestoneTDD_PolicyValidation(t *testing.T) {
	t.Parallel()

	t.Run("unknown value is usage error and makes no mutation", func(t *testing.T) {
		t.Parallel()
		root := milestoneTDDSetup(t)

		before := commitCountSafe(t, root)
		rc := cli.Execute([]string{
			"milestone", "tdd", "M-0001",
			"--policy", "bogus",
			"--actor", "human/test",
			"--root", root,
		})
		if rc != cliutil.ExitUsage {
			t.Errorf("milestone tdd --policy bogus = %d, want %d", rc, cliutil.ExitUsage)
		}
		// No mutation: still `tdd: none` from setup, and no new commit.
		body, err := os.ReadFile(milestoneOnePath(root))
		if err != nil {
			t.Fatalf("read milestone: %v", err)
		}
		if !strings.Contains(string(body), "tdd: none") {
			t.Errorf("milestone mutated by a rejected --policy value:\n%s", body)
		}
		if after := commitCountSafe(t, root); after != before {
			t.Errorf("commit count = %d, want %d (rejected value must land no commit)", after, before)
		}
	})

	for _, val := range []string{"none", "advisory", "required"} {
		t.Run("valid value "+val, func(t *testing.T) {
			t.Parallel()
			root := milestoneTDDSetup(t)
			rc := cli.Execute([]string{
				"milestone", "tdd", "M-0001",
				"--policy", val,
				"--actor", "human/test",
				"--root", root,
			})
			if rc != cliutil.ExitOK {
				t.Errorf("milestone tdd --policy %s = %d, want %d", val, rc, cliutil.ExitOK)
			}
		})
	}
}

// TestMilestoneTDD_RefusesRequiredWhenMetACPhaseless pins AC-4: a flip
// to `required` that would strand an already-`met` AC lacking
// `tdd_phase: done` is refused with an error naming the offending AC,
// aborting before any commit — never auto-seeding a phase.
//
// Serial (no t.Parallel): captureStderr swaps the os.Stderr process
// global to read the refusal message — see setup_test.go's serial list.
func TestMilestoneTDD_RefusesRequiredWhenMetACPhaseless(t *testing.T) {
	root := milestoneTDDSetup(t)

	// Under tdd: none, an AC may be promoted `met` without a phase.
	if rc := cli.Execute([]string{"add", "ac", "M-0001", "--title", "legacy work", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add ac: %d", rc)
	}
	if rc := cli.Execute([]string{"promote", "M-0001/AC-1", "met", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("promote AC met: %d", rc)
	}

	before := commitCountSafe(t, root)
	var rc int
	stderr := captureStderr(t, func() {
		rc = cli.Execute([]string{
			"milestone", "tdd", "M-0001", "--policy", "required",
			"--actor", "human/test", "--root", root,
		})
	})
	if rc == cliutil.ExitOK {
		t.Fatalf("flip to required with a met phaseless AC unexpectedly succeeded")
	}
	// The verb-layer refuse-with-hint fired (not the projection
	// fallback) and names the offending AC.
	if !strings.Contains(stderr, "cannot set tdd: required") || !strings.Contains(stderr, "AC-1") {
		t.Errorf("refusal is not the verb-layer hint naming AC-1:\n%s", stderr)
	}
	// Aborts before committing: no new commit.
	if after := commitCountSafe(t, root); after != before {
		t.Errorf("refused flip landed a commit: count %d, want %d", after, before)
	}
	// Working tree unmutated: still `tdd: none`, never auto-seeded a phase.
	body, err := os.ReadFile(milestoneOnePath(root))
	if err != nil {
		t.Fatalf("read milestone: %v", err)
	}
	if !strings.Contains(string(body), "tdd: none") {
		t.Errorf("milestone policy mutated despite refusal:\n%s", body)
	}
	if strings.Contains(string(body), "tdd_phase:") {
		t.Errorf("refusal auto-seeded a tdd_phase (must never happen):\n%s", body)
	}
}

// TestMilestoneTDD_AllowsRequiredWhenMetACPhaseDone pins AC-4's
// precision: the guard blocks only a met+phaseless AC, not any met AC.
// A milestone whose met AC carries `tdd_phase: done` flips to required
// cleanly.
func TestMilestoneTDD_AllowsRequiredWhenMetACPhaseDone(t *testing.T) {
	t.Parallel()
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"add", "epic", "--title", "Foundations", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add epic: %d", rc)
	}
	// advisory milestone: the phase ladder is meaningful but non-blocking.
	if rc := cli.Execute([]string{"add", "milestone", "--epic", "E-0001", "--tdd", "advisory", "--title", "First", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add milestone: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "ac", "M-0001", "--title", "done work", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add ac: %d", rc)
	}
	for _, phase := range []string{"red", "green", "done"} {
		if rc := cli.Execute([]string{"promote", "M-0001/AC-1", "--phase", phase, "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
			t.Fatalf("promote AC --phase %s: %d", phase, rc)
		}
	}
	if rc := cli.Execute([]string{"promote", "M-0001/AC-1", "met", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("promote AC met: %d", rc)
	}

	if rc := cli.Execute([]string{
		"milestone", "tdd", "M-0001", "--policy", "required",
		"--actor", "human/test", "--root", root,
	}); rc != cliutil.ExitOK {
		t.Errorf("flip to required with a met+phase-done AC = %d, want %d (guard must not over-block)", rc, cliutil.ExitOK)
	}
}

// TestMilestoneTDD_LockContentionBusy covers runTDD's AcquireRepoLock
// guard: with the repo lock already held, the verb blocks on Acquire,
// times out, and returns ExitUsage via the `release == nil` branch —
// never proceeding to mutate. Mirrors TestRun_ConcurrentMutations.
func TestMilestoneTDD_LockContentionBusy(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	preLock, err := repolock.Acquire(root, 0)
	if err != nil {
		t.Fatalf("pre-acquire: %v", err)
	}
	defer func() { _ = preLock.Release() }()

	var rc int
	done := make(chan struct{})
	go func() {
		defer close(done)
		rc = cli.Execute([]string{
			"milestone", "tdd", "M-0001", "--policy", "required",
			"--actor", "human/test", "--root", root,
		})
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("milestone tdd did not return within 5s; lock acquisition seems unbounded")
	}
	if rc != cliutil.ExitUsage {
		t.Errorf("lock-contended milestone tdd returned rc=%d, want %d (busy)", rc, cliutil.ExitUsage)
	}
}

// TestMilestoneTDD_BannerNamesVerb pins AC-5's banner surface: the root
// `aiwf --help` banner documents the `milestone tdd` verb and its
// --policy flag, so the verb is discoverable without grepping source.
//
// Serial (no t.Parallel): captureHelpBanner swaps os.Stdout — see
// setup_test.go's serial list.
func TestMilestoneTDD_BannerNamesVerb(t *testing.T) {
	banner := captureHelpBanner(t)
	for _, want := range []string{"milestone tdd", "--policy"} {
		if !strings.Contains(banner, want) {
			t.Errorf("root --help banner missing %q (AC-5 discoverability):\n%s", want, banner)
		}
	}
}

// TestMilestoneTDD_CompositeIDRejected pins AC-1's verb-level guard:
// tdd is a milestone-level field, so a composite id (M-NNNN/AC-N) is
// rejected before any mutation.
func TestMilestoneTDD_CompositeIDRejected(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)
	if rc := cli.Execute([]string{"add", "ac", "M-0001", "--title", "first ac", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add ac: %d", rc)
	}

	rc := cli.Execute([]string{
		"milestone", "tdd", "M-0001/AC-1",
		"--policy", "required",
		"--actor", "human/test",
		"--root", root,
	})
	if rc != cliutil.ExitUsage {
		t.Errorf("milestone tdd M-0001/AC-1 = %d, want %d (composite ids rejected)", rc, cliutil.ExitUsage)
	}
}

// TestMilestoneTDD_TargetNotMilestone pins AC-1's kind guard: the
// positional id must resolve to a milestone, not any other kind.
func TestMilestoneTDD_TargetNotMilestone(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	rc := cli.Execute([]string{
		"milestone", "tdd", "E-0001",
		"--policy", "required",
		"--actor", "human/test",
		"--root", root,
	})
	if rc != cliutil.ExitUsage {
		t.Errorf("milestone tdd E-0001 = %d, want %d (E-0001 is not a milestone)", rc, cliutil.ExitUsage)
	}
}

// TestMilestoneTDD_TargetUnknown pins AC-1's not-found guard.
func TestMilestoneTDD_TargetUnknown(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	rc := cli.Execute([]string{
		"milestone", "tdd", "M-0999",
		"--policy", "required",
		"--actor", "human/test",
		"--root", root,
	})
	if rc != cliutil.ExitUsage {
		t.Errorf("milestone tdd M-0999 = %d, want %d (M-0999 doesn't exist)", rc, cliutil.ExitUsage)
	}
}

// TestMilestoneTDD_NoPolicyIsUsage pins the verb's contract: --policy is
// required; a bare invocation is a usage error.
func TestMilestoneTDD_NoPolicyIsUsage(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	rc := cli.Execute([]string{
		"milestone", "tdd", "M-0001",
		"--actor", "human/test",
		"--root", root,
	})
	if rc != cliutil.ExitUsage {
		t.Errorf("milestone tdd with no --policy = %d, want %d", rc, cliutil.ExitUsage)
	}
}

// TestMilestoneTDD_FlipsEitherDirection pins AC-1's either-direction
// contract at the happy-path level: none -> required -> none both land
// as clean mutations.
func TestMilestoneTDD_FlipsEitherDirection(t *testing.T) {
	t.Parallel()
	root := milestoneTDDSetup(t)

	if rc := cli.Execute([]string{"milestone", "tdd", "M-0001", "--policy", "required", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("flip to required: %d", rc)
	}
	if rc := cli.Execute([]string{"milestone", "tdd", "M-0001", "--policy", "none", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("flip back to none: %d", rc)
	}

	body, err := os.ReadFile(milestoneOnePath(root))
	if err != nil {
		t.Fatalf("read milestone: %v", err)
	}
	if !strings.Contains(string(body), "tdd: none") {
		t.Errorf("frontmatter missing `tdd: none` after flip-back:\n%s", body)
	}
}
