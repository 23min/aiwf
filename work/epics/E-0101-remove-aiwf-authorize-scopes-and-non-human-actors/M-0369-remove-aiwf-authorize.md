---
id: M-0369
title: Remove aiwf authorize
status: in_progress
parent: E-0101
depends_on:
    - M-0370
tdd: required
acs:
    - id: AC-1
      title: aiwf authorize is not a command
      status: met
      tdd_phase: done
    - id: AC-2
      title: No verb writes the scope or branch trailers
      status: met
      tdd_phase: done
    - id: AC-3
      title: trailer-verb-unknown accepts an old authorize commit
      status: met
      tdd_phase: done
    - id: AC-4
      title: The commit-msg hook refuses a new authorize commit
      status: met
      tdd_phase: done
    - id: AC-5
      title: The legal-workflow spec has no authorize or global rules
      status: met
      tdd_phase: done
    - id: AC-6
      title: No shipped skill, help text or doctor advice names aiwf authorize
      status: met
      tdd_phase: done
    - id: AC-7
      title: README and the design docs name the removed surface only as history
      status: met
      tdd_phase: done
    - id: AC-8
      title: aiwf update removes the aiwf-authorize skill
      status: met
      tdd_phase: done
    - id: AC-9
      title: The stress suite passes without authorize
      status: met
      tdd_phase: done
    - id: AC-10
      title: The end-to-end specs pass without authorize
      status: met
      tdd_phase: done
    - id: AC-11
      title: spec/check_test.py passes with no spec/scope
      status: met
      tdd_phase: done
---

## Goal

`aiwf authorize` is gone from the command line, the skills and the specs, and old
`authorize` commits stay recognized.

## Closes

- G-0706: no doc or shipped skill describes an agent's `--actor` with a principal, so none
  disagrees with the verbs about it (M-0369/AC-6, M-0369/AC-7).
- G-0786: there is no `--pause` or `--resume` to refuse a repeat of (M-0369/AC-1).
- G-0787: there is no `aiwf authorize` to act on an id two entities carry (M-0369/AC-1).

## Context

M-0368 leaves no actor that could work under a scope, and M-0370 leaves no rule that
reads one. What remains is the verb, the trailers it writes, the automatic scope end on
a terminal promote or cancel, and the text and tests that name them.

## Acceptance criteria

### AC-1 — aiwf authorize is not a command

`aiwf authorize` exits 2 as an unknown command, with any arguments. **Edge cases**: the
root help and shell completion no longer list it. **Code references**:
`internal/cli/authorize/`, its registration in `internal/cli/root.go`, and
`internal/verb/authorize.go`.

### AC-2 — No verb writes the scope or branch trailers

No non-test code builds an `aiwf-scope`, `aiwf-scope-ends`, `aiwf-branch` or
`aiwf-branch-sha` trailer. **Edge cases**: a terminal `promote` or `cancel` of an entity
whose history holds an open scope, which writes no `aiwf-scope-ends`. The policy M-0368
adds for the other three trailers covers these four as well. **Code references**:
`internal/verb/authorize.go`, `internal/cli/cliutil/provenance.go`.

### AC-3 — trailer-verb-unknown accepts an old authorize commit

`aiwf check --since <ref>` over a range holding an old `authorize` commit reports no
`trailer-verb-unknown` for it. **Edge cases**: opened, paused, resumed and ended
commits; a verb that never existed, which is still reported. **Code references**:
`RunTrailerVerbUnknown` in `internal/check/trailer_verb_unknown.go`,
`internal/cli/check/verbs.go`.

### AC-4 — The commit-msg hook refuses a new authorize commit

The commit-msg hook refuses a message carrying `aiwf-verb: authorize`, as it refuses any
unregistered verb. The check accepts old `authorize` commits (M-0369/AC-3), so the verb is
known to the check and not to the hook. **Edge cases**: an old `authorize` commit replayed
by a clean rebase or by `git cherry-pick --allow-empty`, for which git does not run the
hook. The test calls the hook on a message file. **Code references**: `runCommitMsg` in
`internal/cli/check/commit_msg.go`.

### AC-5 — The legal-workflow spec has no authorize or global rules

The branch spec and the global rules hold no rule for `authorize`, `GlobalRules()` no
longer exists, and `docs/reference/workflow-legality.md` matches its generator.
**Edge cases**: the drift tests that read both rule sets read `Rules()` alone; the
reference drops its global-restrictions section. **Code references**:
`internal/workflows/spec/rules.go`, `internal/workflows/spec/reference.go`,
`internal/workflows/spec/branch/rules.go`; `internal/policies/adr_0013_test.go`, removed
(D-0113).

### AC-6 — No shipped skill, help text or doctor advice names aiwf authorize

No shipped skill or ritual, command help text or `aiwf doctor` message names
`aiwf authorize`. **Edge cases**: doctor's detached-HEAD advisory, whose reason is
the promotes aiwf refuses there; the rituals `aiwfx-start-epic` and
`aiwfx-start-milestone`, whose delegation steps go; ADR-0006 lists the skill as shipped
and gets a note. The policy that resolves a skill's backticked verbs covers the skills;
the help and doctor text need a check of their own. **Code references**:
`internal/skills/`, `internal/cli/root.go`, `internal/cli/doctor/doctor.go`,
`internal/policies/skill_coverage.go`.

### AC-7 — README and the design docs name the removed surface only as history

A search of `README.md`, `docs/design/`, `docs/initiatives/` and `CLAUDE.md` for `authorize`, `--principal`
and `aiwf-on-behalf-of` finds them only where an old commit's format is described.
**Edge cases**: `docs/design/provenance-model.md`, which keeps the removed trailers as
the format of old commits; `docs/design/performance.md`, whose dated measurements stay;
the text on the scope views, which M-0371 removes with the views.
The evidence is the recorded search with a reason for each match kept; D-0102 rules out
a pinned sentence in `CLAUDE.md`. **Code references**: the files named here.

### AC-8 — aiwf update removes the aiwf-authorize skill

In a repository where an earlier aiwf installed the `aiwf-authorize` skill, `aiwf update`
removes it. **Edge cases**: both hosts, Claude Code and Codex; a file the user added to
the skill's folder, which is kept. **Code references**: `removeOwnedArtifact` in
`internal/skills/ownership.go`; the goldens in
`internal/cli/integration/testdata/claude-baseline/`.

### AC-9 — The stress suite passes without authorize

`make stress-tests` passes, and its catalog has no scenario that opens a scope. The
evidence is a record of the run, since `make ci` does not include it. **Edge cases**:
the refusal the scenario proves, promoting an epic to `done` while a child milestone is
unfinished, stays covered by `internal/verb/promote_epic_terminal_guard_test.go`.
**Code references**:
`internal/stresstest/archive_during_active_scope.go`.

### AC-10 — The end-to-end specs pass without authorize

`make e2e` passes on a fixture that opens no scope. The evidence is a record of the run,
since `make ci` does not include it. **Edge cases**: the test that expects an active scope
row goes; the one that expects the "No authorized scopes" line stays until M-0371 removes
the line. **Code references**: `e2e/playwright/fixture.ts`,
`e2e/playwright/tests/render.spec.ts`.

### AC-11 — spec/check_test.py passes with no spec/scope

`python3 spec/check_test.py "$VK"` exits 0 with `spec/scope/`,
`conformance/adapter_scope.py`, `conformance/adapter_scope.cmd` and
`conformance/margin_scope` deleted. The evidence is a record of the run, since it needs a
verifier-kit checkout at v0.5.0. **Edge cases**: each rule of `spec/check.py` that a scope
record exercises today is exercised on the operation records, or is named as dropped.
**Code references**: `spec/check_test.py`, `spec/README.md`,
`spec/operation/chapter.md`.

## Constraints

- Old `authorize` commits stay readable, and `aiwf history` still lists them.
- The dated audit records under `spec/operation/audit/` are not edited.

## Design notes

- D-0113: `GlobalRules()` goes with its last rule, ADR-0013 is superseded by ADR-0059, and ADR-0059 and D-0077 get their notes. ADR-0059's also names D-0114, which adds two trailers to the ones its actor rule judges.
- The records that wait for the removal are settled here: ADR-0057 and ADR-0058 are revised to drop the dependencies ADR-0059 names, and E-0074 is narrowed. A gap closes in the milestone that ends the behaviour it describes, named in that milestone's `## Closes` when it starts.
- `gitops.ValidateTrailer` loses its cases for the trailers no verb writes: principal, on-behalf-of and authorized-by, which M-0368 stopped writing, and the scope and branch ones this milestone stops.
- The spec deletion (M-0369/AC-11) depends on nothing else here and can be done first or last.
- G-0121 counts the `--branch` flag, the `aiwf-branch` trailer and the isolation-escape finding as working protection. M-0370 removed the finding and this milestone removes the other two, so it corrects that sentence.
- The exemption for the `aiwf-authorize` skill in `internal/policies/removed_finding_codes_test.go` goes with the skill.

## Surfaces touched

- `internal/cli/authorize/`, `internal/verb/authorize.go`
- `internal/cli/check/verbs.go`, `internal/cli/check/commit_msg.go`
- `internal/workflows/spec/`
- `internal/skills/embedded/`, `internal/skills/embedded-rituals/`
- `spec/`, `conformance/`, `e2e/playwright/`

## Out of scope

- The scope views in `aiwf history`, `aiwf show`, `aiwf status` and the HTML render: M-0371.

## Dependencies

- M-0370: the check rules and their tests use `authorize` until then.

## References

- E-0101, ADR-0059, ADR-0006, ADR-0013, ADR-0057, ADR-0058, D-0077, D-0102, D-0113

---

## Release note

**Breaking:** `aiwf authorize` is gone, and running it exits 2 as an unknown command. Remove the
call from any script that makes it. Nothing takes its place: an assistant you direct runs aiwf
commands under your own identity.

**Old scopes:** `authorize` commits already in history stay valid. `aiwf history` lists them
and `aiwf check` accepts them. A scope still open stays open: `aiwf promote` and `aiwf cancel`
no longer end it when they close its epic or milestone, and no longer write `aiwf-scope-ends`.

**The commit-msg hook** refuses `aiwf-verb: authorize` in a new message. That includes amending
or rewording an old `authorize` commit. A clean rebase of one does not run the hook. A plain
`git cherry-pick` of one stops, because the commit is empty, and committing it then runs the hook;
`git cherry-pick --allow-empty` carries it over.

**`aiwf update`** removes the `aiwf-authorize` skill and keeps any file you added to its folder.
The `aiwfx-start-epic` and `aiwfx-start-milestone` rituals no longer ask whether to delegate the
work.

**Changed:** on a detached HEAD, `aiwf doctor` now says that `aiwf promote` refuses to activate an
epic or start a milestone there, and which branch to check out first.

## Decisions made during implementation

None: every decision was made before the start, in ADR-0059, D-0113 and D-0114.

## Validation

- The steps of `make check-fast`, run on 2027-01-01 in the Linux development container
  (`go1.25.12`) on the source `162079ef3` holds. `make vet lint` and `make test` were each
  expected to exit 0 and did: the linters reported `0 issues.`, and no package failed.
- M-0369/AC-9, run on 2027-01-01 in the Linux development container (`go1.25.12`), on the
  working tree that held the removal of the command and of the scenario. `make stress-tests`
  was expected to exit 0 and did, with `ok` for `internal/stresstest` and `cmd/stresstest`.
  The catalog lists no scenario that opens a scope:
  `go run ./cmd/stresstest run --scenario archive-during-active-scope` was expected to
  refuse the name and did.
- M-0369/AC-7, run on 2027-01-01 in the same container, on the working tree that held the
  changed documents. This search was expected to match only text about old commits or the
  scope views, a retired rule, a dated record or the word in another sense:

  ```
  git grep -n -E 'authorize|--principal|aiwf-on-behalf-of' -- README.md CLAUDE.md docs/design docs/initiatives
  ```

  `CLAUDE.md` has no match. Why each other match stays:
  - `README.md`: the row on `aiwf history --show-authorization`, which goes with the view in
    M-0371.
  - `docs/design/provenance-model.md`: the link to ADR-0059, and the section on commits
    older releases wrote.
  - `docs/design/design-decisions.md`: the link to ADR-0059, and the ordinary verb
    "authorizes".
  - `docs/design/legal-workflows-audit.md` and
    `docs/design/legal-workflows-first-principles.md`: rows marked retired, rows on the
    format of an older commit, the row that says a verb writes none of these trailers, and
    the ordinary verb "authorizes" once. A retired rule keeps its row, so that a reference
    to its id still resolves. Two rows of the audit describe `--show-authorization`.
  - `docs/design/performance.md`: measurements of reading history, and the search for old
    opening commits that they time.
  - `docs/initiatives/agent-agnostic-execution-topology.md`: the title of G-0116.
  - `docs/initiatives/agent-host-artifact-adapters.md`: the ordinary word "authorized".
  - `docs/initiatives/tdd-cycle-subagent-boundaries.md`: the link to ADR-0059, which it
    cites for the removal.
  - `docs/initiatives/current-context-as-a-first-class-projection.md`: the ordinary verb
    "authorize".
  - `docs/initiatives/archive/verb-layer-cleanup.md`: an archived record.
- M-0369/AC-10, run on 2027-01-01 in the same container, with Node 26.15.0, Playwright
  1.59.1 and its Chromium headless shell 147.0.7727.15, on the working tree that held the
  fixture change. `make e2e` was expected to exit 0 with no failed or skipped test, and
  reported `54 passed`. The suite's setup doesn't work in this container (G-0806), so the run
  used a browser unpacked by hand from Playwright's archive, and its libraries from unpacked
  Ubuntu 24.04 packages through `LD_LIBRARY_PATH`. Before the change the suite failed while
  building its fixture, at `aiwf promote M-001 in_progress`, which aiwf refuses outside the
  epic's branch.
- M-0369/AC-11, run on 2027-01-01 in the same container (Python 3.12.3, git 2.51.1), with
  verifier-kit v0.5.0 at `cafe2ef`, on the working tree that held the deletion.
  `python3 spec/check_test.py "$VK"` was expected to exit 0 and did, with
  `77 breaks, 0 not caught as expected`; `python3 spec/check.py operation "$VK"` printed
  `all passed`. With the scope model deleted and the script unchanged, the script stopped on
  the missing `spec/scope/readings/reading-b.yaml`. No rule of `spec/check.py` is dropped:
  each break made on a scope record is now made on an operation record. The forms that only
  scope's records held are breaks of their own: a rule that rejects, one that ignores, a
  comment among the rules, a source whose claim is a section, and a defect line that names a
  gap.

## Deferrals

- G-0806: `make e2e-install` doesn't make `make e2e` runnable in the devcontainer.

## Reviewer notes

The deciding review approved the change in two parts: it read the code at `6a3ca3cfe`, and
the docs, the records and this spec at `51abdd8c3`. Everything committed after those is
text: code comments, one sentence of the `aiwf-add` skill with its frozen hashes, docs and
records.

What this milestone obliges a later change to do:

- **No shipped text or Go string names `aiwf authorize`** (`PolicyNoNonHumanActorOffers`).
  Owner: whoever edits a skill or a help text. Retires if a decision brings the verb back.
- **No code outside tests builds a scope or branch trailer**
  (`PolicyNoDelegationTrailerWrites`, which M-0368 added for three keys and which now covers
  seven). Owner: M-0371. Retires with the constants.
- **A removed command is added to three lists:** `retiredVerbs` in
  `internal/cli/root_test.go`, the same list in
  `internal/cli/integration/help_banner_drift_test.go`, and `olderReleaseVerbs` in
  `internal/check/trailer_verb_unknown.go`, the last unless the record that removes it ends
  its trailer value too. Owner: whoever removes the command. Nothing enforces it, and a plain
  `aiwf check` can pass without the last entry: it reports the command's old commits only in
  the range it judges, such as a branch ahead of its upstream or one named by `--since`.

Left as they are:

- `PolicyNoNonHumanActorOffers` does not see `authorize` in a list of verbs without `aiwf`
  before it, and `PolicyNoDelegationTrailerWrites` does not see a key assigned, aliased or
  held in a variable. Each says so, and both are left to review.
- No test fails without the `closing != ""` guard in `FinishClosing`. It saves reading every
  record's body when nothing was closed.
- No test reports a catalogue cell whose id ends in `-` when its test pin ends the same way.
- D-0074 names `branchparse.RungOf`, now `branchparse.IsRitual`. An accepted decision's text
  is not edited, and the rule it decides is unchanged.
- `gitops.SortedTrailers` has no caller outside tests, as before this milestone.
