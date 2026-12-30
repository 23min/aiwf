package branch

import "github.com/23min/aiwf/internal/workflows/spec"

// ac3ExpandedCells returns the M-0162/AC-3 cell-expansion entries:
// one per discriminating E2E subtest across the M-0159 / M-0160 /
// M-0161 surfaces. Generated from the
// CellID/Name pairs stamped into internal/cli/integration/*_test.go
// at AC-3 RED time. Each cell is a catalog-vocabulary entry:
// Outcome=Legal means "the test body's Expect assertion is the
// behavioral pin; this cell exists for the AC-4 bijection mapping."
//
// The bijection invariant at AC-4 will assert:
//  1. Every cell here has at least one Pin (every scenario has a
//     CellID referencing it).
//  2. Every Pin references an ID present in this list (no orphan
//     CellIDs in Scenario literals).
//
// Maintenance: when a scenario is added, removed, or renamed,
// re-stamp via scripts/m0162-stamp-cellid.sh and regenerate
// this file via scripts/m0162-build-ac3-cells.py. The AC-3
// cell-presence test at internal/policies/m0162_ac3_expanded_set_test.go
// pins the CellID → branch.Rules() consistency.
func ac3ExpandedCells() []spec.Rule {
	return []spec.Rule{
		// branch-cell-m0159-ac4-c3 — branch_scenarios_ac4: forced-untrailered acknowledged is silent (M-0159/AC-4: G-0214 asymmetry closed)
		{
			ID:      "branch-cell-m0159-ac4-c3",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0159-ac4-c4 — branch_scenarios_ac4: forced-untrailered NOT acknowledged on its own SHA still fires (M-0159/AC-4: per…
		{
			ID:      "branch-cell-m0159-ac4-c4",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0159-ac5-c1 — branch_scenarios_ac5: trailer-verb-unknown without acknowledgment fires as error (M-0159/AC-5: baselin…
		{
			ID:      "branch-cell-m0159-ac5-c1",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0159-ac5-c2 — branch_scenarios_ac5: trailer-verb-unknown acknowledged is silent (M-0159/AC-5: silencing happy path)
		{
			ID:      "branch-cell-m0159-ac5-c2",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0159-ac5-c3 — branch_scenarios_ac5: trailer-verb-unknown NOT acknowledged on its own SHA still fires (M-0159/AC-5: p…
		{
			ID:      "branch-cell-m0159-ac5-c3",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0159-ac5-c4 — branch_scenarios_ac5: trailer-verb-unknown acknowledged preserves fabricated aiwf-verb trailer on orig…
		{
			ID:      "branch-cell-m0159-ac5-c4",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0160-ac4-c1 — id_rename_untrailered_scenarios: inline git mv of an id-bearing entity file with no aiwf-verb trailer fires id-re…
		{
			ID:      "branch-cell-m0160-ac4-c1",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0160-ac4-c2 — id_rename_untrailered_scenarios: aiwf rename (with aiwf-verb: rename trailer) does NOT fire id-rename-untrailered…
		{
			ID:      "branch-cell-m0160-ac4-c2",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0160-ac4-c3 — id_rename_untrailered_scenarios: aiwf acknowledge illegal silences id-rename-untrailered for the specific SHA (M-…
		{
			ID:      "branch-cell-m0160-ac4-c3",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0160-ac4-c4 — id_rename_untrailered_scenarios: inline git mv of a non-entity file does NOT fire id-rename-untrailered (M-0160/A…
		{
			ID:      "branch-cell-m0160-ac4-c4",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac1-github-classic-master — authorize_scenarios: trunk shape github-classic-master
		{
			ID:      "branch-cell-m0161-ac1-github-classic-master",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac1-main — authorize_scenarios: trunk shape main
		{
			ID:      "branch-cell-m0161-ac1-main",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac1-operator-chosen-dev — authorize_scenarios: trunk shape operator-chosen-dev
		{
			ID:      "branch-cell-m0161-ac1-operator-chosen-dev",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac1-operator-chosen-trunk — authorize_scenarios: trunk shape operator-chosen-trunk
		{
			ID:      "branch-cell-m0161-ac1-operator-chosen-trunk",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-epic_to_epic — authorize_scenarios: rung-pair epic_to_epic
		{
			ID:      "branch-cell-m0161-ac2-epic_to_epic",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-epic_to_milestone — authorize_scenarios: rung-pair epic_to_milestone
		{
			ID:      "branch-cell-m0161-ac2-epic_to_milestone",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-epic_to_patch — authorize_scenarios: rung-pair epic_to_patch
		{
			ID:      "branch-cell-m0161-ac2-epic_to_patch",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-epic_to_trunk — authorize_scenarios: rung-pair epic_to_trunk
		{
			ID:      "branch-cell-m0161-ac2-epic_to_trunk",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-milestone_to_epic — authorize_scenarios: rung-pair milestone_to_epic
		{
			ID:      "branch-cell-m0161-ac2-milestone_to_epic",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-milestone_to_milestone — authorize_scenarios: rung-pair milestone_to_milestone
		{
			ID:      "branch-cell-m0161-ac2-milestone_to_milestone",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-milestone_to_patch — authorize_scenarios: rung-pair milestone_to_patch
		{
			ID:      "branch-cell-m0161-ac2-milestone_to_patch",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-milestone_to_trunk — authorize_scenarios: rung-pair milestone_to_trunk
		{
			ID:      "branch-cell-m0161-ac2-milestone_to_trunk",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-patch_to_epic — authorize_scenarios: rung-pair patch_to_epic
		{
			ID:      "branch-cell-m0161-ac2-patch_to_epic",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-patch_to_milestone — authorize_scenarios: rung-pair patch_to_milestone
		{
			ID:      "branch-cell-m0161-ac2-patch_to_milestone",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-patch_to_patch — authorize_scenarios: rung-pair patch_to_patch
		{
			ID:      "branch-cell-m0161-ac2-patch_to_patch",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-patch_to_trunk — authorize_scenarios: rung-pair patch_to_trunk
		{
			ID:      "branch-cell-m0161-ac2-patch_to_trunk",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-sovereign-override — authorize_scenarios: inline pin in authorize_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac2-sovereign-override",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-trunk_to_epic — authorize_scenarios: rung-pair trunk_to_epic
		{
			ID:      "branch-cell-m0161-ac2-trunk_to_epic",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-trunk_to_milestone — authorize_scenarios: rung-pair trunk_to_milestone
		{
			ID:      "branch-cell-m0161-ac2-trunk_to_milestone",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-trunk_to_patch — authorize_scenarios: rung-pair trunk_to_patch
		{
			ID:      "branch-cell-m0161-ac2-trunk_to_patch",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac2-trunk_to_trunk — authorize_scenarios: rung-pair trunk_to_trunk
		{
			ID:      "branch-cell-m0161-ac2-trunk_to_trunk",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c1 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c1",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c2 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c2",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c3 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c3",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c4 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c4",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c5 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c5",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac7-c7 — detached_head_scenarios: inline pin in detached_head_scenarios_test.go
		{
			ID:      "branch-cell-m0161-ac7-c7",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c1 — promote_wrong_branch_scenarios: AC-8 cell 1: epic active on trunk → silent (baseline)
		{
			ID:      "branch-cell-m0161-ac8-c1",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c2 — promote_wrong_branch_scenarios: AC-8 cell 2: milestone in_progress on parent epic branch → silent (baseline)
		{
			ID:      "branch-cell-m0161-ac8-c2",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c3 — promote_wrong_branch_scenarios: AC-8 cell 3: epic active on epic/E-X branch → fires
		{
			ID:      "branch-cell-m0161-ac8-c3",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c4 — promote_wrong_branch_scenarios: AC-8 cell 4: milestone in_progress on milestone/M-Y branch → fires
		{
			ID:      "branch-cell-m0161-ac8-c4",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c5 — promote_wrong_branch_scenarios: AC-8 cell 5: milestone in_progress on trunk (skipped parent epic) → fires
		{
			ID:      "branch-cell-m0161-ac8-c5",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c6 — promote_wrong_branch_scenarios: AC-8 cell 7: non-activating promote (epic active → done) on wrong branch → silen…
		{
			ID:      "branch-cell-m0161-ac8-c6",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c7 — promote_wrong_branch_scenarios: AC-8 cell 8: wrong-branch promote + aiwf acknowledge illegal → silent
		{
			ID:      "branch-cell-m0161-ac8-c7",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
		// branch-cell-m0161-ac8-c8 — promote_wrong_branch_scenarios: AC-8 cell 9: wrong-branch promote --force --reason → silent (per-commit override…
		{
			ID:      "branch-cell-m0161-ac8-c8",
			Outcome: spec.OutcomeLegal,
			Sources: spec.RuleSource{Decision: "ADR-0010"},
		},
	}
}
