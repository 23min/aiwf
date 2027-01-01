---
id: G-0802
title: 'A commit can acknowledge itself with aiwf-force-for: HEAD'
status: open
discovered_in: M-0370
---
## What's missing

`aiwf check` accepts any git revision name in an `aiwf-force-for` line, not only a commit SHA,
so a commit written by hand can clear its own findings with `aiwf-force-for: HEAD`. An epic
activated by hand in a throwaway repository, with the binary built from `15a393fb8` on
Linux:

```
$ git commit -qm "hand-made activation" --trailer aiwf-verb:promote --trailer aiwf-entity:E-0001 --trailer aiwf-to:active
$ aiwf check | grep -o 'error [a-z/-]*'
error fsm-history-consistent/forced-untrailered
error provenance-no-human-actor
```

The same commit with `--trailer "aiwf-force-for: HEAD"` added draws no finding, and
`aiwf check` exits 0.

`resolveFullSHA` in `internal/check/acks.go` passes the line's value to `git rev-parse`, which
resolves `HEAD`, a branch or a tag as readily as a SHA. `aiwf acknowledge illegal` writes only
a SHA, so only a commit written by hand carries such a value.

## Why it matters

D-0114 says a commit that clears a finding must name a human, or the push stops until a human
ratifies it. A commit that ratifies itself is pushed with no human named anywhere.

The value is resolved again at each check, so what it clears changes. `HEAD` clears the errors
of whichever commit is the tip: the hand-made activation above is reported again once another
commit follows it, after it was pushed, and the same line in an older commit clears a later
tip nobody has looked at. A tag name clears the tagged commit for as long as the tag exists.
