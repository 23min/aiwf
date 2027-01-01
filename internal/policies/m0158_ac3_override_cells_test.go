package policies

import (
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/workflows/spec"
	"github.com/23min/aiwf/internal/workflows/spec/branch"
)

// TestM0158_AC3_AllOverrideCellsAreLegalOutcome asserts the
// structural invariant that every override cell carries
// OutcomeLegal: an override IS the legitimate acceptance path,
// not an additional illegal cell. A regression that marked an
// override cell as Illegal would invert the catalog's semantic.
func TestM0158_AC3_AllOverrideCellsAreLegalOutcome(t *testing.T) {
	t.Parallel()

	byID := indexBranchRulesByID(t)
	for id, rule := range byID {
		if !strings.HasPrefix(id, "branch-cell-override-") {
			continue
		}
		if rule.Outcome != spec.OutcomeLegal {
			t.Errorf("M-0158/AC-3: %s.Outcome = %v; want %v (override cells are legitimate acceptance paths, not illegal)", id, rule.Outcome, spec.OutcomeLegal)
		}
		if rule.ExpectedErrorCode != "" {
			t.Errorf("M-0158/AC-3: %s.ExpectedErrorCode = %q; want empty (Legal cells must leave ExpectedErrorCode empty)", id, rule.ExpectedErrorCode)
		}
		if rule.RejectionLayer != spec.RejectionLayerNone {
			t.Errorf("M-0158/AC-3: %s.RejectionLayer = %v; want %v (Legal cells have no rejection)", id, rule.RejectionLayer, spec.RejectionLayerNone)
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
