---
id: G-0798
title: The untrailered-entity audit refuses a rebased branch over commits on the trunk
status: addressed
addressed_by_commit:
    - 5cda7292ab0fc4842bb9a67e58232a9f08c96d2b
---
## What's missing

Rebasing a pushed branch onto the trunk makes `aiwf check` report
`provenance-untrailered-entity-commit` for commits that are already on the remote's trunk, and the
pre-push hook refuses the push. The audit range is `@{u}..HEAD`, and after the rebase the branch's
upstream still names its old tip, so the range holds the trunk's new commits as well as the branch's
own. Fast-forwarding a pushed branch to the trunk does the same.

`ReadUntrailedCommits` (`internal/cli/check/provenance.go`) reads the range with
`git log --first-parent`, which leaves out trunk commits that a merge brought in, but not those the
branch was rebased onto. `RunProvenanceCheck` (same file) passes all it returns to
`RunUntrailedAudit` (`internal/check/provenance.go`). The other rules over the range,
`trailer-verb-unknown`, `entity-body-section-dropped` and the instruction-file fence, take the trunk
into account.

Measured 2026-12-27 with aiwf built from `main` at `c7c51e95c`, git 2.51.1, Linux devcontainer,
`GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1`, in an empty directory. `other` is a clone
without aiwf's hooks, and its commit has the subject GitHub gives a squash merge. The setup
commands' output is left out, and the finding is cut at its hint:

```
$ git init -q --bare -b main remote.git && git init -q -b main w && cd w
$ git config user.name t && git config user.email t@example.invalid
$ aiwf init --no-prompt && git add -A && git commit -qm init
$ printf "## What's missing\n\nX.\n\n## Why it matters\n\nY.\n" > ../g.md
$ aiwf add gap --title "A gap" --body-file ../g.md
$ git remote add origin ../remote.git && git push -q -u origin main
$ git checkout -qb feature && echo a > a && git add a && git commit -qm "feat: a"
$ git push -q -u origin feature
$ git clone -q ../remote.git ../other && cd ../other
$ git config user.name o && git config user.email o@example.invalid
$ echo more >> work/gaps/G-0001-a-gap.md && git commit -qam "Reword the gap (#12)"
$ git push -q origin main && cd ../w
$ git fetch -q && git rebase -q origin/main && aiwf check
error provenance-untrailered-entity-commit/squash-merge: commit b94f399 touched G-0001 with no aiwf-verb: trailer — hint: …

1 findings (1 errors, 0 warnings)
$ git log --oneline '@{u}..HEAD'
2a0b65d feat: a
b94f399 Reword the gap (#12)
$ git push -q --force-with-lease origin feature; echo "push exit $?"
error provenance-untrailered-entity-commit/squash-merge: commit b94f399 touched G-0001 with no aiwf-verb: trailer — hint: …

1 findings (1 errors, 0 warnings)
error: failed to push some refs to '../remote.git'
push exit 1
```

Expected: no finding, since the branch's own commit touches no entity and `b94f399` is already on
`origin/main`. Merging `origin/main` into the branch instead of rebasing gives `ok — no findings`,
and that push succeeds.

## Why it matters

Whoever rebases such a branch is refused over a commit that is already published, often someone
else's. Rewording it on the branch clears the finding, but leaves the branch with a second version
of a trunk commit. The hint asks for a different merge strategy, or for an audit record that the
branch then carries for a change it did not make. `git push --no-verify` gets past too, and skips
every other pre-push check on that push.

A repository that squash-merges on GitHub meets this in ordinary use, since the squash commit lands
on the trunk without passing aiwf's pre-push hook. If that commit touches an entity file and its
message does not end in an `aiwf-verb` trailer, it blocks every branch with an upstream of its own
that is rebased over it, until someone acknowledges it on the trunk.

## Related

- G-0794 — the same range, for `trailer-verb-unknown`, which skips commits already on the remote's
  trunk.
- G-0795 — another push refused over a commit it does not publish.
- G-0031 — added the squash-merge finding, and says the commit is no longer scanned once it is
  pushed or pulled.
