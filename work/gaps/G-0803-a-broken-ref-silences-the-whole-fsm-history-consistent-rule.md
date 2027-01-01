---
id: G-0803
title: A broken ref silences the whole fsm-history-consistent rule
status: open
discovered_in: M-0370
---
## What's missing

One ref that points at a commit git does not have makes `fsm-history-consistent` report
nothing in the whole repository, and `aiwf check` does not say so. An epic moved from
`proposed` to `done` in a throwaway repository with an upstream, by a commit with
`aiwf-verb: promote` and a human `aiwf-actor`, with the binary built from `15a393fb8` on
Linux:

```
$ aiwf check | grep -o 'error [a-z/-]*'
error fsm-history-consistent/illegal-transition
$ printf '%040d\n' 12 > .git/refs/heads/broken
$ aiwf check | grep -o 'error [a-z/-]*'; aiwf check > /dev/null; echo $?
0
```

`hasAnyCommit` in `internal/gitops/revwalk.go` runs `git rev-list --all -n 1` and answers
"no commits" when git fails, so `bulkRevwalk` returns without walking and without an error.
The rule has a finding for a walk that failed, `history-walk-error`, which is never raised
here.

## Why it matters

The rule's errors stop a push. In such a clone, an illegal status change that carries aiwf's
trailers, or an epic an agent activated for a human principal, is pushed with a clean check.
A plain `git commit` that changes a status is still stopped, by
`provenance-untrailered-entity-commit`. `git status` and `git push` say nothing about the
broken ref; `git fetch` fails on it.
