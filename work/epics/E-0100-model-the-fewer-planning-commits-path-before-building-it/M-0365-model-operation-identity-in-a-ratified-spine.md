---
id: M-0365
title: Model operation identity in a ratified spine
status: in_progress
parent: E-0100
tdd: none
acs:
    - id: AC-1
      title: Every question the audit raises has a recorded answer
      status: met
    - id: AC-2
      title: The chapter answers every case the two readings split or leave open
      status: met
    - id: AC-3
      title: The ratified spine passes spine check and matches its drawing
      status: met
    - id: AC-4
      title: Every divergence conform reports against today's aiwf is classified
      status: met
---
## Goal

A ratified spine for an operation's identity as ADR-0057 has it, from the record a verb or a
ritual writes through the copies a cherry-pick, a merge, a rebase or an amend makes, to what
`aiwf history` and `aiwf check` read; and a record of where today's `aiwf` departs from it.

## Context

ADR-0057's Context counts the operations this repository recorded twice and the routes that
recorded them. Today's `aiwf` writes no operation identity, so the spine and the binary differ
wherever the spine observes one.

## Acceptance criteria

### AC-1 — Every question the audit raises has a recorded answer

The audit's every question has an answer the chapter is written from. **Pass criterion**: each
conflict, case no source covers and name that doesn't fit the lifecycle, as recorded in
`spec/<machine>/audit/docs.md` and in `audit/history.md` when the history reader runs, has an
entry in `audit/decisions.md` giving its date, the answer, the reason and the sources the answer
makes wrong; each entry whose answer makes a doc wrong says how that doc is corrected: by the
gap that lists it, by a revision this epic or a later epic makes, or not at all, with the
reason. **Edge cases**: an answer no source gives; a conflict between the docs and the code, which is
one source among the others; a case the two audit files name differently. **Code references**:
`spec/<machine>/audit/`; verifier-kit's prompts B1–B3 at v0.3.3.

### AC-2 — The chapter answers every case the two readings split or leave open

Two readings on different models are made from the chapter, and the chapter answers every case
they split or leave open. **Pass criterion**: `readings/reading-a.yaml` and `reading-b.yaml`
come from two different models, each under the header verifier-kit's step 4 asks for (reader,
model, date, and the `git hash-object` of the chapter, prompt and format text it was given);
every finding of `spine diff` between them, and every `undecided-cell` and `missing-case` from
`spine check` of each, has an answer recorded under `spec/<machine>/` and written into the
chapter at the rule it settles. **Edge cases**: a case both readings leave out, which only
`spine check` shows; a reader's reply saved edited, which it must not be. **Code references**:
`spec/<machine>/chapter.md`, `spec/<machine>/readings/`.

### AC-3 — The ratified spine passes spine check and matches its drawing

The spine with the answers in it passes `spine check`, and its drawing is the one `spine draw`
makes from it. **Pass criterion**: `spine check spec/<machine>/spine.yaml` exits 0; `spine diff`
of the spine against each reading reports only cases an answer decided; `spine draw` of the
spine with `drawing.yaml` prints no warning, and its output is byte-identical to the committed
`drawing.svg`. The spine's header names the lifecycle, says it was built from `readings/` and the
answers and where those are, and says "Ratified by the reviewed merge of this file."
**Edge cases**: a state no rule reaches, which `spine check` refuses; a diff finding no answer
accounts for, which goes back as a question. **Code references**: `spec/<machine>/spine.yaml`,
`drawing.yaml` and `drawing.svg`; verifier-kit's `docs/reference/spine-format.md` and
`docs/reference/drawing-layout.md` at v0.3.3.

### AC-4 — Every divergence conform reports against today's aiwf is classified

`spine conform` plays the ratified spine against today's `aiwf`, and every divergence it reports
is classified. **Pass criterion**: `conformance/adapter_<machine>.py` plays each event with the
`aiwf` on `PATH` in a disposable repository and only translates, and
`conformance/adapter_<machine>.cmd` holds the line that starts it; a run at margin 2 or more is
recorded with the verifier-kit commit, the `aiwf version` it ran and its run time; each
divergence is classified as the change ADR-0057 makes, or as a defect with a gap.
**Edge cases**: a divergence the adapter causes, which is fixed in the adapter and the run
repeated; a divergence an open gap already describes cites that gap instead of filing another.
**Code references**: `conformance/`; the pilot's adapters, for driving `aiwf` in disposable
repositories.

## Out of scope

- Any change to `aiwf`.
- Commits that record several operations: ADR-0058's, modeled by the verb commit output
  milestone.

## Dependencies

- None among E-0100's milestones.

## References

- ADR-0057, and ADR-0056 for the identity's shape.

## Release note

Nothing user-facing changes: aiwf's code and docs are as they were. For maintainers, the
repository gains `spec/operation/`, a verifier-kit model of one operation's records as ADR-0057
has it, from the branch a verb or a ritual records it on, through the copies a cherry-pick, a
rebase or a re-made commit makes and the merges that bring them to `main`, to what
`aiwf history`, `aiwf check` and `aiwf status` show there; and `conformance/adapter_operation.py`,
through which `spine conform` plays that model against an `aiwf` binary. `spec/check.py` checks
this machine's records too, and for every machine it now reads not-covered pairs written as
"`state` / `event`, `event`" under the names an audit's `docs.md` declares, accepts a
classification row whose last column holds an ADR's id as well as a gap's, leaves a run's
untried cases out of the classification, and passes a conform run with no divergence. `spec/README.md` points a reader of a machine's names to its chapter's glossary.

## Decisions made during implementation

- The audit's answers, each with its date, reason and the sources it makes wrong:
  `spec/operation/audit/decisions.md`.
- The answer to the readings' question: `spec/operation/answers.md`.
- The readings are by Claude Sonnet 5.5 at high effort and Claude Fable 5.2, with a third by
  gpt-6-astra through Codex, each named in its reading's header.
- The classification made at M-0365/AC-4: `spec/operation/conform.md`.
- A doc an answer makes wrong is corrected by a gap that lists it, by a revision this epic or a
  later epic makes, or not at all, with the reason, where verifier-kit's guide (step 3) files a
  tracker item for each; M-0365/AC-1 and E-0100's scope and success criteria say so.

## Validation

Run 2026-12-01 on this milestone's branch at `bf1bea790` in the Linux devcontainer: git 2.51.1,
Python 3.12.3, verifier-kit v0.3.3 at `0952e0f` (`$VK`, its `spine` built by go1.27.1), and the
`aiwf` that `spec/operation/conform.md` names, built by go1.25.12.

- `aiwf check`: exit 0, 0 errors, 1 warning, `provenance-untrailered-scope-undefined` (the
  branch has no upstream). `aiwf check --since 1df524362`, the milestone's base, which runs the
  provenance audit that warning skips: exit 0, "ok — no findings".
- `python3 spec/check.py operation "$VK"`: exit 0, every check `ok`, "all passed".
  `python3 spec/check.py scope "$VK"`, after this milestone's changes to `check.py`: exit 0,
  "all passed".
- `spine check spec/operation/spine.yaml`: exit 0, "0 errors, 0 findings".
- The `spine conform` run, its command, output and classification: `spec/operation/conform.md`.
- Go's tests, build and lint: not run. No Go, module, `Makefile`, lint, workflow, embedded or
  guidance file changes (`git diff --name-only 1df524362..HEAD` over those paths is empty), so
  CLAUDE.md's cadence skips them. `python3 -m py_compile conformance/adapter_operation.py
  spec/check.py`: exit 0.
- Doc-lint over the change-set's markdown, 2026-12-03: no broken link, no TODO marker, no
  structural issue. Every `aiwf` verb named exists, apart from `aiwf acknowledge-illegal`, which
  `audit/history.md` quotes from G-0218 as it stood, now `aiwf acknowledge illegal`. Every path
  resolves, apart from the audit readers' shortened paths, `cmd/aiwf/admin_cmd.go` as
  `audit/history.md` names it before a move, and verifier-kit's own `docs/reference/` files.

## Deferrals

- The defects in aiwf found here are gaps discovered in M-0365, which
  `git grep -l 'discovered_in: M-0365' main -- work/gaps` lists. This milestone changes no aiwf
  code, so it fixes none of them; D-0112 sets when each is fixed.
- D-0112's triage at this wrap: G-0779, G-0794 and G-0797 lie off M-0366's ground, and are
  fixed after the move to verifier-kit v0.5.0 below, which the owner put first on 2026-12-13;
  G-0791, G-0792 and G-0795 lie on it, and are fixed when M-0366 wraps.
- For the epic that builds ADR-0057: a unit test that its readers read a record that carries no
  identity as today, one event per commit and no warning (audit Q18.3).
- For M-0366:
  - playing a copy of a commit that records an agent act (audit Q18.4);
  - that an amended commit keeps the refusal of a trailer value that spans lines, which `main`
    has had since G-0793's fix (`e9e12a712`): ADR-0058's trailer paragraph holds one group per
    operation, each starting at `aiwf-verb`, so a further line in one value that does not start
    with whitespace would end git's reading of the paragraph, losing every operation in it, or,
    shaped as a trailer, read as one of its own;
  - before relying on `spec/check.py`, reading it against M-0366's criteria, and wording its
    AC-1 as M-0365/AC-1 is worded.
- For E-0100, before M-0366 starts, in a milestone of its own: moving to verifier-kit v0.5.0
  (`cafe2ef`), whose `docs/reference/records.md` defines the records this milestone keeps. Both
  machines' records are reshaped to it and their conform runs made again with its `spine`,
  `spec/check.py` is based on it or retired, and the epic's open question on the pinned release
  records the move.
- For E-0100's criterion that ADR-0057 and ADR-0058 are revised before acceptance: ADR-0057's
  bullet title on the warning (audit Q3) and the docs its "What changes" leaves out (audit Q1),
  and ADR-0058's Validation (audit Q11).

## Reviewer notes

- What the change obliges later changes to do, none of it run automatically (`git grep` over
  `Makefile` and `.github/` finds no `check.py` or `spine conform`):
  - any byte change to `spec/operation/spine.yaml` or `conformance/adapter_operation.py` needs a
    new conform run at margin 2 or more and the new hashes in `conform.md`, and `drawing.svg` is
    drawn again after any change to the spine or its layout;
  - the adapter's events keep the chapter's §5 true, each commit an event makes, but a merge's,
    adding a file of its own or being G-0001's status change, which nothing enforces: a conform
    run shows a breach only as a divergence on a sequence it plays that exercises it;
  - `spec/check.py`'s rules, which `grep -cE '^\s*report\(' spec/check.py` counts, and the record
    shapes it parses: an audit's declared names, its "`state` / `event`" lines, and a
    classification row's last column.

  E-0100 owns them, and then the first build epic that makes `spine conform` its done-check;
  the check rules and shapes retire at the move to verifier-kit v0.5.0 (Deferrals), the rest
  when that build epic makes `./verify` its done-check.
- Not pinned by a committed check: the adapter matching aiwf's readers against every record, and
  `check.py` passing a conform run with no divergence. The review showed each with a test double
  and a mutated record; `spec/` has no test harness, and `check.py` is based on verifier-kit's
  `records.md` or retired at the move to v0.5.0.
- Read, not pinned: that each answer saying a doc is wrong says how it is corrected
  (M-0365/AC-1); that each name that doesn't fit has an answer (M-0365/AC-1), which `check.py`
  checks per part of a Names section rather than per name; that the readings' replies are
  unedited (M-0365/AC-2), which rests on their headers; that the adapter only translates and
  that the classification is ADR-0057's change (M-0365/AC-4).
- Known limits of `check.py`: a misspelt state or event on a not-covered line drops its pairs
  without a finding, and a classification row's id is checked for its shape, anywhere in the
  cell before the row's last pipe, not that it names a gap or an ADR.
- Kept against the subtraction review: reading C, whose agreement with reading B is the evidence
  `answers.md` Q1 rests on; `spec/README.md`'s one line per paragraph, which renders the same
  either way and reads better as source; and the adapter's shape, guards included, over a shorter
  rewrite, since its check of the operation's trailers fails loudly where a later aiwf records
  operations differently.
- The deciding review's verdict: the code, the conform record and the spine approved; the audit's
  answers, the chapter, the readings, the answers to them and the specs found sound.
