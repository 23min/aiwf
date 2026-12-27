---
id: G-0799
title: aiwf check refuses a push over commits already pushed on a non-trunk branch
status: open
---
## What's missing

`aiwf check` refuses a push over a commit that the remote already holds on another branch, when that
branch is not the trunk. Four rules read `@{u}..HEAD` and leave out only what is on the trunk. A
pushed milestone branch that is rebased onto its pushed epic branch, or fast-forwarded to it,
answers for the epic branch's commits too, and for two of the rules so does one that merges it.

`ResolveUntrailedRange` (`internal/cli/check/provenance.go`) picks the range. Three places leave out
the trunk, and no other branch:

- `RunProvenanceCheck` (same file), for `provenance-untrailered-entity-commit` and
  `trailer-verb-unknown`
- `WalkInstructionCommits` (`internal/check/instruction_fence.go`), for the instruction-file fence
- `WalkDroppedBodySections` (`internal/check/entity_body_section_dropped.go`), for
  `entity-body-section-dropped`

Measured 2026-12-27 with aiwf built from `main` at `cf17a0bfb`, git 2.51.1, Linux devcontainer,
`GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1`, that aiwf first on `PATH`, in an empty
directory. The setup commands' output is left out, and the finding is cut at its hint:

```
$ git init -q --bare -b main remote.git && git init -q -b main w && cd w
$ git config user.name t && git config user.email t@example.invalid
$ aiwf init --no-prompt && git add -A && git commit -qm init
$ printf "## What's missing\n\nX.\n\n## Why it matters\n\nY.\n" > ../g.md
$ aiwf add gap --title "A gap" --body-file ../g.md
$ git remote add origin ../remote.git && git push -q -u origin main
$ git checkout -qb milestone/M-0001-x && echo a > a && git add a && git commit -qm "feat: a"
$ git push -q -u origin milestone/M-0001-x
$ git checkout -qb epic/E-0001-x main
$ echo more >> work/gaps/G-0001-a-gap.md && git commit -qam "Reword the gap"
$ git push -q -u origin epic/E-0001-x; echo "push exit $?"
provenance-untrailered-scope-undefined (warning) × 1 — no upstream configured and no --since <ref>; provenance audit, body-section gate and instruction-file fence skipped

1 findings (0 errors, 1 warnings)
run `aiwf check --verbose` for each warning's location and remediation hint
push exit 0
$ git checkout -q milestone/M-0001-x && git rebase -q epic/E-0001-x && aiwf check
error provenance-untrailered-entity-commit: commit 4ff85e8 touched G-0001 with no aiwf-verb: trailer — hint: …

1 findings (1 errors, 0 warnings)
$ git log --oneline HEAD --not --remotes
7da9e78 feat: a
$ git push -q --force-with-lease origin milestone/M-0001-x; echo "push exit $?"
error provenance-untrailered-entity-commit: commit 4ff85e8 touched G-0001 with no aiwf-verb: trailer — hint: …

1 findings (1 errors, 0 warnings)
error: failed to push some refs to '../remote.git'
push exit 1
```

Expected: no finding, since the only commit the push would add to the remote is `feat: a`, which
touches no entity.

The same setup with a different commit on the epic branch, and the milestone branch rebased onto the
epic branch, fast-forwarded to it, or merged with it. For the fast-forward, the milestone branch has
no commit of its own:

| Commit on the epic branch | Finding | Rebase or fast-forward | Merge |
|---|---|---|---|
| hand edit to a gap | `provenance-untrailered-entity-commit` | refused | passes |
| `aiwf-verb: madeup`, made with `--no-verify` | `trailer-verb-unknown` | refused | passes |
| edit to `CLAUDE.md` outside aiwf's block, naming no entity | `instruction-commit-entity-missing` | refused | refused |
| required section cut from a gap, with `edit-body` trailers | `entity-body-section-dropped` | refused | refused |

The first two rules pass a merge because they walk `--first-parent` and the untrailered audit skips
an ordinary merge commit.

## Why it matters

Whoever brings a pushed branch up to date with a shared branch other than the trunk is refused over
a commit that is already published and may be someone else's. For the last two rules, rebasing,
fast-forwarding and merging are all refused.

An acknowledgment on the branch clears three of the four rules. The instruction-file fence reads
none; rewriting the epic branch's commit on the milestone branch clears it, and leaves two versions
of that commit. `git push --no-verify` gets past all four, and skips every other pre-push check on
that push.

## Related

- G-0798 — the same refusal over commits on the trunk, addressed.
- G-0679 — one way such a commit reaches a pushed branch: the epic branch's first push above is not
  judged, so the milestone branch's refusal is the first report of it.
- G-0765 — why the first two rules pass a merge.
- G-0795 — another push refused over a commit it does not publish.
