package policies

import (
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/workflows/spec"
	"github.com/23min/aiwf/internal/workflows/spec/branch"
)

// TestLegalitySpec_JudgesNoScopeOrAgentCommit pins that no rule of the legality
// spec refuses with a removed finding code, or depends on a scope or on the role
// of a commit's actor. aiwf records only human actors and gates no act on a
// scope (ADR-0059), so such a rule would describe a check nothing performs.
func TestLegalitySpec_JudgesNoScopeOrAgentCommit(t *testing.T) {
	t.Parallel()
	for _, r := range slices.Concat(spec.Rules(), spec.GlobalRules(), branch.Rules()) {
		name := r.ID + " " + r.Verb + " " + r.ExpectedErrorCode
		if removedFindingCode.MatchString(r.ID) || removedFindingCode.MatchString(r.ExpectedErrorCode) {
			t.Errorf("rule %q names a finding code no check raises", name)
		}
		for _, p := range r.Preconditions {
			if strings.HasPrefix(p.Subject, "scope-") || p.Subject == "commit-actor-role" {
				t.Errorf("rule %q depends on %q, which aiwf judges nowhere", name, p.Subject)
			}
		}
	}
}
