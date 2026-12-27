# Epic wrap — E-0100

**Date:** 2026-12-27
**Closed by:** human/peter
**Integration target:** main
**Epic branch:** epic/E-0100-model-the-fewer-planning-commits-path-before-building-it

## Milestones delivered

- M-0364 — Model the authorize scope in a ratified spine (merged e7b138029)
- M-0365 — Model operation identity in a ratified spine (merged 65d545706)
- M-0367 — Redo the scope and operation records on verifier-kit v0.5.0 (merged e2e44583e)

M-0366 — Model verb commit output in a ratified spine — moved to E-0102 as a draft; see *Summary*.

## Changelog entry

### Changed (internal) — E-0100: models of an authorize scope and of an operation's records, compared with aiwf

Nothing user-facing changed. The repository gains
[verifier-kit](https://github.com/23min/verifier-kit) models of two parts of aiwf as two ADRs would
change them, which is not how `aiwf` behaves today. Each comes with the record of a run that
compared it with an `aiwf` binary and a classification of every difference found:

- `spec/scope/` (M-0364): one agent's authorize scope on a milestone, as ADR-0056 would have it.
- `spec/operation/` (M-0365): the records of one operation, as ADR-0057 would have them, through
  cherry-picks, rebases and merges to `main`.

Both are kept in the forms of verifier-kit v0.5.0 (M-0367), and `spec/README.md` says how to run
and check them.

## Summary

E-0100 set out to write the behavior ADR-0056, ADR-0057 and ADR-0058 ask for as ratified
verifier-kit spines before any of them is built. The scope and operation machines have theirs, each
played against `aiwf` with every divergence classified, and the defects found are filed as gaps.
M-0367 was added to remake both machines' records in the forms verifier-kit v0.5.0 defines. The
third machine, what a verb commits under ADR-0058, is not modelled: M-0366 waits in E-0102 until
planning commits are measured under the flow that E-0101 and an epic not yet planned, which replaces
TDD phases with test evidence, leave.
ADR-0057 and ADR-0058 are revised where the audits' answers change them and stay proposed, since
that measurement also decides whether to build them.

## ADRs ratified

- none

## Decisions captured

- D-0112 — Sequence scope and provenance fixes around E-0100. ADR-0059, proposed, would supersede
  it.

The answers to the audits, the answers to the readings and the classifications are in
`spec/<machine>/audit/decisions.md`, `spec/<machine>/answers.md` and
`spec/<machine>/conform.expected`; the reasons M-0366 waits are in E-0102.

## Follow-ups carried forward

Gaps the milestones found that are open:

- On authorize scopes, which E-0101 removes, closing these with them:
  - G-0776 — After reallocate, pause, resume, end and close miss a scope the agent still uses
  - G-0779 — isolation-escape skips agent commits on ACs and on an epic scope's milestones
  - G-0786 — authorize --pause on a paused scope, or --resume on an active one, is refused
- On the rest of aiwf, in no epic:
  - G-0789 — promote and cancel --audit-only record a status only the working copy holds
  - G-0794 — trailer-verb-unknown stays a warning in every repository but aiwf's own
  - G-0795 — fsm-history-consistent refuses a push over a commit only another branch holds
  - G-0797 — The milestone rituals disagree on whether ACs are met before the wrap's review

D-0112 holds G-0795 until M-0366 wraps, unless ADR-0059 is accepted first and ends the hold. G-0794
and G-0797 can be fixed now (M-0365, *Deferrals*). G-0789 is not routed.

M-0366, in E-0102, carries the third machine, and the work the other milestones leave to it.

M-0364 leaves the docs ADR-0056 makes wrong, and a unit test, to the epic that builds ADR-0056. Both
lapse if ADR-0059 is accepted, since it supersedes ADR-0056.

## Doc findings

Clean, over the Markdown files the epic changed: every link and anchor resolves, no heading level is
skipped, no heading is repeated, and there is no TODO marker. The paths they name that are not in
this tree are verifier-kit's own files, git's and the system's, paths shortened with `...` or
written from inside `internal/` or a machine's `spec/` folder, files the audits cite from past
commits, scratch paths of the audits' runs, and `conformance/margin_operation`, whose absence
`spec/operation/conform.md` explains. Every `aiwf` command they name exists, except
`aiwf acknowledge-illegal`, an old spelling an audit quotes, and `aiwf scope` and `aiwf revoke`,
which were proposed and never built.

## Handoff

Ready: E-0101, which starts after this epic and deletes `spec/scope/` and its adapter. Once E-0101
has revised ADR-0057 and the operation chapter, `spec/operation/` is ready for an epic that builds
ADR-0057, if one is planned; that epic owes a unit test (M-0365, *Deferrals*).

Left open on purpose:

- Whether ADR-0057 and ADR-0058 are built, decided from the measurement (E-0101, *Out of scope*).
- What retires `spec/check.py`, `spec/check_test.py` and the operation adapter. `spec/README.md`
  hands them to the first build epic that makes `spine conform` its done-check. If neither ADR is
  built, no such epic comes, and that decision has to say what happens to them and to
  `spec/operation/`.
