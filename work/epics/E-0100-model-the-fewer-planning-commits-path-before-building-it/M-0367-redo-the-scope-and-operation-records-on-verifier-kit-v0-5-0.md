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
itself, keeping E-0100's rules that every case an audit leaves uncovered has an answer, which it
checks as some answer deciding each case the spine decides, that each machine's recorded run is
at margin 2 or more, and that each divergence classified as a defect names a gap. An audit's Not
covered section is no longer read. It no longer runs `spine`: `verify` checks that each spine is
sound and that its drawing is current. No tool checks any longer that a spine departs from
readings A and B only where they disagree or leave a case open, or that each such case has an
answer; that `spine draw` gives no warning; that each name an audit lists as not fitting is named
by an answer; that the audit files have their Conflicts, Not covered and Names sections; that a
divergence classified as a change names an ADR or a gap; that the adapter command is the one
`conform.md` records; or that `conform.md` names the verifier-kit checkout's release and commit
and gives a run time. A reading may cite any version of `readings/prompt.md` in this repository's
history, and of `spine-format.md` in verifier-kit's, where it had to cite the current one.
`spec/check_test.py` shows each of its checks failing on a record broken for it, and
`spec/README.md` gives v0.5.0's commands and says what retires the two scripts.

## Decisions made during implementation

- Scope's audit gains Q22, the owner's answer on the claims no other question settles:
  `spec/scope/audit/decisions.md`.
- Each divergence's classification, the owner's rulings at active/check (G-0751), paused/rebase
  (G-0752) and closed/act among them: `spec/<machine>/conform.expected`.
- Scope's record holds every line of its margin 3 run, so its margin is 3: `spec/scope/conform.md`.
  A record of the lines margin 2 finds would pass at margin 2, in a fraction of the time, and
  still show each cause, but it would leave out divergences the margin 3 run found. Whether
  margin 4 finds more is unmeasured; the record's command at `--margin 4` would settle it.
- `check.py` no longer checks that a spine departs from readings A and B only where they disagree
  or leave a case open, or that each such case has an answer the chapter cites, as M-0367/AC-1
  has it check `records.md`'s forms in place of E-0100's. The owner's read for M-0367/AC-4 was of
  these spines, and the readings have changed since only in header comments, which `spine` does
  not read. Measured 2026-12-17, Python 3.12.3, git 2.51.1, verifier-kit v0.5.0 at `cafe2ef`: the
  `spec/check.py` of `a9d53417a`, run on these records in a throwaway clone, reports `ok` for
  both checks on both machines. A reading or spine changed later is not checked for them.
- `check.py` checks E-0100's success criterion that every uncovered case an audit raised has an
  answer as some answer's Cases deciding each case the spine decides. It reads the spine and the
  Cases, whose forms `records.md` fixes for a program, and not the audits' Not covered sections,
  which verifier-kit's prompts leave as free text: a pattern that picks pairs out of prose reads one
  wherever a state's name, a comma and an event's name stand together, whether or not the bullet
  lists that pair. The rule is stricter than verifier-kit, whose guide lets the spine take a case
  from reading A that no answer decides, and both machines meet it. An uncovered case outside the
  spine's states and events, such as operation's `copied` with reads on `main`, is checked by no
  tool. A fixed form for the Not covered bullets would keep the audit's own list, but each audit
  would be rewritten into it by hand, as verifier-kit's prompts do not write one: `spec/check.py`'s
  header.
- `check.py` keeps E-0100's success criterion that each machine has a recorded run at margin 2 or
  more, with each defect filed as a gap: the command in `conform.md` gives `--margin` of 2 or more,
  `Observed` shows that margin, and each `# defect, ` line in `conform.expected` names a gap, where
  `records.md` allows any tracker item. It drops the checks E-0100 asks for in its Scope only, that
  `spine draw` gives no warning and that a divergence classified as a change names an ADR or a gap,
  and those E-0100 does not ask for: that each name an audit lists as not fitting is named by an
  answer, that the audit files have their Conflicts, Not covered and Names sections, that the
  adapter command is the one `conform.md` records, that `conform.md` gives a run time, which
  `records.md` leaves optional, and that it names the verifier-kit checkout's release and commit. A
  reading's `readings/prompt.md` hash may be of any version in this repository's history, as
  `records.md` has it, and its `spine-format.md` hash of any version in verifier-kit's, as the
  reader may have been given an earlier release's file than the checkout's; each had to be of the
  current file. Measured 2026-12-18, Python 3.12.3, git 2.51.1, verifier-kit v0.5.0 at `cafe2ef`,
  each holds of these records: the `spec/check.py` of `a9d53417a` reports `ok` for the warnings, the
  names, the sections and the hashes of the current `prompt.md` and `spine-format.md` on both
  machines, and operation's reading C cites those versions too; each
  `conformance/adapter_<machine>.cmd` is the `--adapter-cmd` its `conform.md` records; both
  `conform.md` name `v0.5.0` at the checkout's commit and give a run time; and each `# change, `
  line in either `conform.expected` names an ADR. A record changed later is not checked for them.
- Operation's reading C keeps its letter, though `records.md` defines readings A and B only:
  `spec/check.py`'s header.
- `conform.md`'s eight fields come in `records.md`'s order, which `records.md` does not require,
  so that each machine's record reads the same: `spec/check.py`'s header.
- `check.py` and `check_test.py` retire when the first build epic that makes `spine conform` its
  done-check closes, unless that epic keeps them and names their next owner and what retires
  them; verifier-kit checks none of these records: `spec/README.md`.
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
- **M-0367/AC-1, the records in v0.5.0's forms and `spec/check.py` over them.** 2026-12-24, Python
  3.12.3, git 2.51.1, verifier-kit v0.5.0 checked out at `cafe2ef` as `$VK`. Commands, from the
  repository root: `python3 -B spec/check.py scope "$VK"` and `python3 -B spec/check.py operation
  "$VK"`. Expected: every check passes. Observed: each ends `all passed`. Each check is shown to
  fail on a broken copy by `python3 -B spec/check_test.py "$VK"`, which breaks one record at a time
  in a throwaway clone, runs `check.py` there with git's `log.diffMerges` set to `combined`, and
  looks for the failure text of the rule the break aims at. Expected: each break fails one check,
  with its rule's text and for one answer only, beside the hash in `conform.md` that an edit to a
  spine also changes, and `check.py` ends its report, exiting 1 with nothing on stderr, a reading
  that is not UTF-8 text and an answers path too long for a file's name among them; a reading that
  cites a chapter version only a merge made, or only a branch merged as ours holds, passes, as do an
  answer giving twice a field outside the six, a comment line after the spine's header, a word of
  the adapter command too long for a file's name, and a run at margin 2; and a missing spine, a
  spine with no states, a rule with a condition, `vars:`, or a state line `check.py` cannot read,
  `{kind: final}` among them, stops it. Observed: `85 breaks, 0 not caught as expected`, in 89 s.
- **M-0367/AC-2, the conform records `verify` accepts.** Each `spec/<machine>/conform.expected`
  holds the error lines of the machine's margin 3 run (M-0367/AC-3), each `diverges` line followed
  by its classification. 2026-12-14, in the environment the margin 3 runs name, with `$AIWF_BIN`
  holding that `aiwf`: `GOTOOLCHAIN=auto PATH="$AIWF_BIN:$PATH" "$VK/verify" "$PWD"`, as
  `spec/README.md` gives it, from the root of an export of the working tree whose `spec/` and
  `conformance/` are those of `fd673ea5c`. Expected: both spines sound, both drawings matching,
  each machine's line `ok`, and the content-checks step failing on `no-checks`. Observed: so,
  `ok    operation: code matches its record at margin 1, 1 divergence and 14 untried cases` and
  `ok    scope: code matches its record at margin 3, 20 divergences and 0 untried cases`, with
  `FAIL  content checks` on `no-checks` and exit 1, in 1 h 46 min 25 s. Since `fd673ea5c`,
  `git diff --stat fd673ea5c -- spec conformance` shows no file `verify` reads changed but the
  two `conform.expected`, and those only in the text after `# change, ` on three lines, which
  `verify` reads for that prefix and a rest that is not empty (verifier-kit
  `tools/internal/verify/plan.go`, `classifies`). The scope adapter's commit dates are settled
  in the version `conform.md`'s inputs give, `7134133e9ed50dbe52c7f5066aba054943faff92`:
  2026-12-15, with the `aiwf` of `main` at `80062c7ca` on `PATH`, two processes a minute apart
  played authorize, act, rebase, pause, copy, resume, act, end, authorize, copy, reallocate, act,
  check, close, rebase and check through the adapter's `new`, `apply` and `observe`, printing
  after each step its result, the state and every ref's hash. Expected: the same output.
  Observed: byte for byte the same.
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

- What the change obliges later changes to do. Nothing runs any of it: `git grep -n -E
  "check\.py|check_test|spine conform|verifier-kit|conform\.expected" -- Makefile .github`
  finds nothing, nor does `grep -l -E` with that pattern over the hooks git runs, in
  `$(git rev-parse --git-common-dir)/hooks`. E-0100 owns each, and then the first build epic
  that makes `spine conform` its done-check (`spec/README.md`).
  - A byte change to `spec/<machine>/spine.yaml` or `conformance/adapter_<machine>.py` fails
    `check.py`'s inputs check until a new margin 3 run makes the machine's `conform.expected`
    and `conform.md` again and its margin is chosen again. The new run's command gives
    `--margin` of 2 or more, and each `# defect, ` line names a gap. Retires for a machine when
    conform passes and both files are removed (`records.md`, "A conform run kept before
    building").
  - `drawing.svg` is drawn again after a change to the spine or to `drawing.yaml`, which
    `verify` checks whether or not the machine has a conform record. Lasts as long as the
    machine keeps `drawing.yaml`, without which `verify` skips the drawing.
  - A change to a spine's rule fails `check.py` until each answer whose Cases name that cell
    gives the new outcome, and a new state or event fails it until some answer's Cases decide
    each of its cells, as `check.py` compares each case with the spine's rule and looks for each
    rule among the cases. A spine `check.py` cannot read, with variables, outputs or a state of
    another kind, stops it, until its reader is extended (`spec/check.py`'s header). Each
    retires with the two scripts.
  - Each `verify` plays scope at margin 3 (`conformance/margin_scope`), which takes hours.
    Retires with scope's record.
  - A change to `check.py` or to a record's text runs `check_test.py`, and a new check gets a
    break there (`spec/README.md`). Retires when that build epic closes, unless it keeps the two
    scripts.
  - Fixing a gap a classification cites deletes its lines from `conform.expected`, which
    `grep -n <gap id> spec/*/conform.expected` finds, as no gap points back at the record; it
    then runs `verify` again and classifies each line reported as not recorded, since a run
    stops each sequence at its first divergence, so removing one can expose cases it never
    reached. Retires with the record.
  - E-0100 reaches `main` by a merge that keeps its history, and `check.py` runs in a clone
    that holds it, as the readings cite chapter versions only that history holds: in a
    `git clone --depth 1`, each reading's chapter check fails. The merge retires when E-0100 is
    on `main`, the clone with `check.py`.
- aiwf's own rules, stricter than `records.md`, in `spec/check.py`'s header: a third reading,
  C; the owner's answers only in a file under `spec/<machine>/`, where `records.md` also allows
  an issue or a commit; in a section of `decisions.md`, only bullets that start with a bold
  label, and in `conform.md`, whose one section is its run, the eight fields only, in
  `records.md`'s order, where `records.md` leaves what is not a field as free text; each case the
  spine decides decided by some answer, where verifier-kit's guide lets the spine take a case
  from reading A; a recorded run at margin 2 or more; and each defect naming a gap, where
  `records.md` allows any tracker item.
- Not pinned:
  - Two conditions within checks: that an audit has claim rows, in the check that each claim is
    settled, and that `decisions.md` has sections, in the check of its headings. Each fails only
    beside another check, as with no claim table a claim cited is no row and with no section no
    claim is settled, so no break shows either alone.
  - `ignore` and `reject` among the outcome words: without them a case that sends an output from
    either still fails, by the comparison with the spine's rule rather than as an output.
  - Date, Answer and Claims settled among the six field names: that each answer has the six is
    one rule, which the break dropping Reason pins, and a break per name would test the list's
    entries. Cases and Sources have breaks of their own because a missing one reads as `none`.
- Declined:
  - The spine header pattern's issue, link and commit alternatives: the pattern is verifier-kit's
    own conventions test's, so it can be compared with its source, and the next check narrows
    the answers to a file under `spec/<machine>/`.
  - Shortening `check.py` with a `git()` helper or a loop over the three hash checks: it saves
    lines and changes no behaviour.
  - Dropping the margin sentences from both `conform.md`: each is the reason for its record's
    margin, and stays with the record once this milestone is archived.
  - Dropping the introductions of both audit files and `check.py`'s list of its checks, which
    `spec/README.md` points readers at.
  - Accepting `none.` with a period: `records.md` writes the field as `none`.
  - Breaks anchored on record text: a reworded record stops `check_test.py` with an error at the
    break after the last one it printed, and `spec/README.md` says to give the break the record's
    new text.
  - The file `check_test.py` writes as `a9d53417a` in its clone and leaves: nothing reads the
    clone's root.
  - Naming the scope adapter's commit dates and `verify`'s hours at margin 3 in the release
    note: it says what changed in the tree, not how to run it, and `spec/README.md` and the
    records carry both.
  - Rewriting M-0364's and M-0365's pointers to the classifications in `conform.md`: each names
    where the record was when that milestone wrapped, which git's history holds. Their
    measurements name the `aiwf` they ran on.
  - Q17 and Q18 of scope's audit naming code since removed, `scope.LoadScope` and
    `mostRecentScopeInState`: each is an answer dated 2026-11-21 about the code then, and its
    sources cite the gaps whose fixes removed it, G-0781 and G-0785.
  - `check.py` ending its report, rather than stopping with a traceback, on three inputs that
    still exit 1: a claim id longer than Python turns into a number, past 4300 digits; an
    adapter command naming a file that cannot be read, which `git hash-object` refuses; and a
    reading whose file name is not UTF-8, which `report` cannot print under a locale such as
    `en_US.UTF-8`, though under `C.UTF-8` it fails the readings' checks. Each needs an id no
    record could mean or a fault in the machine rather than in a record.
