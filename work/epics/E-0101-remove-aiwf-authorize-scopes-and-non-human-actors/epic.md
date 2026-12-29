---
id: E-0101
title: Remove aiwf authorize, scopes and non-human actors
status: active
---

## Goal

Remove `aiwf authorize`, its scopes and non-human actors, so that every actor aiwf
records from now on is `human/<id>` and no check depends on an agent declaring
itself.

## Context

- A non-human actor exists only when a caller passes `--actor` with a role other
  than `human` (`internal/cli/cliutil/actor.go`) or an `aiwf import` manifest names
  one (`internal/cli/importcmd/importcmd.go`); otherwise the actor is `human/`
  followed by the local part of `git config user.email`. Scopes act only on such
  callers. ADR-0059 records why that leads to removal, and how little scopes were
  used.
- The epic changes the provenance commitment in `CLAUDE.md`, a kernel-level change.
- ADR-0057 and ADR-0058 depend on parts of the removed surface; ADR-0059 names
  which.

## Scope

- **The ADR.** Accept ADR-0059, which decides the removal and the actor rule.
  Supersede the records it supersedes, reject ADR-0001, and add its note to the
  records it keeps in force. D-0113 decides how a verb refuses a non-human actor and
  revises what ADR-0059 says of ADR-0013.
- **The verb.** Remove `aiwf authorize` and the automatic scope end at a terminal
  promote or cancel.
- **Actors.** Refuse a non-human actor at every verb, `aiwf init` and the contract
  verbs included, whether it comes from `--actor` or an `aiwf import` manifest, and
  remove `--principal`.
- **Trailers.** Stop writing `aiwf-principal`, `aiwf-on-behalf-of`,
  `aiwf-authorized-by`, `aiwf-scope`, `aiwf-scope-ends`, `aiwf-branch` and
  `aiwf-branch-sha`.
- **Old history.** Keep every removed trailer readable in old commits: readers still
  show the principal of an old agent commit, and `authorize` stays a recognized
  historical verb, so `aiwf check --since` reaching an old `authorize` commit
  reports nothing about its verb, while the commit-msg hook refuses `authorize` in
  a new commit.
- **Check rules.** Replace the rules that judge scopes, principals or non-human
  actors with the actor rule ADR-0059 decides, keeping
  `fsm-history-consistent/forced-untrailered`. Removed:
  - the `provenance-authorization-*` rules, `provenance-authorized-by-malformed`,
    `provenance-no-active-scope`, and the rules on principals, `on-behalf-of` and
    non-human `--force` or `--audit-only`;
  - the `isolation-escape` family, its branch oracle, and the reflog walk for
    orphaned agent commits, except the shallow-clone warning, which is kept under a
    code of its own;
  - the human checks in the sovereign-act gate, `acknowledge illegal` and
    `acknowledge mistag`, and the principal handling in `archive` and `import`;
  - the legal-workflow table's global rules, with the `GlobalRules()` accessor that
    holds them, and the branch cells for `authorize` and agent commits
    (`internal/workflows/spec/rules.go`, `internal/workflows/spec/branch/rules.go`).

  `provenance-untrailered-scope-undefined`, the untrailered audit's warning that
  its range could not be resolved, stays, and so does `provenance-actor-malformed`.
  `forced-untrailered`'s message changes to
  name a missing human actor rather than a non-human one.
- **Readers.** Remove the scope views from `aiwf history` (with
  `--show-authorization`) and `aiwf show`, the scope rows in the HTML render, and
  `aiwf status`'s use of `authorize` commits to match worktrees to entities. Remove
  `internal/scope`'s state machine; the commit type that `trailer-verb-unknown` and
  `promote-on-wrong-branch` read moves elsewhere.
- **Skills and docs.** Delete the `aiwf-authorize` skill, and check that
  `aiwf update` then removes it from a consumer repository. Rewrite the provenance
  commitment in `CLAUDE.md` and `docs/design/design-decisions.md` as ADR-0059
  decides. Update every shipped skill and ritual that describes authorize, scopes
  or non-human actors, the root help, `aiwf doctor`'s detached-HEAD advisory,
  `README.md`, `docs/design/provenance-model.md` and the two
  legal-workflows documents in `docs/design/`, and regenerate
  `docs/reference/workflow-legality.md`.
- **Tests beyond the unit tests.** Update the policy tests and allowlists under
  `internal/policies` that pin the removed surface, the stress scenario that opens a
  scope (`internal/stresstest/archive_during_active_scope.go`), and the Playwright
  fixture and render spec that run `aiwf authorize` (`e2e/playwright/`).
- **E-0100's specs.** Delete the scope spec (`spec/scope/`,
  `conformance/adapter_scope.*`, `conformance/margin_scope`) and rewrite
  `spec/check_test.py`'s cases on the operation records; update the operation
  chapter where it describes authorize or the scope machine.
- **Records.** Revise ADR-0057 and ADR-0058 to drop the dependencies ADR-0059
  names in them. Supersede ADR-0013 by ADR-0059, with a note on ADR-0059 and a
  corrected note on D-0077 (D-0113). Add a note to ADR-0006, which lists the
  `aiwf-authorize` skill as shipped. Cancel E-0019. Close the open gaps whose subject
  is the removed surface — G-0460, G-0544, G-0706, G-0751, G-0752, G-0755, G-0766,
  G-0776, G-0779, G-0786, G-0787, G-0788, G-0790, G-0791, G-0792 and G-0796, and any
  filed against that surface before the epic closes. Close G-0550, which the actor
  rule fixes. Each closes as `addressed` by the milestone that ends the behaviour it
  describes.
  Narrow G-0060, G-0157, G-0282, G-0459, G-0553, G-0638, G-0651, G-0789 and E-0074 to
  what remains of them without authorize. Add a note to D-0062 once the coherence
  rules it governs are reduced to `audit-only-with-force`: it decides how they are
  declared, and it cites D-0060, which ADR-0059 supersedes.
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
- G-0765, the untrailered audit missing a merged branch's commits. The actor rule
  does not share it: it judges every commit reachable from HEAD.

## Constraints

- No commit that passes `aiwf check` today is newly reported for the trailers or
  actors this epic removes.
- Every changed verb still produces exactly one commit or none.

## Success criteria

- [ ] `aiwf authorize` is not a command, and no verb accepts `--principal`.
- [ ] A verb given a non-human actor, by `--actor` or by an `aiwf import`
      manifest, refuses before writing.
- [ ] No verb writes any of the trailers listed under *Scope*.
- [ ] `aiwf check` reports an error for an aiwf commit whose actor is not
      `human/<id>` and that carries no human `aiwf-principal`, and for one with no
      `aiwf-actor`.
- [ ] `aiwf check` passes on this repository, whose history holds commits made under
      scopes and by non-human actors.
- [ ] In a shallow clone, `aiwf check` warns that part of the history was not judged.
- [ ] `aiwf history` and `aiwf show` display an old `authorize` commit with its
      actor, verb and date and no scope state, and still show the principal of an
      old agent commit.
- [ ] The HTML render shows no scope rows, and its end-to-end specs pass.
- [ ] A search of `internal/skills`, `docs/design`, `README.md` and `CLAUDE.md` for
      `authorize`, `--principal` and `aiwf-on-behalf-of` finds them only where a
      historical format is described.
- [ ] `docs/reference/workflow-legality.md` matches its generator's output.
- [ ] `aiwf update` in a consumer repository that holds the `aiwf-authorize` skill
      removes it.
- [ ] ADR-0057 and ADR-0058 keep none of the dependencies ADR-0059 names in them.
- [ ] The tests of `spec/check.py` run with no `spec/scope/` in the tree.
- [ ] `make ci` passes.
- [ ] ADR-0059 is accepted, every record it supersedes is `superseded`, ADR-0001 is
      `rejected`, and every record it keeps in force carries its note.
- [ ] Every gap and record named under *Scope* has the status, or the narrowed
      body, given there.

## Open questions

- (none)

## Risks

| Risk | Impact | Mitigation |
|---|---|---|
| A consumer repository whose history holds an aiwf commit with no `aiwf-actor`, or with a non-human actor and no human principal, gets an error from every `aiwf check` after upgrading | low | aiwf writes an actor on every commit. Only a contract verb run with `--actor`, in a release before M-0368, wrote a non-human actor with no principal, and `aiwf check` already reports that commit. The release note says to ratify each with `aiwf acknowledge illegal` |
| A reader or rule outside the listed surface still keys on a removed trailer | med | each removal milestone runs `aiwf check`, `aiwf history` and `aiwf show` on this repository; `aiwf-branch-sha` is on no commit in `main`, so its readers are covered by unit tests instead |

## Milestones

- `M-0368` — Record only human actors: refuse any other at every verb, and remove
  `--principal` · depends on: —
- `M-0370` — Replace the check rules on scopes, principals and agent commits with the
  actor rule · depends on: `M-0368`
- `M-0369` — Remove `aiwf authorize`, its trailers, skill, specs and docs, and settle
  the records that name it · depends on: `M-0370`
- `M-0371` — Remove the scope views from the readers and the render · depends on:
  `M-0369`

## References

- ADR-0059: the decision, with the records it supersedes, the one it rejects and
  the records it keeps in force with a note.
- D-0113: the refusal of a non-human actor, and the end of `GlobalRules()`.
- ADR-0057 and ADR-0058: proposed; revised here.
- E-0100: its scope spec is deleted here; its operation spec stays.
- E-0019: cancelled; it builds on authorize scopes.
- E-0074: its `Authorize` entry goes.
- `docs/design/provenance-model.md`, `internal/cli/cliutil/actor.go`,
  `internal/cli/check/provenance.go`, `internal/verb/authorize.go`, `internal/scope/`.
