package integration

import (
	"strings"
	"testing"
)

// branch_scenarios_ac4_test.go — M-0159/AC-4: real-git E2E coverage of
// `aiwf acknowledge illegal` silencing a forced-untrailered finding
// (an fsm-history-consistent subcode), for the acknowledged SHA alone.
//
// The scenarios use the real verb: its commit's aiwf-force-for trailer is
// what the gather layer's WalkAcknowledgedSHAs picks up.

// TestBranchScenarios_AC4_AckSilencing drives real-git E2E
// scenarios for the acknowledge-illegal-silences contract.
func TestBranchScenarios_AC4_AckSilencing(t *testing.T) {
	t.Parallel()
	RunScenarios(t, []Scenario{
		// Forced-untrailered acknowledged → silent:
		// forcedUntraileredFindings exempts a commit in the
		// gather-computed ackedSHAs.
		{
			CellID: "branch-cell-m0159-ac4-c3",
			Name:   "forced-untrailered acknowledged is silent (M-0159/AC-4: G-0214 asymmetry closed)",
			Setup: func(t *testing.T, env *ScenarioEnv) {
				t.Helper()
				env.MustRunBin("add", "epic", "--title", "Engine")
				untrailedSHA := SimulateForcedUntrailedActivate(t, env, "E-0001")
				AcknowledgeIllegal(t, env, untrailedSHA, "fabricated promote was the only way to reach the rule's predicate end-to-end")
			},
			Expect: Expectation{
				NoFindingWithCode: "fsm-history-consistent",
				FindingSubcode:    "forced-untrailered",
			},
		},

		// Forced-untrailered acknowledged on a DIFFERENT SHA →
		// the original untrailered commit STILL fires. Pins
		// per-SHA closed-set scoping for the forced-untrailered
		// path at E2E level.
		{
			CellID: "branch-cell-m0159-ac4-c4",
			Name:   "forced-untrailered NOT acknowledged on its own SHA still fires (M-0159/AC-4: per-SHA scoping E2E)",
			Setup: func(t *testing.T, env *ScenarioEnv) {
				t.Helper()
				env.MustRunBin("add", "epic", "--title", "Engine")
				untrailedSHA := SimulateForcedUntrailedActivate(t, env, "E-0001")
				_ = untrailedSHA
				// Acknowledge a different SHA so the
				// ackedSHAs map is non-empty but doesn't
				// cover the untrailered commit.
				addSHA := strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD~1"))
				AcknowledgeIllegal(t, env, addSHA, "ack a different SHA to populate the map without covering the offender")
			},
			Expect: Expectation{
				FindingPresent: "fsm-history-consistent",
				FindingSubcode: "forced-untrailered",
			},
		},
	})
}
