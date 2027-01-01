---
id: M-0371
title: Remove the scope views from the readers and the render
status: draft
parent: E-0101
depends_on:
    - M-0369
tdd: advisory
acs:
    - id: AC-1
      title: aiwf history shows an old authorize commit without scope state
      status: open
    - id: AC-2
      title: aiwf history and aiwf show keep an old agent commit's principal
      status: open
    - id: AC-3
      title: aiwf show lists no scopes
      status: open
    - id: AC-4
      title: The HTML render shows no scope rows
      status: open
    - id: AC-5
      title: aiwf status ignores authorize commits when matching a worktree
      status: open
    - id: AC-6
      title: No shipped text describes a scope view
      status: open
---

## Goal

The readers and the render show no scope state, and old agent and `authorize` commits
still read correctly.

## Closes

- (none)

## Context

After M-0369 nothing writes a scope, so the scope views show only old history. The same
readers are where an old agent commit's principal appears, and that stays.

## Acceptance criteria

### AC-1 — aiwf history shows an old authorize commit without scope state

`aiwf history <id>` lists an old `authorize` commit with its date, actor and verb, and
with no scope state, in text and in JSON. `--show-authorization` is an unknown flag,
exit 2. **Edge cases**: opened, paused, resumed and ended commits; a promote that carries
an old `aiwf-scope-ends`, which is listed as a promote. **Code references**:
`internal/cli/history/history.go`, `internal/entityview/historyevent.go`,
`internal/entityview/eventfromcommit.go`.

### AC-2 — aiwf history and aiwf show keep an old agent commit's principal

For an old commit by `ai/claude` with principal `human/x`, `aiwf history` shows
`human/x via ai/claude`, and the JSON of `aiwf history` and `aiwf show` carries both
values. **Edge cases**: a human commit, which shows its actor alone; a principal with no
actor, which shows the principal alone. **Code references**: `RenderActor` in
`internal/entityview/renderfields.go`, `internal/entityview/eventfromcommit.go`.

### AC-3 — aiwf show lists no scopes

`aiwf show` prints no scopes section, and its JSON has no `scopes` key, for an entity
whose history holds scopes. **Edge cases**: an entity whose scope was never ended; an
acceptance criterion an agent changed under a scope, which lists that scope today.
**Code references**: `internal/cli/show/scopes.go`, `internal/cli/show/show.go`,
`internal/entityview/scopes.go`.

### AC-4 — The HTML render shows no scope rows

The milestone page's Provenance tab has no scopes table, no empty-scopes line and no
scope-ended marker, and its timeline still lists every commit. **Edge cases**: a
milestone whose history holds a scope, and one whose history does not. A unit test covers
the page, and a recorded `make e2e` covers the site. **Code references**:
`internal/htmlrender/embedded/milestone.tmpl`, `internal/htmlrender/pagedata.go`,
`internal/cli/render/singlepass.go`, `e2e/playwright/tests/render.spec.ts`.

### AC-5 — aiwf status ignores authorize commits when matching a worktree

On a branch whose name gives no entity, `aiwf status` matches the worktree from the
branch's other aiwf commits, as if its `authorize` commits were not there.
**Edge cases**: an `authorize` commit for one entity and an older promote for another,
which matches the promoted one; a branch whose only aiwf commit is an `authorize`, which
matches no entity, so the fallback to the newest `aiwf-entity` skips `authorize` commits
too. **Code references**: `scopeDefiningEntity` and `mostRecentEntity` in
`internal/cli/status/worktrees.go`.

### AC-6 — No shipped text describes a scope view

No shipped skill, command help, `README.md` or design doc describes a scope view:
`--show-authorization`, the scope chips in `aiwf history`, the scopes in `aiwf show` and
the render, or matching a worktree by an `authorize` commit. With that text gone, the
search E-0101 names, of `internal/skills`, `docs/design`, `README.md` and `CLAUDE.md` for
`authorize`, `--principal` and `aiwf-on-behalf-of`, finds only descriptions of old
commits. **Edge cases**: `docs/design/performance.md`, whose dated measurements stay. A
test covers the skills, the help and the design docs; `CLAUDE.md` is a recorded search
(D-0102). **Code references**: `internal/cli/root.go`, `README.md`, the skills
`aiwf-history` and `aiwf-status`, `docs/design/design-decisions.md`.

## Constraints

- `internal/scope` is deleted. The commit type that `trailer-verb-unknown` and `promote-on-wrong-branch` read moves first.
- The readers keep parsing `aiwf-principal`.

## Design notes

- `internal/scope` can go only here: M-0370 removes the check rules that use its state machine and M-0369 the verb, and `aiwf show` and the render are its last users.
- The JSON of `aiwf history` and `aiwf show` loses its scope fields; the release note names them.
- G-0460, G-0752, G-0755, G-0776, G-0788, G-0790 and G-0792 close here and not in M-0369, and G-0157 is narrowed here, because `aiwf show` replays scopes until this milestone.

## Surfaces touched

- `internal/cli/history/`, `internal/cli/show/`, `internal/cli/status/worktrees.go`
- `internal/entityview/`, `internal/cli/cliutil/scopes.go`
- `internal/cli/render/`, `internal/htmlrender/`
- `internal/scope/`

## Out of scope

- The untrailered audit and the other history readers that take no scope.

## Dependencies

- M-0369: until `authorize` is gone, a new scope could be opened and not shown.

## References

- E-0101, ADR-0059

---

## Release note

## Decisions made during implementation

- (none)

## Validation

## Deferrals

- (none)

## Reviewer notes

- (none)
