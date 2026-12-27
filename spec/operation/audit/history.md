# Operation lifecycle: what the history and the code show

The machine is `operation`: one aiwf operation recorded on a branch `side` and read on `main`.
This file reports what the commits touching the lifecycle's files, the entities those commits
cite, the code at `1df524362` and runs of that code show about each case. It does not say which
source is right.

## Evidence read

**Commits.** Every non-merge commit that touches the fifteen files, followed across renames
with `git log --full-history` (the default history simplification hides the pre-`a13713213`
`tools/` paths), plus the commits that touched the `aiwf history` code while it lived in
`tools/cmd/aiwf/admin_cmd.go` and `cmd/aiwf/admin_cmd.go`: 203 commits, 2026-04-28 to
2026-11-08. The subject of each was read and every message searched for the events' words;
the full message of the 61 that bear on writing or reading a record, and the diff or the file
as it stood for the handful cited by revision. Four further commits were found with
`git log -S`: `08b20a0ac` (subject and message), `5a31e6e72`, `f66eb839c`, `934e59c6a`
(subject only). The 159 merge commits that the `--full-history` walk also lists were not read.

**Entities**, each as it stood at the citing commit: G-0218 (`0baed90b9`), M-0186
(`5be6580d9`), M-0327, G-0601 (`8a321fb0a`), G-0602 (`88e623d17`), G-0685 (`b58463e86`),
G-0372 (`0daea843c`), M-0137 (`ef8e3ec13`, the walk line only), M-0283 (`51d04c882`, its
frontmatter and goal only).

**Code** as it is at `1df524362`: the fifteen files, plus `verb/apply.go`
`checkNoGitOperationInProgress`, `check/cherry_picks.go`, `check/trailer_verb_unknown.go`,
`check/fsm_history_consistent.go` (head), `skills/ritual_trailer_verbs.go`, and
`check/fsm_history_consistent.go` as it stood at `ef8e3ec13^`.

**Tests**, read-only: `go test -count=1 -run
'TestFSMHistoryConsistent_IllegalOnBranchPlusMergeFiresOnlyOnOriginal_PerD0010|TestWalkCherryPicks_FromHead'
./internal/check/` printed `ok github.com/23min/aiwf/internal/check 0.082s`;
`TestBulkRevwalk_MergeCommit` in `./internal/gitops/` and
`TestRunCommitMsg_ShippedSurfaceGuardLeavesAMergeAlone` in `./internal/cli/check/` printed `ok`.

**Runs.** `go build -o "$S/aiwf" ./cmd/aiwf` in this worktree at `1df524362`; `go version -m`
reports the build's stamp as `vcs.revision=b2b76f7be…`, `vcs.modified=true`. Environment: Linux,
git 2.51.1, go1.25.12, `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null`, the binary
first on `PATH` so the installed hooks resolve it, and `safe.directory=*` passed as
command-line config (`GIT_CONFIG_COUNT=1`), because the scratch mount intermittently reported
another owner and git refused with `fatal: detected dubious ownership` in the first attempt.
`GIT_AUTHOR_DATE` and `GIT_COMMITTER_DATE` advance 60 s per step, so an amend gets a new SHA.
The first scratch `aiwf init` (repository `r0`) fetched the default guidance pack from its
upstream; every later repository set `guidance: enabled: false` before `aiwf init`.

Each run builds, under `$S/runs/<name>/`, a bare `remote.git` and a clone `w`:
`git init -b main`, `aiwf.yaml` with `hosts: []` and `guidance: enabled: false`, `aiwf init`,
`git add -A && git commit -m "chore: adopt aiwf"`, `aiwf add gap --title "First gap"`,
`aiwf add epic --title "First epic"`, `aiwf add milestone --epic E-0001 --tdd none --title
"First milestone"` (bodies from files), `git remote add origin ../remote.git`,
`git push -u origin main`, `git branch side`. The events are:

| Event | Commands |
|---|---|
| record | `git checkout side; aiwf promote G-0001 addressed --by-commit <root>; git checkout main` |
| ritual | `git checkout side`; append a `## Wrap` section to M-0001's file and `git add` it; `git commit -m "chore(milestone): wrap M-0001 — First milestone" --trailer "aiwf-verb: wrap-milestone" --trailer "aiwf-entity: M-0001" --trailer "aiwf-actor: human/human"`; `git checkout main` |
| pick | `git checkout main`; commit a line to `NOTES.md` as `chore: main moves`; `git cherry-pick main..side` |
| merge | `git checkout main; git merge --no-edit side` |
| rebase | `git checkout side; git rebase main; git checkout main` |
| amend | `git checkout side; git commit --amend --no-edit; git checkout main` |
| push | `git checkout main; git push origin main` |

After each step the run reads, on `main`: the records of the operation counted from
`git log --format='%(trailers:key=aiwf-verb,…)%(trailers:key=aiwf-entity,…)'` over `main`, over
`main..side` and over the remote's `main`, printed as `[records main=… side-only=…
remote-main=…]`; `aiwf history <id>`; and `aiwf check` with its exit code. Three findings every
repository carries (`archive-sweep-pending`, `milestone-draft-incomplete-acs`,
`terminal-entity-not-archived`) are left out of the quotes. States are reached as: aside =
record; copied = record, pick; once = record, merge (a fast-forward); once by pick = record,
pick, rebase; repeated = record, pick, merge; settled = record, pick, merge, push.

The grid runs every event from every state twice: once with the record operation (`aiwf
promote G-0001`, read through `aiwf history G-0001`), cited as `grid record/<state>/<event>`,
and once with the ritual operation (the wrap-milestone commit on M-0001, read through `aiwf
history M-0001`), cited as `grid ritual/<state>/<event>`. Named runs: **A** (record, pick,
merge, push, read after each); **HK**, **HK2**, **HK3** (a `.local` sibling beside each aiwf
hook that only logs its name, which aiwf's hook runs before its own work; HK2 moves `main`
before the rebase and again before a merge); **V4** (a stopped pick, then verbs and a push from `side`); **V6** (a
ritual stamped `aiwf-verb: merge`); **V7** (merges carrying trailers); **V8** (a ritual whose
trailer block sits above a `Co-Authored-By:` paragraph); **V9** (a ritual on `side` that
hand-edits M-0001 from draft to done); **AU** (`--audit-only` on `side`); **JSON** (`aiwf history
G-0001 --format=json`, `aiwf show`, `aiwf status` in the repeated repository).

## 1. Claims

Case notation: a state, then an event, then any qualifier. "Refused" means a non-zero exit and
no commit. No machine variables exist, so none are given.

| # | Case | What happens | Source | Date | Line quoted |
|---|---|---|---|---|---|
| H1 | any, record | One verb run makes one commit through `git commit`, carrying `aiwf-verb`, `aiwf-entity`, `aiwf-actor`; a run whose projection fails makes none. | 9230fa4bf "feat(aiwf): Session 2 — mutating verbs (add/promote/cancel/rename/reallocate)" | 2026-04-28 | "either writes files + creates a single commit (when clean) or returns findings without touching the working tree. No rollback path." / "thin wrapper around `git mv`, `git add`, `git commit` with structured trailers" |
| H2 | any, record that fails after its first write | Worktree and index go back to HEAD; no commit. | f77740cbd "fix(aiwf): G2 — atomic rollback on Apply failure" | 2026-05-01 | "This restores the load-bearing "every mutating verb produces exactly one git commit" guarantee under partial failure" |
| H3 | any, record | The commit still goes through `git commit`, so git's pre-commit hook fires on it; staged work the verb did not write is stashed for the commit and popped after. | 890ab01f6 "fix(aiwf): G34 — isolate verb commits from user's pre-staged work via stash" | 2026-05-04 | "The verb's normal `git commit` flow runs unchanged so the pre-commit STATUS.md hook composes correctly." |
| H4 | any, record | The commit is built with `commit-tree` and `update-ref` against a temporary index; git fires no hook for it, so neither pre-commit nor commit-msg reads it. The stash is removed. | 4718d496e "feat(verb): retrofit Apply onto CommitTree/ReconcilePaths, remove git-stash isolation (M-0186/AC-3)"; M-0186 at 5be6580d9, AC-6 | 2026-07-05 | "The pre-commit-hook shape check no longer fires on a verb's commit (`git commit-tree` fires no hooks)" |
| H5 | any, record | aiwf runs the post-commit hook itself once the commit lands and ignores its exit status. | 4718d496e; 45d4c3ed1 "feat(gitops): factor commit-construction into CommitVerbChange seam (M-0186/AC-5)"; `gitops/verbcommit.go` `CommitVerbChange` | 2026-07-05 | "CommitTree is plumbing (commit-tree + update-ref) — it fires no git hooks at all, unlike the `git commit` porcelain it replaces. Firing post-commit explicitly restores parity" |
| H6 | any, record while HEAD moves | The parent is HEAD as read at the start and `update-ref` compares against it, so the verb fails instead of overwriting the moved HEAD. | `gitops/committree.go` `CommitTree` | 2026-11-27 (code at 1df524362) | "`update-ref` moves HEAD (compare-and-swap against the parent SHA captured at the start, so a concurrent HEAD move is detected rather than silently overwritten)" |
| H7 | none, record | Moves to aside. History and check on `main` are unchanged. Only post-commit fires. | grid record/none/record; run HK | 2026-11-27 | "aiwf promote G-0001 open -> addressed" "record exit=0" "[records main=0 side-only=1 remote-main=0]" "history: (no promote row)" "check exit=0"; HK: "hooks fired: post-commit" |
| H8 | aside, copied, once (both ways), repeated, settled, record | Stays. The verb reports nothing to change, exits 0 and makes no commit. | grid record/{aside,copied,once,once by pick,repeated,settled}/record | 2026-11-27 | "G-0001 is already addressed; nothing to change" "record exit=0" |
| H9 | any, record while a merge, cherry-pick, revert or rebase is unfinished | Refused before anything is written. Before this commit the verb committed on top of the unfinished operation. | 08b20a0ac "fix(verb): refuse apply-routed verbs during a pending merge/rebase/cherry-pick/revert"; `verb/apply.go` `checkNoGitOperationInProgress` | 2026-07-11 | "A committing verb run while a merge/cherry-pick/revert/rebase is in progress previously committed on top of the pending operation, leaving its on-disk markers (MERGE_HEAD, etc.) stale with no error raised." |
| H10 | copied, record after a stopped pick (H23) | A verb with something to change is refused, exit 3. The record's own promote, run on `side`, still converges to a no-op at exit 0: the no-op answer comes before the guard. | run V4 | 2026-11-27 | "aiwf promote: a cherry-pick is in progress in this repo; complete or abort it before running this command" "promote exit=3"; on `side`: "G-0001 is already addressed; nothing to change" "exit=0" |
| H11 | once, record with `--audit-only` | Makes a second promote record of the status the entity already has: an empty-diff commit on `side` carrying `aiwf-audit-only`. | bc4183e70 "feat(aiwf): I2.5 step 5b — --audit-only recovery mode (G24)"; run AU | 2026-05-02; 2026-11-27 | "entity must already be at the named target state (audit-only records what's already true; it never transitions)"; AU: "aiwf promote G-0001 addressed [audit-only]" "[records main=1 side-only=1 remote-main=0]" |
| H12 | any, ritual, before 2026-06-05 | Nothing refuses a hand-typed `aiwf-verb` value when the commit is made: pre-commit runs only the shape check and push reports an unknown verb as a warning. Two wrap merges carried `aiwf-verb: merge`. | G-0218 at 0baed90b9 | 2026-06-05 | "for plain git operations (`git commit`, `git merge`, `git rebase`, etc.) the operator composes the commit message by hand, and **nothing in the kernel watches the in-progress message**." / "Push proceeds; the rule informs but does not block." |
| H13 | any, ritual | The commit-msg hook refuses an `aiwf-verb` outside the Cobra verb tree ∪ the ritual allowlist, and an empty one. | 0baed90b9 "feat(check,initrepo,doctor): commit-msg hook refuses fabricated aiwf-verb trailers (G-0218)"; `cli/check/commit_msg.go` `runCommitMsg` | 2026-06-05 | "refuses any value outside the running binary's Cobra verb tree ∪ the embedded ritualVerbs allowlist." / "Empty values (`aiwf-verb:` with nothing after) are refused as malformed" |
| H14 | none, ritual | Moves to aside. Pre-commit, commit-msg and post-commit fire. | grid ritual/none/ritual; run HK | 2026-11-27 | "ritual exit=0" "[records main=0 side-only=1 remote-main=0]"; HK: "hooks fired: pre-commit commit-msg post-commit" |
| H15 | none, ritual stamped `aiwf-verb: merge` | Refused, exit 1. With `--no-verify` the same commit lands on `side`. | run V6 | 2026-11-27 | "aiwf check: commit-msg refuses aiwf-verb trailer value(s): ["merge"]" "exit=1"; "== same with --no-verify" "exit=0" |
| H16 | any, ritual whose aiwf block sits above a final `Co-Authored-By:` paragraph | Refused by commit-msg: git reads trailers only from the last paragraph. | fc5501d9f, 1b4d7a144, c02e431a0 (M-0327); `commit_msg.go` `checkHiddenTrailerBlock` | 2026-08-31 | "leaves the aiwf block as ordinary body prose: `aiwf history` never sees the commit" |
| H17 | none, ritual with that hidden block made with `--no-verify`, then merge | On `main` no history row and no counted record; check exits 1 with an error naming the commit. | run V8 | 2026-11-27 | "commit-msg refuses an aiwf trailer block git will not read: aiwf-verb, aiwf-entity, aiwf-actor" "exit=1"; after merge: "[records main=0 side-only=0 remote-main=0]" "history: (no wrap-milestone row)" "check exit=1; … error provenance-untrailered-entity-commit: commit 0c928ba touched M-0001 with no aiwf-verb: trailer" |
| H18 | any, ritual whose subject ends `(M-NNNN/AC-N)` | Refused unless `aiwf-entity` names that criterion; a subject starting `fixup! `, `squash! ` or `amend! ` is not judged. | 2fc6a807d "feat(check): refuse an AC-scoped subject without its trailer (M-0327/AC-2)"; b1c020b7c; `commit_msg.go` `checkACScopedSubject` | 2026-08-31 | "refuses a commit whose subject claims to implement an acceptance criterion while its aiwf-entity trailer names something else, or nothing" / "refusing broke rebase --autosquash" |
| H19 | any, ritual with a `Co-Authored-By:` address listed in `provenance.refuse_coauthors` | Refused by commit-msg. The list is empty by default. | ec29a8143 "feat(check): refuse an AI Co-Authored-By trailer behind an opt-in address list"; `checkRefusedCoauthor` | 2026-09-20 | "the refusal ships as a commit-msg ground gated by provenance.refuse_coauthors, absent by default." |
| H20 | aside, ritual | A second ritual commit lands; `side` now holds two records. A ritual commit does not converge the way the verb does (H8). | grid ritual/aside/ritual (also ritual/copied/ritual: main 1, side 2) | 2026-11-27 | "ritual exit=0" "[records main=0 side-only=2 remote-main=0]" |
| H21 | once, repeated, settled, ritual | `side` gains a record `main`'s history lacks: once gives main 1, side 1; repeated gives main 2, side 1; settled gives main 2, side 1, remote 2. | grid ritual/{once,repeated,settled}/ritual | 2026-11-27 | "[records main=1 side-only=1 remote-main=0]" / "[records main=2 side-only=1 remote-main=0]" / "[records main=2 side-only=1 remote-main=2]" |
| H22 | aside, pick | Moves to copied. `main` gains a new commit with the same subject, trailers and author date. The pick fires only post-commit. | grid record/aside/pick, ritual/aside/pick; run HK | 2026-11-27 | "[main a4dc566] aiwf promote G-0001 open -> addressed" "[records main=1 side-only=1 remote-main=0]"; HK: "hooks fired: pre-commit commit-msg post-commit post-commit" (the first three belong to the `chore: main moves` commit) |
| H23 | copied, pick | git stops on an empty pick and leaves `CHERRY_PICK_HEAD`; verbs that change something are refused until it is resolved (H10). Stays copied. | grid record/copied/pick, ritual/copied/pick; run V4 | 2026-11-27 | "The previous cherry-pick is now empty, possibly due to conflict resolution." "You are currently cherry-picking commit 38a6830." ".git/CHERRY_PICK_HEAD" |
| H24 | none, once (both ways), repeated, settled, pick | `main` gains its `chore: main moves` commit; the pick of an empty range fails. Records unchanged. | grid {record,ritual}/{none,once,once by pick,repeated,settled}/pick | 2026-11-27 | "error: empty commit set passed" "fatal: cherry-pick failed" "pick exit=128" |
| H25 | aside, pick of a `--no-verify` ritual stamped `aiwf-verb: merge` | It lands on `main` with no hook refusing it; history lists it as a `merge` row; check warns and the push goes through. | run V6 | 2026-11-27 | "2026-05-28T20:33:40Z  human/human  merge  -  chore(milestone): wrap M-0001  1ca88a5"; push: "trailer-verb-unknown (warning) × 1 — commit 1ca88a5d carries aiwf-verb: "merge" which is not a registered top-level verb or subverb" "exit=0" |
| H26 | any, pick, as check reads it | Check recognizes a cherry-pick only to exempt it from isolation-escape, and only when author and committer differ and the body carries git's `-x` line. A plain pick by the same person is neither. | `check/cherry_picks.go` `WalkCherryPicks` | 2026-11-27 (code at 1df524362) | "the commit qualifies iff author email AND committer email AND author email != committer email (the identity gap) AND the body matches cherryPickedMarkerRE (the `(cherry picked from commit <sha>)` marker line)" |
| H27 | aside, merge, `main` not moved | A fast-forward; moves to once with `side`'s own commit. No hook fires. | grid record/aside/merge, ritual/aside/merge; run HK | 2026-11-27 | "Fast-forward" "[records main=1 side-only=0 remote-main=0]"; HK: "hooks fired: " (none) |
| H28 | aside, merge, `main` moved | A merge commit with git's default message and no aiwf trailer; moves to once. Only commit-msg fires. | run HK2 | 2026-11-27 | "Merge made by the 'ort' strategy." "hooks fired: commit-msg" "Merge branch 'side'" "[records main=1 side-only=0 remote-main=0]" |
| H29 | copied, merge | Moves to repeated with no conflict. History, `aiwf show` and `aiwf status` list both records; the two history events are equal in every field but `commit`. Check exits 0 with no finding about them. | grid record/copied/merge, ritual/copied/merge; run A; run JSON | 2026-11-27 | "[records main=2 side-only=0 remote-main=0]" "check exit=0"; JSON: "{'date': '2026-05-29T03:00:40Z', 'actor': 'human/human', 'verb': 'promote', 'detail': 'aiwf promote G-0001 open -> addressed', 'commit': 'c7a29e5', 'to': 'addressed'}" and the same with "'commit': '3efc640'"; show: "Recent history (3):" |
| H30 | none, once (both ways), repeated, settled, merge | Nothing to merge; stays. | grid | 2026-11-27 | "Already up to date." "merge exit=0" |
| H31 | aside, merge whose message carries `aiwf-verb: merge` | commit-msg refuses; the merge is left uncommitted with `MERGE_HEAD`. | run V7 | 2026-11-27 | "Not committing merge; use 'git commit' to complete the merge." "exit=1" "M  work/gaps/G-0001-first-gap.md" ".git/MERGE_HEAD" |
| H32 | aside, merge made the wrap way (`git merge --no-ff --no-commit`, then `git commit` with the ritual trailers) | `main` holds `side`'s promote once, and history lists the merge commit itself as a wrap-milestone event of M-0001. | run V7 | 2026-11-27 | "[records main=1 side-only=0 remote-main=0]"; "wrap-milestone  -  chore(milestone): wrap M-0001 — First milestone  89c736d" |
| H33 | any, merge in aiwf's own source tree that brings in ritual-tree edits | Exempt from the shipped-surface owner refusal; a consumer repository never reaches that refusal. | 88e623d17 "fix(check): exempt a merge from the shipped-surface owner guard (M-0327)" | 2026-09-01 | "The path predicate exists only in aiwf's own source tree, so a consumer repo never reaches this guard." |
| H34 | aside or copied, merge, when both branches carry planning commits, before 2026-05-14 | Each branch's commits carried a regenerated `STATUS.md`, so the merge conflicted on it. From this commit `STATUS.md` is regenerated after the commit and is gitignored. | 63acc4074 "fix(aiwf): regenerate STATUS.md post-commit instead of pre-commit (G-0112)" | 2026-05-14 | "Two such branches merging both carried their own regenerated copy, producing an unresolvable three-way merge conflict on a fully-derived artifact" |
| H35 | copied, rebase | Moves to once: git drops `side`'s record as already applied. | grid record/copied/rebase, ritual/copied/rebase | 2026-11-27 | "warning: skipped previously applied commit a569164" "hint: use --reapply-cherry-picks to include skipped commits" "[records main=1 side-only=0 remote-main=0]" |
| H36 | aside, rebase, `main` moved | Stays aside; the record is rewritten with a new SHA and keeps its subject, trailers and author date. Only post-commit fires. | run HK2 | 2026-11-27 | "Rebasing (1/1)Successfully rebased and updated refs/heads/side." "hooks fired: post-commit" "0b028ba aiwf promote G-0001 open -> addressed" "[records main=0 side-only=1 remote-main=0]" |
| H37 | none, aside (`main` not moved), once (both ways), rebase | Nothing to replay; stays. | grid | 2026-11-27 | "Current branch side is up to date." "rebase exit=0" |
| H38 | repeated, settled, rebase | `side` moves up to `main`; stays. | grid | 2026-11-27 | "Successfully rebased and updated refs/heads/side." "[records main=2 side-only=0 …]" |
| H39 | aside, amend | Stays aside; the record gets a new SHA. Pre-commit, commit-msg and post-commit fire, and commit-msg passes the verb's own trailers. | grid record/aside/amend, ritual/aside/amend; run HK | 2026-11-27 | "[side 5524eb3] aiwf promote G-0001 open -> addressed" "[records main=0 side-only=1 remote-main=0]"; HK: "hooks fired: pre-commit commit-msg post-commit" |
| H40 | copied, amend | Stays copied; `side`'s copy gets a new SHA. | grid record/copied/amend, ritual/copied/amend | 2026-11-27 | "[side 9c69c8d] aiwf promote G-0001 open -> addressed" "[records main=1 side-only=1 remote-main=0]" |
| H41 | once (both ways), amend | Moves to copied: `side`'s tip is the record `main` holds, and amending it gives `side` a second record. | grid {record,ritual}/{once,once by pick}/amend | 2026-11-27 | "[side ab8f8cf] aiwf promote G-0001 open -> addressed" "[records main=1 side-only=1 remote-main=0]" |
| H42 | repeated, settled, amend | `main` keeps two records (the remote two, when settled) and `side` gains a third. | grid {record,ritual}/{repeated,settled}/amend | 2026-11-27 | "[records main=2 side-only=1 remote-main=0]" / "[records main=2 side-only=1 remote-main=2]" |
| H43 | none, amend | `side`'s tip, `main`'s `aiwf add milestone` commit, gets a new SHA: `side` now holds a copy of that operation's record. This operation stays none. | grid record/none/amend | 2026-11-27 | "[side 5f5895d] aiwf add milestone M-0001 "First milestone"" "[records main=0 side-only=0 remote-main=0]" |
| H44 | any, push | `aiwf init` installs a pre-push hook that runs `aiwf check`. | 9d7a20e12 "feat(aiwf): session 3 — skills, init/update, history, doctor" | 2026-04-28 | "marker-aware pre-push hook (refuses to clobber an alien hook with ErrPreHookConflict)" |
| H45 | any, push with no `aiwf.yaml` at the root | The hook exits 0 without checking. | 675e471ce "fix(aiwf): brownfield guard — both hooks no-op when aiwf.yaml is absent"; `initrepo.go` `preHookScript` | 2026-05-01 | "if no aiwf.yaml exists at the repo root, exit 0 silently." |
| H46 | any, push | The hook ran the absolute path baked at install; from 2026-05-19 it looks `aiwf` up on `PATH` and refuses the push when it is not found. | 667fe70c9 "chore(aiwf): tighten session 3 — robust hook path, more tests, doc"; facf6533c "feat(initrepo): PATH-relative aiwf lookup in installed git hooks" | 2026-04-28; 2026-05-19 | "Pre-push hook now bakes in os.Executable() (with EvalSymlinks) instead of relying on `$PATH` at push time." / "pre-push and pre-commit exit non-zero with a clear stderr message (validation hooks must not silently skip)" |
| H47 | any, push of `main` from a checkout of another branch, before 2026-09-24 | The check judged the checked-out branch, so the pushed `main` went unexamined. | G-0685 at b58463e86 | 2026-09-24 | "`aiwf check` then resolves its commit range from the checked-out branch's upstream, so the hook judges the branch that is checked out, not the branch being pushed." |
| H48 | any, push of `main` while `side` is checked out | Refused by the hook. | b58463e86 "fix(hooks): refuse a pushed ref the pre-push check cannot judge"; run V4 | 2026-09-24; 2026-11-27 | "refuses any ref whose commit is not HEAD before running the check"; V4: "aiwf pre-push: refusing to push refs/heads/main: not the checked-out commit." "exit=1" |
| H49 | repeated, push | Moves to settled. The pre-push check passes with no finding about the two records. | run A; grid record/repeated/push, ritual/repeated/push | 2026-11-27 | "push exit=0" "[records main=2 side-only=0 remote-main=2]" "check exit=0; other findings: " |
| H50 | copied, once (both ways), push | The remote's `main` gains one record; the state does not change. | grid | 2026-11-27 | "[records main=1 side-only=1 remote-main=1]" / "[records main=1 side-only=0 remote-main=1]" |
| H51 | none, aside, settled, push | Nothing to send; the pre-push hook still fires and passes. | grid; run HK3 | 2026-11-27 | "Everything up-to-date" "push exit=0"; HK3: "hooks fired: pre-push" |
| H52 | any, push of a commit carrying an unknown `aiwf-verb`, in a consumer repository | A warning; the push goes through. The error is kept for commits descending from the aiwf repository's own hook-install commit. | `check/trailer_verb_unknown.go` `RunTrailerVerbUnknown`, `HookInstallSHA`; 934e59c6a; run V6 (H25) | 2026-06-05; 2026-11-27 | "When HookInstallSHA is unreachable from HEAD (shallow clone, fork that diverged before the hook landed), the walk yields an empty set and every finding stays at warning" |
| H53 | aside, push, when `side`'s record changes a status illegally | Check on `main` reports the commit that exists only on `side`, and the push of `main` is refused. | run V9 | 2026-11-27 | "error fsm-history-consistent/illegal-transition: entity M-0001 status changed draft → done in commit 1ab3dd46" … "error: failed to push some refs to '../remote.git'" "push exit=1" |
| H54 | any, push | The hook's own account of what the check judges. | `initrepo/initrepo.go` `preHookScript` doc | 2026-11-27 (code at 1df524362) | "`aiwf check` judges the checked-out branch's commit range and the working tree, not the refs git names on the hook's stdin." |
| H55 | any, read by history | History greps `git log` from HEAD for `aiwf-entity` and `aiwf-prior-entity` trailers naming the id and returns one event per matching commit, oldest first. Merge commits are not filtered out and same-message commits are not merged. | 9d7a20e12 `readHistory`; `entityview/historyevent.go` `ReadHistoryChain` | 2026-04-28; 2026-11-27 | "`aiwf history` queries both `aiwf-entity:` and `aiwf-prior-entity:` trailers so reallocate events surface from either id"; code: "returns one HistoryEvent per commit whose `aiwf-entity:` or `aiwf-prior-entity:` trailer matches id. Events are returned oldest-first." |
| H56 | any, read by history | A grep match whose parsed verb and actor are both empty is dropped. | 7141f2a13 "fix(aiwf): G30 — drop prose-mention false-positives from aiwf status / aiwf history" | 2026-05-03 | "readHistory: skip records where both aiwf-verb and aiwf-actor columns are empty (a real entity event always carries both)." |
| H57 | any, read by history | A commit is admitted when git's parser returns an `aiwf-entity` or `aiwf-prior-entity` value, so a commit carrying the entity trailer alone is listed. | 8a321fb0a "feat(history): admit a commit by its parsed entity trailer (M-0327/AC-1)"; M-0327 at 8a321fb0a, AC-1 | 2026-08-31 | "Both drop sites test the entity trailer git's own parser returned, rather than verb-or-actor" |
| H58 | aside, read by history and check | No history row; check exits 0 with nothing about the record. | grid record/aside/*, ritual/aside/* | 2026-11-27 | "[records main=0 side-only=1 remote-main=0]" "history: (no promote row)" "check exit=0; other findings: " |
| H59 | any, read by render | Render builds every history row from one walk of HEAD's commits, one event per commit, stated to match `ReadHistory`. | 1da42bf16 "perf(render): collapse per-entity history fan-out into one HEAD pass (M-0221)"; `render/singlepass.go` `buildHistoryIndex` | 2026-07-03 | "Route render's ~N-per-milestone git-log fan-out (per-entity ReadHistory + per-milestone LoadEntityScopeViews re-walk + authorize-opener grep + per-SHA git show) through ONE check.WalkHeadCommits pass" |
| H60 | any, read by check | The shared walk feeding the provenance, acknowledgement and cherry-pick rules is HEAD's history, one record per commit. | 6c21e249d "perf(check): collapse five HEAD-history walks into one shared pass (M-0216 AC-5)"; `check/head_history.go` `WalkHeadCommits` | 2026-06-30 | "WalkHeadCommits walks HEAD's reachable history once, oldest-first, and returns one HeadCommit per commit." |
| H61 | aside, read by check | fsm-history-consistent walked each entity's file history from HEAD. | `check/fsm_history_consistent.go` `listCommitPathPairs` at ef8e3ec13^ | 2026-05-20 (649bdc5aa) to 2026-05-21 | `exec.CommandContext(ctx, "git", "log", "--follow", "-m", "--name-only", "--pretty=format:COMMIT %H", "--", currentPath)` |
| H62 | aside, read by check | fsm-history-consistent walks every ref with `--all`, so it reads `side`'s commits from `main`. | d83a1d308 "feat(gitops): implement BulkRevwalk + helper tests (M-0137/AC-1)"; 5a31e6e72 "feat(check): batched walker + history-walk-error finding (M-0137/AC-3+4+5)"; `gitops/revwalk.go` `BulkRevwalk` | 2026-05-21 | "Implements BulkRevwalk via one `git log --all --name-status -M -m --pretty=...` subprocess."; M-0137: "Replaces the per-entity `git log --follow` loop." |
| H63 | any, merge, as check reads the merge commit | The walk asks git for a per-parent diff of every merge (`-m`); from 2026-07-05 it does not, and a merge commit carries no paths. | d83a1d308; 0daea843c "perf(check): drop dead -m revwalk fan-out and duplicate mistag HEAD walk" | 2026-05-21; 2026-07-05 | "gitops.BulkRevwalk no longer requests -m — every current consumer of its output discards merge-commit observations unconditionally" |
| H64 | aside, read by check | Check and history keep to their own branch: the cross-branch reading added to `aiwf show` is not given to them. | 8017432a8 "feat(show): resolve and label cross-branch entity content (M-0260)" | 2026-07-16 | "check and history keep their original isolation contract." |
| H65 | any, record or ritual, at commit time | The pre-commit hook runs only the tree-discipline shape check, which reads no commit history. | fb2e1e4c4 "feat(aiwf): G41 — pre-commit gate + aiwf check --shape-only"; G-0218 at 0baed90b9 | 2026-05-05; 2026-06-05 | "Runs only the tree-discipline rule."; G-0218: "The shape mode does NOT include the `trailer-verb-unknown` rule, which walks commit history (full-check territory)." |
| H66 | settled, after a fabricated `aiwf-verb` reached the remote | Stays in history for good; `aiwf acknowledge-illegal` silences the finding, and rewriting history is blocked. | G-0218 at 0baed90b9 | 2026-06-05 | "the only remediation paths are `aiwf acknowledge-illegal <sha>` (silences the rule without rewriting history) or history rewrite (blocked by the trunk-aware push model)." |
| H67 | any, push of a commit carrying an unknown `aiwf-verb` | No finding before this commit; from it, a `trailer-verb-unknown` warning. | f66eb839c "feat(check): trailer-verb-unknown finding for fabricated aiwf-verb values" | 2026-05-28 | (subject) "trailer-verb-unknown finding for fabricated aiwf-verb values" |
| H68 | any, push of a post-hook commit carrying an unknown `aiwf-verb` | G-0218 proposes making the finding an error for commits made after the hook is installed. | G-0218 at 0baed90b9 | 2026-06-05 | "Promoting the rule from warning to error severity for commits authored after the hook lands closes the loop; historical fabricated trailers stay at warning to avoid retroactive breakage." |
| H69 | any, ritual, pick, rebase, merge: a hand-composed message | G-0218 proposes the commit-msg hook as the gate where a composed message is judged. | G-0218 at 0baed90b9 | 2026-06-05 | "`commit-msg` runs AFTER the message is composed (editor closed, or `-m` value finalized) but BEFORE the commit object is created — has the message file as `$1`, can refuse by exiting non-zero. **This is the composition-time gate.**" |

## 2. Changes

Oldest first. Each entry names the case, the behavior before and after, and the commit.

1. **any, record: which hooks see the verb's commit.**
   - 2026-04-28, 9230fa4bf: the verb commits with `git commit`, so any installed commit hook fires on it (H1); aiwf installs a pre-commit hook from 2026-05-01, 3fd1fbef5 "feat(aiwf): step 3 — embed pre-commit hook script + ensurePreCommitHook installer".
   - 2026-05-04, 890ab01f6: the verb stashes staged work it did not write around its `git commit`; pre-commit still fires (H3).
   - 2026-06-05, 0baed90b9: the new commit-msg hook also fires on the verb's commit, since `verb/apply.go` still called `gitops.Commit` at that commit (`git show 0baed90b9:internal/verb/apply.go` line 153: `commit := gitops.Commit`).
   - 2026-07-05, 4718d496e: `commit-tree` and `update-ref`; pre-commit and commit-msg stop firing, the stash is removed, and aiwf runs post-commit itself (H4, H5).
2. **any, record that fails mid-way.** 2026-04-28, 9230fa4bf: "No rollback path". 2026-05-01, f77740cbd: the worktree and index are restored and no commit is made (H1, H2).
3. **any, read by history: which matching commits are events.**
   - 2026-04-28, 9d7a20e12: every commit the grep matches (H55).
   - 2026-05-03, 7141f2a13: only those whose parsed verb or actor is non-empty (H56).
   - 2026-08-31, 8a321fb0a: those whose parsed entity or prior-entity trailer is non-empty (H57).
4. **any, merge of two planning branches.** Before 2026-05-14 each branch's commits carried `STATUS.md` and the merge conflicted on it; 63acc4074 moved the regeneration to post-commit and gitignored the file (H34).
5. **any, push: how the hook finds `aiwf`.** 2026-04-28, 667fe70c9: a path baked at install. 2026-05-19, facf6533c: `command -v aiwf` at push time, refusing when not found (H46).
6. **any, push with no `aiwf.yaml`.** From 2026-05-01, 675e471ce, the hook passes without checking; before, it ran the check (H45).
7. **aside, read by check.** Until 2026-05-21 fsm-history-consistent walked each entity's history from HEAD, so a commit only on `side` was not read on `main` (H61). From d83a1d308 and 5a31e6e72 the walk covers `--all` (H62, H53).
8. **any, merge as check reads the merge commit; a change later undone.** The per-parent `-m` diff of merges, present in the HEAD walk at ef8e3ec13^ and in BulkRevwalk from 2026-05-21 (d83a1d308), was dropped on 2026-07-05 (0daea843c) (H61, H63).
9. **any, push of a commit carrying an unknown `aiwf-verb`.** No finding before 2026-05-28; a warning from f66eb839c (H67); from 2026-06-05, 934e59c6a, an error for commits descending from the aiwf repository's hook-install commit, still a warning elsewhere (H52).
10. **any, ritual: what commit-msg refuses.**
    - Before 2026-06-05 nothing (H12).
    - 2026-06-05, 0baed90b9: a verb outside the allowed sets, or empty (H13).
    - 2026-08-31, 2fc6a807d and fc5501d9f: also an AC-scoped subject without its trailer, a hidden trailer block, and an ownerless edit to the ritual authoring tree (H16, H18).
    - 2026-08-31, b1c020b7c: autosquash subjects stop being judged (H18).
    - 2026-09-01, 88e623d17: a merge stops being judged by the ownerless-edit ground (H33).
    - 2026-09-20, ec29a8143: also a listed `Co-Authored-By:` address (H19).
11. **any, ritual with an aiwf block above the last paragraph; a change later undone.** b1c020b7c (2026-08-31) refused such a block only when the final paragraph carried no aiwf key ("A block earlier than the last is only hidden when the final paragraph carries no aiwf key"). a0c99a060 (2026-08-31) replaced that test with a count of aiwf lines in the block ("Two aiwf lines make a block; one does not").
12. **any, ritual with a hidden block whose keys git did parse elsewhere.** 1b4d7a144 (2026-08-31) compared the block's keys with the keys git parsed; c02e431a0 (2026-08-31) compares key and value, so a hidden value sharing a key with a parsed one is refused (H16).
13. **any, record during an unfinished git operation.** Before 2026-07-11 the verb committed on top of it; from 08b20a0ac it refuses (H9).
14. **any, push of `main` from another checkout.** Before 2026-09-24 the check judged the checked-out branch and the push went through (H47); from b58463e86 the hook refuses it (H48).

## 3. Conflicts

1. **aside, read by check; aside, push.** 8017432a8 says check keeps its own branch, unlike `aiwf show` (H64). The walk has covered `--all` since 2026-05-21, before that statement (H62), and run V9 shows check on `main` reporting a commit that exists only on `side` and refusing the push of `main` over it (H53).
2. **aside, push.** The hook's comment says the check judges the checked-out branch's commit range and working tree (H54), and G-0685 says the hook judges the branch that is checked out (H47). Run V9 shows a push of `main` from `main` refused over a commit on an unpushed branch that is not checked out (H53).
3. **any, push of a post-hook commit carrying an unknown `aiwf-verb`.** G-0218 proposes an error for commits made after the hook is installed (H68). The code keys the error to the aiwf repository's own hook-install commit, so in a consumer repository with the hook installed such a commit, made with `--no-verify`, gives a warning and the push goes through (H52, H25).
4. **pick, rebase of a ritual commit.** G-0218 counts `git rebase` among the operations whose hand-composed messages nothing watches and names the commit-msg hook as the gate for composed messages (H12, H69). The runs show no commit-msg hook firing on a cherry-pick or on a rebase that replays a commit (H22, H36), and a refused `aiwf-verb` reaching `main` through a pick (H25).

## 4. Not covered

Every state (none, aside, copied, once, repeated, settled) and every event (record, ritual,
pick, merge, rebase, amend, push) appears in at least one claim, and each of the 49 (state,
event) pairs was played in the grid for both operations.

The pairs on pick, rebase and amend, and every move into or out of copied and repeated, rest on
this audit's runs alone: no commit, entity or code statement read here speaks to them, apart
from H26 (how check recognizes a cherry-pick), H18 (autosquash subjects) and H34 (a merge of two
branches that both carry planning commits).

## 5. Names that don't fit

**States and values**

| Name | Where | How it differs from the list |
|---|---|---|
| two records on `side` | runs ritual/aside/ritual, ritual/copied/ritual (H20) | A repeated ritual leaves `side` holding two records; no state has more than one record outside `main`. |
| two records in `main`, one more on `side` | runs ritual/repeated/ritual, record/repeated/amend, settled/amend (H21, H42) | No state has `main` holding two records while `side` holds another. |
| an unfinished git operation: "a merge", "a cherry-pick", "a revert", "a rebase" in progress | `verb/apply.go` `checkNoGitOperationInProgress`; runs V4, V7 (H9, H10, H23, H31) | A stopped pick leaves `CHERRY_PICK_HEAD`, a refused merge leaves `MERGE_HEAD`; verbs refuse while either stands. No state names it. |
| "nothing to change" | runs record/*/record (H8, H10) | The verb's answer to a second record of the same operation: exit 0, no commit. The machine has no such outcome. |
| `aiwf-audit-only` record | bc4183e70; run AU (H11) | A second record of a status the entity already holds. |
| fast-forward, merge commit | runs (H27, H28) | The two outcomes of merge: `side`'s own commit enters `main`, or a trailerless merge commit joins them. |
| a history event per commit | `entityview/historyevent.go` `ReadHistoryChain`, `ShortHash`; run JSON (H29, H55) | Records are told apart only by commit SHA; nothing in history or check names an operation, so a record and its copy are two events. |
| `aiwf-verb`, `aiwf-entity`, `aiwf-actor`, `aiwf-to`, `aiwf-prior-entity` | `gitops/trailers.go` | The trailers that make a commit a record; history admits by the entity pair. |
| ritual verbs `wrap-milestone`, `wrap-epic` | `skills/ritual_trailer_verbs.go`; commit-msg refusal text | The allowed values a ritual may stamp. |
| post-cutoff, `HookInstallSHA` | `check/trailer_verb_unknown.go` (H52) | Commits descending from the aiwf repository's hook-install commit, judged more strictly. |
| commit range from the upstream | G-0685 (H47) | What range-scoped rules of check read: the checked-out branch's commits past its upstream. |
| finding and refusal codes | runs V6, V8, V9; `commit_msg.go` | `trailer-verb-unknown`, `provenance-untrailered-entity-commit`, `fsm-history-consistent/illegal-transition`, `fsm-history-consistent/history-walk-error`, and the commit-msg refusals. |
| `prior_ids` lineage | b9d73d866; `cli/history/history.go` `Run` | History follows an entity's earlier ids, so records filed under a renumbered id are read as the same entity's. |

**Events**

| Name | Where | How it differs from the list |
|---|---|---|
| `git commit --no-verify` | runs V6, V8 (H15, H17, H25) | Lands a ritual commit the commit-msg hook would refuse. |
| `aiwf promote --audit-only` | bc4183e70; run AU (H11) | Records the operation again without a status change. |
| the wrap merge: `git merge --no-ff --no-commit`, then `git commit` with ritual trailers | 88e623d17; run V7 (H32, H33) | A merge that is itself a record, of another operation. |
| `git cherry-pick --skip` / `--abort`, `git merge --abort` | runs V4, V7; git's own hints | The ways out of a stopped pick or a refused merge. |
| `git commit --fixup` with `git rebase --autosquash` | b1c020b7c (H18) | Rewrites a commit through a `fixup!`/`squash!`/`amend!` subject, which commit-msg leaves unjudged. |
| `git rebase --reapply-cherry-picks` | git's hint in H35 | Keeps the copy that a plain rebase drops. |
| `aiwf acknowledge illegal` | G-0218 (H66); `trailer_verb_unknown.go` | Silences a finding on a landed record without removing it. |
| `aiwf reallocate` | b9d73d866 | Records `aiwf-prior-entity`, which history reads as part of the entity's lineage. |
| revert | `checkNoGitOperationInProgress` | An unfinished revert blocks verbs like the other three operations. |
| `aiwf init` / `aiwf update` installing the hooks | 0baed90b9, 49e7764e5 | Whether the commit-msg and pre-push hooks exist decides what ritual and push refuse; `.local` siblings run first. |

**Readers**

| Name | Where | How it differs from the list |
|---|---|---|
| `aiwf show`, `aiwf status`, `aiwf render` | run JSON (H29); `render/singlepass.go` (H59); `status/status.go` `ReadRecentActivity` | Three more readers of the records on `main`; each lists a record and its copy as two rows. |
| `aiwf status` worktree view; `aiwf show` cross-branch content | e25fd62da, 87294f4fa; 8017432a8 | Readers on `main` that look at other branches and worktrees. |
| pre-commit `aiwf check --shape-only`, commit-msg `aiwf check --commit-msg` | fb2e1e4c4, 0baed90b9 (H13, H65) | Checks that read a commit while it is being made, not on `main` afterwards. |
