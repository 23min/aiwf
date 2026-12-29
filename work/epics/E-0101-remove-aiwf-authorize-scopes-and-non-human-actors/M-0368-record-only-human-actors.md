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
      status: met
      tdd_phase: done
---

## Goal

Every verb records a `human/<id>` actor or refuses, and nothing in aiwf accepts or
writes a principal.

## Closes

- G-0544: the four contract verbs refuse a non-human actor, so none commits an agent's
  act with no human named (M-0368/AC-1).
- G-0766: `aiwf add` refuses a non-human actor, so it no longer admits a create that
  `aiwf check` reports as out of scope (M-0368/AC-1).
- G-0796: no verb takes `--principal` or writes `aiwf-principal`, so none writes a
  malformed one (M-0368/AC-3, M-0368/AC-4).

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
`internal/cli/cliutil/actor.go`, `DeriveActor` in `internal/initrepo/initrepo.go`.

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

**Breaking:** aiwf records only human actors. Every command that takes `--actor` accepts
`human/<id>` and refuses any other role, such as `ai/claude` or `bot/ci`, before it
writes anything. `aiwf import` applies the same rule to the manifest's `actor:`, unless
`--actor` overrides it. `--principal` is gone from every command, and no command writes
`aiwf-principal`, `aiwf-on-behalf-of` or `aiwf-authorized-by`. An open `aiwf authorize`
scope no longer lets an agent act.

**To migrate:** an assistant that passed `--actor ai/<id> --principal human/<you>` drops
both flags, and the actor comes from `git config user.email`. A CI job that passed
`--actor bot/<id>` sets that email, or passes `--actor human/<id>` for the person who
answers for the job.

**For scripts:** a refused actor exits 2, where most commands exited 1 for a missing
principal or scope. The refusal is plain text on stderr even under `--format=json`, as it
already was for a malformed actor; only `aiwf archive` and `aiwf import` print a JSON
envelope. With no usable git identity, `aiwf whoami` exits 2 instead of 1, and a first
`aiwf init` exits 2 instead of 3. An id that holds a no-break space, any other Unicode
space or a control character is refused.

Commits that already carry the three trailers still show in `aiwf history`, and
`aiwf check` still reads them.

## Decisions made during implementation

- (none)

## Validation

Measured 2026-12-29 at `791d82843`, Linux 7.0.14, git 2.51.1, go1.25.12. Each command was
expected to exit 0, and did, unless its line says otherwise.

- `go vet ./...`, `make lint` and `go build ./cmd/aiwf`.
- `go test -count=1 -skip '^TestFSMHistoryConsistent_PerfBudget$' ./...`, run as four
  parallel parts that together ran every test, then
  `go test -count=1 -run '^TestFSMHistoryConsistent_PerfBudget$' ./internal/check` alone,
  since it measures time.
- `aiwf check --since cf2f03b2f`, built from this branch, where `cf2f03b2f` is the commit
  the branch starts from: 0 errors. Without `--since`, a branch that has no upstream skips
  every check of the commits a push would carry, the instruction-file fence among them.
- Commitment 9 in `CLAUDE.md` (M-0368/AC-6): `grep -niE 'principal|authorize|may be an
  LLM|\bbot\b' CLAUDE.md`, expected no match, observed none (exit 1).

## Deferrals

- G-0800: the policy against a second identity regex misses most copies. It predates this
  milestone.

## Reviewer notes

The deciding review read `ff080f447` and found no code defect in the change. Everything
committed after it is text: planning records, design docs, initiatives and the README of the
Claude baseline.

What this milestone obliges a later change to do:

- **A new command that takes `--actor` needs an entry in `actorCommandArgs`**
  (`internal/cli/integration/human_actor_test.go`). Owner: whoever adds the command.
  Retires with the flag.
- **No command registers `--principal`** (`TestNoCommand_AcceptsPrincipal`). Owner: whoever
  adds a command. Retires if a decision brings principals back.
- **No code outside tests writes the three trailers** (`PolicyNoDelegationTrailerWrites`).
  Owner: M-0369, which extends it to the scope and branch trailers. Retires with the constants.
- **No shipped text offers `--principal` or a non-human actor**
  (`PolicyNoNonHumanActorOffers`). Owner: whoever edits a skill, the help or a design doc.
  M-0369 removes its exemption for the `aiwf-authorize` skill. Retires if a decision admits
  other actors.
- **No sovereign-act actor rule in the legal-workflow spec**
  (`TestRules_NoSovereignActActorRule`). Owner: M-0369, which removes `GlobalRules()`.

Left as they are:

- The refusal ignores `--format=json` on every command but `archive` and `import`. It takes
  the path a malformed actor already took, and G-0456 declined to change that path.
- The two bans match the usual spellings. A trailer key held in a variable, or an offer
  worded another way, is left to review.
- `TestRules_NoSovereignActActorRule` overlaps the generated-document test. Only it fails
  when the rule returns together with a regenerated document.
- No verb passes `gitops.ValidateTrailer` a principal, on-behalf-of or authorized-by
  trailer. Its cases for them go in M-0369.
- `internal/check` keeps its own copy of the identity shape, `roleIDOK`, until M-0370.
- R-RULE-067 partly repeats R-RULE-065 in `docs/design/legal-workflows-audit.md`.
