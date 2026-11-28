---
id: G-0795
title: fsm-history-consistent refuses a push over a commit only another branch holds
status: open
discovered_in: M-0365
---
## What's missing

`fsm-history-consistent` observes every ref: `gitops.BulkRevwalk` runs `git log --all`, "so
feature-branch history is observed" (its comment in `internal/gitops/revwalk.go`). Its
`illegal-transition` and `forced-untrailered` findings are errors whether or not the commit is in
HEAD's history, so a commit that only another branch holds, a local branch or a fetched
remote-tracking one, makes `aiwf check` on `main` fail and the pre-push hook refuse the push of
`main`, which does not publish that commit. The severity is set in `illegalTransitionFindings`
and `forcedUntraileredFindings` (`internal/check/fsm_history_consistent.go`).

Measured 2026-11-28 with aiwf built by `go build ./cmd/aiwf` from `main` at `35356d4a4`, git
2.51.1, Linux devcontainer, `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null`, the binary
first on `PATH`. The setup commands' output is left out, and so is every line of `aiwf check`'s
but the error, cut at its hint, and the summary:

```
$ git init -q --bare -b main remote.git && git init -q -b main w && cd w
$ git config user.email t@example.com && git config user.name t
$ printf 'hosts: []\nguidance:\n  enabled: false\n' > aiwf.yaml && aiwf init
$ git add -A && git commit -q -m "chore: adopt aiwf"
$ aiwf add epic --title "First epic"
$ aiwf add milestone --epic E-0001 --tdd none --title "First milestone"
$ git remote add origin ../remote.git && git push -q -u origin main
$ git checkout -q -b side
$ sed -i 's/^status: draft/status: done/' work/epics/E-0001-first-epic/M-0001-first-milestone.md
$ git commit -q -am "hand edit M-0001 to done"
$ git checkout -q main && git rev-parse --short HEAD
c20fdb5
$ aiwf check; echo "exit=$?"
work/epics/E-0001-first-epic/M-0001-first-milestone.md: error fsm-history-consistent/illegal-transition: entity M-0001 status changed draft → done in commit a621df14 — not a legal milestone FSM transition and no aiwf-force trailer — hint: …
7 findings (1 errors, 6 warnings)
exit=1
$ git push origin main
7 findings (1 errors, 6 warnings)
error: failed to push some refs to '../remote.git'
$ cd .. && git clone -q remote.git w2 && cd w2 && git rev-parse --short HEAD
c20fdb5
$ aiwf check; echo "exit=$?"
6 findings (0 errors, 6 warnings)
exit=0
```

Expected: the same verdict for `main` at `c20fdb5` in both clones, and the push of `main` not
refused over a commit it does not publish.

## Why it matters

While any branch in a clone, its own or fetched, holds an illegal status change, every push of
`main` from that clone is refused, though `main` does not hold the change. Two clones of one
`main` give opposite verdicts, according to which other branches each holds.

## Related

- The decided behaviour is answer Q9 of M-0365's audit (`spec/operation/audit/decisions.md`,
  which reaches `main` with E-0100): the rule keeps reading every ref; its findings on a commit
  outside HEAD's history are warnings, and errors once that commit is in HEAD's history.
  Acknowledgments stay read from HEAD's history alone, as `internal/check/acks.go` gives the
  reason for, so an acknowledgment committed on the other branch does not lift the error on
  `main` today, and leaves a warning there once this is fixed.
- As of 2026-11-28 nothing orders it after other work: E-0100 changes no aiwf code, and no
  unmerged branch touches `internal/`.
