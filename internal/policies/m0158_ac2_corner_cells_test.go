package policies

import (
	"fmt"
	"testing"

	"github.com/23min/aiwf/internal/workflows/spec"
	"github.com/23min/aiwf/internal/workflows/spec/branch"
)

// TestM0158_AC2_RetainedCornerCellsPresent pins the corner cases of E-0030
// that keep a cell: `branch-cell-1` and `branch-cell-2`, the refusals of
// `aiwf authorize`. TestM0162_AC1_DropSet pins the corner cases that have
// none.
func TestM0158_AC2_RetainedCornerCellsPresent(t *testing.T) {
	t.Parallel()

	retainedCornerCells := []int{1, 2}
	byID := indexBranchRulesByID(t)
	for _, n := range retainedCornerCells {
		id := fmt.Sprintf("branch-cell-%d", n)
		if _, ok := byID[id]; !ok {
			t.Errorf("M-0158/AC-2 + M-0162/AC-1: branch.Rules() missing %q (corner case %d, retained per M-0162/AC-1 cleanup)", id, n)
		}
	}
}

// TestM0158_AC2_CornerCellOutcomesMatchEpic pins the spec-side
// alignment between cell.Outcome and the outcome the epic body gives
// the case. A regression that flipped an Outcome would fire this test
// even before the behavioral tests under internal/verb/ caught the
// runtime drift.
func TestM0158_AC2_CornerCellOutcomesMatchEpic(t *testing.T) {
	t.Parallel()

	want := map[int]spec.Outcome{
		1: spec.OutcomeIllegal, // AI authorize on main no --branch → refused
		2: spec.OutcomeIllegal, // AI authorize --branch <typo> → refused
	}

	byID := indexBranchRulesByID(t)
	for n, wantOutcome := range want {
		id := fmt.Sprintf("branch-cell-%d", n)
		got, ok := byID[id]
		if !ok {
			continue // covered by RetainedCornerCellsPresent above; don't double-report
		}
		if got.Outcome != wantOutcome {
			t.Errorf("M-0158/AC-2: %s.Outcome = %v; want %v (per E-0030 epic §\"Corner cases\" #%d)", id, got.Outcome, wantOutcome, n)
		}
	}
}

// TestM0158_AC2_IllegalCellsCarryExpectedErrorCode asserts that
// every Illegal corner-case cell carries an ExpectedErrorCode
// matching the cell's actual kernel emission point. A regression
// that left an Illegal cell's code empty would surface here.
func TestM0158_AC2_IllegalCellsCarryExpectedErrorCode(t *testing.T) {
	t.Parallel()

	wantCode := map[int]string{
		1: "branch-context-required",
		2: "rung-pair-illegal",
	}

	byID := indexBranchRulesByID(t)
	for n, want := range wantCode {
		id := fmt.Sprintf("branch-cell-%d", n)
		got, ok := byID[id]
		if !ok {
			continue
		}
		if got.ExpectedErrorCode != want {
			t.Errorf("M-0158/AC-2: %s.ExpectedErrorCode = %q; want %q", id, got.ExpectedErrorCode, want)
		}
	}
}

// indexBranchRulesByID returns branch.Rules() keyed by Rule.ID.
// Helper used by all M-0158 cell-existence tests. The function
// fatals if any branch.Rules() entry has an empty ID — a
// regression there would silently mask the presence assertions
// in the tests that use this helper.
func indexBranchRulesByID(t *testing.T) map[string]spec.Rule {
	t.Helper()
	out := map[string]spec.Rule{}
	rules := branch.Rules()
	for i := range rules {
		r := &rules[i]
		if r.ID == "" {
			t.Fatalf("branch.Rules() contains entry with empty ID: %+v", r)
		}
		if _, dup := out[r.ID]; dup {
			t.Fatalf("branch.Rules() contains duplicate ID %q", r.ID)
		}
		out[r.ID] = *r
	}
	return out
}
