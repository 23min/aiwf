package integration

import (
	"strings"
	"testing"
)

// detached_head_scenarios_test.go — M-0161/AC-7 (G-0207)
// real-git E2E scenarios for detached HEAD behavior in `aiwf check`, where
// detached state alone is not an error, and in `aiwf doctor`, which surfaces
// an advisory `head: detached-head: ...` line. Doctor has no JSON output, so
// its tests match its text.

// TestDetachedHEAD_AC7_CheckSucceedsNoFalseFindings pins
// AC-7 matrix row 4: `aiwf check` on a detached HEAD reports no
// error. MustRunBin fails the test on a non-zero exit.
func TestDetachedHEAD_AC7_CheckSucceedsNoFalseFindings(t *testing.T) {
	t.Parallel()
	pinCell("branch-cell-m0161-ac7-c4", t.Name())
	env := newScenarioEnv(t)
	env.MustRunBin("add", "epic", "--title", "Engine")
	mainSHA := strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
	env.MustRunGit("checkout", mainSHA)
	env.MustRunBin("check")
}

// TestDetachedHEAD_AC7_DoctorSurfacesAdvisory pins AC-7
// matrix row 6: `aiwf doctor` on a detached HEAD surfaces
// an advisory line containing the substring `detached-head`.
// Substring is the load-bearing signal for today's text-only
// doctor output (deferred JSON envelope per file header).
func TestDetachedHEAD_AC7_DoctorSurfacesAdvisory(t *testing.T) {
	t.Parallel()
	pinCell("branch-cell-m0161-ac7-c5", t.Name())
	env := newScenarioEnv(t)
	env.MustRunBin("add", "epic", "--title", "Engine")
	mainSHA := strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
	env.MustRunGit("checkout", mainSHA)

	out := env.MustRunBin("doctor")
	if !strings.Contains(out, "detached-head") {
		t.Errorf("expected doctor output to contain %q on detached HEAD; got:\n%s", "detached-head", out)
	}
	if !strings.Contains(out, "advisory") {
		t.Errorf("expected doctor output to mark severity as advisory; got:\n%s", out)
	}
}

// TestDetachedHEAD_AC7_DoctorSilentOnAttachedHEAD pins AC-7
// matrix row 7: when HEAD is on a real branch, the doctor
// detached-head advisory does NOT appear.
func TestDetachedHEAD_AC7_DoctorSilentOnAttachedHEAD(t *testing.T) {
	t.Parallel()
	pinCell("branch-cell-m0161-ac7-c7", t.Name())
	env := newScenarioEnv(t)
	env.MustRunBin("add", "epic", "--title", "Engine")
	// HEAD is on main (attached state); doctor should not
	// emit the detached-head advisory.
	out := env.MustRunBin("doctor")
	if strings.Contains(out, "detached-head:") {
		t.Errorf("doctor emitted detached-head advisory on attached HEAD; should be silent:\n%s", out)
	}
}
