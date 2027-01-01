---
id: G-0804
title: aiwf check misreads trailers when trailer.separators does not start with a colon
status: open
discovered_in: M-0370
---
## What's missing

`aiwf check` misreads aiwf's own trailers in a repository whose git setting
`trailer.separators` does not start with a colon. In a throwaway repository with an upstream,
where one `aiwf add epic` commit follows `$base`, with the binary built from `15a393fb8` and
git 2.51.1 on Linux:

```
$ aiwf check --since $base > /dev/null; echo $?
0
$ git config trailer.separators '=:'
$ aiwf check --since $base | grep -o 'error [a-z/-]*'
error provenance-untrailered-entity-commit
$ git log -1 --format='%(trailers:unfold=true)'
aiwf-verb= add
aiwf-entity= E-0001
aiwf-actor= human/t
```

The commit holds `aiwf-verb: add`; this git prints a trailer with the first configured
separator, and aiwf splits the line at a colon. The readers that take whole trailer lines are
affected, among them:

- `WalkHeadCommits` in `internal/check/head_history.go`. A commit with `aiwf-verb: edit-body`
  and `aiwf-actor: ai/x` draws `provenance-no-human-actor` without the setting and nothing
  with it.
- The range walk in `internal/cli/check/provenance.go`, which gives the error above.
- `internal/cli/check/commit_msg.go`, which reads `git interpret-trailers --parse`. With the
  setting, `aiwf check --commit-msg` exits 0 on an unknown `aiwf-verb` and on a co-author
  that `provenance.refuse_coauthors` lists; without it, 1.

With `=:`, git 2.43.0 prints `git log` trailers as written, so there only the commit-message
check fails. With `=` alone, git reads no `key: value` line as a trailer, and the error above
appears on both versions.

## Why it matters

On a branch with an upstream, a push that holds a commit an aiwf verb made to an entity file is
refused, with a hint to repair a commit that is sound. Following the hint does not help: after
`aiwf acknowledge illegal <sha> --for-entity E-0001` the error stays, because that commit is
misread too. A commit by an agent is not reported by the rule that exists for it.
