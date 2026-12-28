---
id: M-0368
title: Record only human actors
status: in_progress
parent: E-0101
tdd: required
acs:
    - id: AC-1
      title: Every verb refuses a non-human actor before writing
      status: met
      tdd_phase: done
    - id: AC-2
      title: aiwf import refuses a non-human actor from its flag or its manifest
      status: met
      tdd_phase: done
    - id: AC-3
      title: No verb accepts --principal
      status: met
      tdd_phase: done
    - id: AC-4
      title: No verb writes the principal, on-behalf-of or authorized-by trailers
      status: met
      tdd_phase: done
    - id: AC-5
      title: The legal-workflow spec has no sovereign-act actor rule
      status: met
      tdd_phase: done
    - id: AC-6
      title: No shipped skill, help text or design doc offers --principal
      status: open
      tdd_phase: green
---

## Goal

Every verb records a `human/<id>` actor or refuses, and nothing in aiwf accepts or
writes a principal.

## Closes

- (none)

## Context

A verb accepts any `<role>/<id>` actor today, and refuses a non-human one only where
a scope, a principal or a sovereign act is at stake. Verbs that skip that layer
accept it: `aiwf contract recipe install jsonschema --actor ai/claude` commits
`aiwf-actor: ai/claude` with no principal, `aiwf import --actor human/` commits
`aiwf-actor: human/`, and `aiwf init --actor ai/claude --dry-run` exits 0 (measured
2026-12-27, aiwf built from `main` at `b91522673`, git 2.51.1, Linux).

## Acceptance criteria

### AC-1 — Every verb refuses a non-human actor before writing

Given an actor that is not `human/<id>`, every verb exits 2, names the actor it
refused, and writes no file and no commit. **Edge cases**: `ai/claude`, `bot/ci`,
`human/` and `nonsense`; `aiwf init`, which derives its actor apart from the other
verbs; the contract verbs, which skip the provenance layer; `--force` and
`--audit-only`, which do not get past the refusal; `--format=json`. The actor derived
from `git config user.email` still works. The test takes its verbs from the command
tree, every one that registers `--actor`, so a new verb is covered. **Code references**: `ResolveActor` in
`internal/cli/cliutil/actor.go`, `deriveActor` in `internal/initrepo/initrepo.go`.

### AC-2 — aiwf import refuses a non-human actor from its flag or its manifest

`aiwf import` exits 2 and writes nothing when the actor it would record is not
`human/<id>`, whether it comes from `--actor` or the manifest's `actor:`.
**Edge cases**: `human/` from either source, which import accepts today; a human
`--actor` over a non-human manifest actor, which imports, since the flag wins;
`--dry-run`, which refuses as the real run does; neither source given, which falls
back to the git identity. **Code references**: the actor resolution in
`internal/cli/importcmd/importcmd.go`.

### AC-3 — No verb accepts --principal

`--principal` is an unknown flag, exit 2, on every command. **Edge cases**: the
persistent flag `aiwf add` passes to its subcommands; `archive` and `import`, which
register the flag with help text of their own; hidden commands. The test walks the
command tree, so a flag added to one verb fails it. **Code references**:
`PrincipalFlagUsage` in `internal/cli/cliutil/provenance.go` and the `principal` flag
registrations under `internal/cli/`.

### AC-4 — No verb writes the principal, on-behalf-of or authorized-by trailers

No non-test code builds an `aiwf-principal`, `aiwf-on-behalf-of` or
`aiwf-authorized-by` trailer. **Edge cases**: `archive` and `import`, which stamp a
principal outside the shared decoration path; the readers, which keep parsing all
three. One policy that bans the writes replaces the two that police how they are
written. **Code references**: `internal/cli/cliutil/provenance.go`,
`internal/cli/archive/archive.go`, `internal/cli/importcmd/importcmd.go`; the policies
`internal/policies/principal_write_sites.go` and
`internal/policies/authorized_by_via_allow.go`.

### AC-5 — The legal-workflow spec has no sovereign-act actor rule

No rule in the legal-workflow spec names the sovereign-act shape together with an
actor role, and `docs/reference/workflow-legality.md` lists none. **Edge cases**: the
sovereign transitions themselves stay in `internal/entity/sovereign.go`, where
`forced-untrailered` reads them. `TestReferenceMatchesCommittedDocument` fails if the
rule returns without the document. **Code references**: `GlobalRules` in
`internal/workflows/spec/rules.go`; `internal/policies/m0324_spec_sovereignty_test.go`,
removed with the rule (D-0113).

### AC-6 — No shipped skill, help text or design doc offers --principal

A search of the shipped skills, the root help and `docs/design/` finds no text that
offers `--principal` or tells a reader to run a verb as a non-human actor.
**Edge cases**: the `aiwf-authorize` skill is exempt, since M-0369 deletes it; text on
the trailers in old commits stays. The test covers the skills, the help and the design
docs; the matching change to commitment 9 in `CLAUDE.md` is a recorded search, since
D-0102 bars evidencing a criterion with a sentence pinned there. **Code references**:
`internal/cli/root.go`; the skills `aiwf-add`, `aiwf-edit-body`, `aiwf-promote` and
`aiwf-check`; `docs/design/provenance-model.md`, `docs/design/design-decisions.md`.

## Constraints

- A refusal comes before any write, and every changed verb still makes one commit or none.
- Old commits that carry the three trailers stay readable: no reader changes here.

## Design notes

- D-0113: the refusal carries no finding code and exits 2.
- Checks the refusal makes unreachable go with it: `requireHumanActorForSovereignAct` on `promote` and `cancel`, the human checks in `acknowledge illegal` and `acknowledge mistag`, and `verb.Allow` with its scope errors. `internal/policies/m0293_force_enforcement_surfaces_test.go` reads the first one's comment and changes with it. `authorize`'s own check goes with the verb, in M-0369.
- The scope-reach global rule and its finding code stay until M-0370, because `aiwf check` still reports the code. The two tests that provoke the refusal through a verb, `TestM0146_ScopeReachMachinery` and `TestM0147_AC3_GlobalRuleExercised`, go here.
- Tests that run a verb as `ai/claude` to build history use a helper that writes the old commit shape directly. The isolation scenarios share one, in `internal/cli/integration/branch_scenarios_helpers_test.go`. M-0370 and M-0371 need the same helper.

## Surfaces touched

- `internal/cli/cliutil/actor.go`, `internal/cli/cliutil/provenance.go`
- `internal/initrepo/initrepo.go`, `internal/cli/importcmd/importcmd.go`, `internal/cli/archive/archive.go`
- `internal/verb/allow.go`, `internal/verb/promote_sovereign_act.go`
- `internal/workflows/spec/rules.go`, `docs/design/provenance-model.md`

## Out of scope

- What `aiwf check` reports about actors, principals and scopes: M-0370.
- `aiwf authorize` and the scope trailers: M-0369.

## Dependencies

- ADR-0059 and D-0113.

## References

- E-0101, ADR-0059, D-0113, ADR-0047, D-0102

---

## Release note

## Decisions made during implementation

- (none)

## Validation

## Deferrals

- (none)

## Reviewer notes

- (none)
