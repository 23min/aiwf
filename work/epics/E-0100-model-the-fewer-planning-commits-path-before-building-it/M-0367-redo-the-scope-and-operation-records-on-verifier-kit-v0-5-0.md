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
`conformance/margin_<machine>` holds the lowest margin of 1 or more at which `verify`'s line for
that machine passes against the record, with no file when that margin is 1; and
`spec/<machine>/conform.md` holds only `## The run`, whose fields describe the margin 3 run and
whose Command names the margin chosen. **Edge cases**: a lower margin that reaches a divergence by
another path, shown as one `not-recorded` and one `not-reproduced` line for the same case; margin
2 missing a line the margin 3 run found, which sets the margin at 3. **Code references**:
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
- G-0751 and G-0752: the gaps scope's divergences at active/check and paused/rebase cite, neither
  of which the margin 1 run above shows.
- M-0365, Deferrals: the move to v0.5.0, and when each open gap is fixed.

## Release note

Nothing user-facing changes: aiwf's code and docs are as they were. For maintainers:

- The scope and operation records under `spec/` take the forms verifier-kit v0.5.0's
  `docs/reference/records.md` defines.
- Each machine gains `spec/<machine>/conform.expected`, its conform run's error lines with each
  divergence classified. v0.5.0's `verify` compares it with a fresh run, at margin 3 for scope
  (`conformance/margin_scope`) and margin 1 for operation. The scope adapter dates each step's
  commits a minute after the last, so a run gives the same lines each time.
- Both adapters act only on their throwaway repositories. Before, run where git sets `GIT_DIR`, as
  `git rebase -x` does in a linked worktree, they changed the repository it names.
- `spec/check.py` checks the records against those forms, in place of the shapes E-0100 set itself.
  It keeps three of E-0100's rules: each machine's recorded run is at margin 2 or more; each
  divergence classified as a defect names a gap; and every case an audit leaves uncovered has an
  answer. For the last, it looks for an answer that decides each case of the spine, and no longer
  reads the audits' Not covered sections.
- `check.py` no longer runs `spine`. `verify` checks that each spine is sound and that its drawing
  is current.
- No tool checks these any longer:
  - that `spine` finds nothing in readings A and B but the cases they disagree on or leave open;
  - that a spine departs from those readings only at those cases;
  - that each of those cases has an answer the chapter cites;
  - that `spine draw` gives no warning;
  - that a spine's header names `answers.md`;
  - that the audit files have their Conflicts, Not covered and Names sections;
  - that a claim the Conflicts or Not covered section cites is a row of an audit's tables;
  - that each part of the Names section is named in an answer's claims settled;
  - that a divergence classified as a change names an ADR or a gap;
  - that the adapter is `conformance/adapter_<machine>.py`, and its command the one `conform.md`
    records;
  - that `conform.md` names the verifier-kit checkout's release and commit, names the code in
    backticks and gives a run time.
- A reading may cite any version of `readings/prompt.md` in this repository's history, where it had
  to cite the current one.
- `spec/check_test.py` breaks the records one at a time and shows each check of `check.py` failing.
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
- Operation keeps margin 1, though `verify` passes it at 0 as well: the guide's step 8 starts at 1,
  and a longer run can show state the adapter cannot see, for about two minutes more.
- `check.py` checks the forms of `records.md` and, beyond them, only what E-0100's success criteria
  ask for: a recorded run at margin 2 or more, a gap for each defect, and an answer for every
  uncovered case. The checks the Release note lists as dropped are ones no success criterion asks
  for. Today's records pass each of them, and a record changed later is not checked for them.
  Measured 2026-12-26, Python 3.12.3, git 2.51.1, verifier-kit v0.5.0 at `cafe2ef`:
  - The `spec/check.py` of `a9d53417a`, run on these records in a throwaway clone, reports `ok` for
    each dropped check but the ones it looks for in the old layout of `conform.md`.
  - Those hold when read by hand: each `conformance/adapter_<machine>.cmd` names
    `conformance/adapter_<machine>.py` and is the `--adapter-cmd` its `conform.md` records; both
    `conform.md` give a run time; both name the code, `aiwf`, in backticks; and each `# change, `
    line in either `conform.expected` names an ADR.
  - Operation's reading C, which that script does not read, cites the current `prompt.md`.
- `check.py` takes "every uncovered case has an answer" to mean that some answer's Cases decide each
  case of the spine. The spine and the Cases have fixed forms (`spine-format.md`, `records.md`). The
  audits' Not covered sections are free text, and a pattern that picks cases out of prose also picks
  up a state and an event that only happen to stand side by side.
  - The rule is stricter than verifier-kit's guide, which lets a spine take a case from a reading
    that no answer decides. Both machines meet it.
  - No tool checks an uncovered case outside the spine's states and events, such as operation's
    `copied` with reads on `main`.
  - The alternative, a fixed form for the Not covered bullets, would keep the audit's own list, but
    each audit would have to be rewritten into it by hand, as verifier-kit's prompts do not write
    one.
- A record `check.py` cannot read stops the checks of its part only, and is reported as a failed
  check, so `check.py` has no guard for each way a record can be broken: `spec/check.py`'s header.
- Operation's reading C keeps its letter, though `records.md` defines readings A and B only:
  `spec/check.py`'s header.
- `check.py` and `check_test.py` retire when the first build epic that makes `spine conform` its
  done-check closes, unless that epic keeps them and names their next owner and what retires them:
  `spec/README.md`. No tool of verifier-kit's makes the checks they make.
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
- **M-0367/AC-1, the records in v0.5.0's forms and `spec/check.py` over them.** 2026-12-26,
  Python 3.12.3, git 2.51.1, verifier-kit v0.5.0 checked out at `cafe2ef` as `$VK`, from the
  repository root.
  - `python3 -B spec/check.py scope "$VK"` and `python3 -B spec/check.py operation "$VK"`.
    Expected: every check passes. Observed: each ends `all passed`.
  - `python3 -B spec/check_test.py "$VK"`, which breaks the records one at a time in a throwaway
    clone and runs `check.py` there. Expected: each broken record fails the one check its break aims
    at, and `check.py` ends its report, with nothing on stderr. Two kinds of break differ: an edit
    no rule forbids passes (a comment after the spine's header, a field outside the six given twice,
    a run at margin 2), and an edit to a spine also fails the check that `conform.md` gives the
    spine's hash. Observed: `72 breaks, 0 not caught as expected`.
- **M-0367/AC-2, the conform records `verify` accepts.** Each `spec/<machine>/conform.expected`
  holds the error lines of the machine's margin 3 run (M-0367/AC-3), each `diverges` line followed
  by its classification.
  - 2026-12-26, started 10:08:28 UTC, in the environment the margin 3 runs name, with `$AIWF_BIN`
    holding that `aiwf`: `GOTOOLCHAIN=auto PATH="$AIWF_BIN:$PATH" "$VK/verify" "$PWD"`, as
    `spec/README.md` gives it, from the root of an export of `9ebe43a1c`. Expected: both spines
    sound, both drawings matching, each machine's line `ok`, and the content-checks step failing on
    `no-checks`. Observed: so,
    `ok    operation: code matches its record at margin 1, 1 divergence and 14 untried cases` and
    `ok    scope: code matches its record at margin 3, 20 divergences and 0 untried cases`, with
    `FAIL  content checks` on `no-checks` and exit 1, in 2 h 26 min 9 s.
  - The scope adapter gives each step's commits the same dates in every run. 2026-12-26, with the
    adapter and the `aiwf` that scope's `conform.md` names, two processes started 61 s apart played
    authorize, act, rebase, pause, copy, resume, act, end, authorize, copy, reallocate, act, check,
    close, rebase and check through the adapter's `new`, `apply` and `observe`, printing after each
    step its result, the state and every ref's hash. Expected: the same output. Observed: byte for
    byte the same.
- **M-0367/AC-3, each margin chosen from a margin 3 run.** Each machine's record is the error lines
  of the one `spine conform` run at `--margin 3` its `conform.md` describes. The margin is the
  lowest of 1 or more at which `verify` passes the machine.
  - Operation passes at margin 1, in the `verify` run under M-0367/AC-2, so it has no margin file.
    It passes at margin 0 too: 2026-12-27, the same command on an export of `8fa7a2953` holding
    operation alone, with `conformance/margin_operation` holding 0. Expected: a pass. Observed:
    `ok    operation: code matches its record at margin 0, 1 divergence and 14 untried cases`.
  - Scope passes at margin 3 in that run, which `conformance/margin_scope` holds. It fails at lower
    margins: 2026-12-26, the same command ran on two exports of `9ebe43a1c` holding scope alone, one
    without `conformance/margin_scope` and one where it holds 2. Expected: only lines not
    reproduced, at margin 1 the record's lines at active/check, paused/rebase, paused/check,
    ended/check, closed/check and closed/act, and at margin 2 the last four of them. Observed: so,
    in 3 min 58 s and 29 min 16 s.
  - `python3 -B spec/check.py <machine> "$VK"` checks that each `conform.md` holds only
    `## The run`, and passes for both.
- **The wrap's gates.** 2026-12-26, on the files of `89b2d06ac`, Go 1.25.12, from the worktree's
  root: `make check-fast`, which runs `go vet`, the linters and the tests, exits 0 on its second
  run, the linters reporting `0 issues.`. The first failed only
  `TestFSMHistoryConsistent_PerfBudget`, at 11.7 s against a limit of 10 s; ordinary load decides
  whether that test passes (G-0730). `aiwf check --since a9d53417a` reports `ok — no findings`. The
  milestone changes no Go, module, build or guidance file.

## Deferrals

- For M-0366, before it starts: its AC-1 and AC-3 cite verifier-kit v0.3.3, and its AC-4 asks for a
  conform run recorded and classified as v0.3.3 had it. It is revised to v0.5.0's records, as this
  milestone's are. Its records then meet the rules `check.py` adds to `records.md`, among them that
  some answer decides each case of its spine, and `check.py` reads its spine only once its reader is
  extended, if that spine has variables or outputs (Reviewer notes). Its adapter gives git and
  `aiwf` none of the variables `git rev-parse --local-env-vars` lists, as the two adapters here do,
  or a run under `git rebase -x` in a linked worktree changes the real repository.

## Reviewer notes

- The deciding review's verdict: approved. It read `a9d53417a..3b29758d1` in two halves. The one on
  `check.py`, `check_test.py` and the adapters read them at `9ebe43a1c`, and only a comment in
  `check.py` changed from there to `3b29758d1`. The other read everything else at `3b29758d1`.
- What the change obliges later changes to do. `grep -n 'report(' spec/check.py` lists what
  `check.py` checks. Only a person runs it, `check_test.py` or `verify`: `git grep -n -E
  "check\.py|check_test|spine conform|verifier-kit|conform\.expected" -- Makefile .github` finds
  nothing, nor does `grep -l -E` with that pattern over the hooks git runs, in
  `$(git rev-parse --git-common-dir)/hooks`. A record that no longer holds therefore shows only when
  someone runs them. E-0100 owns each obligation, and then the first build epic that makes
  `spine conform` its done-check (`spec/README.md`).
  - **A spine or an adapter changes,** even in a comment, such as the path to the answers in the
    spine's header. `check.py` fails until a new run, at margin 2 or more, gives the machine a new
    `conform.expected` and `conform.md`, and its margin is chosen again. Lasts while the machine has
    a record. Once conform passes, `records.md` has both files removed ("A conform run kept before
    building"); `check.py` then fails, as it expects both, until the build epic that removes them
    also removes those checks or retires the script.
  - **`aiwf` changes in something an adapter plays.** `verify` fails, naming each line of the record
    the run no longer gives and each line it gives that the record lacks. A fix for a gap a
    classification cites deletes that gap's lines, which `grep -n <gap id> spec/*/conform.expected`
    finds, as no gap points back at the record. `verify` is then run again and each new line
    classified: a run stops each sequence at its first divergence, so removing one can expose cases
    it never reached. Retires with the record.
  - **A spine's rule, state or event changes.** `check.py` fails until the answers' Cases give each
    case the outcome the spine now gives it, and some answer decides each case. Retires with the two
    scripts.
  - **A question, a point of its answer or a chapter's rule is renumbered.** The `# change, ` lines
    of `conform.expected` cite them by number, and no tool notices one that no longer fits. Retires
    with the record.
  - **A claim is added** to `docs.md` or `history.md`. `check.py` fails until some answer's Claims
    settled cite it. Retires with the two scripts.
  - **A spine has variables, a rule with an output or a condition, or a state of another kind.**
    `check.py` fails until its reader is extended (its header). Retires with the two scripts.
  - **A spine or its `drawing.yaml` changes.** `drawing.svg` is drawn again, which `verify` checks
    whether or not the machine has a conform record. Lasts as long as the machine keeps
    `drawing.yaml`, without which `verify` skips the drawing.
  - **Scope runs at margin 3** (`conformance/margin_scope`), so each `verify` takes hours. The
    margin is chosen again once ADR-0056 is built: the divergences only margin 3 finds, at
    paused/check, ended/check, closed/check and closed/act, are changes that ADR makes.
  - **`check.py` or a record's text changes.** `check_test.py` is run, and a new check gets a break
    there (`spec/README.md`). Most breaks replace text a record holds, so rewording that text stops
    `check_test.py` with an error until the break has the new text. Retires with the two scripts.
  - **verifier-kit moves past v0.5.0.** `check.py` is compared with that release's `records.md` and
    `spine-format.md`, whose forms it reads. If `spine-format.md` changed, every reading made from
    the older file fails `check.py`, which compares the reading's hash with the checkout's file; the
    file is the same in v0.3.3, v0.4.0 and v0.5.0. Retires with the two scripts.
  - **E-0100 reaches `main`** by a merge that keeps its history, and `check.py` runs in a clone that
    holds it, as the readings cite chapter versions only that history holds: in a
    `git clone --depth 1`, each reading's chapter check fails. The merge retires when E-0100 is on
    `main`, the clone with `check.py`.
- The rules `check.py` adds to `records.md` are in its header.
- Not pinned:
  - Two conditions within checks: that an audit has claim rows, in the check that each claim is
    settled, and that `decisions.md` has sections, in the check of its headings. Each fails only
    beside another check, so no break shows either alone: with no claim table, a claim cited is no
    row, and with no section, no claim is settled.
  - `ignore` and `reject` among the outcome words. Without them, a case that sends an output from
    either still fails, by the comparison with the spine's rule rather than as an output.
  - Each name in a list one rule covers. The break that drops Reason pins that an answer has the six
    fields, and the one that empties Answer pins that three of them are not empty. Cases and Sources
    have breaks of their own because a missing one reads as `none`.
  - Other spellings and other parts of a form a break already pins, such as a hash in capitals or of
    the wrong length, or the first words of a spine's header.
  - That `check_test.py` and the adapters ignore `GIT_DIR`, which no break of a record can show.
    Measured 2026-12-26, in a linked worktree of a throwaway clone: `git rebase -x` running
    `check_test.py`, or `spine conform` with either adapter at margin 0, leaves the branch, its
    `user.email` and its hooks as they were.
- Declined:
  - The spine header pattern's issue, link and commit alternatives, which no spine here uses: the
    pattern is the one verifier-kit's own conventions test has, so it can be compared with its
    source.
  - An adapter command that starts with a program outside the repository, such as `/usr/bin/env`:
    `check.py` takes each file the command names for the adapter's program and fails, asking for
    that file's hash among the inputs. Neither machine's command is written so.
  - Keeping a person's own git ignore and attributes files, `~/.config/git/ignore` and
    `~/.config/git/attributes`, from the adapters, which turn off only git's config. Nobody who runs
    them has either today. With `*.txt` ignored there, scope's adapter stops at `rebase` with git's
    error that a path is ignored (measured 2026-12-26), so `verify` fails though `aiwf` is right.
    The adapters can set `core.excludesFile` and `core.attributesFile` when one next changes, as any
    change to them needs new runs.
  - Failing a claim range written backwards, such as `C999–C91`, which `check.py` reads as no claim,
    or an empty Answer whose colon stands outside the bold, which it reads as the answer. Each is
    another input of a rule a break pins, and no record has either.
  - Shortening `check.py` with a `git()` helper: it saves lines and changes no behaviour.
  - Dropping the margin sentences from both `conform.md`: each is the reason for its record's
    margin, and stays with the record once this milestone is archived.
  - Dropping the introductions of both audit files and `check.py`'s list of its checks, which
    `spec/README.md` points readers at.
  - Accepting `none.` with a period: `records.md` writes the field as `none`.
  - Freeing two breaks from Q22: the one that puts text before the list of Q11's cases, and the one
    that puts a line that is no item in that list. Either makes Q11's cases unreadable, so it fails
    one check only because Q22 also decides `closed/authorize`. If that case leaves Q22, each fails
    two checks, and `check_test.py` names both breaks.
  - Rewording scope's Q12, which names the sources of C9, C11 and C12 twice, as made wrong and again
    among the passages its search finds, and gives "until ADR-0056 is built" as the reason each
    stays.
  - Rewording operation's Q1, whose Answer says what the readers show in `repeated`, while its Cases
    also give `copied/merge`: the claims it settles, C29 and H29, say that a merge leads there.
  - Dropping the limit on a claim range's length: without it, a range mistyped as `C90–C200000000`
    uses up 2 GB of memory in 18 s (measured 2026-12-26), where `check.py` now fails it at once.
  - Naming the question in the error of an answer `check.py` cannot read: the error is Python's own,
    as for every other record it cannot read.
  - Naming `verify`'s hours at margin 3 in the release note: it says what changed in the tree, not
    how to run it, and `spec/README.md` and the records carry them.
  - Rewriting M-0364's and M-0365's pointers to the classifications in `conform.md`: each names
    where the record was when that milestone wrapped, which git's history holds. Their
    measurements name the `aiwf` they ran on.
  - Q17 and Q18 of scope's audit naming `scope.LoadScope` and `mostRecentScopeInState`, which
    G-0781's fix has since removed: each is an answer dated 2026-11-21 about the code then.
