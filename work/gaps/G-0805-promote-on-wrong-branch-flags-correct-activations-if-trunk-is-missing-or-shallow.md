---
id: G-0805
title: promote-on-wrong-branch flags correct activations if trunk is missing or shallow
status: open
discovered_in: M-0370
---
## What's missing

`promote-on-wrong-branch` reports a correct activation as misplaced in a clone that has no
local trunk branch, or that is too shallow. Measured with the binary built from `15a393fb8` on
Linux. In `src`, two epics are activated on `main`, then `epic/E-0001-one` is cut, then a
third epic is activated and three more commits land on `main`. `aiwf check` reports nothing
there. Two clones of it, each made from the folder that holds `src`:

```
$ git clone -q -b epic/E-0001-one src nomain
$ (cd nomain && aiwf check | grep promote-on-wrong)
promote-on-wrong-branch (warning) × 2 — commit ce04a96c: aiwf promote E-0001 -> active is not reachable from the expected parent branch "main"

$ git clone -q --depth 4 --no-single-branch "file://$PWD/src" shallow
$ (cd shallow && git branch -q epic/E-0001-one origin/epic/E-0001-one && aiwf check | grep 'promote-on-wrong\|shallow-history')
promote-on-wrong-branch (warning) × 2 — commit ce04a96c: aiwf promote E-0001 -> active is not reachable from the expected parent branch "main"
shallow-history (warning) × 1 — this is a shallow clone, so the commits beyond its boundary were not judged
```

The first clone has no local `main`, only `origin/main`, which the rule does not look at. In
the second, the path from `main` back to the activations is cut off, while the epic branch
still reaches them. In both, `RunPromoteOnWrongBranch` in
`internal/check/promote_on_wrong_branch.go` treats an ancestry it cannot see as an absent
one. `TestPromoteOnWrongBranch_AC8_TrunkTipUnresolvable_Fires` pins that for a missing trunk
branch. A clone with no local branch at all, such as a detached checkout, reports nothing.

## Why it matters

A person or a CI job with only an epic branch checked out gets a warning that covers every
epic activated on the trunk before that branch was cut, all of them correct. A misplaced
activation is lost among them, and someone who follows the hint acknowledges commits that did
nothing wrong.
