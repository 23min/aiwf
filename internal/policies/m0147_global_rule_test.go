package policies

import (
	"testing"

	"github.com/23min/aiwf/internal/codes"
	"github.com/23min/aiwf/internal/workflows/spec"
)

// globalScopeReachRule returns the scope-reach global rule from
// spec.GlobalRules() (ADR-0013: global rules live in their own accessor,
// not in Rules()), failing if it is absent or duplicated. As of E-0030
// the accessor holds more than one global rule (the branch-context
// preflight cells joined the catalog), so this helper selects by the
// rule's ExpectedErrorCode rather than by slice index.
func globalScopeReachRule(t *testing.T) spec.Rule {
	t.Helper()
	const code = "provenance-authorization-out-of-scope"
	globals := spec.GlobalRules()
	var matchIdxs []int
	for i := range globals {
		if globals[i].ExpectedErrorCode == code {
			matchIdxs = append(matchIdxs, i)
		}
	}
	if len(matchIdxs) != 1 {
		t.Fatalf("expected exactly 1 rule in spec.GlobalRules() with ExpectedErrorCode=%q, got %d", code, len(matchIdxs))
	}
	return globals[matchIdxs[0]]
}

// TestM0147_AC1_GlobalRulePresent asserts the marked global scope-reach
// rule exists with M-0144 / ADR-0013's shape: Global, empty cell
// coordinate, Illegal+VerbTime+BlockingStrict, the scope-reach == false
// precondition, the code, and the D-0006 source.
func TestM0147_AC1_GlobalRulePresent(t *testing.T) {
	t.Parallel()
	r := globalScopeReachRule(t)

	if r.Kind != "" || r.FromState != "" || r.Verb != "" {
		t.Errorf("global rule should have empty cell coordinate, got Kind=%q FromState=%q Verb=%q", r.Kind, r.FromState, r.Verb)
	}
	if r.Outcome != spec.OutcomeIllegal {
		t.Errorf("global rule Outcome = %v, want OutcomeIllegal", r.Outcome)
	}
	if r.RejectionLayer != spec.RejectionLayerVerbTime {
		t.Errorf("global rule RejectionLayer = %v, want RejectionLayerVerbTime", r.RejectionLayer)
	}
	if !r.BlockingStrict {
		t.Error("global rule should be BlockingStrict (verb-time refusal)")
	}
	if r.ExpectedErrorCode != "provenance-authorization-out-of-scope" {
		t.Errorf("global rule ExpectedErrorCode = %q, want provenance-authorization-out-of-scope", r.ExpectedErrorCode)
	}
	if r.Sources.Decision != "D-0006" {
		t.Errorf("global rule Sources.Decision = %q, want D-0006", r.Sources.Decision)
	}
	var sawScopeReach bool
	for _, p := range r.Preconditions {
		if p.Subject == "scope-reach" {
			sawScopeReach = true
			if p.Op != "==" || p.Value != "false" {
				t.Errorf("scope-reach precondition = {Op:%q Value:%q}, want {== false} (the out-of-scope violation)", p.Op, p.Value)
			}
		}
	}
	if !sawScopeReach {
		t.Error("global rule missing the scope-reach precondition")
	}
}

// TestM0147_AC2_CodeIsLegality asserts provenance-authorization-out-of-scope
// is classified ClassLegality by the same scanner the AC-5 fourth arm
// uses, and that the fourth-arm invariant holds for it (a legality code
// must be named by ≥1 illegal spec rule).
func TestM0147_AC2_CodeIsLegality(t *testing.T) {
	t.Parallel()
	implCodes, err := collectImplFindingCodes(repoRoot(t))
	if err != nil {
		t.Fatalf("collectImplFindingCodes: %v", err)
	}
	const code = "provenance-authorization-out-of-scope"
	class, ok := implCodes[code]
	if !ok {
		t.Fatalf("%s not discovered by collectImplFindingCodes", code)
	}
	if class != codes.ClassLegality {
		t.Errorf("%s class = %v, want ClassLegality", code, class)
	}
	if !specIllegalErrorCodes()[code] {
		t.Errorf("%s is ClassLegality but named by no illegal spec rule — AC-5 fourth arm would fail", code)
	}
}
