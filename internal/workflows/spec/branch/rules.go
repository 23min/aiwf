package branch

import (
	"sort"

	"github.com/23min/aiwf/internal/workflows/spec"
)

// Rules returns the layer-4 branch-choreography cells, sorted by cell
// id for deterministic output (M-0158/AC-7). The closed set comprises:
//
//   - the override cell `branch-cell-override-f-nnnn-waiver` from E-0030
//     §"Sovereign override surface".
//   - one cell for each branch-choreography finding code.
//   - the per-scenario cells of ac3ExpandedCells and the meta-cells.
//
// Top-level integration: consumers union with `spec.Rules()` at the
// call site (the parent package cannot import this sub-package without
// a cycle; see package doc).
func Rules() []spec.Rule {
	out := []spec.Rule{
		// Override cells per E-0030 §"Sovereign override surface".
		// Each names a kernel-readable override mechanism that
		// suppresses the otherwise-illegal cell's outcome. All are
		// Legal cells in the spec table — the override IS the
		// gated, audited acceptance.

		// branch-cell-override-f-nnnn-waiver — At-check F-NNNN waiver
		// per ADR-0003: `aiwf promote F-NNNN waived --force --reason
		// "..."` records a finding-waiver as a sovereign act. The
		// waiver itself is the override. Gated by the F-NNNN
		// AC-closure rule and the standard trailer-shape rule.
		// Behavioral tests live in the F-NNNN milestone family
		// (outside E-0030 scope); this cell registers the override
		// surface in the spec table for catalog completeness.
		//
		// Kind is `finding` per ADR-0003 §"Decision" — the ADR
		// declares finding as the seventh entity kind, stored at
		// work/findings/F-NNNN-*.md. The entity kind itself isn't
		// implemented in the PoC yet (entity.AllKinds returns only
		// the six existing kinds); this cell forward-declares the
		// correct surface name so consumers reading the spec table
		// see the right Kind value without needing the entity-side
		// implementation. Pinned by
		// internal/policies/m0159_ac8_kind_correction_test.go.
		{
			ID:            "branch-cell-override-f-nnnn-waiver",
			Kind:          "finding",
			Verb:          "promote",
			Preconditions: []spec.Predicate{{Subject: "self.status", Op: "==", Value: "waived"}, {Subject: "force", Op: "==", Value: "true"}, {Subject: "actor-role", Op: "==", Value: "human"}, {Subject: "reason", Op: "non-empty", Value: ""}},
			Outcome:       spec.OutcomeLegal,
			Sources:       spec.RuleSource{Decision: "ADR-0003"},
		},
		// branch-cell-id-rename-untrailered — M-0160/AC-4: an
		// inline `git mv` rename of an id-bearing entity file (the
		// failure mode the shipped guidance's rule against `git mv`
		// names) commits without an
		// `aiwf-verb` trailer in the rename-class closed set
		// (retitle / rename / reallocate / archive / move). The
		// kernel rule id-rename-untrailered fires at check time.
		// Tests:
		// TestIDRenameUntrailered_TypedCodeClassIsBranchChoreography
		// (unit) +
		// TestIDRenameUntrailered_AC4_InlineGitMvFiresFinding
		// (integration via the M-0159 RunScenarios framework).
		{
			ID:                "branch-cell-id-rename-untrailered",
			Preconditions:     []spec.Predicate{{Subject: "rename-class-verb-trailer", Op: "==", Value: "absent"}, {Subject: "renamed-file", Op: "==", Value: "id-bearing-entity"}},
			Outcome:           spec.OutcomeIllegal,
			ExpectedErrorCode: "id-rename-untrailered",
			RejectionLayer:    spec.RejectionLayerCheckTime,
			BlockingStrict:    false, // warning severity at first land (M-0160/AC-4 design)
			Sources:           spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-promote-on-wrong-branch — M-0161/AC-8
		// (G-0209 partial-close): the new check-time finding
		// fires when an activating-promote commit (epic→active,
		// milestone→in_progress) lands on a branch other than
		// the entity's expected parent branch per ADR-0010.
		// Composes with AC-1 (trunk name) and with the
		// acknowledge-illegal / aiwf-force per-commit overrides.
		//
		// Tests:
		// TestPromoteOnWrongBranch_AC8_Matrix
		// (integration; 9 cells: 2 silent baselines, 4 firing
		// cases, 1 non-activating silent, 2 sovereign overrides).
		// Plus unit-level coverage at
		// internal/check/promote_on_wrong_branch_test.go.
		//
		// AC-9 (G-0210) consolidates the matrix.
		{
			ID:                "branch-cell-promote-on-wrong-branch",
			Preconditions:     []spec.Predicate{{Subject: "activating-promote-on-wrong-branch", Op: "==", Value: "true"}},
			Outcome:           spec.OutcomeIllegal,
			ExpectedErrorCode: "promote-on-wrong-branch",
			RejectionLayer:    spec.RejectionLayerCheckTime,
			BlockingStrict:    false, // warning severity per AC-8 body / M-0125 ratchet
			Sources:           spec.RuleSource{Decision: "ADR-0010"},
		},
	}

	// M-0162/AC-3 cell expansion: one cell per discriminating
	// E2E subtest across the M-0159 / M-0160 / M-0161 surfaces. Each
	// cell carries Outcome=Legal as a catalog-vocabulary entry — the
	// actual legal/illegal behavior is pinned by the test body's Expect
	// assertion (silent vs FindingPresent). The cells exist to satisfy AC-4's
	// bijection invariant: every Pin from a Scenario CellID
	// must reference an entry here. Cells are appended below
	// rather than inlined above to keep the M-0158-era + M-0161-
	// era cells readable as a contiguous block.
	out = append(out, ac3ExpandedCells()...)

	// M-0162/AC-4 meta-cells: register the bijection enforcement
	// chokepoints in the catalog itself (per AC-4 body §"Meta-cells
	// registered"). 3 cells, each pinned by the integration-package
	// bijection meta-test.
	out = append(out, ac4MetaCells()...)

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}
