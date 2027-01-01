package check

import (
	"context"
	"testing"

	"github.com/23min/aiwf/internal/tree"
)

// fsm_history_consistent_ack_test.go — M-0159/AC-3: FSMHistoryConsistent
// reads the acknowledged SHAs from the ackedSHAs parameter the CLI gather
// layer populates, rather than walking history for them itself.

// TestFSMHistoryConsistent_M0159AC3_AcceptsAckedSHAsParam pins
// that the rule HAS a callable surface accepting ackedSHAs as a
// 4th positional argument — same shape as the other two AC-3
// consumers. The body assertion is intentionally minimal: this
// is the seam pin, not a behavior pin (the behavioral surface
// for FSM-history ack-silencing already lives in the M-0136/AC-2
// tests at internal/check/fsm_history_acknowledgment_test.go:
// TestFSMHistoryConsistent_AC2_AcknowledgmentExemptsIllegalTransition
// and TestFSMHistoryConsistent_AC2_AcknowledgmentScopedToTarget).
//
// Note: the milestone-qualified test name (M0159AC3 rather than
// AC3) disambiguates from M-0136's own AC-3 test in the same
// package per the second-reviewer naming-collision note.
//
// On a fresh empty repo with an empty tree, the rule returns no
// findings regardless of the ackedSHAs map content — the
// hasGitCommits short-circuit returns nil. The compile-RED is
// the signal: today the function only accepts 3 args.
func TestFSMHistoryConsistent_M0159AC3_AcceptsAckedSHAsParam(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	tr := &tree.Tree{}
	ackedSHAs := map[string]bool{}

	got := FSMHistoryConsistent(context.Background(), root, tr, ackedSHAs, mustHead(t, root))
	if len(got) != 0 {
		t.Fatalf("FSMHistoryConsistent on empty fixture returned non-empty findings: %+v", got)
	}
}
