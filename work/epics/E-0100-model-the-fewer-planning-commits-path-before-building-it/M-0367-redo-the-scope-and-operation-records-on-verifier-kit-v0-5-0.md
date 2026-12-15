---
id: M-0367
title: Redo the scope and operation records on verifier-kit v0.5.0
status: in_progress
parent: E-0100
depends_on:
    - M-0364
    - M-0365
tdd: none
acs:
    - id: AC-1
      title: Both machines' records take v0.5.0's forms, and spec/check.py checks them
      status: met
    - id: AC-2
      title: Each machine has a conform record that v0.5.0's verify accepts
      status: met
    - id: AC-3
      title: Each machine's margin is chosen from a margin 3 run and kept
      status: met
    - id: AC-4
      title: The owner reads each spine's diff against each reading, and its drawing
      status: met
---

## Goal

The records of the scope machine (M-0364) and the operation machine (M-0365) take the forms
verifier-kit v0.5.0 defines, and each machine has a conform record that v0.5.0's `verify` holds
today's `aiwf` to.

## Closes

- (none)

## Context

M-0364 and M-0365 made each machine's records with verifier-kit v0.3.3, in forms E-0100 set
itself and `spec/check.py` checks. v0.5.0 (`cafe2ef`) defines those records in its
`docs/reference/records.md`, and adds a kept conform record, `spec/<machine>/conform.expected`,
which its `verify` compares with a fresh run. M-0365's Deferrals put this move before M-0366.

Measured 2026-12-13 in a Linux devcontainer, against an export of the epic branch at `3618de7ab`,
with the `aiwf` on `PATH` built from `a195d18d3e31`: `GOTOOLCHAIN=auto "$VK/verify" <export>`,
with `$VK` a v0.5.0 checkout, exits 1. Both spines are sound and both drawings match; operation at
margin 1 gives 1 divergence and 14 untried cases, and scope at margin 1 gives 14 divergences; the
content-checks step fails with `no-checks: no checks/run.cmd`. The same run with the toolkit
installed in the export took 5m22s and gave the same error lines. Under the devcontainer's
`GOTOOLCHAIN=go1.25.12`, `verify` stops at its build: `go.mod requires go >= 1.27`.

## Acceptance criteria

### AC-1 — Both machines' records take v0.5.0's forms, and spec/check.py checks them

Each machine's records take the forms v0.5.0's `records.md` gives, and `spec/check.py` checks
those forms in place of the ones E-0100 set itself. **Pass criterion**: `python3 -B spec/check.py
<machine> "$VK"`, with `$VK` a v0.5.0 checkout, passes for scope and operation, and checks each
section of `audit/decisions.md` as
`## Q<n>. <title>` with its six bold fields, each reading's header and the spine's header in
their fixed forms, and `conform.md` as `## The run` with its eight fields and its input hashes
against the files. It no longer checks a classification or the error lines in `conform.md`,
which `conform.expected` and `verify` now hold. Each check is shown once to fail on a copy that
breaks its form. **Edge cases**: operation's third reading, `reading-c.yaml`, where `records.md`
defines only readings A and B; reading headers with text between the date and `Made from`; the
spine headers' "answers in answers.md", where the form needs a path starting `spec/`. **Code
references**: `spec/check.py`; `spec/<machine>/audit/decisions.md`, `readings/`, `spine.yaml`
and `conform.md`.

### AC-2 — Each machine has a conform record that v0.5.0's verify accepts

**Pass criterion**: `spec/<machine>/conform.expected` holds the error lines of the machine's
margin 3 run (AC-3), each `diverges` line followed by `# change, <where it is decided>` or
`# defect, <gap id>`; and `verify`, run as `spec/README.md` gives it, prints
`ok    <machine>: code matches its record at margin <K>, …` for scope and operation. Its
content-checks step still fails, since content checks are outside E-0100. **Edge cases**: G-0751
(active/check) and G-0752 (paused/rebase), each classified only once the owner has ruled whether
the code is wrong or the spine lacks a state; a missing state changes the spine through its
chapter, and the runs are made again. A divergence an open gap already describes cites that gap.
The scope adapter's commit dates, which it leaves to the clock where the operation adapter fixes
them (G-0791), are settled before the margin 3 run. **Code references**:
`spec/<machine>/conform.expected`, `conformance/adapter_<machine>.py`, `spec/README.md`.

### AC-3 — Each machine's margin is chosen from a margin 3 run and kept

**Pass criterion**: each machine's record comes from one `spine conform` run at `--margin 3`;
`conformance/margin_<machine>` holds the lowest margin at which `verify`'s line for that machine
passes against the record, with no file when that margin is 1; and `spec/<machine>/conform.md`
holds only `## The run`, whose fields describe the margin 3 run and whose Command names the margin
chosen. **Edge cases**: a lower margin that reaches a divergence by another path, shown as one
`not-recorded` and one `not-reproduced` line for the same case; margin 2 missing a line the
margin 3 run found, which sets the margin at 3. **Code references**:
`conformance/margin_<machine>`, `spec/<machine>/conform.md`; the guide's step 8, "Choosing the
margin".

### AC-4 — The owner reads each spine's diff against each reading, and its drawing

An observation, met by its record. **Pass criterion**: before the margin 3 runs, the owner has
read, for each machine, `spine diff` of `spine.yaml` against each reading, and the spine's
drawing, case by case, and has accepted each case or sent it back as a question; this
milestone's Validation records the commands, the `git hash-object` of the spine read, the date,
and each case sent back with its answer. **Edge cases**: a case sent back, whose answer changes
the chapter and the spine before the margin 3 runs; operation's reading C. **Code references**:
`spec/<machine>/spine.yaml`, `spec/<machine>/readings/`, `spec/<machine>/drawing.svg`.

## Constraints

- verifier-kit v0.5.0, at `cafe2ef`, runs from a checkout outside the repository, and nothing of
  it is committed. It builds with Go 1.27 under `GOTOOLCHAIN=auto`; aiwf keeps its own Go version.
- The `aiwf` compared is built from `main` at a named commit and put first on `PATH`;
  `conform.md`'s **The code** names that commit.
- The margin 3 runs come after everything that can change a spine or an adapter, since
  `conform.md` names their hashes and `check.py` rejects it once either changes. The work runs in
  this order: the spines' headers; the owner's read of the diffs (AC-4); the rulings on G-0751
  and G-0752; the scope adapter's commit dates; the margin 3 runs; choosing the margin; the
  record.
- No change to `aiwf`: each defect conform finds goes in a change of its own (E-0100, Out of
  scope).

## Out of scope

- Installing verifier-kit in the repository.
- Behaviors, content checks, mutants and the gates (guide steps 7 and 9–11), which E-0100 leaves
  out.
- The fixes M-0365's Deferrals place after this milestone (G-0779, G-0794, G-0797) or at
  M-0366's wrap (G-0791, G-0792, G-0795).
- The account of where v0.5.0's definitions don't fit what this milestone finds, which goes to
  the owner rather than into the repository.

## Dependencies

- M-0364 and M-0365, whose records this milestone reshapes.
- verifier-kit v0.5.0 (`cafe2ef`).

## References

- verifier-kit v0.5.0: `docs/guide.md`, `docs/reference/records.md` and
  `docs/reference/tool-contract.md`, at <https://github.com/23min/verifier-kit/tree/v0.5.0/docs>.
- G-0751 and G-0752: the gaps scope's divergences at active/check and paused/rebase cite, two
  cells the margin 1 run above doesn't reach.
- M-0365, Deferrals: the move to v0.5.0, and when each open gap is fixed.

## Release note

Nothing user-facing changes: aiwf's code and docs are as they were. For maintainers, the scope
and operation records under `spec/` take the forms verifier-kit v0.5.0's
`docs/reference/records.md` defines, and each machine gains `spec/<machine>/conform.expected`,
its conform run's error lines with each divergence classified, which v0.5.0's `verify` compares
with a fresh run: scope's at margin 3, from `conformance/margin_scope`, and operation's at margin
1. `spec/check.py` checks the records against those forms in place of the shapes E-0100 set
itself, `spec/check_test.py` shows each of its checks failing on a record broken for it, and
`spec/README.md` gives v0.5.0's commands and says what retires the two scripts.

## Decisions made during implementation

- Scope's audit gains Q21, the cases no source covers, and Q22, the owner's answer on the claims
  no other question settles: `spec/scope/audit/decisions.md`.
- Each divergence's classification, the owner's rulings at active/check (G-0751), paused/rebase
  (G-0752) and closed/act among them: `spec/<machine>/conform.expected`.
- Scope's record holds every line of its margin 3 run, so its margin is 3: `spec/scope/conform.md`.
  A record of the lines margin 2 finds would pass at margin 2, in a fraction of the time, and
  still show each cause, but it would leave out divergences the margin 3 run found. Whether
  margin 4 finds more is unmeasured; the record's command at `--margin 4` would settle it.
- Operation's reading C keeps its letter, though `records.md` defines readings A and B only:
  `spec/check.py`'s header.
- `verify` runs under `GOTOOLCHAIN=auto`, as `spec/README.md` gives it. The container's pin to
  CI's Go stays exact: `internal/policies/devcontainer_go_toolchain.go` refuses a pin ending
  `+auto`, so that local builds keep CI's Go.

## Validation

- **M-0367/AC-4, the owner's read of the spine diffs and drawings.** 2026-12-13, verifier-kit
  v0.5.0 at `cafe2ef`, spines at `f9c75e820` (git hash-object: `spec/scope/spine.yaml`
  `a59a43ec317fd87a55d40a7e5e10407df22913f5`, `spec/operation/spine.yaml`
  `5697047898c2946a1b99a974dc458b7eb6f3623b`). Commands, from the repository root:
  `"$VK/tools/bin/spine" diff spec/<machine>/spine.yaml spec/<machine>/readings/reading-<x>.yaml`
  for scope's readings A and B and operation's A, B and C (22, 4, 0, 7 and 7 findings), and each
  machine's `drawing.svg`, which `spine draw` of the spine and `drawing.yaml` prints byte for
  byte. Expected: each difference a case a reading leaves undecided and an answer decides.
  Observed: so. The owner accepted every case, read in groups by the answer that decides them —
  scope's closed/authorize, act, pause, resume, end, close, rebase, reallocate and check
  (`answers.md` Q1); scope's none/copy and closed/copy (`answers.md` Q2); operation's
  settled/record, ritual, pick, merge, rebase, recommit and push (`answers.md` Q1) — and both
  drawings. No case was sent back.
- **M-0367/AC-1, the records in v0.5.0's forms and `spec/check.py` over them.** 2026-12-14,
  Python 3.12.3, git 2.51.1, verifier-kit v0.5.0 checked out at `cafe2ef` as `$VK`. Commands,
  from the repository root: `python3 -B spec/check.py scope "$VK"` and
  `python3 -B spec/check.py operation "$VK"`. Expected: every check passes. Observed: each ends
  `all passed`. Each check is shown to fail on a broken copy by `python3 -B spec/check_test.py
  "$VK"`, which breaks one record at a time in a throwaway clone, runs `check.py`, and looks for
  the failure text of the rule the break aims at. Expected: each break fails one check, with its
  rule's text and for one answer only, beside the hash in `conform.md` that an edit to a spine
  also changes; a valid `ended` state line passes; and a spine with no states, a rule with a
  condition, `vars:`, or a state line `check.py` cannot read, `{kind: final}` among them, stops
  it. Observed: `54 breaks, 0 not caught as expected`, in 24 s. Run with the `check.py` of
  `bd492dc69` in its place, it reports ten breaks not caught: a reading date that doesn't exist,
  a chapter hash only on another branch, a field given twice in an answer and in `conform.md`'s
  run, a case that sends an output, the `ended` state line, `vars:`, a state of a kind it doesn't
  read, an unreadable state line, and a bullet with no bold label in `conform.md`, which that
  `check.py` failed without naming. Two scripts that are not kept disable `check.py`'s guards one
  at a time; for each guard, a record fails or `check_test.py` reports a break not caught, but for
  three. The check that an audit has claims, and the check that `decisions.md` has sections, each
  fail only beside another check: with no claim table, a claim cited is no row; with no section,
  no claim is settled. And any outcome word but `stay`, `ignore` or `reject` already fails the
  comparison with the spine's rule.
- **M-0367/AC-2, the conform records `verify` accepts.** Each `spec/<machine>/conform.expected`
  holds the error lines of the machine's margin 3 run (M-0367/AC-3), each `diverges` line followed
  by its classification. 2026-12-14, in the environment the margin 3 runs name, with `$AIWF_BIN`
  holding that `aiwf`: `GOTOOLCHAIN=auto PATH="$AIWF_BIN:$PATH" "$VK/verify" "$PWD"`, as
  `spec/README.md` gives it, from the root of an export of the working tree whose `spec/` and
  `conformance/` are those of `fd673ea5c`. Expected: both spines sound, both drawings matching,
  each machine's line `ok`, and the content-checks step failing on `no-checks`. Observed: so,
  `ok    operation: code matches its record at margin 1, 1 divergence and 14 untried cases` and
  `ok    scope: code matches its record at margin 3, 20 divergences and 0 untried cases`, with
  `FAIL  content checks` on `no-checks` and exit 1, in 1 h 46 min 25 s.
- **M-0367/AC-3, each margin chosen from a margin 3 run.** Each machine's record is the error lines
  of the one `spine conform` run at `--margin 3` its `conform.md` describes. 2026-12-14, in the
  environment those runs name, `GOTOOLCHAIN=auto PATH="$AIWF_BIN:$PATH" "$VK/verify" <root>` was run
  on copies of the records holding one machine each, every file `verify` reads byte for byte as at
  `fd673ea5c`, with `conformance/margin_<machine>` absent or holding 2 or 3. Expected: the lowest
  margin at which the machine's line passes. Observed: operation passes at margin 1,
  `ok    operation: code matches its record at margin 1, 1 divergence and 14 untried cases`, so it
  has no margin file. Scope fails at margin 1, its record's lines at active/check, paused/rebase,
  paused/check, ended/check, closed/check and closed/act not reproduced, and at margin 2, the last
  four of them not reproduced, and passes at margin 3,
  `ok    scope: code matches its record at margin 3, 20 divergences and 0 untried cases`, which
  `conformance/margin_scope` holds. No run gave a line the record lacks. `python3 -B spec/check.py
  <machine> "$VK"` checks that each `conform.md` holds only `## The run`, and passes for both.
- **The wrap's gates.** 2026-12-14, at `42bcf0bf1`, Go 1.25.12, from the worktree's root:
  `make check-fast`, which runs `go vet`, the linters and the tests, exits 0, the linters reporting
  `0 issues.`; `aiwf check --since a9d53417a` reports `ok — no findings`. The milestone changes no
  Go, module, build or guidance file.

## Deferrals

- For M-0366, before it starts: its AC-1 and AC-3 cite verifier-kit v0.3.3, and its AC-4 asks for
  a conform run recorded and classified as v0.3.3 had it. It is revised to v0.5.0's records, as
  this milestone's are.

## Reviewer notes

- (none)
