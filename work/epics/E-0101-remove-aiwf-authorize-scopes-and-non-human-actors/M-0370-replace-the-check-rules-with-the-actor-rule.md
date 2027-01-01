---
id: M-0370
title: Replace the check rules with the actor rule
status: in_progress
parent: E-0101
depends_on:
    - M-0368
tdd: required
acs:
    - id: AC-1
      title: aiwf check reports a non-human actor without a human principal
      status: met
      tdd_phase: done
    - id: AC-2
      title: aiwf check reports an aiwf commit with no aiwf-actor
      status: met
      tdd_phase: done
    - id: AC-3
      title: aiwf check passes on this repository
      status: met
      tdd_phase: done
    - id: AC-4
      title: aiwf check emits none of the codes E-0101 removes
      status: met
      tdd_phase: done
    - id: AC-5
      title: audit-only-with-force is the only coherence rule
      status: met
      tdd_phase: done
    - id: AC-6
      title: forced-untrailered names a missing human actor
      status: met
      tdd_phase: done
    - id: AC-7
      title: The legal-workflow spec has no agent, isolation or scope-reach rules
      status: met
      tdd_phase: done
    - id: AC-8
      title: aiwf check warns when a shallow clone hides history
      status: met
      tdd_phase: done
---

## Goal

`aiwf check` judges a commit's actor with one rule, and no rule judges a scope, a
principal or an agent's branch.

## Closes

- G-0550: `aiwf check` reports a commit that carries `aiwf-force` and no `aiwf-actor`
  (M-0370/AC-2).
- G-0751: `aiwf check` no longer looks up the commit `aiwf-authorized-by` names, so a
  rebase cannot make that lookup fail (M-0370/AC-4).
- G-0779: the `isolation-escape` rule goes, and with it the agent commits it skipped
  (M-0370/AC-4).
- G-0791: `aiwf check` no longer judges whether a scope was paused or ended when a commit
  landed, so a merge cannot turn an accepted agent commit into an error (M-0370/AC-4).

## Context

After M-0368 no verb can write a non-human actor, so the rules that judge scopes and
agent commits have only old history and hand-made commits to read. They go before
`authorize` does, because they depend on it: four of their hints tell the reader to run
it, and some of their tests run it to open a scope.

## Acceptance criteria

### AC-1 — aiwf check reports a non-human actor without a human principal

A commit that carries `aiwf-verb` or `aiwf-force` and a well-formed actor that is not
`human/<id>` is reported at error severity, unless it also carries a human
`aiwf-principal`. **Edge cases**: a principal that is not `human/<id>`, which is
reported; an old agent commit with a human principal, with or without a scope, which
passes; a commit named by `aiwf acknowledge illegal`, which passes; a commit reachable
only through a merge, which is judged; a malformed actor, which
`provenance-actor-malformed` keeps reporting, so that one commit draws one finding.
**Code references**: `RunProvenance` in `internal/check/provenance.go`.

### AC-2 — aiwf check reports an aiwf commit with no aiwf-actor

A commit that carries `aiwf-verb` or `aiwf-force` and no `aiwf-actor` is reported at
error severity, wherever it sits in the history of HEAD. **Edge cases**: `aiwf-force`
with no `aiwf-verb`, the shape G-0550 records; an empty actor value; an acknowledged
commit, which passes; a commit with no aiwf trailer, which this rule leaves to the
untrailered audit. **Code references**: `RunProvenance` in
`internal/check/provenance.go`.

### AC-3 — aiwf check passes on this repository

`aiwf check` run on this repository with the new rules exits 0. Its history holds agent
commits made under scopes, so this shows on real commits that the exemption in
M-0370/AC-1 covers what aiwf wrote. The evidence is a record: the command, the
expectation, the output, the commit and the binary it was built from. The same commit
shapes are pinned by fixtures in M-0370/AC-1 and M-0370/AC-2.

### AC-4 — aiwf check emits none of the codes E-0101 removes

No code in the check layer emits `provenance-authorized-by-malformed`,
`provenance-no-active-scope`, `provenance-principal-non-human`,
`provenance-on-behalf-of-non-human`, `provenance-force-non-human`,
`provenance-audit-only-non-human`, `provenance-trailer-incoherent`, a
`provenance-authorization-*` code or an `isolation-escape` code, and no hint, command
help, shipped skill or `README.md` names one. **Edge cases**: the help of
`aiwf acknowledge illegal`, which lists several; the `aiwf-authorize` skill, exempt since
M-0369 deletes it; `provenance-actor-malformed`,
`provenance-untrailered-scope-undefined`, `promote-on-wrong-branch` and
`id-rename-untrailered` stay; `provenance-trailer-incoherent` stays as the code of the
verb refusal in M-0370/AC-5. **Code references**: `internal/check/provenance.go`,
`internal/check/isolation_escape.go`, `internal/check/reflog_walk.go`,
`internal/cli/check/isolation_escape_oracle.go`, `internal/check/hint.go`,
`internal/cli/acknowledge/illegal.go`, `internal/skills/`.

### AC-5 — audit-only-with-force is the only coherence rule

Of the trailer sets the coherence domain generates, the verb layer refuses exactly
those carrying both `aiwf-audit-only` and `aiwf-force`. **Edge cases**: either trailer
alone passes; `verb.Apply` still refuses the pair for every verb, and the policy that
keeps that guard at one call site still holds. **Code references**: `coherenceRuleSpecs`,
`CheckTrailerCoherence` and `CheckForceTrailerCoherence` in
`internal/verb/coherence.go`; `internal/policies/coherence_guard_chokepoint.go`.

### AC-6 — forced-untrailered names a missing human actor

`fsm-history-consistent/forced-untrailered` says that the sovereign transition has
neither a human actor nor `aiwf-force`, and fires for the commits it fires for today.
**Edge cases**: a plain `git commit` with no actor at all, the case its present message
misdescribes as a "non-human actor"; an old agent commit; an acknowledged commit, which
passes. **Code references**: the `forced-untrailered` finding in
`internal/check/fsm_history_consistent.go`.

### AC-7 — The legal-workflow spec has no agent, isolation or scope-reach rules

The branch spec holds no cell for an agent commit or an `isolation-escape` code,
`GlobalRules()` has no scope-reach rule, and `docs/reference/workflow-legality.md`
matches its generator. `authorize`'s own cells stay for M-0369, pinned by its tests.
**Edge cases**: the detached-HEAD scenarios cover both, so only their agent-commit cases
go; the cells for `promote-on-wrong-branch` and `id-rename-untrailered` stay.
**Code references**: `internal/workflows/spec/rules.go`,
`internal/workflows/spec/branch/rules.go`,
`internal/workflows/spec/branch/rules_m0162_ac3.go`,
`internal/policies/m0162_ac4_bijection_test.go`.

### AC-8 — aiwf check warns when a shallow clone hides history

In a shallow clone, `aiwf check` reports one warning that commits beyond the shallow
boundary were not judged, with a hint to run `git fetch --unshallow` or to set
`fetch-depth: 0` in CI. **Edge cases**: a full clone, which draws no warning; a shallow
clone with a finding of its own, which draws both; a shallow clone with none, which still
exits 0. The warning takes a code that names shallow history rather than isolation, with a
hint and a row in the `aiwf-check` skill. **Code references**: `isShallowRepository` in
`internal/cli/check/isolation_escape_oracle.go`, which moves before that file goes;
`RunProvenanceCheck` in `internal/cli/check/provenance.go`.

## Constraints

- No commit that passes `aiwf check` before this milestone is newly reported, with two exceptions. One is a commit whose last `aiwf-actor` is missing or malformed, or is not human while its last `aiwf-principal` names no human. The other is a commit that activates, finishes or cancels an epic and carries two `aiwf-actor` lines, a human's and then an agent's. In a repository where a ref points at a commit git no longer has, `promote-on-wrong-branch` also reports what it was silent about there.
- The actor rule reads every commit reachable from HEAD, not a recent range (ADR-0059). Where a shallow clone keeps it from doing so, `aiwf check` says so.

## Design notes

- ADR-0059 decides the actor rule and its exemption for old agent commits.
- The rule takes a finding code of its own (D-0113), with a hint and a row in the `aiwf-check` skill.
- D-0062 gets a note: its refusal of a cell registry stands, and what it says of the nine rules and their derived lists now covers one.
- What only the isolation rules use goes with them: the branch oracle, the reflog walk and the cherry-pick gathering. The shallow-clone warning stays under a new code, since it says when history was not judged. `promote-on-wrong-branch` reads the commit graph and the tips of the local branches, which stay; the second moves out of `isolation_escape_oracle.go`. It resolves a renumbered entity through `prior_ids` alone, because the commits it is given carry no `aiwf-prior-entity`.
- `TestPolicy_AcksHelperLift` lists the isolation rules among the readers of acknowledgments and changes with them.
- The release note says to ratify a newly reported commit with `aiwf acknowledge illegal`, as the epic's risk table promises.
- `roleIDOK` in `internal/check/provenance.go` is a second copy of the identity shape in `internal/gitops/trailers.go`, and accepts Unicode spaces and control characters that one refuses. The actor rule settles which of the two judges history.
- M-0368's release note ends by saying `aiwf check` still reads the three old trailers. This milestone's note corrects that if it stops being true.
- The two legal-workflows documents in `docs/design/` drop the same rules.

## Surfaces touched

- `internal/check/provenance.go`, `internal/cli/check/provenance.go`
- `internal/check/isolation_escape.go`, `internal/check/reflog_walk.go`
- `internal/verb/coherence.go`
- `internal/workflows/spec/`, `internal/policies/`

## Out of scope

- `aiwf authorize`, its spec cells and the rest of `GlobalRules()`: M-0369.
- The scope views in the readers, and deleting `internal/scope`: M-0371.
- G-0765, the untrailered audit missing a merged branch's commits.

## Dependencies

- M-0368: until verbs refuse a non-human actor, removing these rules would leave agent commits unjudged.

## References

- E-0101, ADR-0059, ADR-0040, D-0062, D-0113, G-0550

---

## Release note

**Changed:** `aiwf check` has a new rule for who made a commit. A commit that carries
`aiwf-verb`, `aiwf-force`, `aiwf-force-for` or `aiwf-audit-only` must name a human in
`aiwf-actor`; otherwise it is an error, `provenance-no-human-actor`. A commit an older
release made for an agent passes this rule when its `aiwf-principal` names the human. The
rule reads every commit reachable from HEAD, as the rules it replaces did, and reads a
trailer the way git does, so `Aiwf-Verb:` and `aiwf-verb :` count too.

**Still an error in old history:** an agent commit made by an `aiwf contract` command, which
recorded no principal, and an agent commit that activated, finished or cancelled an epic,
which `fsm-history-consistent/forced-untrailered` reports.

**Newly reported:** a commit with one of those four trailers and no `aiwf-actor`. No aiwf
command writes one, so it was made by hand or by another tool; a wrap commit typed without its
`aiwf-actor` line is one. If it is not pushed yet, add the line with
`git commit --amend --trailer "aiwf-actor: human/<id>"`, or drop the commit and make the change
with the aiwf command. Otherwise ratify it with
`aiwf acknowledge illegal <sha> --reason "..."`.

**Removed:** the findings about scopes, principals and agent commits:
`provenance-no-active-scope`, `provenance-authorization-missing`,
`provenance-authorization-out-of-scope`, `provenance-authorization-ended`,
`provenance-authorization-paused`, `provenance-authorized-by-malformed`,
`provenance-principal-non-human`, `provenance-on-behalf-of-non-human`,
`provenance-force-non-human`, `provenance-audit-only-non-human`,
`provenance-trailer-incoherent`, `isolation-escape`, `isolation-escape-oracle-failure` and
`isolation-escape-orphaned-ai-commit`. `aiwf check` no longer reads `aiwf-on-behalf-of` or
`aiwf-authorized-by`, and no longer says that an agent worked on the wrong branch.

**Renamed:** `isolation-escape-shallow-clone` is now `shallow-history`. It is still a warning,
and says that commits beyond a shallow clone's boundary were not judged. In CI, set
`fetch-depth: 0` on `actions/checkout`.

**Changed:** `fsm-history-consistent/forced-untrailered` says that the commit has no human
actor, and its hint no longer tells a person to use `--force`. When a commit carries two
`aiwf-actor` lines it judges the last: adding a human's line with `git commit --amend` clears
it, and an agent's line after a human's is now reported.

**Fixed:** two cases of `promote-on-wrong-branch`. One ref pointing at a commit git no
longer has, such as a branch or a tag, made it report nothing in the whole repository; it now
judges nothing against such a branch and still reports an activation misplaced elsewhere. A tag
with the name of the trunk or of an epic's branch made it report a correct activation there.

## Decisions made during implementation

- D-0114: a commit written by hand that clears a finding, with `aiwf-force-for` or
  `aiwf-audit-only`, is judged by the actor rule too.

M-0370/AC-5 names `coherenceRuleSpecs`, `CheckTrailerCoherence` and a generated coherence
domain. They went with the rules they served; `CheckForceTrailerCoherence` holds the one that
remains.

Which of the two identity shapes judges history, left open under Design notes, is the looser
one; the comment on `roleIDOK` in `internal/check/provenance.go` says why.

## Validation

Measured 2026-12-30 on Linux 7.0.14, git 2.51.1, go1.25.12.

- `make ci` at `be94dda16`: expected exit 0; observed exit 0. It runs vet, the linters, every
  test with the race detector, the coverage gate and the self-check. On a loaded machine it
  can fail on `TestFSMHistoryConsistent_PerfBudget` alone (G-0730).

### M-0370/AC-3

Measured in this repository's full clone at `be94dda16`, with a binary built from that
commit. The warnings depend on which branches the clone holds; the exit code does not.

- `aiwf check`: expected exit 0 and no error; observed exit 0, 0 errors, 21 warnings.
  Nineteen are `terminal-entity-not-archived`, one is `archive-sweep-pending`, and one is
  `provenance-untrailered-scope-undefined`, because the branch has no upstream.
- `aiwf check --since origin/main`, with `origin/main` at `ffee82aab`, which also runs the
  checks that need a range: expected exit 0; observed exit 0, 0 errors, and the first two
  kinds of warning.
- The agent commits among those reachable from HEAD, counted from the trailers in
  `git log HEAD`: 92 carry `aiwf-verb` and an actor that is not `human/<id>`. Each has a
  human `aiwf-principal` and an `aiwf-on-behalf-of`. No commit the rule judges lacks an
  actor.
- `aiwf check` from a build that differs only in `actorFinding` ignoring the principal:
  expected to report agent commits; observed exit 1 with 87 `provenance-no-human-actor`
  errors. The other 5 are commits `aiwf acknowledge illegal` names. The exemption in
  M-0370/AC-1 is therefore what lets the 87 pass.

## Deferrals

- G-0801: the shipped skills call `provenance-untrailered-entity-commit` a warning, and it is an
  error.
- G-0802: a commit can clear its own finding with `aiwf-force-for: HEAD`.
- G-0803: one broken ref silences `fsm-history-consistent`.
- G-0804: a `trailer.separators` value that does not start with a colon makes `aiwf check`
  misread trailers.
- G-0805: `promote-on-wrong-branch` reports correct activations when the local trunk branch is
  missing or cut short.

## Reviewer notes

The deciding review read `15a393fb8`, and its reach ends there. It found no defect in the code
that a test does not pin, Deferrals does not list, or this section does not decline.

What this milestone obliges later changes to do:

- No string in `internal/check` or `internal/cli`, no shipped skill and no line of `README.md`
  may name a removed finding code. `TestRemovedFindingCodes_AreNamedNowhere` holds this. M-0369
  drops its exemption for the `aiwf-authorize` skill; the ban stays.
- No rule of the legality spec may use a removed finding code, a `scope-` precondition or the
  role of a commit's actor. `TestLegalitySpec_JudgesNoScopeOrAgentCommit` holds this for as
  long as ADR-0059 stands. M-0369 drops its `GlobalRules()` call.
- A second coherence rule over the trailers that say who acted, for whom and on what
  authority, or over `aiwf-force` and `aiwf-audit-only`, has to change
  `TestCheckForceTrailerCoherence_RefusesOnlyAuditOnlyWithForce`.
- Renaming `CheckHumanActor` means editing the rows of `docs/design/legal-workflows-audit.md`
  that cite it, and `TestM0293_AuditCatalogueCitesTheSeamThatRefuses`, which holds the rows to
  that name. No test fails on the rename itself.
- A new trailer that clears a finding belongs in `actorJudgedTrailers` for as long as D-0114
  stands. No test enforces it.
- A new caller of `CommitDAG` has to check that the graph holds a branch tip before it reads a
  missing ancestry as an answer. A comment in `internal/check/commit_dag.go` says so, and no
  test enforces it.

Declined:

- Beside a `Signed-off-by:` or `(cherry picked from commit …)` line, the actor rule judges a
  line whose key ends in a no-break space, which git does not read as a trailer. No aiwf
  command writes one.
- A 0x1f byte in a commit's subject hides its trailers from the actor rule. `aiwf import`
  passes one through, and its commit names a human.
- In a repository with SHA-256 object ids, `aiwf acknowledge illegal` refuses a full id.
- The ban on removed codes misses a glob such as `provenance-authorization-*`, which nothing
  writes, and a check that reported the constant `verb.CodeProvenanceTrailerIncoherent`.
- `TestM0162_AC1_RetainedSet` overlaps two other tests. It is older than this milestone.
- Shorter forms of `actorFinding`, `shallow_history.go`, `coherence.go` and
  `findEntityBodyPath`, and four one-line guards that could go, would save little and fix
  nothing.
