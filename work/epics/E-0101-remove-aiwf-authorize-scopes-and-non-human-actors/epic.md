---
id: E-0101
title: Remove aiwf authorize, scopes and non-human actors
status: proposed
---

## Goal

Remove `aiwf authorize`, its scopes and non-human actors, so that every actor aiwf
records from now on is `human/<id>` and no check depends on an agent declaring
itself.

## Context

- A non-human actor exists only when a caller passes `--actor` with a role other
  than `human` (`internal/cli/cliutil/actor.go`); without the flag the actor is
  `human/` followed by the local part of `git config user.email`. Scopes, and every
  rule that asks whether the actor is human, act only on such callers. The epic's
  ADR records why that leads to removal.
- No scope has been opened in this repository since 2026-07-21
  (`git log --grep '^aiwf-verb: authorize'`).
- The epic changes the provenance commitment in `CLAUDE.md`, a kernel-level change.
- ADR-0057 takes its id shape and generator from ADR-0056, and ADR-0058 requires
  ADR-0056's scope ids before an amended commit is written.

## Scope

- **The ADR.** Retires authorize, scopes and non-human actors; supersedes or amends
  the records under *References*, each confirmed there; rewrites the provenance
  commitment in `CLAUDE.md` and `docs/design/design-decisions.md` as it decides;
  settles the actor rule's range (see *Open questions*).
- **The verb.** Remove `aiwf authorize` and the automatic scope end at a terminal
  promote or cancel.
- **Actors.** Refuse an `--actor` whose role is not `human` at every verb, and remove
  `--principal`.
- **Trailers.** Stop writing `aiwf-principal`, `aiwf-on-behalf-of`,
  `aiwf-authorized-by`, `aiwf-scope`, `aiwf-scope-ends`, `aiwf-branch` and
  `aiwf-branch-sha`.
- **Old history.** Keep every removed trailer readable in old commits: readers still
  show the principal of an old agent commit, and `authorize` stays a recognized
  historical verb, so `aiwf check --since` reaching an old `authorize` commit
  reports nothing about its verb.
- **Check rules.** Replace the rules that judge scopes or test whether an actor is
  human with one rule: the actor of every aiwf commit in the checked range is
  `human/<id>`. Removed:
  - the `provenance-authorization-*` rules, `provenance-authorized-by-malformed`,
    `provenance-no-active-scope`, and the rules on principals, `on-behalf-of` and
    non-human `--force` or `--audit-only`;
  - the `isolation-escape` family, its branch oracle, and the reflog walk for
    orphaned agent commits;
  - `fsm-history-consistent/forced-untrailered`;
  - the human checks in the sovereign-act gate, `acknowledge illegal` and
    `acknowledge mistag`, and the principal handling in `archive` and `import`;
  - the authorize entries in the legal-workflow table's global rules, and the
    branch cells for `authorize` and agent commits
    (`internal/workflows/spec/rules.go`, `internal/workflows/spec/branch/rules.go`).

  `provenance-untrailered-scope-undefined`, the warning that the checked range
  could not be resolved, stays.
- **Readers.** Remove the scope views from `aiwf history` (with
  `--show-authorization`) and `aiwf show`, the scope rows in the HTML render, and
  `aiwf status`'s use of `authorize` commits to match worktrees to entities. Remove
  `internal/scope`'s state machine; the commit type that `trailer-verb-unknown` and
  `promote-on-wrong-branch` read moves elsewhere.
- **Skills and docs.** Delete the `aiwf-authorize` skill, which `aiwf update` then
  removes from consumer repositories (`internal/skills/ownership.go`). Update every
  shipped skill and ritual that describes authorize, scopes or non-human actors,
  `README.md`, `docs/design/provenance-model.md` and the two legal-workflows
  documents in `docs/design/`, and regenerate `docs/reference/workflow-legality.md`.
- **Tests beyond the unit tests.** Update the policy tests and allowlists under
  `internal/policies` that pin the removed surface, the stress scenario that opens a
  scope (`internal/stresstest/archive_during_active_scope.go`), and the Playwright
  fixture and render spec that run `aiwf authorize` (`e2e/playwright/`).
- **E-0100's specs.** Delete the scope spec (`spec/scope/`,
  `conformance/adapter_scope.*`, `conformance/margin_scope`) and rewrite
  `spec/check_test.py`'s cases on the operation records; update the operation
  chapter where it describes authorize or the scope machine.
- **Records.** Revise ADR-0057 to define its own id shape without ADR-0056, and
  ADR-0058 to drop its ADR-0056 precondition. Cancel E-0019. Close the open gaps whose
  subject is the removed surface — G-0460, G-0544, G-0706, G-0751, G-0752, G-0755,
  G-0766, G-0776, G-0779, G-0786, G-0787, G-0788, G-0790, G-0791, G-0792 and G-0796,
  and any filed against that surface before the epic closes — and narrow G-0157,
  G-0459, G-0550, G-0638 and E-0074 to what remains of them without authorize.
- **Release note.** The release that ships this epic names the removed verb, flags
  and trailers.

## Out of scope

- Building ADR-0057 or ADR-0058: decided after the TDD-phase evidence epic, from a
  measurement of the planning commits that remain.
- Replacing TDD phases with test evidence: a later epic.
- Identity for an autonomous agent that carries its own git identity: designed when
  such an agent is used.
- The dated audit records under `spec/operation/audit/`: they record what was found
  on their dates.
- Commits reached only through a merge's second parent, which the checked range
  does not walk (G-0765): the actor rule inherits that range.

## Constraints

- E-0100 is wrapped before work starts.
- No rule judges a commit already in history for the trailers or actors this epic
  removes.
- Every changed verb still produces exactly one commit or none.

## Success criteria

- [ ] `aiwf authorize` is not a command, and no verb accepts `--principal`.
- [ ] A verb given an `--actor` whose role is not `human` refuses before writing.
- [ ] No verb writes any of the trailers listed under *Scope*.
- [ ] `aiwf check` reports an error for an aiwf commit in the checked range whose
      actor is not `human/<id>`.
- [ ] `aiwf check` passes on this repository, whose history holds commits made under
      scopes and by non-human actors.
- [ ] `aiwf history` and `aiwf show` display an old `authorize` commit with its
      actor, verb and date and no scope state, and still show the principal of an
      old agent commit.
- [ ] The HTML render shows no scope rows, and its end-to-end specs pass.
- [ ] A search of `internal/skills`, `docs/design`, `README.md` and `CLAUDE.md` for
      `authorize`, `--principal` and `aiwf-on-behalf-of` finds them only where a
      historical format is described.
- [ ] `docs/reference/workflow-legality.md` matches its generator's output.
- [ ] ADR-0057 and ADR-0058 state no dependency on ADR-0056.
- [ ] The tests of `spec/check.py` run with no `spec/scope/` in the tree.
- [ ] `make ci` passes.
- [ ] Every record and gap named under *Scope* and *References* has the status, or
      the narrowed body, the ADR gives it.

## Open questions

| Question | Blocking? | Resolution path |
|---|---|---|
| Which commits does the actor rule judge, and does it report an aiwf commit with no `aiwf-actor` (G-0550)? The rules it replaces walk every commit reachable from HEAD, which includes old agent commits; the untrailered audit's range (`@{u}..HEAD`, or `--since`) is unresolved on a branch's first push. | yes, for the check-rule milestone | the ADR |
| Is D-0032 superseded, or amended to keep its approve-then-execute rule without the sovereign-act gate? Are ADR-0010, ADR-0012 and ADR-0013 superseded or amended? | no | the ADR |
| Do the scope gaps close as `addressed`, by the commit that removes their code, or as `wontfix`? | no | milestone planning |

## Risks

| Risk | Impact | Mitigation |
|---|---|---|
| A consumer repository that holds unpushed agent or `authorize` commits when it upgrades finds them refused at push | med | the release note says to push them before upgrading; the ADR's range decision states how a commit in that window is judged |
| A reader or rule outside the listed surface still keys on a removed trailer | med | each removal milestone runs `aiwf check`, `aiwf history` and `aiwf show` on this repository; `aiwf-branch-sha` is on no commit in `main`, so its readers are covered by unit tests instead |

## Milestones

Candidates, refined and allocated by `aiwfx-plan-milestones`; each updates the policy
tests that pin its surface:

- The ADR and the record changes · depends on: —
- Remove the verb, non-human actors and the trailer writers, keeping old history
  readable · depends on: the ADR
- Replace the check rules with the actor rule, including the legal-workflow table's
  entries · depends on: the verb removal
- Remove the scope views from the readers and the render · depends on: the verb
  removal
- Skills, rituals, docs, the end-to-end fixture, the stress scenario and E-0100's
  scope spec · depends on: the verb removal

## References

- Superseded or amended by this epic's ADR, each confirmed there: ADR-0056,
  ADR-0047, ADR-0040, ADR-0013, ADR-0012 (its `AuthorizeKindError`), ADR-0010 (its
  rule that agent work happens on a ritual branch), D-0006, D-0014, D-0017, D-0018,
  D-0019, D-0059, D-0060, D-0061, D-0081, D-0111 and D-0112.
- D-0032: the assistant runs a sovereign act after an approve/deny gate; see *Open
  questions*.
- ADR-0057 and ADR-0058: proposed; revised here.
- E-0100: its scope spec is deleted here; its operation spec stays.
- E-0019: cancelled; it builds on authorize scopes.
- E-0074: its `Authorize` entry goes.
- `docs/design/provenance-model.md`, `internal/cli/cliutil/actor.go`,
  `internal/cli/check/provenance.go`, `internal/verb/authorize.go`, `internal/scope/`.
