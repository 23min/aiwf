# Changelog

All notable changes to `aiwf` are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project follows [Semantic Versioning](https://semver.org/).

Releases ship as git tags on `main`. The Go module proxy resolves
them when a consumer runs `aiwf upgrade` or
`go install <pkg>@latest`.

When cutting a release, see [the release process](.guidance/project/release.md).
The tag-push CI check at
[`.github/workflows/changelog-check.yml`](.github/workflows/changelog-check.yml)
fails any pushed `v*` tag that does not have a matching `## [X.Y.Z]`
section in this file.

## [Unreleased]

### Removed (internal) — G-0267: `make mutate-diff`, which tested nothing without `gremlins`

aiwf's own `make mutate-diff` target and its script are gone. They needed `gremlins`, which the
devcontainer doesn't install, so the target exited successfully without testing anything. Reviews probe
a diff with the `wf-vacuity` skill's hand-made breaks, and the `mutate-hunt` workflow still runs
`gremlins` on demand. The `wf-patch` and `wf-vacuity` skills no longer name the target as an example.

### Fixed — G-0730: `aiwf check` looks for dropped acknowledgments once, not once per finding

When `aiwf check` reports a status change as `illegal-transition` or `forced-untrailered`, it searches
the clone for an acknowledgment that a rebase dropped. It now searches once per check. Before, it ran
`git fsck` and then one `git show` per unreachable commit, again for every such finding. In aiwf's own
clone, with about 4,400 unreachable commits, one search went from over a minute to about 6 seconds.

### Fixed — G-0798: a branch rebased onto `main` is no longer refused over hand edits already there

`provenance-untrailered-entity-commit` leaves out commits already on the remote's trunk, among them
GitHub squash merges that dropped their aiwf trailers. `aiwf check --since <ref>` still reports them.

### Fixed (breaking) — G-0794: a made-up `aiwf-verb` is an error in every repository

`aiwf check` reports an `aiwf-verb` value that is neither an aiwf verb nor a ritual's as an error, so
the pre-push hook refuses the push. It was a warning everywhere but in aiwf's own repository. Commits
already on the remote's trunk aren't judged, so rebasing onto a `main` that holds an old one doesn't
block the push; `aiwf check --since <ref>` judges those too. As before, the first push of a branch with
no upstream isn't judged (G-0679), nor is a commit that a `--no-ff` merge brought in (G-0765).

The `commit-msg` hook already refuses such a value, so this catches commits that got past it, for
example through `--no-verify` or `git am`. Reword the commit to correct or drop the trailer, or, when
it can't be rewritten, run `aiwf acknowledge illegal <sha> --reason "..."`.

Commits that the `aiwfx-plan-epic` and `aiwfx-plan-milestones` rituals of v0.42.0 and earlier made for
`ROADMAP.md` carry `aiwf-verb: plan-epic` or `plan-milestones`, which are no longer accepted (D-0106,
below). Push them to the trunk before upgrading, or acknowledge them.

### Changed (internal) — E-0100: models of an authorize scope and of an operation's records, compared with aiwf

Nothing user-facing changed. The repository gains
[verifier-kit](https://github.com/23min/verifier-kit) models of two parts of aiwf as two ADRs would
change them, which is not how `aiwf` behaves today. Each comes with the record of a run that
compared it with an `aiwf` binary and a classification of every difference found:

- `spec/scope/` (M-0364): one agent's authorize scope on a milestone, as ADR-0056 would have it.
- `spec/operation/` (M-0365): the records of one operation, as ADR-0057 would have them, through
  cherry-picks, rebases and merges to `main`.

Both are kept in the forms of verifier-kit v0.5.0 (M-0367), and `spec/README.md` says how to run
and check them.

### Changed (internal) — G-0555: test runs remove the build folders that earlier test processes left in the temp folder

Nothing user-facing changed. The test helpers that build a binary once per test process name
the build folder after their process, and the next test process that builds the same binary
removes the folders of processes that have exited, except on Windows. Folders named by earlier
versions of these helpers are not removed.

### Changed (internal) — aiwf's devcontainer keeps zsh history across rebuilds

Nothing user-facing changed. aiwf's own devcontainer, updated to devcontainer-kit v0.5.0,
keeps zsh history in the host's `~/.devkit-history/aiwf`, mounted at `~/.shell-history`, so
it survives a rebuild.

### Fixed (breaking) — G-0793: a reason that spans lines is refused instead of breaking the commit's trailers

A verb that writes a reason into a trailer (`aiwf-reason`, `aiwf-force` or
`aiwf-audit-only`) now refuses one that spans lines, exits 2 and makes no commit. The
reason is the text of `--reason`, or the argument of `aiwf authorize --pause` or
`--resume`. Among these verbs are `aiwf authorize` when it opens, pauses or ends a scope,
`aiwf acknowledge illegal`, and `--force` on `aiwf add` and `aiwf promote`. The verb used
to exit 0 with a commit git read as carrying no trailers, so a pause or an end did not
take, an acknowledgement cleared nothing and a forced promote counted as an illegal
transition; a further line shaped like a trailer became a trailer. The refusal covers
every trailer value a verb writes, so a line break in `--to` or `--principal` is refused
too. It also covers a reason whose further lines begin with whitespace and are not blank:
git joins them onto the first line, so the reason did not read back as written. A plain
`aiwf promote` or `aiwf cancel` puts the reason in the commit body only and still accepts
several lines.

### Fixed (breaking) — G-0777: `aiwf check` reports an agent commit made while its scope was paused

An agent commit whose `aiwf-authorized-by` names a scope that `aiwf authorize <id> --pause`
had paused when the commit landed passed `aiwf check` and the pre-push hook. It now draws
the error `provenance-authorization-paused`. The rule reads the scope's state from the
replay `aiwf show` and the verbs use and, like `provenance-authorization-ended`, judges a
commit by its place in `git log` order, so a commit an agent made through a verb on a
branch where the scope was still active draws the error once that branch is merged, if it
falls after the pause. The rule reads all history reachable from HEAD, so such a commit,
pushed or not, now fails `aiwf check` and every push until
`aiwf acknowledge illegal <sha> --reason "<why>"` ratifies it. Run `aiwf update` to
refresh the installed `aiwf-authorize` and `aiwf-check` skills.

### Changed (internal) — G-0781: the scope state machine's tests run on the replay aiwf uses

`internal/scope` now holds the replay the verbs, `aiwf show` and `aiwf render` derive each scope's state with, and its tests exercise that replay; the unused walker that applied a pause to every active scope, and refused a history with a pause or resume no scope could make, is removed. Nothing user-facing changed.

### Fixed — `aiwf worktree add` run from inside a linked worktree no longer nests the new one in it

With no path argument, `aiwf worktree add` run from inside a linked worktree now puts
the new worktree under the main checkout, in the configured worktree directory
(`.claude/worktrees/<branch>` by default), not under the linked worktree. A run from the
main checkout, and an explicit path argument, behave as before. In a bare repository, a
submodule, or a repository made with `--separate-git-dir`, a run from a linked worktree
puts the new worktree under the directory holding the shared git directory, outside
every working copy.

### Fixed — G-0780: the decision behind the authorize kind rule no longer offers a `--force` override

D-0007, which limits `aiwf authorize` to epics and milestones, said `--force --reason`
lifts that refusal for the other kinds. The verb refuses a gap, decision, contract or
ADR with `authorize-kind-not-allowed`, with or without `--force --reason`. D-0111
supersedes D-0007, keeping the rule and stating that `--force` does not lift it.
`aiwf authorize` behaves as before.

### Fixed — G-0782: the wrap rituals name the refusal an agent meets after its scope ends

The `aiwfx-wrap-milestone` and `aiwfx-wrap-epic` rituals, and Example 5 of the
provenance model, said an agent's verb run after its scope ended writes a commit
that then fails at push with `provenance-authorization-ended`. The verb refuses it
instead and writes nothing, unless another of the agent's active scopes reaches the
target; with no other active scope the refusal is `provenance-no-active-scope`. The
rituals and the example now say so. Run `aiwf update` to refresh installed rituals.

### Fixed — G-0783: the provenance docs stop naming pause and resume refusal codes aiwf never sends

The provenance model's §"Verb behavior" and the first-principles catalog (R-FP-0135,
R-FP-0136) said `aiwf authorize --pause` with no active scope refuses with
`provenance-no-active-scope-to-pause`, and `--resume` with no paused scope with
`provenance-no-paused-scope-to-resume`. No part of aiwf defines either code: both
refusals carry a message and no code. The docs now say so.

### Fixed (breaking) — G-0778: `aiwf check` reports a `bot/` commit made with no scope

`aiwf check`'s `provenance-no-active-scope` rule tested only for an `ai/` actor, so a
commit by any other non-human actor, such as `bot/ci`, that carried no
`aiwf-on-behalf-of:` passed `aiwf check` and the pre-push hook, though the verbs that
check a scope refuse that actor without an active one. The rule now covers every
actor that is not `human/`, the line those verbs draw, and its hint and the
`aiwf-check` skill say so. The rule reads all history reachable from HEAD, so such a
commit, pushed or not, now fails `aiwf check` and every push until
`aiwf acknowledge illegal <sha> --reason "<why>"` ratifies it. `aiwf archive` checks
no scope and writes no `aiwf-on-behalf-of:`, so its commits made with a `bot/` actor
now fail the same way its commits made with an `ai/` actor already did. Run
`aiwf update` to refresh the installed `aiwf-check` skill.

### Fixed — G-0785: the help text and docs say which paused scope `--resume` brings back

`aiwf authorize --help`, the `aiwf-authorize` skill and the design docs said
`--resume` brings back the most recently paused scope. It brings back the most
recently opened of the paused scopes, the same order `--pause` uses for active
ones; the two differ only when more than one scope on an entity is paused. The text
now says so. Run `aiwf update` to refresh the installed `aiwf-authorize` skill.

### Fixed — G-0784: the start-milestone ritual says what the kernel does when the milestone branch is cut first

`aiwfx-start-milestone` said the kernel refuses an authorize run from the milestone
branch with `branch-context-required`, that `isolation-escape` reports it at
`aiwf check`, and that the preflight keeps the authorize commit on the parent epic
branch. None holds: the ritual's step-4 command, with `--branch milestone/…`, is
refused there with `rung-pair-illegal`; an authorize without `--branch` is accepted,
lands on the milestone branch, binds the scope to it and draws no finding; and the
preflight accepts step 4's command from any epic branch. The kernel holds step 3's
promote to the parent epic branch. The ritual now says so. Run `aiwf update` to
refresh installed rituals.

### Changed — G-0430: the README says how to go back to an earlier release

`aiwf upgrade` keeps no rollback of its own, by decision D-0108. The README's
Upgrade section now says how to return to an earlier release: `aiwf upgrade
--version vX.Y.Z` while the installed binary still runs, or `go install …@vX.Y.Z`
followed by `aiwf update` in each consumer repo when it does not.

### Fixed — G-0644: the orphaned-AI-commit warning no longer names a commit `isolation-escape` can still place

`isolation-escape-orphaned-ai-commit` named an AI-actor commit whenever a
non-fast-forward update moved a branch off it, even when trunk or a ritual branch
still held it on its first-parent history, for example after the branch moved
back onto it. Such a commit is no longer reported. One held only through a merge's
second parent still is, since `isolation-escape` cannot place it.

### Changed (internal) — CI actions move to their Node 24 releases

The CI workflows use the releases of `actions/checkout`, `actions/setup-go`, `actions/upload-artifact`, `golangci/golangci-lint-action` and `DavidAnson/markdownlint-cli2-action` that run on Node 24, so GitHub's Node 20 deprecation warning no longer appears on every run; nothing user-facing changed.

### Changed (internal) — trailer-order comments state that commits keep their trailers in append order

The code comments on trailer order no longer say a commit's trailers are re-sorted when written; nothing user-facing changed.

### Changed — D-0107: the milestone wrap commits its prose through `aiwf edit-body`

`aiwfx-wrap-milestone` commits the milestone spec's wrap-side prose with
`aiwf edit-body` instead of a `git commit` carrying hand-typed `aiwf-verb`,
`aiwf-entity` and `aiwf-actor` trailers, so the verb writes the trailers and takes
the actor from `git config user.email`. Its stage, commit-gate and commit steps
become one commit gate, and the steps after it are renumbered. The milestone's
history shows the wrap prose as an `edit-body` event; the merge into the epic
branch keeps its `wrap-milestone` trailers. `## Reviewer notes` now names the
commit the deciding review read, so a later reader can tell what came after the
review. Run `aiwf update` to refresh installed rituals.

### Changed — D-0106: the rituals no longer commit `ROADMAP.md`

- `aiwfx-plan-epic`, `aiwfx-plan-milestones`, `aiwfx-wrap-milestone` and
  `aiwfx-wrap-epic` no longer regenerate `ROADMAP.md` or commit it, and the
  `planner` and `reviewer` agents no longer update it or check against it, so
  planning and wrapping make fewer commits. `aiwfx-plan-epic` reads the output
  of `aiwf render roadmap` instead of the file. A project that keeps
  `ROADMAP.md` in git, for instance for a hand-maintained `## Candidates` block,
  which regeneration preserves, refreshes it with `aiwf render roadmap --write`
  and commits it itself. Run `aiwf update` to refresh installed rituals.
- `aiwf-verb: plan-epic` and `aiwf-verb: plan-milestones` are no longer accepted,
  since no ritual writes them: the `commit-msg` hook refuses them. Copies of
  `aiwfx-plan-epic` and `aiwfx-plan-milestones` installed before this release
  still attempt that roadmap commit, and the hook refuses it; `aiwf update`
  installs copies that no longer attempt it.

## [0.42.0] — 2026-10-24

### Added — the statusline shows free disk space

- The aiwf statusline ends with free disk space, in whole GiB: green, yellow below
  30G and red below 10G. Outside a container it shows the disk holding the session's
  directory (💻). Inside one it shows the container's own disk (📦), plus 💻 when the
  session's directory is on another mount, as in a devcontainer whose workspace is
  shared from the host: `📦 96G 💻 115G`. A container is recognised by `/.dockerenv`
  or `/run/.containerenv`. It runs one `df` per render and calls no web service;
  when `df` gives no usable figure the segment is left out. Run `aiwf update` to
  refresh an installed statusline.

### Fixed — G-0719: `aiwf doctor` says `none` when no guidance is installed

- `aiwf doctor`'s `project policy: installed revision:` row reads `none` for a
  repository with no guidance installed, as the guidance section of `aiwf update` does.
  `unknown (no intact owned index)` is kept for an installation whose recorded index is
  not intact.

### Changed — E-0099: a stale aiwf binary in the aiwf repository says so before every verb

- Inside the aiwf repository, every `aiwf` verb run by a binary whose source differs
  from the worktree's `HEAD` prints `aiwf: warning: stale binary — built from
  <revision>, whose source differs from HEAD` to stderr before it runs. Its output and
  exit status are unchanged, a commit that touches only planning files or `_test.go`
  files does not trigger it, and a consumer repository sees nothing. A plain `go build`
  or `go install` binary run in a linked worktree is not judged, because the go1.25
  toolchain stamps it with the main checkout's commit; build with `make diag-aiwf`
  there.
- `aiwf doctor`'s `binary:` row judges `make install` builds, tagged releases and dirty
  builds by their source against the trunk instead of skipping them.

## [0.41.0] — 2026-10-21

### Changed (breaking) — E-0095: `aiwf init` and `aiwf update` adopt applicable guidance automatically

`aiwf init`, including the first run in a repository, and `aiwf update` now adopt applicable
engineering guidance on their own, on a terminal or not, and so does `aiwf upgrade` through the
update it runs. Every catalogue pack whose detection patterns match the project's files and that is
not listed in `guidance.ignored` is installed with host routing and added to `guidance.packs`; a
project that later gains matching files gains the pack on the next `aiwf update`.

- Adoption is add-only: a selected pack is never removed from `guidance.packs` automatically.
  `packs: []` is now an empty selection that adoption fills rather than a way to select none. To keep
  a pack out, list it in `guidance.ignored`; moving an adopted pack's id from `guidance.packs` to
  `guidance.ignored` retires its unmodified files. `guidance.enabled: false` still performs no
  download or adoption.
- The select / not now / ignore guidance prompt is gone, and `--no-prompt` on `init`, `update` and
  `upgrade` now governs hook consent only.
- A selected pack the catalogue no longer lists is reported with its fix; `init` and `update` delete
  its unmodified files from `.guidance/` and install the rest of the selection, while
  `aiwf worktree add` leaves installed guidance unchanged.
- The first adoption performs the handover from legacy ai-dotfiles guidance in `CLAUDE.md`, as an
  explicit selection always has.
- Recording a pack keeps the rest of `aiwf.yaml` as written where the layout allows and otherwise
  re-encodes it with its fields and comments. When `aiwf.yaml` cannot record a newly applicable
  pack — it is not a single UTF-8 YAML document, `guidance` holds anchors or aliases, or `guidance`
  is inherited through a merge key — the run leaves installed guidance, including already-selected
  packs, unrefreshed and reports why.

### Added — E-0095: a guidance report closes `aiwf init`, `aiwf update` and `aiwf upgrade`

- `aiwf init` and `aiwf update` end with a `Guidance:` section, including runs that stop on a
  hook-chain collision or a later error, and so does `aiwf upgrade` when it installs a release and
  re-executes update; `aiwf init --dry-run` prints none. The section lists the selection (or that it
  is unset or explicitly empty), the packs adopted in this run, the installed packs with their
  source commit, and the ignored packs. When they apply, it adds that maintenance is disabled, a
  `pending:` line for an interrupted installation, a `blocked:` line naming why guidance was not
  fully installed and recorded and, where the installer names one, the action that clears it, and,
  while maintenance is enabled, a `missing:` line with its fix for each selected pack an intact
  installed index does not list. A blocked installation leaves the exit status and the other steps
  unchanged.
- While guidance maintenance is enabled, `aiwf doctor` warns about each selected pack an intact
  installed index does not list, and words the selection, disabled maintenance, a pending
  installation and missing packs as the report does.
- Guidance refusals for an unreadable source catalogue or pack document, a source with no commit, and
  unreadable personal-instruction paths name the action that clears them. A regular file on `PATH`,
  or at `CODEX_HOME` or `CLAUDE_CONFIG_DIR`, no longer blocks guidance as a suspected legacy
  delivery.

### Changed (internal) — the binary integration tests describe what they guard, not past bugs

Comment-only. Nothing a consumer runs changed.

### Changed (internal) — the envelope-version-source policy explains the rule it enforces

Its violation message names what the policy accepts and why another source matters. It and two sibling
policies no longer repeat a skip the shared file walker already performs. Nothing a consumer runs changed.

### Fixed — a `make install` binary from a branch named like a pre-release is not a tagged release

A binary built with `make install` or `make build` on a branch named like a pre-release, such as
`v0.41.0-rc`, was treated as a tagged release: labelled `(tagged)` and allowed to write `--statusline`
without the untagged-build confirmation. It is now an untagged build like any other `make` build.

### Fixed — `aiwf doctor` and `aiwf upgrade` label a `make install` binary correctly

A binary built with `make install` or `make build` was labelled `(pseudo-version)`, even with uncommitted
changes. It is now labelled `(local build)`, or `(working-tree build)` when its stamp ends in `-dirty`.
When the two versions can't be compared, both now give the reason as one side not being a `vX.Y.Z` release.

### Fixed — `make install` outside a git checkout no longer stamps the version `@`

Built from a source tree with no git, such as an extracted archive, `make install` and `make build` stamped the
binary's version as `@`, so `aiwf --version` printed `@`. They now leave the stamp empty, and the binary reports
the version Go records, `(devel)`.

### Fixed — the README gives Go 1.24 as the minimum version

The README's install prerequisites said Go 1.22+; `go.mod` requires Go 1.24.

### Changed (internal) — G-0740: AI sessions build their diagnostic binary with `make diag-aiwf`

AI sessions in aiwf's own repository now build the binary they diagnose with through `make diag-aiwf`,
so it reports the worktree's own branch and commit. Nothing a consumer runs changed.

### Fixed — the README says what a plain `go install` from a clone reports

The README's install-from-source note said a plain `go install ./cmd/aiwf` leaves `aiwf --version`
reporting `dev`; it reports the version Go reads from git, which names the commit but not the branch.
`make install` remains the way to get the branch as well.

### Added — E-0092: `aiwf check` fences commits that change handwritten instructions

`aiwf check` refuses, by default, a commit in the push range that changes handwritten instructions —
the root `CLAUDE.md` or `AGENTS.md` outside aiwf's generated blocks, `.guidance/project.md`, or a
handwritten document it links to — when the commit also carries unrelated files
(`instruction-commit-unrelated-file`), names no entity in an `aiwf-entity` trailer
(`instruction-commit-entity-missing`), or removes text without a disposition block
(`instruction-commit-disposition-missing`). The findings are errors, so the pre-push hook blocks the
push until the commit is split or amended. Set `guidance.fence_instruction_commits: false` in
`aiwf.yaml` to turn the rule off. Commits already on the configured trunk are not judged when that
ref is remote-tracking, as the default `refs/remotes/origin/main` is, and the rule runs only where
the branch has an upstream or `--since <ref>` is passed.

### Changed — E-0092: the shipped guidance states operating rules aiwf's own repository kept to itself

The always-on guidance `aiwf init` and `aiwf update` install now says:

- any deviation from a declared-sequence gate's list — a conflict, a finding, unexpected dirty
  state, an action not on the list — aborts the sequence and re-gates;
- a remote-branch delete is an outward action and never batches;
- a one-at-a-time decision list ends with "something else", the pick is confirmed in one line,
  and a human asking for "Q&A" or "interview me" asks for the same;
- whether a closely related issue is fixed in place or filed, what you noticed is surfaced, not
  silently deferred.

The `aiwf-promote` skill adds that a milestone's `tdd:` setting never waives the evidence an AC
needs and that the obligation binds at the promote, held at review. The `aiwf-reallocate` skill
adds how to rule out a stale branch before reallocating on a trunk collision, and now says the
new id is allocated against every local branch and remote-tracking ref as well as trunk and
that the verb rewrites mentions of the old id in body prose rather than reporting them.

The `id-rename-untrailered` finding and its hint point at that finding's entry in the
`aiwf-check` skill.

The `aiwf-check` skill documents the `commit-msg` hook's refusals and the
`provenance.refuse_coauthors` setting. The rest of E-0092 reorganizes aiwf's own development
guidance and changes nothing a consumer runs.

### Changed (internal) — E-0098: aiwf's devcontainer is generated from the house devcontainer kit

Nothing changes for repositories that use aiwf. aiwf's own development container:

- is generated from the house devcontainer kit, on an Ubuntu 24.04 base in place of Debian 12;
- opens only at `/workspaces/aiwf` on this checkout: the folder above it is no longer mounted,
  so sibling repositories and any `CLAUDE.md` beside the clone are out of reach, and git does not
  work in a container opened on a sibling worktree, whose `.git` points into the main checkout;
  a sibling that is needed is added through the kit's `siblings` or `writable_siblings` answers;
- runs Go at CI's `GO_VERSION`, builds `aiwf` from the checkout, and installs golangci-lint,
  govulncheck and gitleaks at the versions CI runs, plus gofumpt and goimports; Node is the
  kit's current LTS rather than a pinned 22;
- takes git identity from the host's global git config;
- keeps the Go module and build caches and the npm cache in named volumes shared by every kit
  container, so a rebuild no longer clears them;
- no longer preinstalls the Go extension's helper tools, the `dlv` debugger among them; install
  them with **Go: Install/Update Tools**;
- before each start, removes a `core.hooksPath` naming this repository's own hooks directory by
  its full host path from `.git/config` when that changes nothing on the host, so git hooks run
  in the container too;
- checks Codex at each start and installs it with the kit's standalone installer when it is
  missing or behind, instead of through npm.

`.devcontainer/project/README.md` covers aiwf's additions, the Playwright opt-in and recovery
from a failed container creation.

### Changed (internal) — aiwf's devcontainer mounts personal guidance

Nothing user-facing changed. aiwf's own devcontainer mounts the host's
`~/.guidance` and, once its build has produced `AGENTS.md`, links the
container-only Codex home's `AGENTS.md` to it, so personal assistant rules
reach this container once they live there.

## [0.40.0] — 2026-09-27

### Added — E-0097: ask what a change can do without, at plan time and on demand

- `aiwfx-plan-milestones` can now remove work, not only reshape it. A candidate no
  success criterion requires is dropped, where before it could only be kept, split
  or folded into a sibling, and the cuts are put in front of you, with a yes asked
  for, before any id is allocated.
- New `wf-trim` skill in the `wf-*` rituals: ask of one diff or one named
  unit whether the change needs everything it adds. It looks for duplicated jobs,
  logic that compresses, guards no caller reaches and tests no break needs, and
  settles every removal it proposes by a command: breaking what the removed thing
  protected turns something red, or a guard is shown unreachable; a cut that
  changes no result must pass a differential test. It reports, and applies nothing
  until approved. It needs no aiwf verb or configuration, and a per-stack table
  names the mutation harness, coverage profile and clone detector for Go, Python,
  JavaScript/TypeScript and the JVM.
- `aiwfx-wrap-milestone` and `wf-patch` now call `wf-trim` as a review lens. In the
  milestone wrap it replaces the shape questions the wrap asked inline — deletions,
  same-outcome tests, compression and over-guarding — and the wrap keeps one
  question of its own: what the change obliges later changes to do, each obligation
  named with its owner and what retires it, recorded under the milestone spec's
  `## Reviewer notes`. In `wf-patch`, which asked none of those questions (G-0662),
  it is a new lens that runs on a
  reviewed patch changing code, tests included; a patch that changes only prose or
  configuration states the skip at the commit gate. In both rituals the lens applies
  nothing: its proposals reach you once all reviews have returned.

## [0.39.0] — 2026-09-27

### Changed (internal) — dated audits get their own documentation tier

Nothing user-facing changed. The dated audits move from `docs/initiatives/`
to `docs/audits/`, which `CLAUDE.md`'s documentation hierarchy names as a new
Observational tier, so `docs/initiatives/` holds only initiatives.

### Changed (internal) — consolidate the internal/policies test file-writing helpers

Nothing user-facing changed; several near-identical test-only helpers in
`internal/policies` that wrote a fixture file to disk now route through the shared
`mustWrite` and `writeAt` helpers.

### Changed — G-0110: `make mutate-diff` mutates only the changed lines

The `wf-vacuity` skill now describes a diff-scoped mutation target as one that
mutates the lines you changed, where it said the packages you changed. This
repository's `make mutate-diff` does that: it mutates only the `internal/` Go lines
changed since the merge-base with `origin/main` — committed, staged or unstaged —
rather than every line of every changed package. It names untracked files instead of
mutating them, with `git add -N <path>` as the way to include one, and names packages
whose only changed lines are in their tests instead of mutating them. A gremlins run
that exits non-zero or leaves a report that cannot be read is named as failed, and no
pass is reported while one stands.

### Fixed — G-0712: verbs write entity ids at canonical width, whatever width they were given

An id handed to a verb at a legacy narrow width — `E-01`, `M-001`, `C-001` — is
still accepted, and is now written back at canonical width everywhere aiwf writes
it: every frontmatter reference (`parent`, `depends_on`, `discovered_in`,
`relates_to`, `addressed_by`, `supersedes`, `superseded_by`, `linked_adrs`), the
contract bindings in `aiwf.yaml`, and the commit subjects of `promote`, `cancel`,
`retitle`, `rename`, the `--audit-only` paths and `contract bind` / `unbind`.
`aiwf import` writes the references a manifest declares canonical too, and
`aiwf check --format=json` names a contract binding at canonical width, and its
`no-cycles` rule finds a `depends_on` cycle whichever width an edge is stored at. A
reference an earlier release stored narrow is widened the next time a verb writes
that entity's frontmatter or the contracts block — so `aiwf edit-body --body-file`
on such an entity commits the widened frontmatter alongside the body. An entity's
own id and its `prior_ids` are written as they are, and `aiwf add contract` refuses
when `aiwf.yaml` already binds the id it allocated.

### Fixed — G-0538, G-0707: help, messages and `aiwf.yaml` comments no longer cite aiwf's own ids and paths

Command help (`aiwf --help` and every subcommand's), the report lines `aiwf doctor`
prints, the refusals and commit messages verbs write, configuration and trailer
errors, and the comments `aiwf init` writes into `aiwf.yaml` no longer cite aiwf's
own gaps, milestones, epics or ADRs, and no longer name paths in aiwf's source
tree. In a consumer's repo those ids name nothing, or name the consumer's own
unrelated entity with the same number. Finding hints and messages from
`aiwf check` still carry some.

Examples now illustrate ids with canonical placeholders (`E-NNNN`, `M-NNNN/AC-N`)
instead of narrow ids such as `E-01` and `M-007`, and usage lines name
`<milestone-id>`, `<epic-id>`, `<contract-id>` and `<adr-id>`. The
`aiwf archive --apply` commit body no longer opens with an aiwf ADR citation,
which it wrote into the consumer's history. `aiwf doctor`'s missing-binary advice
now gives the installable `go install github.com/23min/aiwf/cmd/aiwf@latest`
rather than a path into aiwf's source tree.

### Fixed — G-0708: `aiwf update` and `aiwf upgrade` accept `--no-prompt`

`aiwf update --no-prompt` never prompts for guidance selection or hook consent, even
on a terminal: it reports guidance suggestions and leaves undecided hooks undecided,
as `aiwf init --no-prompt` already does. `aiwf upgrade --no-prompt` passes the flag to
the update step it runs, so the target release must support it. Unattended runs on a
pseudo-terminal, such as devcontainer lifecycle commands, can now say no human is
present instead of blocking on a guidance or hook prompt while holding the repository
lock.

### Fixed — G-0674: `--principal` help names the rule instead of an internal label

Every verb's `--principal` help now says what the flag requires: a non-human
`--actor` needs it, and also needs an active `aiwf authorize` scope that reaches the
entity. It no longer cites an internal iteration label a reader cannot look up, and
the verbs share one copy of the text. `aiwf import`'s `--principal` help likewise
drops an internal label and says it checks only that the principal is set
coherently, not an authorization scope.

### Fixed — G-0692: `aiwf check --fast` help no longer names consumers that do not exist

The `--fast` flag's help no longer says it serves the statusline health glyph and a CI
pre-flight; neither invokes it.

### Fixed — G-0695: a withdrawn acceptance criterion no longer blocks starting its milestone

`aiwf promote <milestone> in_progress` no longer refuses because a cancelled or
deferred acceptance criterion has an empty body. The refusal asked for prose under a
criterion already withdrawn from the milestone, while `aiwf check` reported nothing
about that criterion; the promote now exempts withdrawn criteria exactly as the check
does.

### Fixed — G-0685: the pre-push hook no longer passes a branch it did not check

The pre-push hook refuses to push any ref whose commit is not the checked-out
commit, and names each one. `aiwf check` judges the checked-out branch
and working tree, so `git push origin <other-branch>` from another checkout used to
print `ok — no findings` for commits it never examined. Push a branch from a checkout
of it and a tag from a checkout of its commit; a ref no checkout can sit at, such as
`refs/notes/*`, needs `--no-verify`. Deleting a remote branch is not refused, a tag is
judged by the commit it points at, and a `pre-push.local` hook still receives git's
list of pushed refs on stdin. Run `aiwf update` to install the new hook.

### Fixed — G-0666: a long line in an entity body no longer hides the content around it

`aiwf check` and `aiwf add` no longer report a body section as empty when a line
of 64 KiB or more comes before any other text in it. For a gap, decision, ADR or
contract that raised an error-severity `entity-body-empty` finding, so `aiwf add`
refused the body and the pre-push check blocked with nothing to fix. Acceptance
criterion headings and bodies, and the frontmatter line numbers attached to
findings, are also read past a line over 1 MiB instead of stopping there.

## [0.38.0] — 2026-09-24

### Added — E-0094: deliver external engineering guidance as tracked project policy

- Projects can select engineering-guidance packs from an external source in
  `aiwf.yaml` (`guidance.packs`, with `guidance.ignored` for suggestions to
  suppress). `aiwf init` and `aiwf update` download the selected packs on
  demand from the source's default branch and write them as tracked files under
  `.guidance/`, with an index recording the installed commit, and routing blocks
  in `CLAUDE.md` and `AGENTS.md` that tell Claude and Codex to read the
  maintainer's own `.guidance/project.md` overrides first, when that file
  exists, and then only the packs a task needs. aiwf never writes
  `.guidance/project.md`. The default source is `23min/engineering-guidance`;
  `guidance.source` overrides it. No persistent cache is kept, and update never
  commits or pushes the generated files.
- With maintenance enabled, which is the default, every `aiwf init` and
  `aiwf update` clones the source's default branch into a temporary directory,
  whether or not any packs are selected, to compute suggestions. An unreachable
  source is reported as a skipped guidance step and the rest of the command
  continues; `guidance.enabled: false` stops the download.
- A failed download, an invalid or missing pack, or a locally edited generated
  file leaves the installed guidance and its recorded commit unchanged; the
  reason is reported and the rest of the update continues. An interrupted
  installation is finished by the next update. Setting `guidance.enabled: false`
  stops refreshes and suggestions while the installed guidance stays in use.
  `aiwf doctor` reports the installed selection, missing files and edited owned
  content, without claiming the installation is current with its source.
- `aiwf init` and `aiwf update` suggest packs whose file patterns, taken from
  the external catalogue, match the repository, and say what matched.
  Interactive runs offer select, not now, or ignore, and save the choices once
  all prompts finish. Noninteractive runs only report suggestions and keep
  refreshing existing selections.
- An `aiwf.yaml` that is not UTF-8, or that holds more than one YAML document,
  is now refused without being changed — by guidance, hook and contract edits,
  and also by `aiwf check`, the `aiwf contract` commands and `aiwf rename-area`.
  Because `aiwf check` runs as the pre-push hook, a repository with such a file
  cannot push until the file is saved as a single UTF-8 document.
- Projects that have not selected packs keep their existing guidance delivery.
  When a repository adopts aiwf guidance, recognized ai-dotfiles engineering
  imports are replaced only after a compatibility check of the environment
  running the command passes, so handover does not leave a recognized
  ai-dotfiles import beside aiwf's routing in the same host file.

### Fixed — G-0703: the aiwf guidance block in AGENTS.md no longer carries the aiwf version

The header comment of the managed aiwf guidance block in `AGENTS.md` no longer
includes the version of the aiwf binary that wrote it, so running `aiwf update`
with a different aiwf version no longer modifies this tracked file when the
guidance itself is unchanged. The first update after upgrading removes the
`aiwf-version:` field from that header once.

### Changed — E-0089: make TDD phase retries preserve evidence and publish workflow legality

Repeating an AC's recorded TDD phase without test metrics now succeeds without
creating a commit. Supplying metrics on a repeat is refused, including explicit
zero counts, so a successful retry cannot silently discard test evidence.

The repository provides a generated workflow legality reference at
`docs/reference/workflow-legality.md`, showing declared transitions, conditions,
outcomes, applicability exclusions and global restrictions. A freshness test
rejects drift from the specification; regenerate it from the repository root with
`go run ./cmd/workflow-reference`.

### Added — G-0254: refuse an AI `Co-Authored-By:` trailer, behind an opt-in address list

`aiwf.yaml` gains `provenance.refuse_coauthors`, a list of addresses that may
not appear in a `Co-Authored-By:` trailer. The `commit-msg` hook refuses one at
composition, where the repair is a retype rather than an amend. The list is
absent by default and an unconfigured repo is unaffected; a co-author the list
does not name is never matched.

Whether a non-human agent belongs in git's co-author namespace is a project's
call: aiwf records the agent that ran a verb in `aiwf-actor:` and keeps the
accountable principal separate from it, and this ships that reading as an
option rather than imposing it.

The hook is the whole of what a consumer repo gets, and it binds only where
`aiwf init` has wired it and only as the `aiwf` on PATH. aiwf's own repository
additionally runs `coauthor-trailer-ban`, a CI policy that judges the same
property over a pushed commit range, reading the same config; that policy lives
in aiwf's test tree and does not ship. See D-0096.

### Fixed — G-0694: concurrent patch reviews and harness-first mutation checks

`wf-patch` dispatches applicable review lenses concurrently when the host supports
parallel agents, gathers their findings before editing, and directs test-sufficiency
review to the project's mutation harness, preferring its diff-scoped command.
Mutation runs use an isolated checkout containing the staged changes.

### Fixed — `aiwf doctor` checks binary staleness against the configured trunk

The stale-binary advisory always compared against `origin/main`. It now uses
the trunk ref set by `allocate.trunk` in `aiwf.yaml`, like every other trunk
reader; without a readable `aiwf.yaml` it keeps the `origin/main` default.

## [0.37.0] — 2026-09-19

### Added — E-0093: side-by-side Claude Code and Codex workflows

- `aiwf init`, `update`, upgrade refresh, `doctor` and `worktree add` share host
  selection: detect installed commands on PATH, override with `hosts`, or select
  no assistant artifacts with `hosts: []`. Unselected installations are retained.
- Codex receives native `AGENTS.md` guidance, `.agents/skills/` and shared
  templates. Claude retains its artifact layout and consent rules. Setup
  preserves linked or aliased instruction files, reports unsafe guidance and
  ownership conflicts, and diagnoses drift across selected artifact families.
- Handoff and parallel-worktree guidance supports both assistants; live checks
  demonstrate fresh-session discovery and independent Codex review. Codex-managed
  worktrees, hosted review and automatic transcript transfer remain outside scope.
- Devcontainer setup installs Codex independently of editor extensions and
  prepares host-backed state. Actual rebuild persistence remains unverified
  in G-0699. Skill frontmatter corrections preserve the original descriptions.

### Fixed — workflow cell generation works from any checkout

The cell generator locates its repository from the script's own path instead of
a fixed worktree directory. Regeneration preserves the 113-cell catalog and
updates its generated comments.

### Added — explicit seeds for stress replay

`stresstest run --seed <int64>` supplies that seed to every selected attempt,
including with `--repeat`; omitted seeds remain fresh random values per attempt.
Use `--scenario verb-sequence --seed <recorded-seed>` with the same binary and
inputs to replay generated actions. Other scenarios ignore the seed; concurrent
timing and identical outcomes are not guaranteed.

### Fixed — actor identity follows the target repository

Actor derivation reads `git config user.email` in the resolved target repository,
so `--root` no longer borrows the current directory's repository identity.
Explicit `--actor` values still take precedence; Git's global fallback is retained.

### Fixed — terminal status checks follow each entity's FSM

Worktree status uses kind-specific terminal states, so deprecated contracts and
invalid kind/status combinations are not marked stale. Authorization identifies
unrecognized statuses explicitly instead of calling them terminal; the existing
`--force --reason` override remains available.

### Fixed — stress reports preserve verification failures

Failed stress attempts print each violation message and retain the same records
in the JSONL report's `violations` array, with a `message` field per violation.
Passing attempts omit the array; preserved repository paths remain available.

### Fixed — contract binding results use canonical IDs

`aiwf contract bind` and `unbind` emit canonical contract IDs in commit trailers
and result metadata when invoked with a legacy-width ID such as `C-001`.

### Fixed — epic lifecycle guards recognize legacy parent IDs

`aiwf cancel` and terminal `aiwf promote` return their specific child-milestone
refusal when a child's parent reference uses legacy ID padding, including with
`--force`. `aiwf archive` skips terminal epics with those non-terminal children.

### Fixed — history checks retain BOM-prefixed entity states

`aiwf check` detects illegal status transitions when either historical entity
version starts with a UTF-8 byte-order mark, including files with Windows line
endings. History and current-file parsing use the same frontmatter boundaries.

### Fixed — status uses the configured trunk for worktree comparisons

`aiwf status` uses the local branch named by `allocate.trunk` for worktree merge
checks, entity correlation, activity timestamps, and trunk labeling, falling back
to the configured ref when that local branch is absent. Unavailable merge comparisons report
`MERGE STATUS UNKNOWN` instead of suggesting removal. JSON worktree rows expose
`ahead_of_trunk: null` for unknown comparisons, a numeric count for successful
comparisons, and `is_trunk: true` for the configured trunk checkout.

### Fixed — G-0684: dropped-section checks retain Git-quoted entity paths

The push gate detects dropped required sections in entity filenames containing
quotes, backslashes, tabs, or control bytes, including newlines. It follows
renames and credits the commit that removed the section while preserving
exemptions for omissions already present before the push.

### Fixed — G-0690: history checks retain Git-quoted entity paths

`aiwf check` detects illegal status transitions in entities whose filenames
contain Unicode, quotes, backslashes, tabs, or other control bytes that Git
escapes in its history output. Rename tracking preserves the original paths,
so renaming an entity does not hide an earlier illegal transition.

### Fixed — G-0510: enum suppressions require a directive and a reason

The repository's enum-literal and finding-code policies accept only
`//enums:ignore <reason>` line comments, with a space or tab before a non-empty
reason. Spaced prefixes, missing reasons, and longer words no longer suppress
findings. Consumer CLI behavior is unchanged.

## [0.36.1] — 2026-09-18

### Fixed — G-0693: the Darwin signing wrapper no longer defeats the Go test cache off macOS

Every `go test` the Makefile runs passed `-exec=scripts/sign-and-run.sh` on every host.
The wrapper is a no-op away from macOS, but `-exec` with a program sits outside the flag
set `go help test` defines as cacheable, so each local run re-executed the whole suite
over an unchanged tree. The wrapper is now named only on Darwin, where the signing it
does is load-bearing; elsewhere the flag is passed empty, which runs the binary directly
and leaves the run cacheable. Measured in the Linux devcontainer, `make check-fast` over
an unchanged tree went from 225s to 45s. The CI workflows go on naming the wrapper: every
job runs on Linux, where it is the same no-op, but whether a gate should serve cached test
results is a separate question this does not settle.

### Fixed — G-0691: `check --shape-only` and `--fast` refuse an `aiwf.yaml` they cannot read

Every path `aiwf check` offers now refuses an `aiwf.yaml` that exists but does not
parse, at exit 3 with the file named, as the full check already did. The
`--shape-only` path the pre-commit hook runs and the `--fast` pre-flight previously
reported a clean tree on such a file, running with every knob at its default — so a
`tree.strict` or severity override the operator had set went unapplied, and the
first refusal arrived at the pre-push hook after the commits that trusted the green
signal. A missing `aiwf.yaml` is still the pre-init state and keeps its defaults.

### Fixed — G-0464: a deferred acceptance criterion is off the milestone's contract

The three body-completeness lints over acceptance criteria — `acs-empty-body`,
`milestone-draft-incomplete-acs/empty-body`, and `entity-body-empty/ac` — now
exempt an AC at either terminal status rather than `cancelled` alone. A criterion
promoted to `deferred` kept drawing a "body is empty" finding that no status verb
could clear: `aiwf cancel` on a deferred AC converges to a no-op, and
`aiwf promote <milestone-id>/AC-N cancelled` is refused because `deferred` is
terminal. That left writing prose for work explicitly not being done, picking
`cancelled` over `deferred` up front — losing the distinction between deciding not
to do the work and deciding to do it later — or forcing the transition. The three
predicates now ask the AC FSM whether the status is terminal instead of naming one,
so the answer tracks the FSM's edges. `met` is not terminal there — a met criterion
can still be rescoped — so its body is still held to the bar.

## [0.36.0] — 2026-09-17

### Fixed — G-0681: shipped skills spell `aiwf add` commands that run

Skills, rituals and `aiwf add --help` no longer tell a reader to run an `aiwf add`
command that is refused for lacking a body: each such command now carries one, or is
described instead of spelled, and the rituals that file a gap name
`aiwfx-record-gap` alone. `aiwfx-record-decision` drafts the body before it creates
the entity, and records a supersession with `aiwf promote` rather than a frontmatter
edit. The ADR and decision templates say to leave their optional id heading out of
the body passed to `aiwf add`, and to add it afterwards where it is wanted, and the
decision template no longer lists supersession fields a decision does not have.

### Added — growth-report tracks comment volume

`make growth-report` reports three more figures: comment lines in production, the
count of comment blocks over the eight-line cap D-0084 sets, and how many of those
float inside a function body rather than sitting against a declaration. The split
is the point — a block against a declaration is where Go puts a contract and is
exempt by design, so one undivided number would conflate a contract with an
argument. Measured at HEAD: 30,669 comment lines, 35% of production and growing
faster than it; 1,058 blocks over the cap, 98 of them floating, against 1 in May.
The measure is reported, not gated.

### Changed — G-0682: planning and record rituals leave section content to the templates

`aiwfx-plan-epic`, `aiwfx-plan-milestones`, `aiwfx-record-decision` and
`aiwfx-record-gap` now send the author to the entity template for what goes in each
section instead of stating section rules of their own; a rule only a ritual stated
has moved into the template, beside what it governs. Some template sections that
capped their length by a count now say to keep it short instead, and name what may
make one longer.

### Added — E-0084: the push refuses an entity body that dropped a required section

`aiwf check`, and so the pre-push hook, now refuses a push that leaves a required
section — `## Goal`, `## What's missing`, and the rest of each kind's set — out of
an entity's body, reporting `entity-body-section-dropped` at error severity. It
catches edits that never passed through `aiwf edit-body`, including a plain
`git commit` carrying aiwf trailers, and it judges everything the checked-out
branch adds over its upstream as one push: a section removed on a branch merged
in, or in a file a later commit renamed, archived or reallocated, is reported, and
one added and removed again within the push is not. A section already missing
where the branch left its base, or already missing on trunk, is never reported.
An entity the push creates must carry every required section unless
`aiwf import` or `aiwf add --force` created it; an import in per-entity commit
mode now stamps `aiwf-verb: import` on each commit, so `aiwf history` shows
those entities as imported rather than added, and the `aiwf status` digest,
which counts only `add` commits under "Gaps opened" and "ADRs created", no
longer counts them there. Restore
the heading with its content to clear the finding — for a gap, decision, ADR or
contract that is not terminal, an empty required section is itself an error — or
keep a removal with `aiwf acknowledge illegal <sha> --reason "..."`, adding
`--for-entity <id>` when the same commit is also reported by
`provenance-untrailered-entity-commit`. The check runs only when the branch has
an upstream or `--since <ref>` is passed, and the pre-push hook runs it on the
branch checked out where the push is made.

### Changed — E-0084: the `aiwf-add` skill routes to `aiwf template` instead of restating the section set

The `aiwf-add` skill no longer carries a per-kind table of required body
sections. Run `aiwf template <kind>` to see what a kind requires; `aiwf add`
and `aiwf edit-body` already refuse a body that omits one, and the refusal
names the missing headings. Consumers see the change on their next
`aiwf update`.

### Added — G-0652: code review flags added prose that repeats another record

`wf-review-code` now flags a sentence a change adds or rewrites when another record
already holds what it says, so a true, current copy can be cut or replaced by a
pointer to its owner, while reasoning no other record carries stays.

### Fixed — G-0673: rituals move into a new worktree with `cd`, so the wrap can reach its merge target

`wf-patch`, `aiwfx-start-milestone` and `aiwfx-start-epic` told the session to
enter a new worktree with Claude Code's `EnterWorktree` tool. A session entered
that way is refused `cd` and `git -C` into any other checkout, so the matching
wrap ritual could not reach the worktree it merges into from that session. The
start rituals now move the session with `cd`, tell it to stay inside the
repository while it works there (a `cd` outside returns the session to the
directory it started in, not to the worktree), and send sibling-directory
worktrees to a new session or a subagent. The merge and cleanup steps find a
branch's worktree with `git worktree list | grep -F '[<branch>]'` in place of
their multi-line lookup scripts — the merge steps `cd` there, the cleanup steps
remove it — and no longer ask for `ExitWorktree`; `aiwfx-wrap-epic`'s push
names the branch instead of a shell variable an earlier command set.
`wf-patch` now checks the branch in the same command as its commit, and its
merge commit message no longer doubles the `patch/` prefix. The merge flags,
the update and "has the target moved ahead?" checks, the branch check run in
the same command as the merge, and the merge commit's trailers are unchanged.

### Changed — G-0652: the wrap review asks whether each claim belongs, not only whether it holds

The milestone wrap already sends `## Release note`, `## Validation` and
`## Deferrals` to the reviewer as claims to check against the tree. The brief now
also asks whether each claim belongs there, by asking whether a reader who never
saw the earlier version would need it: an account of how the text was drafted or
the work was carried out is reported as a finding even when it is true. A release
note's before-and-after and a measurement record are named as passing that
question.

### Fixed — G-0660: the wrap review's compression question settles a removal by probe, not by a green gate

The question told a reviewer to apply a cut, run the gates, and report what broke.
That settles a rewrite and cannot settle a removal: deleting a test leaves a suite
greener, and removing a guard reds behaviourally only where some test already produces the
state it caught, so a green run read as a clearance for exactly the cuts that lose working
code. A removal now routes to `wf-vacuity`'s mutation probe — break what the removed
thing protected and confirm something else goes red, with nothing red reported as a
surviving mutant rather than an all-clear. Where one cut falls under both the
compression and over-guarding questions, the keep-unless-proven-dead default governs
it. Each trial now names the command it ran and what that returned, so the next
reviewer re-runs it instead of re-reasoning it.

### Changed — D-0094: `## Reviewer notes` carries the review's result, not its rounds

The section was defined as holding "the review's own outcome", which read as licence
for an account of the review itself — how many rounds ran, what each found, which
attacks failed to break the change — and wrapped specs carried exactly that into the
archive. It now holds the result a later reader can act on: findings declined with
their reason, limits knowingly left, trade-offs and rejected approaches, and the
deciding round's verdict. A fix made at wrap is no longer recorded there, since the
commit and the check landing with it already are the record. What the next round
needs travels in its brief instead — what the earlier round checked and found sound —
which the reviewer agent card now names among its inputs.

### Changed — G-0677: the gap template routes misfiled content to its existing homes

The template demanded a location — "a file, a symbol, or an observable behaviour a
reader can go and look at" — and then allowed only two sections, banning the one
authors reached for to write it. Locations now route into `## What's missing` at both
ends, the defect's and the fix's, and so does a pasted reproduction. A section of
your own is allowed where it records something that cannot go stale. The ban on
proposing a fix stays, with both escapes named: an argued position is a decision, a
sequence of steps is an epic or a milestone. The one-paragraph cap on
`## What's missing` is gone — it contradicted the measurement the same section asks
for.

### Added — G-0678: `aiwfx-record-gap`, the gap-authoring ritual

Gaps were authored with no ritual: `aiwf add gap` validates and
commits a body you have already written, but nothing opened the kind's template and
nothing checked that the claim reproduced. The new ritual triages whether the defect
is a gap at all, routes each piece of what you have to the section or entity that
already holds it, requires the claim to be reproduced — or said to be unreproducible,
with the reason — and sends the batch through an independent reviewer that returns a
record rather than a verdict.

Rituals that instruct gap filing now hand off to it (`aiwfx-wrap-milestone`,
`aiwfx-wrap-epic`, `aiwfx-start-milestone`, `aiwfx-plan-milestones`,
`aiwfx-whiteboard`), and the four role-agent cards list it. A ritual that spells
`aiwf add gap` in a paragraph that does not name the ritual now fails the policy
suite.

### Changed — G-0680: the `aiwf-add` skill routes body-content rules to each kind's template

The skill's *What to write per kind* subsection restated what each kind's sections
should hold, and so did the templates. Where they disagreed: an epic goal capped at
four sentences against the template's 1–2, an ADR decision at one or two sentences
against one or two paragraphs, a gap section capped at one paragraph by a skill that
never mentions the reproduction the template asks for. The subsection now points at
the template for each of the six kinds and states no rule of its own for them, so
the rule lives in the file an author has open while writing the entity. An
acceptance criterion is the exception and keeps its rule in the skill: it is a
sub-element of a milestone, with no template file to hold one. Two epic-authoring
rules the skill carried and the template did not — one bullet per major piece of
work, and a one-line "why not yet" beside each exclusion — move into
`epic-spec.md`, the owner.

## [0.35.0] — 2026-09-12

### Changed — G-0670: shipped verb skills drop this repo's internal labels

The `aiwf-history`, `aiwf-promote`, `aiwf-contract`, `aiwf-authorize` and
`aiwf-list` skills no longer name aiwf's own development labels. Some named an
iteration of this repo's plan (`I2`, `I2.5`, `V1`); the rest were gap ids
written without their hyphen (`G22`, `G23`, `G24`, `G37`), which read as labels
and resolve to nothing in the repo a skill materializes into. Where a label
carried a real fact — a git log can hold promote commits predating the
`aiwf-to:` trailer, and reallocates predating `prior_ids` — the fact survives,
stated without the label. `aiwf-contract` now describes what `aiwf import` does
today rather than a planned manifest extension.

### Changed (internal) — G-0669: the two embedded-tree ban policies share one walk

Nothing user-facing changed. The policies banning the retired `## Work log`
section and the retired v1 tracking-doc convention are repo-development
chokepoints that never ship to a consumer; they now apply their rules through
one shared scan instead of two copies of it. The tracking-doc ban reads every
embedded tree as a result, where before it read the ritual snapshot alone, and
gained the firing tests it had been missing.

### Added — E-0091: four gates that hold a spec section, an entity body, and a release's notes to what they claim

A milestone spec now carries `## Release note` — the user-visible delta, written
at the milestone's own wrap by whoever did the work — and `aiwfx-wrap-epic`
composes the epic's changelog entry from those notes rather than reconstructing
it from milestone titles and merge SHAs. `aiwf check` reports a `done` milestone
whose note an author never wrote (`milestone-done-empty-release-note`, warning).
A companion check resolves the section names written in the ritual tree against
the headings the shipped templates actually carry, so a surface naming a section
no artefact has is reported.

`aiwf add` and `aiwf edit-body` now refuse a body missing a section its kind
requires, and the two ask different questions because a create and an edit sit
in different positions. `add` wants every declared section, for every kind, and
`--force --reason` still bypasses it — now stamping its trailer on epic and
milestone too, where it was previously inert. `edit-body` refuses only a write
that *drops* a section the committed body carries, in both bless and
`--body-file` mode, so an author editing one section is never refused over an
omission they did not introduce; a deliberate removal is recorded with
`aiwf acknowledge illegal`. Both refusals name the section they missed.

The `commit-msg` hook gained three refusals, each catching at composition what
was previously found later or not at all: a subject naming an `(M-NNNN/AC-N)`
scope whose `aiwf-entity` trailer names something else or nothing; an aiwf
trailer block git will not read, because a blank line leaves it out of the
message's final paragraph, making it invisible to `aiwf history` and carrying
any unrecognized `aiwf-verb` value straight past the check meant to refuse it;
and a staged edit to the shipped ritual tree whose message names no entity.
Alongside them, `aiwf history <id>` now lists a commit whose only aiwf trailer
names the entity — the implementation commits and shipped-surface edits it used
to discard — rendering `-` where a verb and actor would be.

A release tag now fails when its notes do not say what it ships. The
`changelog-check.yml` workflow gained a second job running `make
changelog-audit`, which compares every commit since the last release that
changed aiwf's embedded skill, ritual, template, agent-card, hook and guidance
content against what the release notes cite, and fails the tag on a shipped
change no entry names. A milestone's delta is cited by its parent epic, never by
its own id; Go source under those trees materializes the content rather than
being content a consumer receives, so it owes no entry. A second finding — a
shipped-surface commit carrying no `aiwf-entity` trailer — is reported without
failing, since with no entity named the audit cannot tell whether an entry
covers it. Run `make changelog-audit` before tagging rather than meeting it at
the push; `AIWF_CHANGELOG_BASE=<ref> make changelog-audit` audits a past range,
and unset, the audit does not run at all.

### Changed — G-0613: a changelog entry may use any of Keep a Changelog's six categories

The rituals that write `CHANGELOG.md` named three categories — `Added`,
`Changed`, `Fixed` — so an epic or a patch that retired something had no listed
heading to write under, and its author either misfiled it or invented a heading
the next reader could not predict. Both surfaces that name the set, the
`wrap.md` scaffold in `aiwfx-wrap-epic` and step 4 of `wf-patch`, now carry
Keep a Changelog's six: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`,
`Security`.

A parenthetical after the category, as in `### Changed (breaking)`, is a note on
that category rather than a seventh one. Work with no user-visible delta is
written under `Changed`, qualified as `### Changed (internal)` where that helps.

### Changed — G-0665: what an acceptance criterion body holds has one owner

The `aiwf-add` skill's *What to write per kind* now states what an acceptance
criterion's title names, what its body carries, and what the body leaves to
records that already hold it. The evidence it then takes to promote one stays
`aiwf-promote`'s subject, and that skill is cited rather than repeated. The
subsection also separates two words that had been reading as one — a title names
*observable* behavior, while an *observational* criterion is one no test can
reach and so is met by a record instead. Every surface that instructs a body to
be written or grown — the milestone-spec template, both milestone rituals and
`aiwf-edit-body` — cites the subsection rather than describing the body itself,
so a criterion grown during a review round meets the same rule as one written
from scratch.

Every one of those citations is held by a check: one reports when a cited
heading no longer exists, another when a surface stops citing the subsection or
points somewhere else in the same skill. The cross-skill citation walk grew to
cover the whole shipped skill tree rather than the rituals alone. One existing
citation had been invisible to it for a separate reason — spaces around the `§`
— and is now both written in the canonical form and readable in either, so the
spelling cannot hide one again. What no check reaches is a surface that keeps its
citation and states a second rule beside it. Prose can say the same thing in
unlimited ways, so there is no name to ban the way the retired `## Work log`
section had one, and that half is carried at review.

### Removed — G-0530: the milestone spec's `## Work log` section

`## Work log` was designed when a milestone spec had no frontmatter and a
checkbox list was the only way to see progress. `acs[]`, the TDD phase ladder and
`aiwf history` have carried that since, and the one fact the section still held
alone — which commit implemented a given acceptance criterion — moved to
`aiwf history M-NNNN/AC-<N>` when the history projection learned to read a
commit's entity trailer. What was left was unbounded: prose with no downstream
reader, in the spec's largest section.

The section is gone from the milestone-spec template, from both milestone
rituals, from `aiwfx-wrap-epic`, and from the builder and reviewer agent cards,
which now read the work record out of `aiwf history`. A commit for milestone work
that no criterion covers carries `aiwf-entity: M-NNNN` and an unscoped subject,
which is what puts it in that history.

The entry line's per-AC test counts go with it, and no ritual asks for them in
their place: nothing derived them and nothing read them back. A project that
wants them recorded already has the route — `aiwf promote --phase <p> --tests
"pass=N fail=N skip=N"` writes an `aiwf-tests` trailer, which `aiwf history
M-NNNN/AC-<N> --format json` and `aiwf show M-NNNN/AC-<N> --format json` carry.
On a `tdd: required` milestone, `tdd.require_test_metrics: true` warns on an AC
at `tdd_phase: done` whose history has none.

A new policy, `embedded-no-work-log-section`, is what makes the retirement hold:
it bans naming the section across every embedded tree aiwf ships, so a
reintroduction reports instead of landing silently. Without it an exact revert of
this change passed every check in the repo, and three separate single-line edits
each restored the convention on their own. It is the mirror of the ban that
retired the v1 tracking-doc convention, and it carries one escape — a line about
the reader's own project, which is what the engineering skills mean when they ask
whether a project keeps a work log alongside its diffs.

Specs already carrying a Work log keep it; nothing rewrites them, and no check
reads the section either way. `## Dependencies`, `## Surfaces touched` and
`## References` — the other three sections G-0530 names — are untouched.

### Changed — G-0636: each milestone-spec section rule has one owner

When a milestone-spec section is filled, and what it holds, was stated
independently in the template, both milestone rituals, and two agent cards.
`builder.md` listed `## Validation` among the sections a builder maintains during
implementation, while the template said it was pasted at wrap; nothing reconciled
them, so a spec was filled differently depending on which surface an agent had
loaded. The template also contradicted itself, carrying a blanket claim that
every section below it is populated continuously through implementation over
two per-section comments saying otherwise.

Each section now has one owner, chosen by where it is first written — most are
written by both rituals, so "where" alone would not decide them.
`aiwfx-start-milestone` owns `## Closes`, `## Decisions made during
implementation` and `## Deferrals` and states what each holds;
`aiwfx-wrap-milestone` owns `## Release note`, `## Validation` and
`## Reviewer notes`. The template carries every heading and names the owning
ritual rather than restating its rules; the agent cards name the sections they
touch and state no rule about them. `## Validation` resolves as pasted at wrap,
which is what both rituals drove — the contrary instruction in `builder.md` was
live, and is overruled rather than reconciled.

The assignment is written in the template and in each ritual, so a reader inside
any one of them is self-sufficient, and a policy compares the three. It reports a
section with no owner, one the map claims that the template no longer carries, one
claimed by both rituals, an owner naming a ritual that ships no skill, a ritual
copy that assigns a section differently or omits it, a map line naming a ritual
without assigning anything, and a wrap-owned section named in the builder agent
card. Whether a rule's prose is restated remains a review obligation.

### Fixed — an acceptance criterion reopened for rework starts its TDD cycle over

`aiwf promote <id>/AC-N open` now clears the AC's `tdd_phase`. The phase FSM is
linear and terminal, so a carried-over `done` satisfied the `acs-tdd-audit` rule
"met requires `tdd_phase: done`" in advance: an AC demoted for rework could be
re-promoted to `met` with no force and no second red-green cycle, riding the
first cycle's evidence. The reset keys on arrival at `open`, so `deferred → open`
is covered as well as `met → open`, and it resets to the pre-cycle empty phase
rather than to `red`, which would claim a failing test that arriving at `open`
does not establish (G-0569).

A redundant `open` promote still converges to a no-op and leaves the phase alone:
an AC sitting at `open` with a finished phase is the ordinary state between a
cycle ending and the `met` promote, indistinguishable from one an older binary
left behind, so the verb does not try to repair it.

### Changed — G-0659: the wrap ritual no longer licenses a finding's reasoning into the spec

A defect found at a milestone's wrap review, fixed there, and pinned by the
check that lands with it needs no further record: the check is the record, and
the commit body says why it changed. `aiwfx-wrap-milestone` said exactly that
and then licensed the opposite in the same sentence — offering `## Reviewer
notes` for the reasoning — so the correct default read as the exception and the
spec accumulated a second copy of every finding. The licensing clause is gone
and the default stands alone.

## [0.34.0] — 2026-08-30

### Changed — E-0090: closing an epic is a human's act

Every edge into a terminal epic status — `active → done`, `active → cancelled`,
`proposed → cancelled` — now requires a `human/` actor, joining the activation edge
that was already gated. A non-human actor is refused at the verb, before anything is
written, and `aiwf cancel` consults the same closed set `aiwf promote` does, so both
spellings of a terminal edge are gated alike. Sovereignty here tracks irreversibility
rather than effort: cancelling a *proposed* epic discards a plan that never became
work, but `cancelled` is terminal whichever state it is reached from.

This changes an invocation that used to succeed. `aiwf promote <epic> done` run by an
agent exited 0 before; it is now refused, and the remedy is for a human to run it —
not `--force`, which a non-human actor cannot wield either. One historical commit in
this repo's own log qualified and was ratified.

Closes G-0646. See ADR-0047.

### Added — `aiwf authorize <id> --end`: retire a scope without closing its entity

An authorization scope had one exit: the terminal promote or cancel of the entity
it was opened on. Withdrawing a delegation therefore meant closing the work, and
there was no way to record that a human ended a delegation while the entity kept
living.

`--end` ends one scope and leaves the entity's status alone. `--scope <auth-sha>`
names which, by full SHA or an unambiguous prefix of four or more characters —
the seven `aiwf show <id>` prints are enough. Four is the floor git holds an
abbreviated revision to: a shorter prefix that is unique by accident is not a
name you meant, and an end has no inverse. Omit it and the verb targets the entity's sole
non-ended scope, refusing and listing the candidates when there is more than one:
ending is terminal, so a wrong guess is not recoverable the way a wrong `--pause`
is. `--reason` is required, because an end moves no status and its commit is the
only artefact that records why the delegation was withdrawn.

The commit carries the same `aiwf-scope-ends: <auth-sha>` the automatic end
already writes, so scope replay is unchanged; an operator end stays
distinguishable in history by riding an `aiwf-verb: authorize` commit rather than
a `promote` or `cancel`. Re-ending an already-ended scope converges at exit 0
without a commit; a `--scope` that matches nothing is refused. See ADR-0047.

### Fixed — a paused scope is now ended when its entity closes, instead of stranded

The automatic scope-end at terminal promote or cancel selected scopes in `active`
state only. A scope left `paused` on an entity that then closed stayed paused
permanently: no verb acts on a terminal entity, so nothing could resume it, and
nothing else emitted its `aiwf-scope-ends:` trailer — while the scope FSM has
permitted `paused → ended` all along.

Both ends now cover every non-ended scope. The side effect fires exactly where it
fired before; only which scopes it covers changes, so the single invocation that
behaves differently is a terminal promote or cancel of an entity carrying a paused
scope.

### Changed — the revising rule covers correcting a claim, not only adding or cutting one

The always-on guidance's *"On revising, re-derive before you rewrite"* rule named two
edit shapes: one that adds or restates a claim, which re-opens the sources that claim
cites, and one that cuts, which asks what depended on the removed text. It now names a
third. An edit that **corrects** a false claim first searches the tree for that claim's
distinctive wording, because the copies you can list are the ones already fixed and the
ones that outlive the correction are the ones you had forgotten were written. Recording
a correction as complete is itself a claim which only that search settles; written
without one it marks every surviving copy as handled, so the next reader stops looking.

How to write each fix — delete the false claim and state what is so, rather than adding
a paragraph saying the old claim was wrong — moves here from the state-the-conclusion
rule, which stated it as a separate case a reader could meet without ever learning to
search first. The two halves are one procedure and now read as one.

### Changed — the always-on guidance names when a rule is already pinned

The guidance said an acceptance criterion needs a test that fails when its claim
breaks. It never said when a rule is *already* pinned, so the standing default was to
keep adding inputs — and a rubric that only fires when someone loads it is the wrong
instrument for a default. It now states the rule where the default is set: **a test
pins a rule, not an input** — one test per rule you decided, however many inputs could
exercise it, so nine spellings of a malformed address are one rule and eight guesses.

Test-first is named as no exception, because without that clause the rule reads as
contradicting a milestone's `tdd: required`: a test written before the code states a
decision, not a forecast. Coverage is named as the arbiter, so the distinction is
checkable rather than a matter of taste — an uncovered branch is a rule not yet
pinned; a covered branch reached with a new input is enumeration.

### Changed — G-0650: the wrap-milestone review brief asks whether the implementation could be smaller

The independent reviewer dispatched at `aiwfx-wrap-milestone` step 2 now answers two
further questions about the change's measured shape. **Compression** asks it to write
the largest logic bucket again in half the lines, apply that rewrite, run the gates,
and report what broke — or name the specific constraint that stops it. **Over-guarding**
asks it to name, for each guard the change adds, a caller that can produce the state the
guard catches, and to treat an unreachability annotation as a claim to check rather than
an answer; that question defaults to keeping the guard, the opposite way to compression.
Both trials run in an isolated worktree, never the shared checkout the wrap commit is
staged from. None of the three existing questions reaches an oversized but
non-duplicative unit, so one passed all three.

### Added — G-0647: a milestone records what it closes at start, in a section a command can read

Wrap reconstructed which gaps a milestone claimed to fix by searching the spec's free
prose — at the point of least context, in a form nothing could query. The
milestone-spec template now carries a `## Closes` section, written at start while the
reason for starting is still in front of you, and the wrap rituals read it as their
worklist. Body sections are already parsed into a slug-keyed map, so the list is
reachable via `aiwf show <id> --format json` with no new code.

`aiwfx-wrap-milestone` reads the section first and keeps its prose sweep as the
residue check — for an opportunistic fix no start-time list could anticipate, and for
a spec predating the section; anything the sweep turns up is added to `## Closes` so
the record matches what happened. `aiwfx-wrap-epic`'s gap-closure backstop reads each
child milestone's section the same way, falling back to prose for a milestone that has
none.

List a gap only when the work is expected to resolve it — one it merely touches or
punts belongs under `## Deferrals` — and delete the section when the milestone closes
nothing.

### Added — G-0628: the `aiwf-promote` skill says to close against what the resolver satisfies

The terminal-status notice `aiwf promote` prints looks outward, at the live records
that name the entity being closed. Nothing looked inward, at the body of the record
being closed — so a record carrying both a defect and the open question that defect
raised could close on evidence for one of them and bury the other, with the status
reading terminal and the unanswered half sitting inside a record nobody reopens.

The skill now says to re-read the record's own body before closing, and where the
resolver answers only part of it, to split the remainder into a record of its own
first and close against what actually landed. Guidance only — no verb behaviour
changes.

### Fixed — G-0641: five exec-bit test writes in `internal/policies` route through the ETXTBSY-safe helper

Test-internal only; no user-facing change. Five fixtures wrote an executable
stand-in with a bare `os.WriteFile(…, 0o755)`, which holds a writable descriptor
a concurrent fork can inherit — making the later `execve` fail with `ETXTBSY` and
losing the verdict the test existed to produce. They now use
`testsupport.WriteExecutable`, and `internal/policies` joins the packages held
clean whole-file, so a bare `os.WriteFile` cannot return to a line a future diff
does not touch.

### Fixed — G-0642: `wf-doc-lint` no longer classes a hand-authored `TODO.md` as generated

The skill excluded `TODO.md` from lint scope by listing it beside `ROADMAP.md`,
`STATUS.md` and `WHITEBOARD.md` as a file "regenerated by a project tool", whose
drift is fixed by regenerating the source. A hand-authored ordering file has no
source to regenerate, so a reader matching their own file against the examples
met a rule whose two halves disagreed.

The working-ordering-file case now carries its own clause and its own reason: it
names work deliberately not done yet, and lint would read the not-yet as drift.
The exclusion is unchanged; what a reader learns from it is not.

### Added — G-0518: `body-prose-id/narrow-width` catches an entity body citing a real entity below canonical width

`body-prose-id` canonicalized an id-shaped token before resolving it, so a body
citing `E-19` resolved it to `E-0019` and passed silently — the planning record could name
an entity at a width no aiwf surface emits, and nothing said so. The new
`narrow-width` subcode reports it, naming the id to write.

The rule is **reference-shaped rather than width-shaped**: it fires on a token
that resolves *only* after padding. Narrow read tolerance is permanent — no verb
widens an id in place, so a tree that archived entities before adopting canonical
width holds narrow ids under `<kind>/archive/` forever — and a body citing one is
correct as written, so it stays silent. So does citing that same entity at
canonical width, which is what every aiwf surface prints. A tree whose ids are
uniformly narrow therefore never trips this at all; `entity-id-narrow-width`
already judges those entities directly. Only the parent segment of a composite
carries a width claim. Backticks remain the opt-out here, unlike the doc rules.

Width is judged on the working-tree and trunk tiers only. A citation that
resolves against a sibling branch keeps reporting its `cross-branch-` subcode and
is judged for width once that branch merges — trunk is authoritative where a
sibling branch is provisional, the distinction ADR-0030 and ADR-0041 already draw.

**Warning severity**, taking the sibling `doc-id-width`'s posture and joining
`cross-branch-pending` / `cross-branch-collision` as the third non-blocking
`body-prose-id` subcode. Blocking would cost more here than at the push: unlike
`entity-id-narrow-width`, which reaches verbs only through the
introduced-findings projection, this scans the whole body, so an error would
refuse `edit-body` / `import` / `reallocate` over a **pre-existing** citation the
verb never touched — sharpest on `reallocate`, which rewrites every active body
and is itself remedial work. No strictness knob ships; add one when a consumer
asks to block on it.

Two citations in this repo's own bodies were swept: D-0016 now writes `M-0070`,
and G-0113's illustrative epic reference was reworded to carry no id shape (an
entity body is where real ids belong, so a `<prefix>-NNNN` placeholder there is
`body-prose-id/malformed-shape` rather than a fix).

### Fixed — G-0633: `aiwf reallocate` no longer rewrites citations of a different entity

`entity.IDGrepAlternation` matched any number of leading zeros, so the pattern for
`M-0007` also matched `M-00007`. Both are legal ids — the grammar takes three
digits or more, and the canonical pad is a minimum rather than a maximum — and
they name different milestones. `aiwf reallocate M-0007` rewrote prose citing
`M-00007` to the new id, silently repointing a reference to an entity that had not
moved. The same slack at the other end matched `M-7`, below the kind's floor,
turning a token that names nothing into a live reference.

The same pattern resolves commit trailers, so `aiwf history E-0022` and
`aiwf authorize`'s scope lookup also returned commits belonging to `E-00022`. Those
now answer for the entity asked about.

The alternation is now derived from `entity.Canonicalize`: a token matches exactly
when it canonicalizes onto the same id. Every width from the kind's floor to the
canonical pad still matches, so `git log --grep` still finds pre-migration commit
trailers — measured across every trailer in this repo's history, none of which sits
outside that range.

### Fixed — G-0639: `body-prose-id` now sees a fabricated id with a non-ASCII suffix

`idTokenPattern` matched `[A-Za-z0-9_]` after the kind prefix, so an id-shaped
token whose suffix began outside ASCII never became a candidate: it was never
classified, never judged against the strict form, and produced no finding at any
severity. `aiwf check` reported a clean tree over four such tokens.

The suffix now matches in two alternatives. ASCII input is governed by the
original class, unchanged. A suffix that starts outside ASCII — `G-α`, `M-АБВ` —
is admitted by a second, Unicode alternative.

Two alternatives rather than one Unicode class, because neither shape of a single
class works. Keeping the trailing `\b` rejects exactly what the widening exists to
admit: Go's `\b` is ASCII-only, so it cannot match after a non-ASCII letter and
`M-α` still yields nothing. Dropping the `\b` leaves the class with no right
boundary, so it runs on through whatever follows a real id where a script sets no
space between words, and the resolvable citation in `M-0001の仕様` becomes one
malformed token. Splitting keeps the ASCII boundary and admits the non-ASCII start.

Punctuation suffixes stay out of reach: `M-…` is not matched. It is the
shape-notation for an unallocated id, and `skill-body-id` scans code spans, so a
class admitting `…` fires on the shipped guidance fragment that writes it
deliberately.

### Fixed — `aiwf reallocate` no longer refuses over prose in an archived body

Reallocation rewrites cross-references wherever they sit, archive included, and
its verb-time body scan judged those writes too — so a malformed token already
frozen in an archived body refused the rewrite, naming a file the operator has no
business editing. Archived entities are outside that convention's scope, as they
already are for `aiwf check` (ADR-0004), and the scan now skips them.

## [0.33.0] — 2026-08-26

### Fixed — embedded content no longer ships without a CI run

`go:embed` compiles the ritual, skill, guidance, statusline, hook, recipe and
HTML-template trees into the binary, but the `go` workflow's path filter listed
only Go sources and build manifests. A commit editing embedded content changed
what ships — and could turn the policy suite red, since those tests parse the
same bytes — while no Go workflow ran and the push reported success.
Releases inherited it: a tag could point at a binary no Go workflow had judged.

The filter now covers every embedded tree on both triggers.
`TestGoWorkflowCoversEveryEmbeddedTree` derives the expected set by reading the
`go:embed` directives, so a newly embedded tree fails the suite until the
workflow names it rather than silently escaping CI.

### Changed — the wrap rituals put their own prose in front of a reviewer

`aiwfx-wrap-milestone`'s deciding review now covers the milestone's evidence, not only
its code. The ritual brings `## Work log`, `## Validation` and `## Deferrals` up to date
and commits them with `aiwf edit-body` before dispatching, then names all three in the
reviewer's brief — a section met as part of a diff gets skimmed as source, and these are
claims. The re-review trigger widened to match: a corrective fix re-enters the scoped
confirmation when it touches one of those sections, not only when it touches source or
tests, and a re-entry commits the changed section first so the re-dispatched reviewer's
diff carries it. The ritual now warns that anything added to the spec after that review
goes unread unless something sends it back through, and that the outcome recorded in
`## Reviewer notes` cannot be read by the review it records. The milestone template says
the same of that section, and both name the later reviewer who does read it. The
reviewer role card asks for `## Validation`, `## Deferrals` and `## Reviewer notes`
among its inputs.

`aiwfx-wrap-epic` referenced no reviewer at any step, while authoring the
`## Changelog entry` that its own step 6 copies verbatim into this file. It now takes
a scoped read of `wrap.md` by someone who did not write it, before the
declared-sequence gate, checking the artefact's claims against the tree — that the
milestones listed merged at the SHAs given, that the ids named resolve at the status
claimed, and that the changelog entry describes what a consumer will observe. A
correction made at the copy step goes back through that read.

### Changed — the wrap rituals ask what the closure just invalidated

`wf-patch`, `aiwfx-wrap-milestone` and `aiwfx-wrap-epic` now carry a step at their
closure point: read the notice the promote just printed, open each record it names,
and look for a sentence that depends on the closed entity still being live. A mention
in passing needs nothing; a premise the closure falsified is corrected with
`aiwf edit-body` while whoever closed it still holds why.

Those corrections are mutations nobody approved, and a closure usually sits inside an
already-approved declared sequence. The step separates the two halves rather than
bending either: judge at the closure, where the understanding is, and gate the edits
once the enumerated actions finish, where the approval belongs. A notice needing no
edit is reported as such — an unremarked one cannot be told apart from an unread one.

`aiwf promote`'s own skill now documents the notice, which reaches the closures no
ritual gives a judgment step — `aiwf cancel`, and superseding a decision record.

This is the second of the two layers that ship. A third — a standing `aiwf check`
rule flagging every citation of a closed entity — was measured and rejected
(D-0078): no deterministic rule separates a citation the closure invalidated
from one that reads correctly, and the shape measured fired 2,047 times across
26% of this repo's body-write commits — reports a reader must judge anyway.

### Added — a closure names the live records that cite it

`aiwf promote <id> <terminal-status>` and `aiwf cancel <id>` now print the still-open
records whose bodies mention the entity being closed, with the file and line of each
first mention. Nothing is printed when no live record names it, which is most
closures.

The notice states a fact and stops: it reports that a record names the entity, not
that anything the record says is now wrong. Whether a mention is a premise the
closure falsifies or a past-tense sentence the closure makes *more* accurate is a
reading, and the person closing the entity is the one holding the context to tell
those apart — briefly. The tree has always known who cites whom; what was missing
was surfacing it at the one moment someone can act on it.

Text output only. `--format=json` speaks to a program, which is not the audience for
a prompt to go and re-read some prose.

This is the first of the two layers that close G-0628, and does not close it alone.

### Changed — G-0627: the AC-evidence rule names the observational shape and bans proxies

The rule governing `aiwf promote M-NNNN/AC-N met` assumed every acceptance criterion
claims a standing property of the repository — something that can later break, and so
something a test can watch. Some criteria claim an observation instead: a command was
run against something the test suite cannot reach, and reported what it reported. That
cannot break, so the rule demanded a tripwire on nothing, and its only escape ("restate
the AC so something mechanical can carry it") silently permitted a *proxy* — a
different, checkable claim written in place of the one the criterion made.

The shipped guidance now states the discriminator: a claim re-derivable from artefacts a
test can reach is asserted; one that is not is met by the four-part measurement record —
command, expectation, observation, environment — left where a reader can re-run it. It
also carries the proxy guard, with the question that separates an honest narrowing from a
substitution: *does this assert what the AC claimed, or something else that happens to be
checkable?* A proxy reads as evidence, which makes it worse than no check, and building
one faithfully does not make it the right thing to build.

The surfaces that check compliance asked for a test against every acceptance criterion
unconditionally, which would have failed a criterion following the amended rule. The
start-milestone preflight and readiness check, the wrap-milestone verification step, the
code-review checklist and the builder agent card all now name the observational record as
the alternative, and the code-review checklist treats an assertion that pins a substitute
claim as blocking.

The guidance fragment's per-turn line budget rises from 151 to 158 to fit the rule, rather
than the rule being packed to fit the budget.

Consumer-visible through `.claude/aiwf-guidance.md`, the `aiwf-promote` skill, the
`aiwfx-start-milestone`, `aiwfx-wrap-milestone` and `wf-review-code` rituals, and the
`builder` agent card, all refreshed by `aiwf init` / `aiwf update`.

### Fixed — E-0088: every path-changing verb repairs the links it breaks

- `aiwf move` now repairs the markdown links that point at a milestone it
  reparents, and recomputes that milestone's own relative links against its new
  directory. It previously rewrote nothing at all, so reparenting a linked
  milestone left every reference to it broken.
- `aiwf archive`, `rename` and `retitle` now repair a moved
  entity's *own* outbound relative links, so a file swept into `archive/` keeps
  its links resolving instead of silently pointing one directory too high.
- A link destination whose `?query` or `#fragment` contains `://` is no longer
  mistaken for an external URL and skipped.
- `aiwf move --help` no longer states the opposite of what the verb does.

### Changed — standing guidance: cite a record for what fails if its claim is wrong

The shipped guidance fragment's *Keep the reasoning; derive the facts* rule now
reaches claims another record already holds, not just facts a check, a field or a
git trailer holds. Where another record's claim is load-bearing on what you are
writing, name the record and say what fails in your own text if that claim is wrong,
rather than reproducing the claim or the reasoning behind it. The test is whether a
correction to the cited record would leave the sentence needing an edit: if it
would, the sentence is a copy, and the correction will not reach it.

Consumers pick the rule up on their next `aiwf init` / `aiwf update`. The
fragment's per-turn line budget rises from 146 to 151 to fit it, rather than the
rule being packed to fit the budget.

### Fixed — the retired-verb documentation scan no longer fails on the audit inventories

Internal only; no user-visible change. The scan that keeps `aiwf rewidth` — retired by
ADR-0039 — out of the docs a reader treats as current truth also walks
`docs/initiatives/`, where two dated drift inventories report, and quote, the gap bodies
still citing it. Both now carry a documentary-mention exemption, alongside the sibling
inventory that already had one.

The exemption list gained a guard of its own: an entry naming a file that has gone
missing, or that has been reworded free of the verb's name, now fails rather than
sitting there reading like live coverage. The scan skips any `archive/` directory, which
is where the archival convention eventually moves a realized initiative, so without the
guard such an entry would stop matching anything and say nothing.

The sibling ban on `docs/pocv3` literals gained one exemption by the same reasoning: the
gap filed here against *its* allowlist cannot state its finding without naming the
literal that list exempts.

### Added — G-0616: `aiwf add epic` refuses off trunk

An epic's activating promote must land on trunk (ADR-0010 Tier 1), so an epic
created on a ritual branch could not be activated at all: the promote refused, and
moving to trunk put the entity out of view, because its file existed only on the
branch that created it. `aiwf add epic` now refuses when the current branch
carries a ritual rung — `epic/`, `milestone/` or `patch/` per ADR-0010's grammar,
classified by `branchparse.RungOf`. `--force --reason "..."` is the bypass.

The predicate is the rung rather than inequality with trunk: a repo whose trunk is
`master` while the configured trunk name is the default `main` has every branch
unequal to trunk, so the inequality form would refuse every epic creation there.

Scoped to epics. ADR-0010 Tier 2 sanctions gaps discovered during ritual work
landing on the branch, so a guard across kinds would refuse a documented flow.
Milestones activate on their parent epic's branch rather than trunk, which turns on
whether trunk was merged into that branch — the wrap rituals' reconcile step, not a
creation-time rule. See D-0074.

### Fixed — G-0616: the promote guard reports an entity absent from the expected branch

Where the entity is not present on the branch the activation expects, the refusal
now says so, instead of advising a move that replaces one refusal with a message
about a different problem. It states the fact and prescribes no remedy: which
recovery is correct is unsettled, and the obvious one — merging the branch to trunk
— drags unrelated in-flight work along with it.

### Fixed — G-0621: the promote branch guard no longer suggests a checkout that fails

An activating promote landing on the wrong branch is refused, and the refusal told
the operator to run `git checkout <expected>`. A branch is checked out in one
worktree at a time, and the expected branch is precisely the one a sibling worktree
is sitting on — so under the worktree convention that command fails at exit 128 with
*"already used by worktree at ..."*, leaving a refusal whose remedy also refuses.
The only other route offered was `--force`, a sovereign override rather than a fix
for standing in the wrong directory.

The refusal now asks git where the branch lives. Where a worktree holds it, the
message names that path and says to change directory into it — which moves no branch
and cannot fail that way. Where nothing holds it, the checkout form is correct and is
kept. The same advice replaces the equivalent phrase in the guard's could-not-
determine-the-branch path.

### Fixed — G-0620: wrap rituals no longer pass a worktree path between commands

`wf-patch`, `aiwfx-wrap-epic` and `aiwfx-wrap-milestone` each resolved the worktree
holding their merge target into a shell variable in one step and read it back in
later ones. A shell variable does not survive to the next command where each command
runs in its own shell, so the variable read back was empty — and `git -C ""` does not
fail, it runs against the current worktree. The merge then reported `Already up to
date.` at exit 0 while the target received nothing, and the promote and roadmap
commits landed on the wrong branch, because `--root ""` resolves the same way.

The rituals now change directory into the target's worktree once, guarded by
`${VAR:?…}` so an unresolved target aborts instead of silently staying put, and every
mutating step afterwards asserts its location in the same command as the action and
aborts on mismatch. Working directory is what survives between commands; a path
carried in prose is not.

`aiwfx-wrap-epic` keeps the path form at its fast-forward step, because steps 6 to 8
commit on the epic branch and it must not move there — and its fallback for a target
no worktree holds is now `git fetch <remote> <ref>:<ref>`, which updates the branch
without one. The old fallback told the operator to check the target out in the epic
worktree, which walked them off the branch the next three steps commit on.

### Fixed — G-0619: the wrap rituals now warn about the failure that actually happens

Both wrap rituals told the operator never to leave the resolved-worktree variable
empty, and named a consequence git will not produce: merging a branch into itself,
which prints `Already up to date.` and changes nothing. A warning whose stated danger
is harmless gets discounted.

Each now describes what was measured instead. In `aiwfx-wrap-milestone` the merge is
the silent step — exit 0, epic branch receives nothing — while the commit after it
fails at exit 1 behind `nothing to commit, working tree clean`, a message that reads
like success; the later branch delete fails too, and between them the promote and the
roadmap regen succeed onto the wrong branch, because `--root ""` resolves to the
current worktree. In `aiwfx-wrap-epic` what the fast-forward does turns on whether the
target's upstream has diverged from the epic rather than on the epic's own commits: a
loud abort where it has, silence where it has not, and a silently moved epic branch
only where the epic carries no unique commits.

Both also gain what neither covered — the variable is shell state, so a new shell, an
aborted sequence or a compaction loses it — and the one-line emptiness check that
`wf-patch` already carries.

Run `aiwf update` to pick both up.

### Changed — G-0617: entity templates point at the vocabulary instead of restating it

Every entity template's frontmatter annotated its fields with the kind's closed
vocabulary — the allowed statuses, and which fields were optional. That is the same
data `entity.schemas` declares and `aiwf schema <kind>` prints, maintained by hand in
six more places, with nothing checking the two agreed. Adding a status to a kind would
have left the templates teaching the old set in every consumer repo, with `aiwf check`
clean.

The annotations are gone. Each block now opens with a comment naming where the
vocabulary actually lives: `aiwf schema <kind>` for statuses, optionality and what
each reference accepts, and `aiwf add <kind> --help` for the value set behind a flag.
What is not printed by either — that `acs` is filled by `aiwf add ac` rather than by
hand — stays as instruction.

### Fixed — G-0617: the epic template offered a depends_on field epics do not have

`epic-spec.md` carried `depends_on: []` annotated "optional: prior epic ids". No such
field exists for the kind: `entity.schemas` declares `depends_on` under milestone
alone, `entity.ForwardRefs` walks it only for milestones, the renderers read it only
for milestones, and `aiwf add --depends-on` is documented milestone-only. Measured
against a fixture tree, an epic carrying the field draws no finding — it parses, is
ignored, and is never validated, so an author declaring an epic dependency got
silence rather than an error. The line is gone; no epic in a tree needs migrating,
since nothing ever read it.

### Fixed — G-0615: `wf-patch` no longer tells you to check out the branch it merges into

`wf-patch` ended by switching to mainline, once to fast-forward it and once to run
the merge. Git allows one checkout per branch, so under the in-repo worktree default
mainline is already held by the primary checkout and both steps fail outright — at
the end of the ritual, partway through a sequence the human has already approved.

The whole terminal sequence now resolves the worktree holding mainline once and
drives it by path with `git -C`, the shape G-0609 gave the wrap rituals: the
reconcile and the merge, the tracker closure (via `--root`, so the closure commit
lands on mainline rather than on the patch branch), the branch delete (which removes
the patch worktree first, since git will not delete a branch a worktree still
holds), and the push. A documented fallback covers the case where mainline is
checked out nowhere.

Run `aiwf update` to pick it up.

### Added — G-0614: gap and contract get the prose templates the other four kinds have

`.claude/templates/` shipped rich templates for adr, decision, epic and milestone;
gap and contract had only the bare heading scaffold `aiwf add` writes. For those two
kinds a consumer's assistant had nothing to fill in, and the shipped path that names
a per-kind template resolved to no file.

`gap.md` records a defect and nothing else — what is wrong and **where**, and what
breaks while it stays open. A gap that cannot point at a file, a symbol, or an
observable behaviour is a wish rather than a defect, and belongs in an epic or a
milestone where a plan belongs. The template carries no section for what to do about
it: that decision belongs to whoever reads the gap. `contract.md` covers the registry
record — who is on each end of the schema, and how far it is allowed to move, in the
frozen / additive-only / breaking-allowed-with-migration vocabulary.

The always-on guidance gains the matching rule, so it binds at the moment a gap is
written rather than only when the template is opened.

### Fixed — G-0614: the add skill described a two-step body route the born-complete kinds refuse

`aiwf-add` offered the `aiwf add` → `aiwf edit-body` flow as working "for every kind
today". Gap, adr, decision and contract are born complete: `aiwf add` refuses a create
whose load-bearing sections are empty, so for those four the body has to land in the
create commit via `--body-file`. The skill now says which kinds each route serves, and
notes that a template's own frontmatter is field reference to delete rather than body
content to pass on — `--body-file` refuses content carrying its own frontmatter.

### Fixed — G-0611, G-0612: the release ritual now describes the release this project actually cuts

`aiwfx-release`'s CHANGELOG step told the operator to build a fresh version section
grouped by Added / Changed / Fixed / Removed, and then to move `[Unreleased]`'s
contents into it. Neither half worked. `[Unreleased]` holds one `###` sub-heading per
wrapped epic and patch, which cannot nest inside the `###` category groups the
template offered — the same heading level. And the template's heading carried a `v`
(`## [vX.Y.Z]`) that the tag-push gate never matches, since it strips the `v` from
the tag before searching. A release cut to the ritual would have failed CI after the
tag was already pushed.

The step now describes the release this project cuts: rename `## [Unreleased]` to
`## [X.Y.Z] — <date>`, open a fresh empty one above it, and leave the accumulated
entries exactly as their authors wrote them. That last part is what the per-epic
accumulator made possible — before it, a release did group its own bullets under
category headings, which is the shape the deleted template still showed. The
`deployer` agent card, which paraphrased the same regrouping instruction, matches.

Two cross-artefact checks pin the shapes. One builds a tag from the gate's own
trigger, runs the gate's own derivation and pattern over it, and tests the result
against the heading the ritual templates. The other compares the ritual's worked
example with the entry shape `aiwfx-wrap-epic` templates. Each compares two artefacts,
so either shape moving turns the suite red.

What carries no shape is not pinned: the step's surrounding prose, and the agent
card's one-line paraphrase. Restoring the regrouping instruction in prose while
leaving the example alone keeps the suite green. D-0070 retires the phrase assertion
that would have covered either, so both stay held at review.

### Changed — G-0610: the drafting-history rule names corrections and gives a keep/drop test

The always-on guidance told assistants to state the conclusion rather than the
drafting history, and drew its examples from how a draft evolved and from how code
evolved — naming the correction case in neither. So finding a claim in a body false
and then writing a paragraph about the correction, instead of deleting the claim,
matched no listed example, and an author could hold the rule and breach it. The
bullet now names the correction case and carries the test that decides any
backwards-reaching sentence: would a reader who never saw the earlier version need
it? A keep and a drop example show which side of that line each falls on.

`wf-review-code`'s documentation lens gains the matching item, so retraction
narration in entity bodies and docs is flagged the way it already is in code
comments.

Run `aiwf update` to pick both up.

### Changed — G-0368: an epic's changelog entry is written once, in `wrap.md`

`aiwfx-wrap-epic` composed the `CHANGELOG.md` `[Unreleased]` entry as its own act of
prose at the wrap-artefact step. It pointed the author at `wrap.md`'s milestone, ADR
and gap lists, but not at the `## Summary` they had written minutes earlier — so the
two prose accounts of one epic were written independently, each free to drop a
milestone the other kept.

The wrap artefact now carries a `## Changelog entry` section directly beneath
`## Milestones delivered`, so the milestone list is in front of the author while
they write it, and the wrap-artefact step copies that section verbatim instead of
composing a second one. `## Summary` stays as its internal counterpart: the same
epic for a reader following the planning state, where the changelog entry addresses
one who has never seen the epic spec. `aiwfx-wrap-milestone` remains changelog-free.

### Fixed — G-0609: the wrap rituals no longer require checking out the branch they merge into

`aiwfx-wrap-epic` and `aiwfx-wrap-milestone` told the operator to `git checkout`
the integration target. Git allows one checkout per branch, so under the in-repo
worktree convention the target is already held elsewhere and the documented step
fails outright.

The epic ritual is reordered: the wrap artefact, the CHANGELOG entry, the promote
to `done` and the roadmap regen all commit on the epic branch, and the merge lands
last, so the target receives exactly one commit and is never checked out. That also
removes an ordering trap — merging before the promote left the target with the merge
but not the status flip. The wrap artefact drops its `Merge commit:` field, which is
what forced the sequence onto the target; the SHA is already recoverable from
`aiwf history`.

The milestone ritual keeps its order, since G-0119 requires its promote to follow
the merge, and instead resolves the worktree holding the epic branch and drives it
with `git -C` and `--root`.

### Changed — E-0087: the skill-edit backstop asks who owns an edit, not whether a test names it

Editing a shipped ritual or skill body no longer requires a policy test to
mention its path. The commit must instead carry an `aiwf-entity:` trailer naming
an entity that resolves in the tree — `skill-edit-provenance-backstop`. The old
rule cost something on every edit and was satisfiable by a test that asserted
nothing; the new one costs once and records who the change belongs to.

The tests that rule generated are retired with it. Assertions that a shipped
surface still contains a particular phrase are deleted rather than converted
(D-0070) — 129 test functions and 18 files — and a new `shipped-prose-assertion`
check stops the shape being reached for again across every test package. Two
classes survive: the phrases that drive skill dispatch, and relationship checks
that compare two artefacts rather than reading one.

The check is syntactic and says so: a green suite means the common spellings are
blocked and the retrofit was done by hand, not that no such assertion can exist
(D-0072). Drift beyond that is held at review, which is what D-0070 chose.

`CLAUDE.md` gains the matching doctrine — over a shipped surface the answer to a
substring assertion is to drop it, not to scope it.

### Added — G-0599: a shipped surface that cites a CLAUDE.md section fails the check

`aiwf check` gains `skill-body-claude-md-section`, at error severity, over the
same shipped surfaces `skill-body-id` already walks. A skill may name the
consumer's own `CLAUDE.md`; it may not cite a named section of one, because the
repo whose `CLAUDE.md` carries those sections never ships.

Two shapes fire: the "Per CLAUDE.md" idiom, and the filename followed by a
section marker. A bare mention passes, so naming the consumer's own file as the
place their rules live keeps working. Unlike its sibling the scan applies no
mask — that rule exempts link carriers so an id may ride in a doc-link
destination, but a link here is exactly as unresolvable as prose.

Scope stops at `CLAUDE.md` by measurement. A rule over any repo-local path
would fire on many legitimate references — `ROADMAP.md`, which
consumers hold as render output, consumer tree paths under `work/`, and the
deliberately fictional docs examples in `wf-doc-lint` — needing an allowlist
larger than the defect set. The rule is inert in a consumer repo, where the
authoring tree it scans does not exist.

### Changed — G-0598: shipped skills no longer delegate rules to CLAUDE.md sections

Eleven skills cited named sections of this repo's `CLAUDE.md` — the
working-with-the-user and gate-discipline sections, commit conventions,
subagent worktree isolation, ADR authoring, the provenance model, id-collision
resolution. That file is repo-development guidance and never ships: `aiwf init`
and `aiwf update` materialize the rituals into a consumer's `.claude/` and
maintain one import line, writing nothing else. So the citations resolved in the
authoring repo and dangled everywhere the skills actually run — or worse,
resolved against a section a consumer happened to name the same way,
substituting their prose for the rule the ritual meant. Gate discipline, which
protects every irreversible act the rituals walk an operator through, was among
the delegated rules.

Every site restated its rule inline immediately after the citation, so the
clauses are deleted and no instruction is lost. Two references survive, both
generic and both correct. Two rituals citing a *Provenance model* section were
mis-targeted even here, since that content lives in a design document.

Run `aiwf update` to pick the skills up.

### Added — G-0597: an option offered in a decision is a claim

The always-on guidance held that a decision is presented as context, options
with pros and cons, an argued lean and a numbered pick-list, written in plain
language — and said nothing about whether the options are real. The measurement
rule carried the verification burden but bound claims written into prose, so
nothing made an option one. Options could be assembled from a summary or from an
entity's own unverified body prose, arrive in exactly the prescribed shape, and
be dead on arrival — discovered only after the human had chosen one.

The numbered list now holds only paths whose load-bearing premise has been
checked, and the lean falls among them. An unchecked candidate sits outside the
list, named with the command that would settle it and roughly what that command
costs, so the human decides whether the check is worth paying for rather than
meeting the cost after the choice. A candidate ruled out stays visible with its
disqualifying evidence, since a silent drop cannot be told from a path never
considered. No option is lifted from an entity's own body or a summary without
being checked — that prose may be the stale claim under review.

The per-turn guidance line budget rises from 120 to 131 to fit the rule, per the
budget guard's own rule that the ceiling moves rather than the rule being
compressed to fit it. Run `aiwf update` to pick the guidance up.

### Added — nothing is settled except by measurement

The always-on guidance carries a rule for what makes a claim true. A claim is
settled true only where four things sit together: the command, the result you
expected, the output you observed, and the environment it ran in. Reading a
record does not settle a claim, and neither does citing one that says so, nor
your own confidence. An unsettled claim is written as unsettled — the command
you would have run, and a blank where the answer goes.

The blank is the point. A later reader can close it; a guess phrased like a
measurement is worse than one, because nothing marks it for checking.

This generalises to every claim the bar that `aiwf promote <id>/AC-<n> met`
already sets for one acceptance criterion. The per-turn guidance line budget
rises from 112 to 120 to fit the rule, per the budget guard's own rule that the
ceiling moves rather than the rule being compressed to fit it.

Nothing enforces it — it is advice on the surface loaded every turn, and it says
so in its own text. D-0069 records where it came from: a dispatched prose-review
method was dropped after four runs of it against one document returned 29
readings and settled 1, and this rule is the part that survived.

### Changed — G-0593: an attribution is written by extraction, not by assertion

The always-on guidance's revision rule gains the case re-opening does not cover.
Writing that a record settles something now means locating the exact sentence
that carries it; where no such sentence exists the claim is wrong rather than
merely unsupported. Re-opening a source confirms a claim's direction and leaves
its scope unchecked, which is how a record gets cited for more than it says.

Both spec templates carry the matching authoring-moment rule — name the record
and what it settles for this work, do not restate what it argues.

`wf-review-code` §7 gains the review-moment check: every attribution in a diff
is opened against its source and reported as supported, with the sentence, or
unsupported. That is the step that catches this class; the writing-moment rules
alone did not.

The per-turn guidance line budget rises to fit the rule rather than the rule
being compressed to fit it. Run `aiwf update` to pick the guidance, templates
and skills up.

### Changed — G-0592: the spec templates say what a spec is for

`epic-spec.md` and `milestone-spec.md` now open with a genre instruction of the
kind `adr.md` already carried: a spec states what will be built and what is
excluded, and the reasoning behind a choice — a rejected alternative, why an
approach fails — lives in an ADR or a decision record, referenced from the spec
by id rather than reproduced.

Both `## Context` prompts drop their request for justification (*"Why is this
work needed now?"*, *"Why now?"*) and ask instead what changed to make the work
possible now. The matching `**Context**` bullets in the `aiwfx-plan-epic` and
`aiwfx-plan-milestones` skills — the step that walks an author through filling
the template — are reworded to match, so the two surfaces do not disagree at the
moment the spec is written.

Run `aiwf update` to pick the templates and skills up. Entities already written
are unaffected — templates are read at authoring time only.

### Added — a revision discipline in the shipped guidance

The always-on guidance carries three checks for revising text. An edit that adds
or restates a claim re-opens the sources that claim cites, then re-reads the rest
of the document for what the claim now contradicts. An edit that cuts asks what
depended on the removed text. All three failures are silent: a claim rewritten
from memory drifts while still reading fluently, a new claim can satisfy one rule
and break another elsewhere in the same file, and a cut leaves a conclusion
standing with its support gone.

Nothing enforces it. It is advice, on the surface loaded every turn, and the rule
says so in its own text. G-0526 tracks the general class of source-discipline
rules that ship as prose with no seam behind them.

### Changed — the import manifest specification moves to the archival tier

`docs/migration/` moves to `docs/archive/migration/`, and CLAUDE.md's
documentation hierarchy lists it as Archival rather than Normative. The
`aiwf import` verb still ships and its documented manifest example still
validates, but no project remains to import, so the specification is no longer
kept in lockstep with the code — which is the only property the Normative tier
asserts. A reader can now tell that from the path alone. Whether the verb itself
retires is tracked separately as G-0588.

### Changed — the specification-quality thread names its one real neighbor

Nothing user-facing changed. `docs/initiatives/quality-signal-and-cadence.md`'s
Q6 finding claimed its question overlapped `tdd-cycle-subagent-boundaries.md` and
E-0019, and told a reader to reconcile three captures before promoting any of
them. Measured against those two artifacts, neither judges what an acceptance
criterion says: the first targets the discipline around a criterion, which the
same finding already sets aside, and the second is execution topology that reads
AC prose only to schedule it. The finding now states the reconciled result and
names G-0583 as the capture that carries the question forward.

### Changed — G-0479, G-0541: the shipped templates and the surfaces naming them agree with the scaffold

The prose templates `aiwf update` materializes into `.claude/templates/` drifted from
the sections the kernel actually scaffolds and validates. The epic template nested its
out-of-scope heading one level below the flat `## Out of scope` that the check, the
`aiwf add` scaffold, and the JSON body map all name, so an epic drafted by following
the ritual carried no `out_of_scope` key in `aiwf show --format=json`. The epic and
milestone templates mandated a title H1 that the scaffold never writes. Seven headings
carried an `(optional)` marker that became part of the section name, so a kept section
produced a JSON key with the marker folded into it. The templates now match the
scaffold, and the H1 is marked optional where it is genuinely a choice.

Four surfaces — the always-on guidance fragment, the builder and planner role-agent
cards, and the `aiwf add` skill — told a reader to fill an entity body from
`.claude/templates/<kind>.md`. Substituted, that path resolved for no kind: the
templates are named for what they are rather than for their kind, and the two whose
names came closest open with their own frontmatter, which `aiwf add --body-file`
refuses. The suggested remedy compounded it, since no version of `aiwf update` was
going to produce the missing files. Each surface now names the kind's template where
one ships and `aiwf template <kind>`, which covers every kind, where none does.

A policy test derives both sides of that claim — cited paths by walking the shipped
roots, resolvable names from what materialization writes — so a surface naming a
template that never arrives fails, without a list for anyone to maintain.

### Changed — G-0482: one table owns the per-kind body sections, and `Approach` leaves the milestone set

The sections each entity kind carries were stated by two independent Go literals
plus prose in the root help banner and two shipped skills. They disagreed: for
milestone the check named `Goal`, `Approach`, `Acceptance criteria` while the
scaffold wrote `Goal`, `Acceptance criteria`. Nothing reported the disagreement,
because `entity-body-empty` fires only on a section that is present and empty and
skips one that is absent.

`entity.RequiredSections` is now the single definition. `aiwf add`'s scaffold
renders from it, the `entity-body-empty` rule reads it, and tests check the help
banner and the `aiwf-add` / `aiwf-show` skill tables against it.

`Approach` is retired from the milestone set. `aiwf add milestone` and
`aiwf template milestone` now scaffold `## Goal` and `## Acceptance criteria`. An
existing body that carries `## Approach` is unaffected and produces no finding —
the rule looks up the names the set holds and never enumerates the rest. The
`aiwf-show` skill's gap row is also corrected to `what_s_missing`, the slug the
kernel actually derives; `whats_missing` matched no envelope key.

Membership remains unenforced on every path — a body that omits a required section
is reported by nothing. That is unchanged by this work and tracked as G-0571.

### Fixed — G-0567, G-0573: every surface applies the same aiwf.yaml severity policy

The four `aiwf.yaml` knobs that raise a finding to error severity — `tdd.strict`,
`areas.required`, `docs.strict`, `archive.sweep_threshold` — were composed
independently at each of the seven places findings are produced. `aiwf check`
applied all four, `aiwf check --fast` two, and `aiwf status`, `aiwf show`,
`aiwf render`, `aiwf doctor` and the verb-time projection guard none. Nothing
held them in any relation to each other.

Consumers saw surfaces contradict the gate they exist to predict. With
`areas.required: true` and an entity carrying an undeclared area, `aiwf check`
reported an error and exited 1 while `aiwf check --fast` reported a warning and
exited 0. With `tdd.strict: true`, `aiwf show` reported at warning severity the
same findings `aiwf check` reported as errors, and `aiwf status` reported a
clean tree the pre-push hook blocks. On the write side, `aiwf import` accepted a
milestone declaring no `tdd:` policy and committed it, and only the next
`aiwf check` refused the push.

All seven now apply one shared policy, so a knob reaches every surface that runs
the rule it escalates. That qualifier is the honest one: `docs.strict` and
`areas.required` cover rules only the full `aiwf check` runs (plus `area-unknown`
on `--fast`), so on the read surfaces those passes are inert rather than
omitted — which is what lets the lighter surfaces share one seam without
becoming stricter, or more permissive, than the gate.

Three behaviours worth naming. Verbs now refuse to commit a state an escalated
knob makes an error, instead of reporting success and leaving the push blocked.
The `archive-sweep-pending` aggregate is deliberately excluded from the
verb-time projection guard: its message names the pending count, so any verb
that changes that count re-keys the finding, and on a tree already past its
ceiling each subsequent terminal promote would be blamed for the breach. That
ceiling remains `aiwf check`'s to enforce, which sees the condition whichever
verb preceded it.

And `aiwf status` now shows its tree-health sweep line at any severity: the
threshold decides whether the sweep blocks the push, not whether the reader is
told it is due. Escalation otherwise moves a finding out of the warnings stream
by definition, and `aiwf status` has always summarised errors behind a count and
a pointer to `aiwf check` — so on the status surfaces a raised finding now shows
in the error count rather than in the warning detail list.

### Changed — G-0556: a cross-branch reference is classified by whether its branch is published

A reference to an id that lives on another branch was non-blocking whichever
branch that was. Two situations were being treated as one: an id on a
remote-tracking ref is published, so anyone who fetches resolves the reference;
an id on a local branch alone exists on a single working copy, and no clone,
teammate, or CI checkout can reach it. `aiwf check` passed the second case as a
warning while CI, seeing only what was pushed, failed on the identical bytes.

`refs-resolve` and `body-prose-id` now split it. A hit carried by any
remote-tracking ref stays `cross-branch-pending` at warning severity, unchanged.
A hit carried by local branch refs alone is the new `cross-branch-local-only`
subcode at **error** severity, so it blocks at the push — the boundary where the
tree stops being local. Resolvable at no tier is still `unresolved`.

The remedy the error names is to push the branch carrying the id. Classification
is recomputed from live refs on every run, so publishing that branch
de-escalates the finding and deleting the remote branch re-escalates it, with
nothing cached in between.

A repository with no remote-tracking ref has nowhere to push, so it has no push
boundary for the error to guard and no way to act on it. There the reference
stays `cross-branch-pending` — the same line `aiwf check` already draws when it
skips the trunk read in a repository with no remote.

The push is the only boundary it blocks. Authoring stays open: `aiwf add`,
`edit-body`, `import` and `reallocate` do not refuse a write for any
cross-branch classification, because which refs carry a target is a fact about
the repository rather than a defect in the bytes being written — and the author
cannot answer it by editing them. A malformed or genuinely unallocated id is
still refused at verb time exactly as before.

This can block a push that previously succeeded, in exactly the case where the
tree references an id nobody else can see. See
[ADR-0041](docs/adr/ADR-0041-classify-a-cross-branch-reference-by-whether-its-branch-is-published.md).

### Fixed — the read paths no longer raise an error the full check does not (G-0558)

`aiwf check --fast`, `aiwf status`, `aiwf show`, and `aiwf render` load the planning tree without the cross-branch ref scan, to stay fast. Each then reported a reference resolving to no local entity as `refs-resolve/unresolved` or `body-prose-id/unresolved` — a blocking error. That verdict claims the id exists at no tier: not the working tree, not trunk, not any local or remote-tracking ref. A load that skipped the scan has evidence for the working tree alone, and an empty hit set cannot distinguish *looked everywhere and found nothing* from *never looked*.

The result was local surfaces rendering opposite verdicts on the same bytes, with the cheap ones stricter than the authoritative one. On this repo's own tree: full `aiwf check` reported 0 errors, `--fast` and `status` reported 2. `status` then closed its Health line by directing the reader to `aiwf check` — the one surface that would tell them nothing was wrong.

Those four surfaces now report `unresolved-unverified` instead: a non-blocking warning that states what was actually established (the id is absent *here*) and names the surface that can settle it. `body-prose-id/unresolved-milestone` is downgraded on the same reasoning, since that rule consults the trunk tier before deciding a composite id's parent is unallocated. Two neighbours are deliberately left alone: `unresolved-ac`, which fires only once the parent entity is in hand and asserts something about the AC list in that file; and `refs-resolve/unresolved-milestone`, which resolves the parent against the working tree alone, so every surface already agrees on it.

`aiwf check --fast` consequently exits 0 where it used to exit 1 for this class; a caller wanting the authoritative answer should run the full check, which is also what the pre-push hook runs.

The downgrade is a presentation pass a reporting surface applies to its own findings, not a change to the resolution rules. The rules are shared with the verb layer, where an error-severity `unresolved` is what suppresses a mutation's plan — softening them there would let a verb commit a reference that resolves nowhere. A surface that only prints may decline to make a claim it cannot support; a surface that acts on the claim has to build the evidence instead.

`aiwf check --shape-only`, and with it the pre-commit hook, was never affected: it runs the tree-discipline rules only and raises no reference findings at all.
### Added — `aiwf acknowledge illegal` now clears provenance findings

`provenance-force-non-human` and its siblings fire on commit history, so they
also fire on commits no verb produced — imported history, commits predating the
verb-time guard, hand-composed trailer sets. Until now nothing cleared them:
these rules never consulted the set of acknowledged commits, so the only
remaining exits were rewriting the commit or leaving the push blocked.

`aiwf acknowledge illegal <sha> --reason "<why>"` now clears the provenance
findings against the named commit. It is human-only, records the reason in a
separate commit, and leaves the acknowledged commit byte-identical — same
author, same trailers, same SHA.

The exemption covers every provenance rule against that commit rather than a
chosen subset, matching how the acknowledgment already works for the rules
outside this family. Clearing only some would leave the push blocked by a second
rule restating the first: a forced act by an authorized agent raises both
`provenance-force-non-human` and a `provenance-trailer-incoherent` whose message
is "force is human-only".

Two provenance-prefixed findings are outside that set and unchanged.
`provenance-untrailered-entity-commit` still needs `--for-entity <id>`, because
its findings are per-(commit, entity) pairs and the verb checks that binding
against the commit's own diff before recording it.
`provenance-untrailered-scope-undefined` reports that the audit range could not
be determined — a property of how you invoked `aiwf check`, not of any commit —
so it is answered by configuring an upstream or passing `--since`, not by an
acknowledgment.

If you are silencing a finding you did not intend to silence, the scope to check
is the commit, not the rule — a reason written about one finding retires the
commit's others too, and nothing on any other commit.

### Changed — `--force` by a non-human actor is now refused when the verb runs

A forced act by an `ai/...` or `bot/...` actor used to succeed at the verb and
commit, then fail the pre-push check with no verb able to clear the resulting
commit. It is now refused before anything is written: the verb exits non-zero,
`HEAD` is unchanged, and the message names `--force` rather than the trailers
behind it.

Automation that was forcing as a non-human actor was already blocked at push, so
no working pipeline changes behavior — but a pipeline that treated the verb's
exit code as success and the push as a separate concern now fails a step
earlier.

A provenance-coherence refusal now exits `1` wherever it is raised — the same
exit `aiwf check` uses for the same violation once it has landed — and carries a
machine-routable `error.code` under `--format=json` where it previously carried
none. That is new at the commit seam described above, and a move from `2` for
the coherence refusals `aiwf authorize` and the `--audit-only` paths already
raised.

The rule is keyed on the `aiwf-force:` trailer rather than on the `--force`
flag, and the two are not the same. `aiwf add --force` bypasses the
born-complete body gate and is inert on kinds that have none, so it records no
sovereign act and is accepted from any actor — an invocation that overrides
nothing has nothing to refuse. That is why the check lives where the assembled
trailers are visible rather than where the flag is parsed.

The `--force` help on `aiwf promote`, `cancel`, `add` and `authorize` now says
the flag is sovereign and names what it does not relax. Where a finding's hint
offers `--force` as the remedy, it now says the same — that the override
reaches only the precondition that finding names, not the finding itself, and
that every other check still runs.
### Fixed — G-0559: `aiwf schema` advertises the id width the allocator actually emits

`aiwf schema` published the per-kind widths ADR-0008 replaced — `E-NN`, `M-NNN`, `G-NNN`, `D-NNN`, `C-NNN` — in both its text output and the `id_format` field of its JSON. The same strings reached the `frontmatter-shape` finding, so an id below the digit floor was answered with `does not match E-NN format`: advice that, if followed, lands on a width `entity-id-narrow-width` reports at error severity. All six now read at canonical width. Consumers parsing `id_format` see a changed value.

The shape is no longer stored per kind. `entity.IDFormat` derives it from the kind's prefix and `CanonicalPad`, the two facts `AllocateID` already formats with, so what the kernel advertises and what it emits cannot drift apart — the table can no longer carry a stale copy. Parser tolerance is untouched: narrower legacy widths still validate on input, which is what keeps references into entities archived before the width convention resolving.

Two checks pin it. `TestIDFormat_MatchesAllocatedIDShape` measures the advertised shape against a real allocation rather than recomputing it, so the two sides stay independent. `TestPolicy_NarrowIDPlaceholderLiteralsAllowlisted` bans a Go string literal that *is* a below-canonical id placeholder, the sibling of the existing sweep for real ids at legacy width — the axis that let this survive, since the numeric sweep's grammar never matched a placeholder. Its scope is the whole-literal form; a narrow placeholder inside comment prose describing composite-id syntax is descriptive text, not an advertised contract.

### Fixed — G-0557: a git hook `aiwf init` cannot read is refused, not overwritten

`aiwf init` and `aiwf update` install four git hooks, and three of them replaced a pre-existing hook they could not read, reporting the result as a successful create. The operator's script was overwritten in place with aiwf's own, no `.local` sibling was written, no conflict was reported, and the step ledger showed `created` at exit 0.

The G45 auto-migration that moves a pre-existing hook aside can only run once the file's content is known. The pre-commit, commit-msg, and post-commit installers each derived two booleans from the read, and both went false on any read fault — so the migration was skipped and control fell through to the write, where `os.Rename` replaces an unreadable file whenever the containing directory is writable. An unreadable hook is ordinary: a restrictive umask, a file owned by another account in a shared checkout, or a permissions change made after the hook was written each produce one.

All four installers now refuse a hook they cannot read, wrapping the underlying error with the hook's name — the contract `pre-push` already had. The refusal covers `--dry-run`, so a preview no longer reports a create it could not perform. It aborts the install at the point of refusal, so hooks earlier in the sequence are installed and later ones are not; fix the file's permissions and re-run, which refreshes what is already there.

`post-commit` reached this refusal on its regeneration-opt-out route and not on its install route. The check now sits ahead of both, and the opt-out route's own read-fault arm is gone with it.

### Fixed — G-0438: flake-hunt runs one package per runner, so its red means a regression

Internal only; no user-visible change to `aiwf` itself.

`flake-hunt` is the workflow whose green says a tag is safe to push, and as a whole-module `go test -race -count=10 ./...` sweep on one runner it could not say that. A v0.28.0 release cut burned an investigation cycle establishing that its four red packages were not a code defect. What separates the causes is a later measurement on four cores: co-tenancy, not machine size, is what fails this repo's subprocess-bearing packages — run alone they pass every repeat, and sharing cores with a broad sweep they report scheduling delay as a defect.

The sweep now fans out over a matrix derived from `go list`, one package per runner, `-count=10` unchanged. A new package joins with no edit to the workflow. `fail-fast: false` keeps one red package from cancelling the rest, since which packages flake is the result the run exists to report.

`-timeout` goes to `45m` under a `60m` job cap. It was already per test binary, and a package always got its own — the raise is headroom, not a correction: on four cores with a warm cache the heaviest package's ten repeats measured around 20 minutes against the previous `30m`, and a runner building cold has less room than that. The job cap sits above the Go timeout so the panic and its goroutine dump land before the runner is killed.

What the fan-out gives up is cross-package interference — two packages contending over the repo lock, `$HOME`, or fd limits only surfaces when they run concurrently. That is the class being reclassified as noise here, and `go.yml` still sweeps `./...` once per push.

`internal/policies/flake_hunt_package_isolation.go` pins the shape by banning a `...` pattern anywhere in the workflow but the `go list` enumerator, which covers the test invocation and a hand-written matrix alike. It scans logical lines, so a wildcard on a backslash continuation counts, and the enumerator's exemption ends on a line that also runs `go test`. A matrix sourced from outside the file is beyond a single-file scan.

### Changed — G-0547: the `aiwf-check` skill's findings tables answer what a code means, and the tool answers what to do about it

The skill's four findings tables carried a `Typical fix` column — a second copy of the hint `aiwf check` already prints beside every finding it emits. The copy was the weaker of the two and had drifted: it told operators to resolve a case collision with `git mv` where the hint says `aiwf rename`, to fix an empty AC title by hand where the hint names `aiwf retitle`, and to find a validator's install instructions in the recipe where the hint names `aiwf contract recipe install`. Nothing derived one from the other, so nothing caught any of it.

The column is gone, and with it the `Fix:` clauses that carried the same guidance inline in the warnings table. All four tables are now `Code | Meaning`. Remediation has one home — `hintTable`, where two existing checks already require every emitted code to have a hint and every hint to name its command. Guidance that lived only in the column moved there rather than being dropped: the partial-clone recovery for `fsm-history-consistent/history-walk-error` now names `git fetch --refetch --no-filter`. Clauses that were describing the rule rather than fixing it moved into the meaning cell, so `refs-resolve/wrong-kind` still says a milestone's `parent` must be an epic, and `milestone-tdd-undeclared` still says `tdd.strict` escalates it. This trims about 11KB from the largest surface `aiwf init` materializes into a consumer repo.

Default `aiwf check` output collapses warnings into one line per code, which drops their hints. Runs that collapse a warning now close with a pointer to `aiwf check --verbose`, where each warning's location and hint are reachable. Errors are unaffected — they already print per instance, hint included.

### Fixed — G-0542: the `aiwf-check` skill's finding tables now match the severities the rules emit

Which table a finding code sits in is how you answer "will this block my push?", and a run of rows disagreed with the rule they described. Errors filed under warnings: `area-required`, `provenance-untrailered-entity-commit` and its `squash-merge` subcode, and the `illegal-transition`, `forced-untrailered` and `history-walk-error` subcodes of `fsm-history-consistent`. Warnings filed under errors: the three `acs-body-coherence` subcodes, `milestone-done-zero-acs`, and `milestone-draft-incomplete-acs`. Each is now filed where its severity says.

A further set of rules has no fixed severity to file under at all: each emits error in some runs and warning in others, decided by an `aiwf.yaml` knob, by the milestone's own `tdd:` policy, by whether a commit descends from the hook-install SHA, or by which subcode fired. They move to a new **Findings (conditional severity)** table whose rows say which way, so neither fixed table makes a promise it cannot keep for every consumer. This covers both ways aiwf escalates — a rule that picks its severity where the finding is built (`unexpected-tree-file`, `acs-tdd-audit`, `trailer-verb-unknown`, `body-prose-id`, `entity-body-empty`) and one that emits a warning which a later strictness pass rewrites (`doc-id-width`, `doc-id-slug`, `milestone-tdd-undeclared`, `archive-sweep-pending`, and the six `area-*` findings `areas.required` escalates). A consumer cannot tell those two apart, so the table no longer does either.

Two rows were saying something false about their own severity. `entity-body-empty` claimed a blanket warning default; it is an **error unconditionally** for gap, ADR, decision and contract, which are live from their create commit, and a warning only for epic and milestone. `terminal-entity-not-archived` claimed `archive.sweep_threshold` escalates it; the knob escalates only the aggregate `archive-sweep-pending`, so a backlog past the threshold blocks once rather than once per entity.

Placement is now mechanically pinned for every row whose emission the checker can read statically, rather than for a single hardcoded code. Both halves of the contract are derived: the expected severity from the rule's own `Severity:` field plus any strictness pass that rewrites it, and the severity a section claims from its own heading text — so neither side can drift from what it describes. A renamed heading fires rather than silently unclassifying the rows beneath it, and one code documented under two tables that disagree fires as the self-contradiction it is.

The scan also now reaches the contract packages, whose findings `aiwf check` surfaces as part of its own run rather than leaving to `aiwf contract verify`. That exposed one more mismatch: `contract-config/no-binding` is advisory, unlike its blocking siblings, and was filed under errors.
### Fixed — G-0462: the golangci-lint firing harness no longer fails when another linter is running

Internal only; no user-visible change to `aiwf` itself.

`TestGolangciConfigRulesFire` proves each guarded golangci-lint config rule
actually fires by running a real `golangci-lint` against a fixture. It inherited
the ambient environment, so it competed for golangci-lint's start-up lock at
`$TMPDIR/golangci-lint.lock` with any other instance on the machine — another
worktree's `make lint`, a pre-push hook, an editor integration. The loser exits
with `parallel golangci-lint is running` and no findings at all, which the
harness reported as the rule being *dormant, disabled, or dropped from the
enable list* — accusing the lint configuration of precisely the defect the
harness exists to detect.

The harness now passes `--allow-parallel-runners`, which is what stops it
blocking, and scopes `GOLANGCI_LINT_CACHE` to a per-subtest directory so each
run is hermetic. If a refusal ever reaches a reader anyway, it is now reported
as a refusal — naming the lock, and stating that the run ended before the config
was applied and so is no evidence about any rule.

Note for anyone reaching for the same fix elsewhere: the lock is keyed to the
temp directory, **not** to the lint cache, so scoping `GOLANGCI_LINT_CACHE`
alone does not avoid it.

### Fixed — G-0462: the `gocritic` row of that same harness was never able to fail

Found while fixing the above. Each harness row asserts that a substring appears
in golangci-lint's output, and golangci-lint echoes the fixture's path — which
`t.TempDir()` derives from the subtest name. The `gocritic-filepathJoin` row
asserted only `filepathJoin`, so it was matched by the directory the test was
running in. Removing `gocritic` from the enabled linters entirely left the row
passing: the guard against a dormant rule was itself dormant. The same mechanism
partly hollowed the `forbidigo-panic` row, whose `panic` element was likewise
satisfied by its own path.

Assertions now run against the message half of each finding line, with the
echoed path stripped, so a row can only pass on something a linter actually
reported.

### Fixed — G-0532: `entity-id-narrow-width` now reads the frontmatter id, not just the filename

An entity carries its id twice — in its filename and in its frontmatter `id:` —
and `aiwf check` tested only the filename for canonical width. An active entity
whose `id:` was narrower than its own canonical-width filename produced no
finding of any code: it loaded, `aiwf list` showed it, and `aiwf check` exited
0. Neither of the other two candidates caught it. `id-path-consistent`
canonicalizes both sides before comparing, so a width-only divergence reads as a
match to it; `frontmatter-shape` validates against the kind's minimum digit
count, which admits narrow ids permanently.

Both axes are now in scope, and each is judged independently — a filename below
the kind's minimum digit count no longer masks a narrow `id:` sitting under it.
An entity narrow on either axis fires `entity-id-narrow-width` at error
severity, and one narrow on both still fires exactly once — the count stays per
entity, not per axis. The message names
whichever axis diverges and quotes only the narrow spelling, so it never prints
a canonical id and calls it narrow. An `id:` below the kind's minimum digit
count is malformed rather than narrow and remains `frontmatter-shape`'s to
report, mirroring the filename axis.

If your tree carries such an entity, `aiwf check` will now report it where it
previously passed. The fix is unchanged: undo the hand-edit or file move that
produced the narrow id — no verb widens an id in place.

### Changed — installed hooks and hook-collision messages no longer cite aiwf's own gap ids

The four hook scripts `aiwf init` writes into your repo — `pre-push`,
`pre-commit`, `commit-msg`, `post-commit` — carried aiwf-internal gap ids in
their shell comments, and the hook-chain-collision message printed by
`aiwf init`, `aiwf update`, and `aiwf worktree add` named one too. Those ids
identify entities in aiwf's own planning tree; they resolve to nothing in your
repo and go stale as the entities behind them change status. The comments now
state what the hook does without them. Running `aiwf update` rewrites the
installed hooks with the new text; behavior is unchanged.

### Fixed — G-0535: the repo-lock policy examines dispatchers again

No user-visible behavior change. `PolicyApplyCallersAcquireLock` asserts that a
verb dispatcher reaching `verb.Apply` takes the repo lock first, and it scoped
its walk to `cmd/aiwf/`, which has held only `main.go` since the per-verb
dispatchers moved to `internal/cli/<verb>/`. It examined nothing.

The obligation it polices was never affected: the repo lock is taken at the
dispatcher layer and at no other — `internal/verb` never acquires it. Only the
scan lost sight of the dispatchers. It now walks `internal/cli/`, excluding the
`cliutil` helper layer by path, since those helpers run inside a dispatcher that
already holds the lock and requiring them to re-take it would assert the
opposite of what the lock is for.

Dispatchers are selected by package rather than by name. The old scan also
filtered on a `run` name prefix, which is case-sensitive: it matched a subverb's
`run<Sub>` and silently dropped every verb's `Run`, which is most of them. A
live-tree test now fails if the prefix stops containing dispatchers, and fails
separately if either naming shape goes unexamined; a second test pins the helper
exclusion.

The other three policies named in G-0535 are untouched and it stays open — their
subjects need re-deciding rather than re-pointing.

### Fixed — G-0475: a commit that renames an entity and changes its status is checked

`aiwf check` now sees a status change that lands in the same commit as a rename
of the entity's file. It previously looked for the parent's copy at the file's
new path, where nothing is yet, and dropped the comparison — so a status change
riding a rename went unexamined, at exit `0`, while the same edit committed on
its own was reported. The prior status now comes from the diff record's
pre-image blob, which is the file as the parent holds it.

Nothing changes for a repo whose history has no such commit. Where one exists,
every `fsm-history-consistent` verdict applies to it as to any other commit —
`illegal-transition` and `forced-untrailered` are errors and block a push until
acknowledged with `aiwf acknowledge illegal <sha>`; `manual-edit` is a warning.

Git pairs a delete with an add by content similarity, not by identity, so
retiring one entity and creating another in a single commit can look like a
rename. `aiwf check` now reads such a pair only when the retired file's
frontmatter id names the same entity — directly, or through `prior_ids` for a
renumbering. That also clears a report it used to make: a mis-paired commit
took the retired entity's path for the surviving one's former home, and every
older status change along that path was reported against the survivor.

### Fixed — G-0327: unreadable history is reported instead of skipped

When `aiwf check` walks history and cannot read a file it needs, it now reports
`fsm-history-consistent/history-walk-error` naming the entity and commit, rather
than passing over that point in the history in silence. That happens on a
damaged object store, and on a partial clone that will not fetch the file —
lazy fetching turned off, or the remote it would fetch from no longer
configured. A partial clone that still fetches is unaffected, because git
retrieves the file to answer the read; so is an ordinary full clone, where
every file the walk names is already present.

### Fixed — verb groups report a usage error instead of success

`aiwf acknowledge`, `aiwf contract`, `aiwf contract recipe`, `aiwf milestone`,
and `aiwf worktree` now exit `2` when handed a subverb they do not have, and
when handed no subverb at all. They still print the group's help either way, so
the route to the available subverbs is unchanged; only the exit code moves. This
matches what `aiwf`, `aiwf add`, and `aiwf render` already report for the same
incomplete invocation, and means a script or agent branching on the exit code no
longer reads a typo as a completed operation.

### Fixed — G-0476, G-0484, G-0470: three internal gates that inspected less than they claimed

No user-visible behavior change. All three are repo-development gates that ran
green while examining the wrong files, or none.

The sovereign-dispatcher policy scoped its walk to `cmd/aiwf/`, which has held
only `main.go` since the per-verb dispatchers moved to `internal/cli/<verb>/`, so
it examined nothing and could not fire. It now scans `internal/cli/`, and a test
asserts against the live tree that the scanned prefix still holds dispatchers and
that each declared trigger matches one — a relocation can no longer empty the
scope unnoticed. Rescoping surfaced that the policy's guard predicate is
satisfied by a flag-help string rather than by a guard in code, which is filed
separately as G-0534; this change does not restore that assertion.

The finding-code discoverability policy read the help banner from
`cmd/aiwf/main.go`, where `printHelp` no longer lives, so it searched three of
the four channels its own error message names — a code documented only in
`aiwf --help` would be reported as documented nowhere. It now reads
`internal/cli/root.go`. Two tests hold it there: one asserts against the live
tree that the path read is the file declaring `printHelp`, so relocating the
banner fails rather than silently dropping the channel; the other asserts the
channel is read at all. The same fix reaches `PolicyConfigFieldsAreDiscoverable`,
which shares the haystack.

`.golangci.yml` did not declare the `testpins` build tag, leaving those sources
outside `make lint`, the pre-push hook, and the `lint` CI job alike. The tag is
now declared; the two findings it surfaces are annotated where the flagged
construct is the assertion itself. Declaring the tag trades one arm for the
other — `golangci-lint` lints the union of declared tags in a single pass, so
the two `//go:build !testpins` files are now outside the lint surface instead.

## [0.32.0] — 2026-08-03

### Added — E-0078: two checks for id shapes in repo-facing documentation

`aiwf check` now reads the documents a repo points it at and reports two id
defects in them. `doc-id-width` fires on an id written below the canonical four
digits — a real id carrying fewer, or an illustrative `<prefix>-NNNN`
placeholder built from fewer N's. `doc-id-slug` fires on an id written together
with a slug that is not the one that entity actually carries, which catches both
a citation left behind by an `aiwf retitle` and a worked example that invented an
id at canonical width and happened to borrow a real one.

Both read prose and code alike — a command example reaches a reader exactly as a
sentence does — and both are **warnings by default**, so an existing repo
upgrades without its next push being blocked.

A new `docs:` block in `aiwf.yaml` configures them:

```yaml
docs:
  paths:
    - README.md
    - docs/workflows.md
  strict: true
```

`docs.paths` **replaces** the default rather than extending it, so name
`README.md` explicitly if you still want it scanned. `docs.strict: true`
promotes both codes to error severity, where the pre-push hook refuses them.

Neither rule asks an id to resolve. Width is a question about shape, and slug is
an exact comparison against an entity already known; whether a bare id names
anything real is a separate question these do not answer.

This project's own `README.md` and workflows guide were swept ahead of the
checks, so the ids they print are the ones a reader can act on.

### Changed — E-0078: id checks on shipped surfaces read code, not only prose

The rule guarding the surfaces aiwf materializes into a consumer's repo — skill
bodies and their `description:` frontmatter, entity templates, role-agent cards,
the always-on guidance fragment, and the statusline's comments — looked only at
plain prose. A real id inside a code span, a fenced transcript, or an HTML
comment passed it. Those surfaces reach a consumer exactly as prose does, where
aiwf's own entity ids mean nothing and go stale as the entities they name change
status or move into an archive.

The rule now reads code constructs too, and fires at error severity on two
shapes: a real entity id, and a placeholder written at any width other than
canonical. Every shipped surface was swept to canonical `<prefix>-NNNN`
placeholders before the enforcement landed, so `aiwf update` delivers the
rewritten text.

The check stays inert in a consumer repo, whose tree carries no aiwf source.

### Changed (breaking) — E-0078: `aiwf rewidth` is retired, and any narrow active id is an error

The one-shot verb that widened legacy narrow-width ids to canonical width is
gone, along with its CLI package and its `aiwf-verb: rewidth` trailer value.
Every tree it targeted has been migrated, and canonical width is now the only
legal width for an active entity.

That makes the drift finding unconditional. `entity-id-narrow-width` previously
classified the active tree and stayed silent unless narrow and canonical widths
coexisted — a shape that let a wholly-narrow tree pass unremarked. It now fires
at **error** severity on any narrow id in an active entity's filename, one
finding per entity. The remediation names no verb: nothing widens an id in
place, and `aiwf reallocate` assigns a different number rather than the same one
at canonical width.

Archive entries never fire, permanently. A repo that archived entities before
adopting canonical width keeps narrow ids under `<kind>/archive/` for good, so
narrow read tolerance is what keeps live cross-references into them resolving —
a standing property of the input space rather than a legacy concession.

ADR-0039 records which of ADR-0008's clauses lapse and which still bind; the
canonical-width policy itself stands.

### Changed — a defect already fixed and pinned needs no further record

The review classification routed unpinned defects to a tracked record and said
that no finding may be silently dropped, without ever saying that a defect
*already* fixed and pinned by the check landing with it is finished. That
silence read as an obligation, so review thoroughness converted into entities to
read later. The dispositions now name the exit explicitly: where the check
exists it is the better record — it fails when the fact stops being true, which
prose about the same defect does not — and a gap opened for finished work is
named as recording an event rather than an obligation.

The guidance rule that stopped hand-written counts now covers facts generally:
before writing a fact into prose, ask whether a check, a field, or a git trailer
already holds it. Counts remain the worked example. What no check or field can
carry — a judgment, a rejected alternative, why the obvious approach fails — is
unchanged and stays worth its words.

One clause was dropped rather than reworded: the rule that a number belongs in
an assertion only where it is an invariant the code must hold to. It governed
numeric literals in test assertions, a narrower surface than the prose rule that
now surrounds it, and the always-on fragment is the one surface paid for on
every turn. Removed deliberately, and recorded here because a rule that leaves
without being named is the failure this same entry ships a guard against.

### Changed — a decision is offered as prose by default, and a card only where a card helps

The one-decision-at-a-time rule described how to *fill* an interactive
decision card — never batch several into one, never let its terseness drop the
pros and cons or the argued lean, keep its question to one short line — without
saying when to open one at all. The choice between a card and prose was
therefore made by taste, per turn.

The rule now names the default and its two exceptions: write prose, and reach
for a card only for a trivial either/or or a side-by-side of concrete options.
Those are the shapes a card renders better than prose; everywhere else it
costs the reasoning a human decides on.

### Changed — decisions are offered in plain language, not in the vocabulary that produced them

The one-decision-at-a-time rule specified a decision's *structure* — context,
pros and cons, risks, an argued lean, a numbered pick-list — and said nothing
about the language it is written in. Options therefore arrived carrying the
vocabulary of whatever analysis produced them, so the reader had to translate
the framing before they could answer.

The rule now also governs register: write it in the plainest language that
carries the trade, name the thing rather than its category, say what breaks
rather than the class of failure, and keep a specialist term only where it is
the subject of the decision. A card's question stays one short line, with the
detail in its options — a question field carrying the whole decision renders as
an unreadable block.

The per-turn guidance budget rises to fit the rule rather than the rule being
compressed to fit the budget.

### Changed — the whiteboard reconciles an ordering you already keep, instead of replacing it

The whiteboard ritual re-derived its recommended sequence from the tree on every
run, so an ordering you had considered and agreed to was replaced by one that
merely resembled it. Re-deriving from scratch is confidently wrong exactly where
prior judgement lives.

When you keep an ordering of your own — commonly a `TODO.md` — the recommended
sequence now renders as a **delta against it**: entries whose entities went
terminal are dropped, entities new since it was written get a proposed
placement, and a move is proposed only where something changed that justifies
it. A cluster's thesis is the stable part and stays put unless you move it;
splitting, merging or inventing one is raised on its own. A from-scratch pass is
correct only when no ordering exists.

The delta is a proposed edit, not a second decision gate — the one-at-a-time
rule still governs pending decisions, and nothing is written that you have not
accepted. aiwf manages no such file: no verb writes it, no check validates it,
and it is not an entity kind.

### Fixed — G-0520: the `aiwf-show` skill said `referenced_by` indexes body-prose cross-references

It doesn't index prose. The reverse-reference index is built only from a kind's
typed frontmatter reference fields, so an id mentioned only in prose creates no edge —
prose ids are resolved by the `body-prose-id` check rules, which is a different
mechanism. The skill now names those fields as the index's only input (pointing at
`aiwf schema` for the per-kind set rather than restating it) and states the
consequence the old text left out: because the reverse direction is derived at tree
load, it is read from `aiwf show`, never hand-authored. An agent reading the old
text could reasonably conclude that a relation's back-reference had to be written
into the target's body as prose, which duplicates a fact the kernel already
computes.

## [0.31.0] — 2026-08-02

### Changed — G-0515: epic wrap checks the epic's own gap claims, not only its milestones'

The `aiwfx-wrap-epic` ritual's backstop for a spec that left a gap open it
claims to fix covered each milestone's spec but not the epic's own — which no
other step reads, so that claim was verified nowhere. The precondition now
covers both, and its disposition admits the partial case: a gap the work
advanced without finishing stays open on its own terms, and the spec's claim is
corrected to say what landed and what remains rather than the gap being closed
to satisfy the check.

### Changed — additions carry: a code-health force, and the change's shape at milestone review

KISS and YAGNI both judge an addition against its own justification, so an
addition that is individually reasonable passes both however much already
exists. Nothing asked the other question. The always-on guidance gains **H3 —
additions carry**: prefer an addition that costs once (a ban) to one that costs
per subject (a mandate), and land a mandate with a named owner and what retires
it, or it is a permanent tax. The full force joins the `wf-codebase-health`
rubric's Economy section beside reuse-over-duplication and no-dead-weight, which
catch what is duplicated and what is unused; H3 catches what is live, unique,
individually justified, and collectively too much.

The milestone wrap's checks were all floors — ACs terminal, check clean, suite
green, lint clean — each asking whether something is missing, none asking
whether something is unnecessary. Its independent-review step now briefs the
reviewer to measure the change's shape before judging it, in the project's own
terms and naming the command used: bucket the diffstat by role, count the rules
the milestone added, and group the new tests by the outcome their names claim.
Three answers are required alongside the verdict — whether a recurring obligation
was added (not answerable as "none" when the rules count says otherwise), what
the milestone considered retiring, and whether same-outcome tests fail for
distinct reasons. The reviewer derives the numbers and decides the last
question; the author does neither.

No new ritual step and no new gate: the numbers ride the review that already
runs, and the judgment stays with the human it already fed.

### Changed — E-0075: verbs refuse to commit entity content they did not compute

A mutating verb re-serialized the whole entity file around the field it
computed, so an uncommitted hand-edit anywhere in that file — frontmatter or
body — rode into the verb's commit wearing the verb's own provenance. A
`promote` could land a hand-changed `priority:`; a directory-moving verb could
land the on-disk bytes of nested entities nobody named.

Verbs now refuse rather than launder. The refusal names the diverging paths and
leaves the working copy untouched, so the edit survives and can be committed
deliberately — with `aiwf edit-body` for body prose, or the matching structured
verb for a field. Two seams enforce it: one covering every path a plan carries,
and one for the same-state case that converges before a plan exists.

`aiwf archive` and the other multi-entity sweeps decline **per candidate**
rather than refusing outright: an entity whose placement depends on a mid-edit
file is left in place and reported under `Skipped:`, while every unaffected
entity sweeps. `aiwf archive --help` and the `aiwf-archive` skill describe what
a skip means and how to clear it.

`aiwf edit-body --body-file` is body-only again — frontmatter differences in the
supplied file are refused rather than silently committed.

### Changed — a cheap-fix test on the deferral mandate, and reference-phrasing for counts

Two shipped guidance rules that manufactured artifacts are narrowed.

The milestone rituals told you to open a gap entity for *every* deferral, with
no size test, so work that was cheaper to finish than to file got filed anyway.
`aiwfx-start-milestone`, `aiwfx-wrap-milestone`, the milestone-spec template and
the always-on guidance fragment now apply a **cheap-fix test** first: a change
that is small, lands in a file
the milestone already touches, and is covered by a test you are already writing
gets made now rather than filed. Mid-implementation it rides the AC's own
commit; at wrap it lands as a corrective commit on the milestone branch and is
recorded under `## Reviewer notes`, so the wrap commit still carries only spec
prose. A gap is for work needing its own branch, its own review, or a decision
you are not ready to make. Deferrals that survive the test still become gaps —
the mandate is narrowed, not lifted — and a new *Ledger padding* anti-pattern
names the failure it prevents.

The always-on guidance fragment also gains the matching rule for prose:
**reference-phrase counts** rather than hand-writing a scalar the tree can move. "Every
criterion listed below is met" survives; "all 16 are met" is wrong the next time
one lands. It applies to code comments and design docs as much as to entity
bodies — keep the reasoning, drop the arithmetic — and it says where a number
does belong: a dated observation when the measurement is the point, an assertion
only when the number is an invariant the code must hold to. aiwf already shipped
this rule for epic specs; it now reaches every surface an assistant writes.

### Fixed — G-0503: the `//coverage:ignore` escape opens only on the directive itself

Nothing user-facing changed; this is a repo-development gate. The coverage
audit decided a block was exempt by testing whether any raw source line in its
span contained the marker's characters, so anything wearing them suppressed a
finding: a bare marker with no reason, a string literal, a longer word
(`//coverage:ignoreable`), the marker inside a block comment, and prose merely
naming the escape. An untested branch stayed untested and the gate reported
clean.

The escape is now read off parsed comments through the same
`hasDirectiveComment` its two siblings use, so all three of `//coverage:ignore`,
`//history:ok` and `//exec:ok` obey one contract: the marker opens a comment and
carries a reason. Exemption scope is unchanged — the directive still exempts the
coverage block whose span holds its line.

An AST census over the tree separates the annotations that were doing work from
the ones that only looked like it. Of 635 lines wearing the marker, 590 are
well-formed directives and keep working; 45 stop matching. Forty-four of those
are prose, doc comments, or test fixtures holding the marker in a string, and
were suppressing nothing. The forty-fifth was a live bare marker on a real
error return, which this change repairs by moving onto the directive the reason
already written in the comment above it — so, measured whole-tree against a
real profile, the gate's verdict changes in exactly that one place.

### Fixed — G-0481: `aiwf import` stores a manifest's explicit id at canonical width

A manifest declaring a below-canonical-width id for a **new** entity had that
width written straight through to disk — into the entity's `id:` frontmatter and
into the filename or directory that names it. Canonicalization was applied when
matching the id against the existing tree, but not when storing it, so `import`
was the one route by which a verb could still put a narrow id into a repo. Every
other creation path already emitted canonical width.

Ids below a kind's grammar minimum were, and remain, refused by the manifest
parser, so the affected range was exactly the grammar-valid widths narrower than
canonical.

A child entity's directory and its `parent:` field now both derive from the
parent's **resolved** id rather than from the spelling the manifest used, so all
three surfaces an epic's id occupies stay in agreement. Two ways they could
otherwise diverge, both reachable from an ordinary legacy manifest:

- A milestone filed beside its epic instead of inside it, in a directory holding
  no `epic.md`. The tree loader resolves such a milestone by frontmatter and
  `aiwf check` reports nothing, so nothing would have surfaced it.
- A `parent:` disagreeing with the epic's stored id. The guards that walk an
  epic's children compare that field literally, so the child becomes invisible to
  them — including the guard refusing to cancel an epic that still owns live
  milestones.

The resolved id is the target rather than the canonical form of the declared one:
an epic already resident at legacy width keeps that width, and canonicalizing a
child's pointer would desync it from the entity it names.

Per-entity commit subjects for an explicit narrow id now read at canonical width
(`aiwf import epic E-0011 …`), matching the trailer that always did.

The `--on-collision=update` path is unchanged: it deliberately keeps the existing
entity's on-disk id, because that is the file it has to write to.

The remaining id-reference fields — `depends_on`, `superseded_by`,
`discovered_in`, `addressed_by` — still store whatever spelling the manifest
declared, and are tracked as G-0505. Each is consumed through a canonicalizing
lookup, so they resolve correctly.

### Fixed — G-0496: the `//history:ok` escape opens only on the directive itself

Nothing user-facing changed; this is a repo-development gate. The escape hatch of
the `comment-history-attrition` push gate matched its marker anywhere in a comment
and accepted whatever followed as the reason, so two comments that are not the
directive silenced it: prose merely naming the escape, and any longer word opening
with the marker's letters (`//history:okay`, read as the directive with "ay" for a
reason). Both suppressed findings on *every* line of the comment group, and both
are reachable by accident — documenting the marker is exactly the kind of comment
that names it, and one such doc comment in this repo's own source was a six-line
blind spot.

The marker must now open the comment and be separated from its reason by
whitespace, and a marker on an interior line of a `/* */` block is text rather
than a directive — the reading Go itself gives `//go:build`. The sibling
`//exec:ok` already required all of this; the two markers were divergent
implementations of one convention, which is why only one of them carried the
bug. They now share a single matcher, exercised by a table that runs every case
against both.

The exemption stays scoped to the comment group, which is the unit a
legacy-format note occupies, and covers a touched line even when the diff left
the directive itself alone. That group scope is the one place the two markers
deliberately differ: `//exec:ok` annotates a call following the comment, so it
reaches no further than that call, while `//history:ok` annotates the prose it
sits in. The blocked-push message and the policy's own finding now state the
placement rule, which an operator who appends the marker to an existing comment
would otherwise get silently wrong.

### Fixed — G-0491: test fixtures no longer depend on where git stores an object

Nothing user-facing changed; this is repo test tooling. Two fixtures reached into
git's loose-object storage and assumed a layout nothing established.

The branch-oracle fixture built a ref whose walk fails by overwriting the commit's
loose object file at a path it computed arithmetically, and failed outright when
the object was not there. It now points the ref at an object id nothing resolves,
which is what the oracle actually needs — `for-each-ref` still lists the ref, the
first-parent walk still fails — and touches no object storage at all.

The two `internal/gitops` tests that assert a write fails against a read-only
object database made only the top-level `objects/` directory read-only. That
blocks *creating* a fanout directory, not writing into one that already exists, so
the assertion broke whenever the repo's own commit happened to share the fanout of
the blob under test — about one seed in 256. The commit id is a function of the
commit timestamp, which has one-second resolution, so within any one second the
outcome is fixed rather than intermittent, and a rerun lands in a later second and
draws a fresh one. That is why it read as unreproducible: a rerun is a new draw,
not a repeat, and pinning the timestamp reproduces it exactly. Every fanout
directory present is now locked alongside `objects/` itself, and the condition is
pinned by a test that creates the colliding directory outright instead of waiting
for it.

### Fixed — G-0491: test stand-ins no longer race the exec they are written for

Nothing user-facing changed; this is repo test tooling. A fixture that wrote an
executable stand-in with a plain `os.WriteFile` held a writable descriptor on it
for the duration of the write. A fork anywhere else in the process during that
window handed the child a copy, and `execve` on a file any descriptor holds open
for writing fails with `ETXTBSY` — so in a package whose tests spawn subprocesses
in parallel, one test's stand-in could be rejected when another test ran it. The
failure named the fixture step, not the property under test, and did not
reproduce under a focused `-run`, because the colliding forks were the rest of
the suite.

Executable stand-ins now go through `testsupport.WriteExecutable`, which holds
`syscall.ForkLock` across the write so no fork the process starts can overlap the
descriptor's lifetime. Measured over 19,200 write-then-exec cycles under
deliberate fork pressure, this reports zero `ETXTBSY` where the plain write
reports 12–17%. Writing to a temp name and renaming into place — the fix this gap
originally recorded — is measurably no better than the plain write, because
`ETXTBSY` is enforced against the inode and the rename carries the same inode,
leaked descriptor and all.

All ten sites in `internal/stresstest` are routed, along with the four in
`internal/contractverify` — that package failed this change's own verification
run with the exact symptom an exec failure produces there, so the race is not
confined to the package it was first measured in. A new diff-scoped policy
(`test-executable-write`) flags any newly added or edited bare executable write
in a test, so the shape cannot spread further by copy. The roughly ninety
remaining sites elsewhere in the tree are left for a separate sweep.

### Added — a check that stops decision tests being stranded off the every-push path

Nothing user-facing changed; this is repo tooling. The `stress` build tag moves
a test onto the on-demand `make stress-tests` path, and it applies per file
rather than per test — so a small fabricated-input decision test sharing a file
with a real-subprocess scenario driver leaves the every-push path along with it.
Nothing reports the loss: the test still passes whenever anyone runs it, it
simply stops running the rest of the time. Four tests sat that way until a
manual audit found them, and the file split that recovered them fixed the
instance rather than the mechanism.

`PolicyStressLaneCensus` closes it. A `stress`-tagged test in either stress
package that starts no process, waits on no clock and runs no goroutine now
fails the policy suite, naming the test to move. Run against the commit that
first applied the tag it reports eight stranded tests, the four later recovered
by hand among them; run against the tree just before that recovery it reports
exactly the three still stranded then.

### Changed — G-0468: no stress oracle measures the machine any more, and the decision tests run on every push again

Nothing user-facing changed; this is the stress harness, which is dev-only
tooling. Three pure-decision tests — an anchor-patching helper's, a fixture
reader's, and a reconcile guard's — sat inside `stress`-tagged driver files only
because a real-subprocess scenario shared the file, so they left the every-push
lane as collateral of the earlier tagging split. Each now lives in an untagged
sibling named for the subject it covers rather than the scenario that first
needed it. One helper moved along with its test, having itself been defined in a
tagged file; an untagged file compiles into the tagged build too, so the
scenario that uses it is unaffected. Three `//coverage:ignore` escapes elsewhere
in the package justify themselves by naming one of those tests as the pin for a
branch — claims that were false on the every-push path while it sat behind the
tag, and are true again now.

`concurrent-milestone-race` gets the same oracle treatment its two siblings got
earlier: a `repo-lock-busy` refusal is the verb honoring its own contention
contract, so it is excused rather than reported; the bound on the acceptance
criterion's transition drops from exactly-one to at-most-one, since contention
can legitimately prevent any promote from landing; and a floor requiring some
actor through keeps a genuine deadlock a violation. The old exactly-one bound
was also asserting that a promote reporting success had done something, which
the floor does not recover — a converged promote reports success too — so that
property gets an arm of its own: a promote that reports success while no
transition commit exists anywhere is a lost mutation, and load cannot produce
that shape.

That completes G-0468. The concurrent-contention oracles judge correctness
rather than throughput, the lock-wait property they used to cover by accident is
pinned directly, the kill-and-observe scenarios are bounded by the process they
watch rather than by a clock, and the decision tests are back on the every-push
path. Which lane a scenario runs in is now a cost decision rather than a
correctness one.

### Added — G-0489: review findings now ratchet into checks, and a review loop has a defined end

The `wf-codebase-health` rubric gains a **D5 — Findings become checks** force: a
confirmed defect leaves behind a check that fails without the fix, and a defect
you cannot pin — or judge not worth pinning — becomes a recorded decision or a
tracked issue rather than a silent correction. The bar is that the disposition
is spoken and written down, not that every defect earns a test. D5 also splits
findings into objective defects (which go to the project's checks, each one
encoded making the next review round smaller) and judgment disagreements: an
accepted one becomes a written rule or a decision, a declined one is recorded
as a non-issue, and neither may return as fresh opinion. It carries a labelled
**stop rule**: a review loop is converged when a fresh reviewer over the whole
surface finds no defect that is not already pinned, recorded, or tracked — a
merely *fixed* defect satisfies none of those, which is the silent correction
the force forbids — and not when findings reach zero.

`wf-review-code` applies the force at the point findings are disposed of. Its
verdict step now classifies on two axes — kind (defect / judgment) alongside the
existing urgency (blocking / track-for-later / non-issue) — requires a blocking
defect's fix to carry a pinning check, and states when the review loop ends: a
verdict closes one pass, and only a full-surface pass can declare convergence.
The always-on guidance fragment primes D5 alongside the existing code-health
forces.

The rituals that dispose of findings now cite the force rather than each
carrying its own wording. `aiwfx-wrap-milestone`'s review loop requires a
corrective commit for a defect to carry the check that pins it, routes a
deliberately-unpinned defect or a finding that reveals a requirement no
acceptance criterion covers to a gap mirrored under the spec's deferrals,
routes an accepted judgment finding to a written rule or a recorded decision,
and ends on the full-surface deciding pass `wf-review-code` defines — it
previously confirmed fixes against the changed surface alone and had no
terminator at all.
`wf-patch` puts the regression test on the same footing as its mandatory
CHANGELOG entry, with two named escapes (a change with no logic to pin, and a
defect you don't pin, recorded in the project's tracker); a bug fix can no
longer land documented but unpinned. Both escapes are stated at the commit
gate, which now asks for the pinning statement alongside the review outcome. `aiwfx-plan-milestones` hands the amend-versus-defer
scope fork to `aiwfx-record-decision` instead of leaving it uncaptured, and the
reviewer role card carries the kind constraint.

### Changed — G-0468: the concurrent-contention stress oracles judge correctness, not throughput

Nothing user-facing changed; this is the stress harness, which is dev-only
tooling. The `concurrent-id-allocation` and `concurrent-move` scenarios
required every racing actor to succeed within repolock's two-second timeout,
so on a loaded machine the tail actors received the documented `repo-lock-busy`
refusal — the verb honoring its specification — and the scenario reported it as
an aiwf defect. Both classifiers now judge only what holds regardless of load:
no failure outside that busy refusal, a commit count matching exactly the
actors that succeeded — so a refusal that nonetheless wrote something is still
caught — and at least one actor through, so a genuine deadlock still fails.
Each keeps its own subject-matter assertion besides: that no id was allocated
twice, and that every milestone reported moved really landed under the target
epic. How many actors get through is no longer asserted anywhere.

### Changed — G-0468: the kill-and-observe stress scenarios are bounded by the process they watch, not by a clock

Nothing user-facing changed; this is the stress harness, which is dev-only
tooling. `mid-write-kill` gave a promote five seconds to reach its write before
reporting *"never caught the write in flight"*, and `lock-kill` gave its
lock-holder five seconds to report ready. Both deadlines measured the machine:
on a loaded runner the work had not failed, it had merely not finished, and the
scenario reported an aiwf defect either way. Measured at 16x CPU
oversubscription, `mid-write-kill` failed on its first attempt every time.

Both now end their observation when the watched process acts or exits, whichever
comes first, so slowness delays the verdict instead of falsifying it. A promote
that runs to completion before the poller samples it is a failure to observe
rather than evidence about aiwf, so it is retried from the same starting state
and reported only if every attempt misses. What remains on a clock in each is a
backstop for a process that neither acts nor exits, set far above any plausible
slowness, since a holder that dies is already caught the moment its output
closes.

### Added — G-0468: the lock-wait property is pinned on the every-push path

Nothing user-facing changed; this is test coverage for behavior that already
worked. Dropping the throughput assertion above left one property covered
nowhere on the every-push path: that a mutating verb *waits* for a contended
repo lock rather than refusing the moment it finds one held. Before this change,
reducing that wait to zero passed every test CI ran, because the tests closest
to the property hold the lock for a whole invocation and so cannot tell a verb
that waited from one that never did. Two arms now pin it — one in
`internal/cli/cliutil` on the shared lock helper, one in
`internal/cli/integration` on a real verb, so both the wait and the wiring to it
are covered. Each holds a lock, starts a single contender, and requires it to
still be running when the holder releases and to succeed once it does; neither
claims anything about how many contenders get through or how fast.

### Fixed — G-0485: the gpg-signing test fixture no longer leaks a daemon per test run

Nothing user-facing changed. Internal test hygiene: `internal/gitops`'s
gpg-signing fixture created a throwaway `GNUPGHOME` and never removed it, so
every `go test` run of that package left behind a directory and the
`gpg-agent` daemon rooted in it. On a long-lived development machine these
accumulated without bound — a devcontainer up for a day held 215 idle agents
and 753 MB of resident memory. The fixture now shuts the agent down and
removes the directory once the test binary's tests have finished. CI was
never affected, since its runners are discarded after each job.

### Added — G-0467: the repo-lock refusals carry a machine-readable code

Every mutating verb takes a per-repo lock before doing any work. Both ways
that can fail now stamp the `--format=json` error envelope's `code` field,
which was empty on either path:

- `repo-lock-busy` — another aiwf process holds the lock. Exit 2, as before;
  the caller should back off and retry.
- `repo-lock-acquire-failed` — the lock could not be taken at all (an I/O or
  permission failure under the repo's git dir). Exit 3, as before; retrying
  will not help.

A consumer scripting `--format=json` can now express "retry on contention,
fail on everything else" against the envelope, instead of matching a
substring of the human-readable message — the only discriminator the two
outcomes previously had. Message text and exit codes are unchanged, so a
consumer reading either keeps working. `aiwf --help` documents both codes
under a new *Concurrency* heading, and a test pins them there — the codes
are a published contract, so neither the strings nor their documentation
can drift without failing.

What an *uncoded* error should exit with is a separate question, filed as
G-0483 rather than settled here: it is a wire-contract change spanning every
verb, not a property of the lock.

### Changed — G-0469: the diff-scoped coverage gate runs locally, before the push

Nothing user-facing in the `aiwf` binary changes. Development-side, the
diff-scoped coverage audit and its sibling profile-driven gates now run as
part of `make ci` instead of only in CI, where their first report arrived
after the push had already landed on trunk.

`make ci` previously ran `vet lint test-cov selfcheck` — not the coverage
gate — so an operator following the wrap rituals to the letter still shipped
the failure. It now gates off the profile `test-cov` already builds, which
costs seconds rather than the second instrumented suite run `make
coverage-gate` pays for — a run the test cache never serves, because every
`go test` in the Makefile passes `-exec`, which is outside `go test`'s
cacheable flag set. `make coverage-gate-only` is the split-out step, and
refuses outright when no profile exists rather than passing vacuously.
`.NOTPARALLEL:` now guards the ordered pipeline the `ci` target depends on;
without it a `-j` invocation could gate against a stale profile and report
green.

The gates diff their base against the **working tree** rather than `HEAD`.
Every one of them already read the content it classifies off disk, so a
`HEAD`-scoped diff numbered lines against content nobody measured whenever
the tree was dirty — and reported nothing at all for a change not yet
committed, which is the state the tree is in when `make ci` runs. Where the
tree is clean, in CI and at the push boundary, the scope is unchanged.

The coverage audit and the ritual skill-edit backstop additionally treat
untracked `.go` and `SKILL.md` files as wholly changed, since a file just
written is where untested or unbacked code lives and `git diff` cannot see
one at any revision. The comment history-attrition scans deliberately keep
their tracked-only scope, so an untracked scratch file cannot fail
`make check-fast`.

`AIWF_COVERAGE_BASE` is now honored when the caller sets it. The recipe used
to overwrite it unconditionally, so the documented escape hatch for auditing
a range that had already landed did not work; `make coverage-gate` also now
says when its base resolves to `HEAD` or to nothing at all instead of
silently reporting green.

### Changed — G-0457: CI gate reports on the change under test again

Nothing user-facing in the `aiwf` binary changes. Development-side, the
`go` workflow now distinguishes a failure caused by the change under test
from one caused by the environment it ran in.

The stress harness's scenario tests split by what their oracle asserts.
Scenarios whose oracle is hermetic — the workflow-legality walk plus the
deterministic collision, isolation and disk-fault scenarios — keep running
on every push. The scenarios that race real concurrent processes or wait on
an observation window move behind a `stress` build tag and run via the new
`make stress-tests`. They caused 18 of the 32 red runs in the preceding 100
and none of them indicated a defect in `aiwf`.

`govulncheck` is pinned to `v1.6.0` instead of resolving `@latest` per run,
and its findings split into two lanes: a reachable CVE in a dependency
still blocks, while a reachable stdlib CVE — clearable only by a toolchain
release this repository does not control — is reported as a warning
annotation and job summary. The workflow's toolchain pin is now a single
`GO_VERSION` value rather than six copies.

### Changed — G-0230: mutating verbs converge on same-state input

- A mutating verb handed input that already equals current state now exits 0
  with a "nothing to change" message instead of erroring, and writes no commit.
  This covers `promote`, `cancel`, `move`, `rename`, `retitle`,
  `acknowledge illegal`, `set-area`, `set-priority`, `rename-area`,
  `milestone tdd`, `milestone depends-on`, and `edit-body --body-file`.
  Re-running any of them — from a script, or after a partial wrap — is now a
  clean no-op rather than a failure.
- Several of these previously landed a commit with an *empty diff* on every
  repeat (`milestone tdd`, `milestone depends-on`, `edit-body --body-file`) or
  appended a duplicate audit record (`acknowledge illegal`), so this is a
  history-correctness fix, not only an ergonomic one.
- `aiwf edit-body` in **bless mode** (no `--body-file`) is unchanged: it still
  refuses when the working copy matches HEAD. It is handed no target to check
  against, so it cannot tell "nothing to change" from "the editor never saved".
- `aiwf rename-area <name> <name>` now validates the area before converging, so
  an undeclared name is still refused rather than reported as already renamed.

### Changed — titles are validated as a single line

- A title containing a line break is now refused by `aiwf add`, `aiwf retitle`,
  `aiwf rename` (on an AC) and `aiwf import`, rather than accepted. A title
  becomes a one-line YAML scalar, a `# <id> — <title>` body H1, and a commit
  subject, and an embedded newline splits the heading so each subsequent
  `retitle` appended the remainder again — a repeat that never converged and
  that `aiwf check` did not report. Put multi-line detail in the entity body
  (`--body` / `--body-file` at create time, `aiwf edit-body` after).
- `aiwf rename` on an AC now applies the same `entities.title_max_length` cap
  `aiwf retitle` applies. The two verbs set the same field, so a title accepted
  by one and refused by the other was a uniformity gap.

### Changed — `aiwf retitle` preserves a slug set deliberately with `rename`

- `aiwf retitle` re-derives the on-disk slug from the new title only while the
  slug still tracks the title. A slug set deliberately with `aiwf rename` is now
  preserved, so `rename`'s effect outlives the next retitle rather than lasting
  only until it. This narrows the unconditional re-derivation described in the
  G-0108 entry below. See ADR-0037.
- The predicate is derived, not stored: retitle compares the current slug against
  the slug the *stored* title would produce. No frontmatter field records that a
  slug was customized, and no history walk is consulted.
- The body `# <id> — <title>` heading is unaffected — retitle still repairs a
  canonical heading whenever it disagrees with the title, because no verb lets an
  operator claim that heading independently.
- Measured against this repo's own tree, 44 entities carry a slug their title
  does not derive; widening the narrow ids embedded in those slugs reconciles 17,
  leaving 27 deliberate short paths that a retitle would previously have
  flattened.

### Changed — G-0228: typed `Status` enum in `internal/entity`

- Internal refactor, no user-visible change — YAML frontmatter, `--format=json`
  envelopes, and commit trailers are byte-identical (a defined string type
  serializes to the same scalar). The closed-set status constants
  (`StatusActive`, `StatusDone`, …) and the `Entity.Status` /
  `AcceptanceCriterion.Status` fields are now the named type `entity.Status`
  rather than bare `string`, and the FSM surface (`ValidateTransition`,
  `IsTerminal`, `CancelTarget`, `AllowedTransitions`, the `transitions` map) and
  the `verb.Promote` entry point carry it through. Passing a plain string or a
  wrong-typed value where a status is expected is now a compile error; the
  string boundary resumes only at the wire/CLI/completion edges. Complements the
  existing `enum-literal-adoption` policy (which still guards comparison-site
  literals). Addresses G-0228.

### Changed — G-0227: Options-struct adapters at the long-signature CLI verb Run boundaries

- Internal refactor, no user-visible change — flag parsing, output, and
  `--format=json` envelopes are byte-identical. The three CLI verbs with the
  longest positional `Run(...)` signatures — `list` (11 params), `authorize`
  (10), `cancel` (8) — now take a single named `Options` struct at the adapter
  boundary, mirroring `internal/verb`'s `PromoteOptions` / `AddOptions`
  convention and removing the transpose-two-adjacent-strings hazard the
  positional form carried. Addresses G-0227.

## [0.30.0] — 2026-07-26

### Changed — E-0072: single-sourced the two per-verb CLI scaffolds

- Internal refactor, no user-visible change — diagnostic events and `--format=json`
  envelopes are byte-identical. The two copy-pasted per-verb scaffolds in
  `internal/cli` are now single-sourced in `cliutil`: the diagnostic-logging block
  (`BeginVerbDiag` / `BeginReadVerbDiag`) and the `ResolveRoot → ResolveActor`
  prelude (`ResolvePrelude` / `ResolvePreludeEnvelope`), with every hand-rolling
  verb migrated. A structural regression-guard policy (`verb-scaffold-single-seam`)
  now fails CI if any verb re-inlines either scaffold. Completes and closes G-0447.

### Added — E-0071: `aiwf milestone tdd` post-creation TDD-policy verb

- `aiwf milestone tdd <M-id> --policy none|advisory|required` changes a
  milestone's TDD policy after creation — a first-class, trailered, discoverable
  verb, closing the `tdd:` slice of the set-at-create verb-chokepoint gap (no
  more hand-editing `tdd:` frontmatter). Gating is uniform-ordinary: any
  authorized actor may flip the policy in either direction with no `--force`. A
  flip to `required` that would strand an already-`met` AC lacking
  `tdd_phase: done` is refused with an actionable hint naming the offending ACs,
  rather than silently back-stamping a phase.

### Changed — G-0447: trailer-triple consolidated onto a single builder

- Internal refactor, no user-visible change. The commit-trailer triple
  (`aiwf-verb` / `aiwf-entity` / `aiwf-actor`) is now emitted from one builder
  (`standardTrailers`) across the `edit-body`, `set-priority`, `set-area`,
  `milestone-tdd`, and `milestone-depends-on` verbs, replacing hand-assembled
  copies (and a duplicate `editBodyTrailers`). Emitted trailers are byte-identical;
  this collapses the audit-trail contract to a single source of truth so a future
  schema change can no longer be applied to some verbs and missed on others.

### Changed — G-0447: path-axis area checks share an `areaFS` preamble helper

- Internal refactor, no user-visible change. The `t.Root == "" → nil`, stat-guard,
  `os.DirFS` preamble — the "never fail on IO" contract for the filesystem-reading
  area checks — was duplicated in `AreaDeadGlob` and `AreaOverlap`; it now lives
  once in an `areaFS(t) (fs.FS, bool)` helper both call. `AreaCoverage` is left
  as-is: despite sharing the one-line root guard, it reads the tree differently
  (per-root `os.ReadDir` + string globbing, not `os.DirFS`), so folding it in
  would have been a false match. Behavior is unchanged.

### Changed — G-0447: milestone-scoped check rules share an `eachActiveMilestone` iterator

- Internal refactor, no user-visible change. The `kind == Milestone &&
  !IsArchivedPath` preamble (with its repeated M-0086/ADR-0004 archive-scoping
  comment) was hand-rolled in five `internal/check` rules; it now lives once in an
  `eachActiveMilestone` iterator the rules call. The two byte-identical rules
  `milestoneDoneIncompleteACs` and `milestoneCancelledIncompleteACs` (differing
  only in the status compared, the finding code, and one word of the message) are
  merged into a shared `milestoneTerminalIncompleteACs` helper, with thin named
  wrappers preserved. Emitted findings are unchanged.

### Changed — G-0447: closed-set membership scans replaced with `slices.Contains`

- Internal refactor, no user-visible change. Nine hand-written linear-scan
  predicates in `internal/entity` (`IsAllowedStatus`, `IsAllowedACStatus`,
  `IsAllowedTDDPhase`, `IsAllowedTDDPolicy`, `IsAllowedPriorityLevel`,
  `IsValidAreaValue`, `ValidateTransition`, `IsLegalACTransition`,
  `IsLegalTDDPhaseTransition`) now use `slices.Contains` — already the repo idiom
  — instead of a bespoke `for … { if == { return } }` loop. Behavior is identical
  (`slices.Contains` is exactly that scan); the change removes the repeated loop
  shape.

### Changed — G-0447: `--format=json` envelope construction consolidated onto shared constructors

- Internal refactor, no user-visible change. The `--format=json` envelope's
  invariant `tool`/`version` pair was hand-assembled at ~15 read-verb sites
  (`list`, `show`, `check`, `schema`, `history`, `status`, `template`, `worktree`,
  `render`, `contract verify`) and repeated again inside the mutating side's
  `emit*` methods. All now flow through three shared constructors
  (`cliutil.OKEnvelope` / `FindingsEnvelope` / `ErrorEnvelope`, over a single
  `newEnvelope` base), so the `aiwf`/`<version>` identity pair has one source of
  truth. Emitted envelopes are byte-identical; a future envelope-shape change no
  longer has to be applied at every call site by hand.

### Changed — G-0447: single-entity write tail consolidated onto `planEntityWrite`

- Internal refactor, no user-visible change. The shared tail of every
  single-entity, single-file mutating verb — serialize the modified entity, run
  the projection safety-net (refuse if the change would introduce a check error),
  and plan exactly one write — is now one helper (`planEntityWrite`) instead of
  seven hand-copied blocks across `cancel`, `milestone-tdd`, `milestone-depends-on`,
  `add`/`rename`/`promote` of ACs, and AC `retitle`. Behavior is unchanged; the
  projection net still runs identically. `set-priority` and `set-area` deliberately
  stay out — they skip the projection net on purpose (for `set-area` it is
  load-bearing: projecting would break `--clear` under `areas.required`), now
  documented at each site so a future pass won't fold them in.

### Fixed — G-0446: `aiwf init` no longer hangs on hook consent where no human can answer

- `aiwf init --no-prompt` — a new flag that skips the interactive hook-consent
  `[y/N]` and leaves undecided hooks undecided. A devcontainer `postCreateCommand`
  can allocate a pty with no human behind it, so the prior TTY check still
  prompted and blocked forever *while holding the repo lock*, wedging every later
  `aiwf` call; the flag is the deterministic non-interactive signal (`isatty`
  cannot tell a fake pty from a real human). The repo devcontainer's `init.sh`
  now passes it.
- `aiwf init` now **honors hook decisions already recorded in `aiwf.yaml`** — on
  a re-run (e.g. a container rebuild) an already-decided hook is carried forward
  untouched instead of being re-prompted or re-defaulted, matching `aiwf update`.
- Hooks the consent gate cannot decide are now **left undecided** (absent from
  `aiwf.yaml`) rather than silently recorded as declined, so they surface as an
  `aiwf doctor` "undecided" warning (yellow in the statusline) for a human to
  decide, instead of hiding the missed config as an honored decline. Applies to
  both `aiwf init` and `aiwf update`.

## [0.29.0] — 2026-07-24

### Added — E-0070: contract-first, red-first AC discipline

- `tdd.test_paths` (`aiwf.yaml`) — opt-in glob set enabling a working-tree
  diff-shape gate on `aiwf promote M-NNNN/AC-N --phase red`: the promote refuses
  when a non-test (implementation) path is already dirty, or when nothing is
  dirty, proving the test was written before the code without running it.
  `--force --reason` overrides (human-only). Red-only per D-0049. (M-0276.)
- `milestone-draft-incomplete-acs` check — warns on a `draft` milestone with
  zero acceptance criteria (`zero-acs`) or an AC with an empty body
  (`empty-body`), so an incomplete contract cannot quietly reach main; ACs are
  now created and body-filled at plan time. (M-0275.)

### Changed — E-0070: AC red phase is a live event

- `aiwf add ac` on a `tdd: required` milestone now seeds the AC at the pre-cycle
  empty phase, not `red`, so the `--phase red` promote is a genuine live
  transition recorded in `aiwf history` as test-before-code. (M-0274.)

### Fixed — G-0443: stale cmd/aiwf/*_cmd.go source paths in design docs

Internal docs/test-only change: the audit catalog (`legal-workflows-audit.md`)
Source column, plus `id-allocation.md` and `design-lessons.md`, cited
pre-restructure `cmd/aiwf/<verb>_cmd.go` paths for CLI verbs that moved to
`internal/cli/<verb>/` in M-0116; the ~37 references now point at their real
files. A catalog structural test (`TestG0443_AuditSourceColumnGoPathsResolve`)
now guards that the Source column's repo-root Go paths resolve on disk. No
user-facing behavior changed.

### Fixed — m0127 docs/pocv3 policy allowlist

Internal test-only change: `G-0439`, whose root-cause narrative legitimately
names the historical `docs/pocv3/` path it documents as dangling, is now on the
`TestM0127_AC3` allowlist so the dangling-reference scan passes. No user-facing
behavior changed.

## [0.28.0] — 2026-07-22

### Added — G-0437: `aiwf check` flags depends_on edges pointing at cancelled milestones

A non-terminal milestone whose `depends_on` names a milestone that has since
been cancelled now surfaces a new `depends-on-cancelled` error-severity
finding — the dependency can never be satisfied, so the rot is caught
instead of sitting silent. Fix by retargeting the dependency
(`aiwf milestone depends-on <id> --on <remaining-ids>`) or cancelling the
dependent milestone too.

### Added — E-0068: mechanical AC/milestone-completeness guards

Closed three places where AC/milestone completeness discipline depended on operator
vigilance instead of a mechanical chokepoint. `aiwf promote M-NNNN in_progress` now
refuses a milestone with zero acceptance criteria, and separately refuses one where any
AC's body is a title-only stub with no real prose — both name the offending AC and, for
the zero-AC case, accept `--force --reason "..."` to override (the empty-body refusal does
not: `aiwf check`'s new `acs-empty-body` error fires on exactly that state regardless of
`--force`, so the only path through is writing real content). `aiwf check` gained two new
findings: `milestone-done-zero-acs` (warning) for a milestone reaching `done` with no ACs
at all, and `acs-empty-body` (error, archive-scoped) for an empty AC body persisting at
`in_progress` or `done`. Separately, `acs-shape/tdd-phase` no longer requires every AC
under a `tdd: required` milestone to carry a `tdd_phase` from creation — absence is legal
until the AC reaches `met`, matching what the design actually commits to; strengthening a
milestone `advisory → required` no longer reddens the tree for every pre-existing AC.

### Changed — E-0034: docs/pocv3/ retired, doc-authority hierarchy declared in CLAUDE.md

The historical `docs/pocv3/` directory (pre-dating aiwf's own trunk promotion)
no longer exists. Every file it held was triaged one-by-one (recorded in a
committed disposition table) and moved to its new home: normative design
records now live under `docs/design/`, forward-looking material under
`docs/explorations/` and `docs/migration/`, and pre-dogfooding artifacts
under `docs/archive/pocv3/`. `CLAUDE.md` gains a new "Documentation
hierarchy" section naming every active `docs/` subtree by authority tier
(normative / forward-looking / exploratory / archival), mechanically
enforced by a new structural test. A repo-wide cross-reference sweep and a
permanent regression test guard against the old path reappearing. Three
long-open gaps about `docs/pocv3/`'s framing and the missing doc-authority
hierarchy (G-0074, G-0075, G-0092) are resolved and archived as part of this
work.

### Changed — G-0435: declared-sequence gate wording clarified as illustrative, not exhaustive

The gate-discipline rule in `CLAUDE.md` and the shipped `aiwf-guidance.md`
fragment now state the declared-sequence gate as a general test — any set
of local, reversible mutations discovered together in one unit of work,
verb types mixed freely — rather than an enumerated closed list of
batchable shapes, so a genuinely local/reversible batch no longer defaults
to per-action gating just because it mixes verb types the prior wording
didn't name.

### Changed — G-0429: internal-only refactor, no user-visible behavior change

`aiwf show`'s `BuildShowView` and `BuildCompositeShowView` no longer each carry
their own copy of the history-read / scope-read / findings-filter tail; both
now call one shared `finishShowView` helper.

### Changed — E-0069: closed the verb-layer call-graph audit findings

Every milestone listed in `work/epics/E-0069-close-the-verb-layer-call-graph-audit-findings/wrap.md`
is now `done`. Three correctness bugs fixed: `aiwf import`'s auto-id allocation
now routes through the shared cross-branch allocator instead of a hand-rolled
scan (closing a sibling-branch collision exposure); `aiwf show`'s scope-view
assembly no longer silently swallows a git-read error its sibling paths treat
as fail-loud; a scope-event timestamp sort that broke across timezones is
fixed. The hand-duplicated verb-layer helpers (`archive`, `rewidth`, `import`)
now route through `cliutil.FinishVerb`'s shared envelope instead of
reimplementing it per package. The read-only verbs (`render`, `check`,
`status`) now consume a neutral `internal/entityview` library instead of
reaching into sibling CLI packages. The four contract-mutating verbs
(`aiwf contract bind`/`unbind`/`recipe install`/`recipe remove`) now share one
diff-based validation gate — findings a mutation introduces are computed as a
before/after diff of the projected config, replacing three previously
divergent per-verb gate styles (an id-filtered check, no gate at all, and a
manual referential-integrity scan).

### Fixed — G-0431: milestone/epic wrap now closes gaps their own prose claims to fix

`aiwfx-wrap-milestone` now identifies any gap a milestone's own spec explicitly
names as something it fixes and closes it (`aiwf promote G-NNNN addressed
--by-commit <sha>`) as part of the milestone's wrap, before the milestone's
own promote-to-`done`. `aiwfx-wrap-epic` carries a matching precondition
backstop for a milestone wrapped under an older ritual version. Previously,
a milestone whose title and body explicitly named the gaps it fixed could
reach `done` with those gaps still `open` — the tracker silently overstated
what was actually left.

## [0.27.0] — 2026-07-18

### Fixed — broken links in verb-layer-cleanup.md to archived gaps G-0422/G-0423

Internal only — no user-facing change. `docs/initiatives/verb-layer-cleanup.md` linked
G-0422 and G-0423 by a relative path baked before G-0422's retitle and before both gaps
archived; the path was stale twice over and `link-check` correctly flagged it. Both
citations are now bare ids, which `aiwf show`/`aiwf history` resolve across active and
archive by construction, matching this repo's own established convention for referencing
an entity that may move.

### Added — G-0423: `dupl` clone-detection linter enabled as an ongoing tripwire

No linter previously compared function bodies across files or packages, so structurally
duplicated logic (the same helper independently reimplemented two or three times) could be
independently correct, independently well-tested, and still pass every existing guardrail.
`.golangci.yml` now enables golangci-lint's built-in `dupl` linter (threshold 100 tokens,
scoped to production code — `_test.go` and test-support packages are excluded, since
table-driven tests are expected to look similar by design) as a going-forward check against
new duplication. Clones already on the tree when the linter was enabled — including the
verb-layer-cleanup audit's F2 finding (`rename.go`/`reallocate.go`'s path-substitution
helpers) — are excluded so this patch doesn't fail CI on debt it isn't scoped to fix. F2's
exclusion names the exact helpers to collapse; seven more pairs turned up purely from
enabling the linter (outside the original audit) and are flagged file-by-file for follow-up
triage rather than investigated here. `dupl` cannot catch every duplication shape — findings
F4, F7, and F9 from the same audit never fire under a token-sequence clone detector regardless
of threshold, confirmed empirically, not just asserted.

### Fixed — G-0422: documented and enforced the actual `projectionFindings` scope

`internal/verb/verb.go`'s package doc previously claimed, unconditionally, that every verb
runs `projectionFindings` before writing — false for 15 verb entry points across 9 files, by
design (git-history-dependent area rules unreachable from an in-memory projection, empty-diff
sovereign/audit-only acts with no content to project, purely structural multi-entity sweeps,
and the contract subsystem's narrower validation gate). The doc now states the actual scope
and its four reason categories, and a new `internal/policies/projection_findings_presence.go`
mechanically enforces it: every exported `internal/verb/*.go` entry point must call
`projectionFindings` (directly or via a same-package helper) unless it appears on a reviewed,
reasoned allowlist, so a future accidental omission fails CI instead of requiring another full
audit to rediscover.

### Fixed — G-0284: skill-coverage policy closes the namespace-subverb blind spot

`internal/policies/skill_coverage.go`'s AI-discoverability check previously walked only
top-level Cobra verbs, so a namespace subverb (`milestone depends-on`, `contract recipe
show`, `worktree add`, `add ac`, `acknowledge illegal`/`mistag`, `render roadmap`) had no
coverage or resolution check at all, and a skill body could reference an invalid subverb
(`aiwf contract bogus-subverb`) without ever failing. The verb-discovery walk now recurses
into every subcommand at every depth, and body-mention resolution validates the full `aiwf
<verb> <subverb>...` path — descending through namespace parents while still tolerating an
ordinary positional argument after a runnable command that also has children (`aiwf add
milestone`, `aiwf render roadmap`). A new axis requires every runnable subverb to be
documented, either via a resolved mention in a skill body or an allowlist entry.

### Fixed — G-0285: root `aiwf --help` banner synced with the registered command tree

The banner printed by `aiwf`, `aiwf --help`, and `aiwf help` had drifted from the actual
Cobra command tree: eight registered verbs (`acknowledge`, `archive`, `list`, `milestone`,
`retitle`, `rewidth`, `set-area`, `set-priority`) were absent, several `add`/`promote`
flags were undocumented, and the `update` verb's one-liner understated its current scope.
The banner now lists every verb and a curated set of value-taking flags, and a new policy
test (`TestPolicy_HelpBannerCoversVerbs` / `TestPolicy_HelpBannerCoversFlags`) walks the
live command tree on every CI run so a verb or flag added without a banner update fails
the build instead of silently drifting again.

### Fixed — G-0424: de-flaked the concurrent-writer-at-scale stress scenario

Internal test harness only — no user-facing change. `ConcurrentWriterAtScaleScenario`
(`internal/stresstest`) now retries a concurrent `aiwf cancel` that loses the repo-lock
race (exit 2 / `ErrBusy`) until it completes, instead of aborting the whole run on the
first busy loss, so the `go` workflow's `test` job no longer flakes under `-race -parallel
8` on a loaded runner.

### Changed — E-0067: cross-branch read path no longer scans collisions it discards

Filtered `aiwf list` and `aiwf check` no longer pay the O(entities × refs) cross-branch
collision scan that E-0060's read path introduced. A single `internal/trunk.ScanCrossBranch`
helper now composes the ref-hit union once and runs collision detection only for ids absent
from the local working tree — the only ids any consumer ever reads a collision for — so in
the common all-merged state the scan does zero blob-stat work. Cross-branch rows and check
findings are byte-identical to before. Relatedly, `aiwf show <cross-branch-id> --area X` now
evaluates the `--area` predicate against the resolving ref's real `area:` (for the kinds that
carry their own area) instead of always reporting the id untagged. `ADR-0035` records the
"collision detection scoped to the locally-absent id set" invariant this rests on; the
cross-branch **milestone** `--area` roll-up is deferred (G-0421).

### Added — E-0066: priority field on gaps and decisions, filterable and rendered

Gaps and decisions can now carry a closed-set `priority` (`urgent`/`high`/`medium`/`low`),
replacing the ad-hoc inline `Severity:` prose nothing could query. Set it at creation
(`aiwf add gap|decision --priority <level>`) or change it later (`aiwf set-priority <id>
<level>`, or `--clear` to unset). Filter by it on `aiwf list --priority <level>` and `aiwf
status --priority <level>`; it rides the JSON envelope's entity payload and `aiwf show`'s
text header; the HTML render (`aiwf render --format=html`) shows it as a badge on each
gap/decision's index row and detail page. `aiwf check`'s `priority-valid` and
`priority-not-applicable` rules are the mechanical backstop — a bad value or a `priority` on
a kind that doesn't carry one (only gap/decision do) is a finding, not silent drift. See
`ADR-0034` for the general "presence-scope check rule" pattern this introduced; sort-by-
priority ordering is deliberately deferred (G-0420).

### Added — E-0060: resolve cross-branch entity references at check and read time

A branch, worktree, or session can now validly reference an entity minted on
a different local branch or worktree — without waiting for a merge and
without copying the entity anywhere. `aiwf check`'s `refs-resolve`/
`body-prose-id` rules classify a reference to a locally-absent id as the
distinct, non-blocking `cross-branch-pending` subcode when it's known on
another local branch or remote-tracking ref, escalating to
`cross-branch-collision` (also non-blocking — see D-0036) when the same id
carries divergent content across refs, and re-escalating to a hard
`unresolved` if the source branch later disappears. `aiwf show`/`aiwf list`
are the read-side counterpart: they resolve and render such an id's content
live via `gitops.BlobReader`, visibly labeled as cross-branch, declining to
pick a side when content diverges — strictly read-only, no working-tree,
index, or ref write at any point. See `ADR-0030`.

### Added — E-0065: broadened the stress catalog's check-clean oracle and added a concurrent-race mode

G-0410 found two structural gaps in the correctness stress harness's oracle
coverage. Every scenario listed under `docs/initiatives/robustness-correctness-stress-testing.md`'s
concurrency tier now asserts its own curated check-clean baseline instead of
one shared pinned finding code — a domain-specific guard regression could
previously slip past `verb-sequence`'s generic oracle even though `aiwf
check` ran (confirmed empirically against a pre-fix G-0335 binary: 30/30
clean runs despite a real guard bypass). A new `concurrent-milestone-race`
scenario closes the deeper gap: N real subprocess actors race `aiwf
promote`/`aiwf cancel` against one shared milestone+AC, judged by a
two-signal oracle (refusal-reason matching plus real git-commit-order
causality) that distinguishes a legitimate race from a guard violation —
proven against a reintroduced, isolated copy of the G-0335 regression
(consistently ~13–19/30 detections, 0 false positives on a healthy binary).
Dev-only stress-testing tooling; no consumer-facing surface changed, except
that three legality-refusal paths (`aiwf promote` on an AC's illegal status/
tdd_phase transition; `aiwf cancel` on an already-terminal entity) now
correctly exit `1` (findings) instead of `2` (usage), matching every other
legality refusal in the CLI.

### Fixed — G-0401: verb-sequence stress walker now reliably creates its milestone

The `verb-sequence` stress scenario used to create its milestone entity only
after the epic finished its own full random walk — and since `stepPromote`
draws its target uniformly across the epic's entire closed status set
(including `done`/`cancelled`), the epic usually went terminal first, so the
milestone was silently skipped for most runs. That starved the walker's
already-rare exercise of `aiwf move` (the only kind it applies to). The
milestone is now created immediately after the epic, while the epic is still
freshly `proposed`, before either is walked — so milestone creation, and the
`move` coverage that depends on it, no longer depends on the epic's own walk.
The now-unreachable G-0398 refusal-tolerance this required is removed along
with it. Dev-only tooling; no production code touched.

### Fixed — G-0406: closed two real vacuity gaps in internal/stresstest's own tests

A partial `mutate-hunt` run against `internal/stresstest` surfaced two real gaps
in the harness's own test suite. The cross-worktree edit-body-race scenario's
real-binary test never independently confirmed its `conflicted` git-merge
outcome — a flipped polarity there passed by coincidence, since a genuine
conflict-marker file already contains both operators' draft text regardless of
which classification branch runs. A new test drives a real, non-conflicting
merge (one operator never edits) to exercise that other branch end-to-end. Two
verb-sequence dispatch counters were also asserted only "not zero," which
missed a decrement mutation that leaves them negative; both now assert a
positive count. Dev-only tooling; no production code touched.

### Fixed — G-0403: `mutate-hunt` no longer silently reports a clean run when it found nothing to mutate

The `mutate-hunt.yml` workflow's `pkg_pattern` input passed a trailing `/...`
straight through to `gremlins`, which could produce a zero-exit-code "No
results to report" (or a hard error, depending on the exact path shape) that
looked identical to "package scanned, nothing to flag" — including for the
workflow's own literal default. A trailing `/...` is now stripped before
invoking `gremlins`, and a new verification step fails the job outright if
the mutation report ends up empty, so a misscoped pattern can no longer pass
as a clean run.

### Added — G-0404: `make stress` target; stress-test harness documented in CLAUDE.md

`cmd/stresstest`'s own doc comment promised "built and invoked by hand (see
`make stress`)", but no such target existed. `make stress` now runs the whole
scenario catalog (`go run ./cmd/stresstest run --scenario all --repeat N`,
`STRESS_REPEAT` overrides the default). CLAUDE.md gains a "Stress-test
harness" section covering the one-line invocation, `list`/`run`/`compose`,
and the `--scenario`/`--repeat`/`--out`/`--module-root` flags. Dev-only
tooling; no production code touched.

### Added — E-0064: test coverage backfilled for every untested CLI-verb error-handling branch

Closes G-0386: every branch `internal/policies/branch_coverage_audit.go`'s
diff-scoped audit flagged against the pre-M-0238/AC-3 baseline (188 branches
across 39 files, surfaced when a mechanical print-call migration touched
lines nothing had ever exercised) now carries either a real regression test
or an honest `//coverage:ignore <reason>` naming the specific untestable
condition. Every milestone listed in `wrap.md` contributed: shared failure
fixtures for root/actor-resolution failure, repo-lock contention, a
malformed/corrupt tree, and a bad `--format` flag; then per-verb-group
backfill across entity-lifecycle, contract, diagnostic/introspection, and
bulk-input verbs. No verb's error-handling *behavior* changed — this is
coverage debt closed, not a functional change.

### Fixed — G-0413: ritual worktree creation now relocates the harness session

`aiwf worktree add` creates a git worktree and materializes rituals into it, but
never moved the calling Claude Code session into it — only the harness's own
`EnterWorktree` tool does that, and no ritual skill invoked it. A worktree entered
by a plain shell `cd` after `aiwf worktree add` was invisible to the statusline
(which reads the harness session's own cwd), to the session-exit keep/remove
prompt, and to cwd-dependent caches. `aiwfx-start-milestone`, `aiwfx-start-epic`,
and `wf-patch` now capture the created path via `aiwf worktree add --print-path`
and chain `EnterWorktree(path: ...)` as an explicit second step wherever the
calling session itself keeps working in the new worktree.

### Fixed — G-0335: promote to cancelled now enforces a milestone's open-AC guard

`aiwf promote <milestone> cancelled` used to bypass `aiwf cancel`'s guard against
cancelling a milestone that still carries an open acceptance criterion — the two
surfaces disagreed on the same transition, so the guard was trivially bypassable.
`aiwf promote` now refuses the same way, mirroring the epic-level fix from
G-0393/G-0394. `aiwf check` also gained a new standing finding,
`milestone-cancelled-incomplete-acs`, as the defense-in-depth backstop for a
milestone that reaches `cancelled` with an open AC by some path outside the verb
layer (a hand-edit, a pre-fix binary) — mirroring the existing
`milestone-done-incomplete-acs` rule for the `done` counterpart.

### Changed — E-0063: entity path-links are rewritten on move, not left to rot

`archive`, `rename`, `retitle`, and `reallocate` now rewrite the markdown
link *destinations* in every entity body affected by a move — not just the
moved entity's own frontmatter and prose references. A link like
`[the loader gap](../work/gaps/G-0045-slug.md)` used to bake a static
relative filesystem path into prose that nothing revisited when its target
moved; a bare id reference already survived a move for free, but a
path-link rotted silently. A new shared, pure, idempotent primitive
(`internal/verb/linkrewrite.go`, generalized from `rewidth`'s region-splitter)
recomputes relative and root-relative destinations against each linking
file's own directory, handles `#fragment`/`?query` suffixes, and leaves
prose, inline code, fenced code, URLs, and non-entity links untouched.
`reallocate`'s existing reference rewrite is unified onto the same
primitive for link-region precision. See `wrap.md` under
`work/epics/E-0063-rewrite-entity-path-links-on-move-to-keep-them-durable/`
for the full milestone list. Decision recorded in `ADR-0033`.

### Fixed — G-0377: Apply's staged-conflict guard now catches edits nested inside a directory move

The pre-flight guard that refuses `aiwf`'s directory-moving verbs (`reallocate`,
`rewidth`) when the user has pre-staged content only compared staged paths
against a moved directory's own source/destination path, missing files nested
inside it — even though the verb's actual commit sweeps every nested file in
via a recursive walk. A staged edit to a file nested inside a directory about
to be moved is now flagged and refused, same as an exact-path conflict.

### Fixed — G-0408: mutate-hunt's scoped-dispatch file-group partition now covers every file

`mutate-hunt.yml`'s documented four-group split for scoped `internal/stresstest`
dispatches missed `promote_on_wrong_branch_detection.go`, a file added after the
groups were originally derived — it fell through every group's exclude pattern
and got mutated redundantly in all four dispatches instead of exactly one. Now
folded into the shared-infra group, with a note on where new files belong.

### Added — G-0269: pre-commit branch guard on epic and milestone activation promotes

`aiwf promote` now refuses, before committing, an epic `proposed -> active`
or milestone `-> in_progress` promote whose current branch doesn't match
the ADR-0010 expected parent branch (trunk for an epic, the parent
epic's ritual branch for a milestone) — the same shared-worktree /
concurrent-session race that G-0270's `promote-on-wrong-branch` check
detects post-hoc is now refused synchronously, before the commit lands.
`--force --reason "..."` remains the sovereign (human-only) override.

### Fixed — G-0270: promote-on-wrong-branch now detects an activation commit on any wrong branch, from any checkout

The `promote-on-wrong-branch` check no longer relies on enumerating and
name-matching local branches to decide where an epic- or milestone-
activation commit landed. It now asks the shared commit graph directly
whether the commit is an ancestor of the expected parent branch's tip —
so a misplaced activation is caught even when it lands on an
arbitrarily-named branch (not just a recognized `epic/`/`milestone/`
one), and even when `aiwf check` is run from a different branch or
worktree than the one the commit actually landed on. Previously, both
conditions caused the check to stay silent. Also fixes a related bug
where `isolation-escape` and `promote-on-wrong-branch` treated the
literal string `"main"` as trunk regardless of the configured trunk
branch name, silently mis-excluding a differently-named trunk branch
from ritual-branch enumeration.

### Added — G-0407: prebuilt-binary reuse for mutate-hunt

`internal/stresstest`'s `sharedTestBinary`/`sharedLockHolderBinary` helpers
now check `AIWF_STRESSTEST_PREBUILT_BINARY`/`AIWF_STRESSTEST_PREBUILT_LOCKHOLDER_BINARY`
first, using that path directly when set to an existing file instead of
building. `mutate-hunt.yml` builds both binaries once and exports their
paths, so a mutation-testing run against `internal/stresstest` no longer
rebuilds them per mutant. Unset in every other invocation (local dev, CI's
regular test job), where the helpers build as before.

### Added — G-0407: scoped multi-dispatch input for mutate-hunt

`mutate-hunt.yml`'s `workflow_dispatch` now accepts an optional
`exclude_files` input, wired to gremlins' `--exclude-files`. A dispatch can
scope to one file group of a package too large to finish inside the job
timeout in one run — leaving the input empty keeps today's single-dispatch
behavior unchanged.

### Fixed — G-0308: promote-on-wrong-branch no longer mis-attributes commits across a reallocation

The `promote-on-wrong-branch` check now resolves a promote commit's
`aiwf-entity:` trailer forward through any reallocation before comparing it
against the expected parent branch. Previously, a pre-reallocation commit
that carried a since-freed id could be mis-attributed to whatever unrelated
entity later reclaimed that id, producing a false-positive finding against a
commit that had correctly landed on its real parent branch at the time.

### Fixed — G-0329: committing verbs refuse to run during a pending merge/cherry-pick/revert/rebase

Any apply-routed verb (`promote`, `add`, `archive`, `cancel`, `reallocate`,
`edit-body`, etc.) now checks the repo's gitdir before mutating anything, and
refuses with a clear error if a merge, cherry-pick, revert, or rebase is
already in progress — rather than committing on top of it and leaving the
in-progress operation's markers (`MERGE_HEAD` and friends) silently stale.
The check resolves the worktree-specific gitdir, so it correctly scopes to
each linked worktree independently.

### Changed — G-0402: shipped guidance and the builder agent now state that entity files are verb- and template-managed

The always-on guidance fragment gains a dedicated rule that entity files are
verb- and template-managed: create via `aiwf add` and fill the body from the
canonical `.claude/templates/<kind>.md`, edit body prose via `aiwf edit-body`,
and change frontmatter only through the structured verbs — never hand-write a
file under `work/`, and never author an entity by copying a neighboring one as
a template (which drifts from the canonical shape and can drop its H1 / header).
The `builder` role agent carries the same reminder. This closes the push-surface
gap where an agent authoring an entity by copying a neighbor never encountered
the discipline, which previously lived only inside the verb skills it had to
already reach for.

### Added — E-0062: on-demand correctness stress harness

A new `cmd/stresstest` binary drives the compiled `aiwf` binary as a real
subprocess against disposable git repos, on demand (never scheduled, never
part of `cmd/aiwf`). 14 scenarios cover four correctness-risk mechanisms:
true simultaneity (goroutine/process fan-out racing `repolock` — id
allocation, cross-worktree races, a `move`-across-two-epics race), divergent
worktrees reconciled later, fault injection via external observation
(`kill -9`, disk-full, permission-denied), and a sequential FSM random walk
driving `promote`/`rename`/`retitle`/`archive`/`move` through many legal
transitions with a post-step invariant cross-checking `aiwf list` against
ground truth. Every scenario has a deterministic pass/fail oracle;
`cmd/stresstest run --scenario <name>|all --repeat N` is the entry point.
See `wrap.md` under `work/epics/E-0062-correctness-stress-harness/` for the
full milestone list and the follow-up gaps this harness surfaced.

### Added — G-0393 / G-0394: epic promote to a terminal status, and archive, both refuse to strand a non-terminal milestone

`aiwf promote <epic> done` and `aiwf promote <epic> cancelled` now refuse when
the epic still owns a non-terminal child milestone, mirroring the existing
`aiwf cancel` guard (D-0003) onto both of Promote's terminal targets — the
operator must cancel or complete each listed milestone first. The guard runs
**unconditionally**, with no `--force` bypass, matching Cancel's own guard: force
relaxes FSM-transition legality, not this structural children precondition. As
defense-in-depth, `aiwf archive` independently declines to sweep an epic whose
subtree still owns a non-terminal milestone (no `--force` of its own), so a
hand-edited epic can no longer strand that milestone in `archive/`; the sweep's
NoOp message now names any skipped epic and its offending children instead of
misreporting the tree as converged. A new standing `aiwf check` rule,
`epic-terminal-non-terminal-children`, additionally catches the state
regardless of how it was reached — including in the active tree, not just at
archive time.

### Fixed — stale path-links in ADR-0008, ADR-0011, ADR-0016 to since-archived/rewidth'd entities

Four references across three ADRs pointed at entities that have since archived
or been rewidth'd (a gap moved and renumbered, an epic archived, another gap
archived), so the links no longer resolved. Rewritten as bare id citations
(`G-0093`, `E-0033`, `E-0031`, `G-0182`) instead of relative paths — archive-
proof, since `aiwf show <id>` / `aiwf history <id>` resolve an id across active
and archive by construction, unlike a hardcoded path.

### Added — G-0390: wf-doc-lint gains link-integrity, CLI-drift, and structural checks; scope widens to root narrative files

`wf-doc-lint` now runs seven mechanical heuristics instead of four: the original
code-reference drift, removed-feature docs, orphan documents, and documentation
TODOs, plus three new ones — markdown link integrity (broken intra-repo links,
broken anchors, broken source-file links), CLI-invocation resolution (a
backticked `aiwf <verb>` in docs must resolve against the binary's own
`--help`), and structural checks (table-of-contents drift, heading-hierarchy
sanity). The default docs root also widens from `docs/`-only to `docs/` plus
the repo's hand-authored root narrative files (`README.md`, `CONTRIBUTING.md`),
while generated/gitignored root files (`ROADMAP.md`, `STATUS.md`,
`WHITEBOARD.md`, `TODO.md`) and the append-only `CHANGELOG.md` stay explicitly
out of scope.

### Added — E-0061: opt-in diagnostic logging with a per-invocation correlation id

`aiwf` now has a retrace-ready diagnostic surface: opt-in, default-off structured
logging (`AIWF_LOG`/`AIWF_LOG_FORMAT`/`AIWF_LOG_FILE`, or `aiwf.yaml`'s `logging:`
block) to a daily-rotated file under `$XDG_STATE_HOME`, with every bare-stderr call
site migrated to it or to the operator-facing text path (backed by a `forbidigo`
lint rule and an independent policy so the discipline holds even if the linter is
ever disabled). Every mutating verb's JSON envelope now carries a `correlation_id`
matching that invocation's own log lines, plus verb-appropriate metadata
(`entity_id`/`from`/`to` and similar); a new `--trace` flag surfaces per-phase
timings without configuring logging first. ADR-0017 (opt-in slog diagnostic
logging) reads `accepted`. Closes G-0223, G-0232, G-0382; see every milestone
listed in `work/epics/E-0061-diagnostic-logging-and-correlation/wrap.md`.

## [0.26.2] — 2026-07-07

### Changed — G-0384: `aiwfx-release`'s push gates hand off to the orchestrating session

The `deployer` agent card and the `aiwfx-release` ritual's two push gates (the
release-prep commit, the tag) used to run `git push` from within the dispatched
subagent's own tool context. That context's sandboxed network layer has stalled on
the push write before (reads succeed; the write hangs). Both push gates — and the
deployer card's constraints — now instruct handing the exact approved command back
to the orchestrating session to execute instead.

## [0.26.1] — 2026-07-07

### Changed — G-0381: `aiwfx-start-epic` gates sovereign promotion instead of handing it off

The `aiwfx-start-epic` ritual's activation step used to instruct the AI assistant to
refuse `aiwf promote E-NN active` and hand the command off to the operator to type
themselves. It now presents the exact command as an explicit approve/deny gate and,
on approval, runs it directly — no `--actor` override, so the commit still resolves
to the operator's own identity exactly as if they had typed it. The kernel's
sovereignty rule (human-only actor unless `--force --reason` is used) is unchanged;
only the ritual's handling of the ordinary, non-delegated case changed.

## [0.26.0] — 2026-07-07

### Fixed — G-0277: `aiwf status` flags stale milestone status vs. an unmerged epic worktree

The default `aiwf status` view (text and markdown) now annotates a milestone's row
when a sibling epic-branch worktree carries a different, more current status than
the current checkout's own copy — e.g. `M-0171 — ... [draft] · done on the epic
E-0043 worktree` — instead of silently presenting the current checkout's copy as
ground truth with only a soft, easy-to-miss footer hinting at `aiwf status
--worktrees`.

### Added — E-0059: atomic ritual materialization at worktree creation

A freshly-cut git worktree now carries the same materialized `.claude/skills/`,
`.claude/agents/`, `.claude/templates/`, and `.claude/aiwf-guidance.md` as the main
checkout, atomically, via the new `aiwf worktree add` verb — every ritual call site in
this repo (`aiwfx-start-milestone`, `wf-patch`, CLAUDE.md's own guidance) is rewired to
it. A generalized, consent-gated hook registry (`aiwf.yaml`'s `hooks:` block,
ADR-0032) lets `aiwf init`/`update` materialize and wire Claude Code hook scripts
per-hook, with its first concrete entry: a `SessionStart`/`SubagentStart` hook that
warns (without blocking) when a session starts inside a worktree whose rituals aren't
materialized. Closes G-0374; see every milestone listed in
`work/epics/E-0059-*/wrap.md`.

### Fixed — G-0378: `ids-unique/trunk-collision` now recognizes a rename landed on trunk after a branch forked

Previously, the `trunk-collision` check only recognized a rename the *branch itself* committed
relative to trunk — a rename landed directly on trunk (e.g. `aiwf retitle`) after a feature branch
had already forked away from it produced a false-positive collision, and the only documented
remediation (`aiwf reallocate`) made it worse by creating a genuine duplicate entity. `aiwf check`
now also detects trunk-side renames via a trailer-only walk (no content-similarity fallback, to keep
a real cross-branch collision from ever being silently misclassified as a rename); the git work is
skipped entirely when no working-tree id is even in dispute against trunk, so this adds no cost to
the common case.

### Added — G-0380: STATUS.md gains a today's-work / since-release activity digest

`aiwf status --format=md` (the source of STATUS.md) had no curated summary of what happened
*today* or *since the project's last release* — a reader had to scan the count-bounded "Recent
activity" tail or `git log` by hand. Two new sections now render between the health line and "In
flight": "Today's work" (falling back to "Yesterday's work" when today has no qualifying
activity — a single hop, never further) and "Since last release (vX.Y.Z)" (or "Since project
start" when no release tag exists yet). Each shows three facts read from commit trailers and the
loaded tree — gaps opened, gaps closed, and ADRs created (with the ADR's current status) — purely
factual, with no release-readiness heuristic.

### Fixed — G-0379: `ids-unique/trunk-collision` hint no longer always tells you to reallocate

The hint for a `trunk-collision` finding fell through to the bare `ids-unique` remediation —
*"run `aiwf reallocate <path>`"* — for every case, including the common one where a rename landed
on trunk after the branch forked (G-0378): reallocating there renames the branch's otherwise-correct
copy and creates a genuine duplicate entity instead of resolving anything. The finding now carries a
subcode-specific hint that leads with checking whether the trunk-side path is a rename of the
branch's entity since the fork (`git log --diff-filter=R --follow` or attempting the merge directly),
and only recommends `aiwf reallocate` once the two paths are confirmed genuinely unrelated. CLAUDE.md's
merge-time collision-resolution guidance carries the same caveat.

### Changed — E-0045: verb commits build via a temp-index + `commit-tree` primitive, not `git stash`

Every mutating verb isolated its commit via `git stash push --staged` + `git commit`, fragile on
staged renames and untracked-path collisions (G-0275's silent half-states). Verb commits now build
via a plumbing primitive — a throwaway `GIT_INDEX_FILE`, never touching the live index or worktree
— with `gitops.CommitVerbChange` as the one exported seam for the whole sequence (commit-tree, a
best-effort post-commit hook, live-index reconciliation). `commit.gpgsign` parity is explicit,
since plumbing doesn't inherit it the way `git commit` does. A structural check
(`PolicyCommitConstructionSingleSeam`) pins the seam as the sole commit-construction path. The
opt-in second consumer this substrate was built to support — filing gaps onto a never-checked-out
ref — is deferred rather than built now; see every milestone listed in
`work/epics/E-0045-plumbing-based-commit-construction-for-aiwf-verbs/wrap.md`.

### Fixed — G-0371: `wf-vacuity`'s mutation probe now names a safe revert mechanism

The mutation probe's revert step named no safe mechanism, so a reviewer filled the gap with
`git stash`/`pop` against a working tree shared with a pending commit — a plain stash/pop restores
content unstaged regardless of prior staged state, and once silently desynced the index from what
actually landed (a commit missing its fix, caught only by after-the-fact inspection). `wf-vacuity`
now specifies capturing pre-mutation content directly (or via `git show HEAD:<path>`) and writing it
back byte-for-byte, and forbids `git stash`/`checkout`/`restore` as reverts. `wf-patch` adds an
orchestrator-side backstop — a diff fingerprint captured before dispatching a reviewer, re-verified
at the commit gate and again immediately before `git commit` — plus a reviewer-dispatch contract (no
shared-tree mutation; use `git show` or an isolated worktree instead), mirrored in `wf-tdd-cycle`'s
vacuity check, the ritual's other required call site.

### Changed — G-0372: `aiwf check` drops two unconditional-but-wasted git costs

`gitops.BulkRevwalk` (the fsm-history-consistent git walk) no longer requests `-m`, which forced
a separate diff record per parent for every merge commit even though every current consumer
discards merge-commit observations unconditionally — a pure cost with no observable effect.
`WalkAcknowledgedMistags` (the area-mistag acknowledgment gather) no longer spawns its own `git
log HEAD` subprocess; it now derives the same result from the HEAD walk `aiwf check` already
computes once per invocation. Together these measurably reduce `aiwf check`'s wall-clock cost on
repos with sizeable history, with no change to which findings are reported. This does not resolve
G-0372's full scope (every history-walking rule still walks from scratch on each invocation) —
only these two provably-safe reductions.

### Fixed — G-0367: `aiwf init/update --statusline` gates untagged binaries before a shared-scope write

`--statusline` always rendered and wrote to the running binary's embedded version with no ordering
check at all — unlike the upgrade-only auto-refresh (`aiwf update`'s passive refresh), which skips
whenever the two versions can't be ordered. A dev/worktree build's untagged version (e.g.
`<branch>@<sha>[-dirty]`) landed unconditionally in the shared, cross-project user scope regardless.
`--statusline` now requires confirmation (an interactive `[y/N]` prompt on a TTY, or the new
`--allow-untagged-statusline` flag otherwise) before writing when the running binary's version is
untagged; a tagged release binary is unaffected and still writes unconditionally, as before.

### Fixed — G-0373: `aiwfx-release`'s CI-green check is stack-neutral, not Go-specific

The pre-release CI-green check named `go.yml` as "the primary Go workflow", grepped
`*.go`/`go.mod`/`go.sum` to find "the most recent Go-affecting commit", and cited a
`release(aiwf): vX.Y.Z` example commit — aiwf's own commit scope, meaningless in a consumer
repo. Every `aiwfx-*` ritual materializes into consumer repos of any language via `aiwf
init`/`update`; the check now asks for the project's own primary CI workflow and build-input
files, substituting the Go example only as an illustration.

## [0.25.0] — 2026-07-05

### Added — E-0057: consumer-discoverable `aiwf.yaml` schema via a generated `aiwf.example.yaml`

Every `aiwf.yaml` config block was previously documented only in Go struct doc comments — invisible
to a consumer unless they read aiwf's source. `aiwf init` now scaffolds a fresh `aiwf.yaml` as a
fully-commented reference (every block, its default, and a one-line description), generated from the
same struct-derived schema model that decodes the file, so a newly-added field can't ship
undocumented. An existing `aiwf.yaml` is never rewritten; instead, `aiwf init`/`aiwf update` write and
refresh a gitignored `aiwf.example.yaml` sibling every run, so the reference never goes stale.
`aiwf init --help` documents the idempotent re-run contract. Ratified in ADR-0027 (generated sibling
over in-file regeneration, extending ADR-0015's posture). Closes G-0360; see every milestone listed in
`work/epics/E-0057-*/wrap.md`.

### Fixed — G-0363: epic-spec template no longer ships a `completed:` key the strict decoder rejects

The embedded epic-spec template scaffolded a `completed:` frontmatter field that no entity struct
field accepts; filling it in verbatim and running `aiwf check` produced a hard `load-error` instead
of a clean tree. The stray key is dropped from the template.

### Changed — G-0361: `aiwfx-release` routes release-cutting intent to the `deployer` agent

`aiwfx-release`'s trigger phrases and "When to use" section now cover common release-cutting
language ("let's ship", "let's release") and explicitly delegate to the `deployer` subagent
instead of running inline — so the agent's configurable model/effort tier (`aiwf.yaml`'s `agents:`
block) actually applies, and the release ritual runs in its own context budget rather than the
calling session's.

### Fixed — G-0352: statusline token count sources from the stdin `context_window` field, not the transcript

The statusline's token segment previously replayed the last assistant `usage` block from the
transcript, so it stayed stale for one render after `/compact`. It now reads Claude Code's own
`context_window.total_input_tokens` / `used_percentage` from stdin, removing the transcript walk
and the BSD/GNU `tail -r`/`tac` portability dance entirely — there is no fallback source left;
a missing or malformed `context_window` field degrades independently to 0 rather than erroring.

### Fixed — G-0332: `aiwf status --worktrees` renders full epic altitude from an epic worktree, regardless of the checked-out branch

Rendering keyed off the checked-out branch name, so an epic worktree with a milestone branch
checked out inside it — the common one-worktree-rotating-branches workflow — collapsed to a
milestone-only view instead of the whole-epic view. The worktree's directory path now drives the
altitude; the checked-out milestone is overlaid as a marker with its ACs expanded, while sibling
milestones stay collapsed to their status badge.

### Fixed — G-0364: `aiwf add ac` no longer misplaces new AC headings past a trailing section

`aiwf add ac` appended a new `AC-N` heading at absolute body-end, so on milestone templates that
place other sections after `Acceptance criteria` (Constraints, Work log, ...), the new heading
landed outside `entity-body-empty`'s scan window and the check falsely reported the section as
empty despite genuine AC content. The heading now inserts inside the `Acceptance criteria` section
itself, via a new `SectionLineBounds` boundary helper.

### Changed — G-0365: `wf-patch` requires a CHANGELOG entry, every time

`wf-patch` had no step adding a `CHANGELOG.md` entry, and unlike a milestone (whose change can
roll up into its parent epic's entry at wrap time), a patch has no parent to roll up into — so a
skipped entry here was permanent. The ritual now has a mandatory "Add a CHANGELOG entry" step
(step 4): every patch adds one under `## [Unreleased]`, with a minimal one-line form allowed for
genuinely internal-only changes, never a full skip. Six patches merged before this fix
(G-0363, G-0361, G-0352, G-0332, G-0364, G-0350) are backfilled above.

### Changed — G-0350: `aiwf render roadmap --write` only writes; it no longer commits

`--write` previously coupled regenerating `ROADMAP.md` with committing it as one atomic step (and
refused to run on a dirty tree), even though the wrap rituals described the step as "no gate
needed" — silently contradicting that framing with a real commit. The verb now only writes the
file; committing is the caller's already-gated concern, and the wrap rituals stage/commit the
regenerated file as part of their existing declared-sequence gate.

## [0.24.1] — 2026-07-04

### Changed — G-0359: reconcile-before-merge is a checklist, not a paragraph

`wf-patch`'s reconcile-before-merge instruction was a ~180-word argued paragraph nested inside a
bullet — easy to skim past at the exact point of use. It now has its own heading in `wf-patch`,
`aiwfx-wrap-epic`, and `aiwfx-wrap-milestone`, placed immediately before the merge step, with the
rationale stripped to a plain checklist. "Fast-forward" language is retired (every merge in this
repo's history is `--no-ff`), and `wf-patch` now hardcodes `git merge --no-ff --no-commit` instead
of deferring to an unwritten project policy, matching its sibling rituals.

### Changed — G-0271: start-milestone frames step 7 as a readiness check, not self-review

`aiwfx-start-milestone` step 7 previously read as author "self-review"; it now reads as a
"readiness check before handoff" that forward-references the authoritative independent two-lens
review in `aiwfx-wrap-milestone`. The reframing is propagated to `aiwfx-wrap-milestone`'s
cross-references and the builder agent card.

### Fixed — G-0224: start rituals cite a live authorize-preflight finding code

`aiwfx-start-epic` and `aiwfx-start-milestone` named `branch-not-found`, a code the authorize
preflight never constructs. Both now name the live `rung-pair-illegal` code, and note
`branch-context-required` for the omitted-`--branch` case.

### Fixed — G-0199: every finding hint names its exact remediation command

Roughly a third of `aiwf check` finding hints named a field or config to change without naming
which command does it. Every hint now carries a backtick-delimited `aiwf …` / `git …` invocation
(with placeholder ids), or names `aiwf check` / `aiwf contract verify` as the re-validation step
for config-only fixes. Finding shapes and counts are unchanged — hint text only.

## [0.24.0] — 2026-07-03

### Added — G-0353: per-agent model/effort tiering via `aiwf.yaml`

A new `agents:` block in `aiwf.yaml` lets you pin a shipped role agent (builder, reviewer,
planner, deployer) to a specific model tier and reasoning effort — e.g. `reviewer: {model:
sonnet, effort: high}`. `aiwf init` / `aiwf update` inject the configured values into the
materialized agent-card frontmatter under `.claude/agents/`, so tiering an agent is a config
edit instead of a hand-edit the next `update` clobbers. An omitted field inherits the session
default; an unrecognized agent name is reported in the step ledger and ignored. Advisory only —
never load-bearing for a guarantee.

### Added — G-0326: refuse empty load-bearing bodies on gap/decision/ADR/contract creation

`aiwf add` now refuses to create a gap, decision, ADR, or contract whose body has an empty
required section — these kinds have no draft phase, so a hollow body was referenceable
immediately with no way to backfill it later. A new inline `--body` flag lets quick captures
skip `--body-file`; `--force --reason "..."` overrides the gate and records the override in the
create commit. The underlying `entity-body-empty` check finding is now unconditionally `error`
severity for these four kinds (previously `warning` unless `tdd.strict` was set).
**Upgrade impact:** if your tree already has a gap, decision, ADR, or contract with an empty
required body section, `aiwf check` (and the pre-push hook) will start failing on it after
upgrading, even with no `aiwf.yaml` change on your part — fix with `aiwf edit-body <id>`.

### Added — G-0354: `aiwf update --remove` for statusline scope cleanup

`aiwf doctor` could detect a statusline wired into both project and user scope, but there was
no verb to fix it short of hand-editing `settings.json` and deleting the script. `aiwf update
--remove` (paired with `--scope`) inspects both the script and the settings key first and
refuses the whole call unless both look aiwf-authored (or `--force` is given), so a mixed
aiwf/foreign pair is never partially torn down.

### Added — G-0351: `aiwfx-handoff` skill for `/compact` priming

A new advisory ritual skill, `aiwfx-handoff`, emits a short paste-ready prime block for
`/compact` — the live reasoning thread, session gotchas, and the exact next action, plus
pointers into the tree (`aiwf show`/`status`/`history`) for durable state, so the block can't
drift into a second source of truth. It fires on request and is referenced from
`aiwfx-wrap-milestone` and the AC boundary in `aiwfx-start-milestone`.

### Changed — G-0346: wrap rituals reconcile mainline before merging

`wf-patch`, `aiwfx-wrap-milestone`, and `aiwfx-wrap-epic` previously merged a ritual branch onto
a checkout of its integration target directly — if the target had diverged, conflicts were
resolved on the target itself with no validated gate re-run, so "gate green before merge" could
pass vacuously. These rituals now integrate the target into the branch first, re-run the full
local gate there, then merge, so the target only ever receives an already-validated result. The
reconcile step compares against local `main` (not `origin/main`) with a fetch + fast-forward
preamble immediately before the merge.

### Changed — G-0293: milestone AC implementation commits land per-AC, not bundled at wrap

`aiwfx-start-milestone`'s per-AC loop now commits each acceptance criterion's implementation
code on the milestone branch as it completes, instead of deferring (and never actually landing)
that commit until wrap. `wf-tdd-cycle`'s record step stops at `phase: done` and no longer
promotes an AC to `met` or cites a commit SHA before the commit exists.

### Changed — G-0314: streamlined TDD phase-promote cadence is now the default

Acceptance-criterion phase promotes (`red`/`green`/`done`/`met`) on `tdd: required` milestones
now flow live and ungated by default in the shipped guidance — previously this relief only
applied inside the aiwf repo itself via a non-shipping override.

### Changed — G-0356: bless-mode guidance for reviewable body-edit commits

The shipped guidance and the `aiwf-edit-body` skill now recommend "bless mode" for body edits:
edit the working tree, let the human review the diff, then commit via `aiwf edit-body <id>` —
giving a reviewable-diff gate to a mutation that previously only offered a commit-on-stated-intent
path.

### Fixed — G-0355: `aiwf promote --by-commit` refuses SHAs unreachable from HEAD

`--by-commit` previously only checked that the given SHA resolved to a real commit, so a gap
closure could record `addressed_by_commit` for a commit the current history doesn't actually
contain (possible when a wrap merge fails to land but a batched tracker-closure still runs). The
non-force path now requires the SHA to be an ancestor of HEAD; `--force` still bypasses this for
documented cross-repo / unmerged-branch cases.

## [0.23.0] — 2026-07-03

### Changed — E-0056: shipped consumer surfaces free of aiwf-internal ids, history, and dead links

The `skill-body-id` chokepoint now covers every surface `aiwf init` / `aiwf update`
materializes into a consumer's `.claude/` — skill bodies *and* their `description:`
frontmatter, entity templates, role-agent cards, the always-on guidance fragment, and the
statusline comments — not just `SKILL.md` bodies (M-0227). The shipped skills, templates,
and statusline carry no aiwf-internal entity ids, development history, rationale, or
war-stories (M-0227, M-0228), and no dead repo-relative doc-links: a new guard bars any
repo-relative markdown link in a shipped skill, and the reference discipline is stated in
`aiwfx-record-decision` (M-0229). Closes the epic seed G-0348 and G-0315.

### Changed — E-0054: fast read paths (single-pass render walk + read-verb grep guard)

- `aiwf render --format=html` now runs in ~4.5s instead of ~35 min on a ~700-entity tree
  (M-0221): its per-entity `git log` history fan-out collapses into one shared HEAD-history
  walk bucketed in memory. Output is byte-identical.
- `aiwf history` and `aiwf show` skip the repo-wide authorize-opener `git log` scan unless
  the entity's events reference a scope (M-0223) — roughly ~44% / ~32% faster on scopeless
  entities. The two near-duplicate grep implementations are consolidated into one shared
  helper. Output is byte-identical.

## [0.22.0] — 2026-07-03

### Changed — G-0344: version-stamped statusline with upgrade-only auto-refresh

The embedded statusline script now carries an `# aiwf-statusline version:` marker stamped
with the binary's version at materialization time. A plain `aiwf update` (no `--statusline`)
auto-refreshes an already-installed, aiwf-marked copy in place — but only when the binary's
version is newer-or-equal to the installed stamp, so an older-version container can never
silently downgrade a statusline shared across a `~/.claude` bind mount (and unorderable
dev/pre-release builds never act). Initial install and `settings.json` wiring still require
the explicit `--statusline` opt-in (ADR-0015 consent unchanged). `aiwf doctor` now reports
the installed-vs-binary statusline version relationship (refresh-available, or
installed-is-newer/not-downgraded) alongside a body-drift check that ignores the version
marker line.

### Added — E-0055: installation-health stoplight in the statusline

`aiwf doctor` now surfaces its warnings and errors as structured problems and writes them
to `.claude/health.aiwf.json` (the fixed ai-dotfiles per-producer schema), refreshed on
`aiwf update` and on demand via `aiwf doctor --write-health`. The aiwf-aware statusline
reads and unions `.claude/health.*.json` and prefixes the line with a four-state
installation-health stoplight — green `●` healthy, yellow `▲` warning, red `▲` error, gray
`●` unknown — at the maximum severity, never running a check on the render path. This
supersedes the earlier tree-check `⚠` glyph (M-0193), which surfaced planning-tree drift
and rendered nothing when healthy (ADR-0026).

### Fixed — G-0345: rich body templates discoverable to the ritual skills

The `aiwfx-record-decision`, `aiwfx-plan-epic`, and `aiwfx-plan-milestones` skills
pointed at their rich body template by an authoring-relative path — "this plugin's
`templates/…`" — that does not resolve in a consumer repo, where the template is
materialized (and gitignored) at `.claude/templates/<kind>.md`. An assistant that
couldn't find it would hand-copy an existing entity, drifting from the canonical
template and dropping its H1/date header. The skills now cite the materialized path
with an `aiwf update` self-heal, and the `aiwf-add` skill gains a per-kind
"Locating the rich body template" note. Obsolete "plugin" wording (the rituals ship
as one embedded snapshot, not a live plugin) is dropped across the affected skills.

## [0.21.1] — 2026-07-02

### Fixed — G-0339: `aiwf contract` subverbs rejected by their own commit-msg hook

The four `aiwf contract` subverbs — `recipe install`, `recipe remove`, `bind`,
and `unbind` — stamped an `aiwf-verb:` trailer (`recipe-install`,
`recipe-remove`, `bind`, `unbind`) that was absent from the closed verb set the
trailer-verb check derives from the command tree. In any repo initialized with
the `commit-msg` hook (v0.21.0's G-0218 chokepoint), each verb's own commit was
refused and the verb aborted, leaving the contract feature unusable. The
trailers now carry the full hyphen-joined command path
(`contract-recipe-install`, `contract-recipe-remove`, `contract-bind`,
`contract-unbind`), agreeing with the single mechanical source of truth. A new
policy test asserts every verb's stamped trailer is a member of the registered
set, so the class cannot recur.

## [0.21.0] — 2026-07-02

### Changed — E-0053: faster `aiwf check`

`aiwf check` now derives each commit's git history once per run instead of
per entity (M-0216), cutting git-subprocess fan-out on large planning trees;
findings stay byte-identical (a pure performance change). The
`internal/cli/integration` test suite is also ~25% faster (`go test
-parallel 8 ./...` 93s → 70s) after re-fixturing a redundant 35s real-tree
check rendering test to a synthetic fixture and sharing the built binary
across check tests (M-0220). Three further candidate optimizations
(M-0217/M-0218/M-0219) were measured and dropped as not worth the risk.

### Added — E-0048: skill & ritual content-integrity chokepoints

Five mechanical chokepoints now keep shipped skill / ritual / guidance content
from drifting: the skill-body id-reference check (pre-push `aiwf check`), the
finding-code documented-superset policy, the skill-edit→structural-test backstop,
the trailered-commit drift chokepoint, and the guidance operating-anchor
chokepoint. The content defects a 2026-06-28 audit found across the verb skills,
the `wf-*` engineering rituals, the planning rituals, the devcontainer
onboarding banner, and `CLAUDE.md` are corrected, and consumer-operating guidance
(such as the cross-branch id-allocation workflow) now ships via the embedded
guidance source rather than living only in this repo's `CLAUDE.md`.

### Fixed — G-0337: statusline resolves in git worktrees

`aiwf init/update --statusline` now defaults to **user scope**
(`$HOME/.claude/statusline.sh`), which resolves from any working directory —
including the git worktrees aiwf's own epic/milestone rituals run in, where
the previous cwd-relative project-scope command silently rendered a blank
statusline. Project scope stays available via `--scope project` and now emits
a `${CLAUDE_PROJECT_DIR:-<root>}`-anchored command. The script is refreshed to
the embedded copy on every `--statusline` run (no longer scaffold-once), and
`aiwf doctor` now warns on a project/user statusLine precedence conflict and
on a stale or cwd-relative project command.

## [0.20.0] — 2026-06-29

### Changed — E-0052: the id allocator catches cross-branch collisions at allocation time

The id allocator's cross-branch view widened from `{working tree + the single trunk
ref}` to the full published surface — the working tree, every local branch
(`refs/heads/*`), every remote-tracking ref (`refs/remotes/*`), and the configured trunk
ref. The dominant collision classes — a sibling git worktree's freshly-committed id, and
an id on a teammate's pushed-but-unmerged feature branch — are now caught when `aiwf add`
allocates, instead of surfacing at push and needing `aiwf reallocate`. The widened set
feeds allocation (prevention) only; the `ids-unique` check keeps its working-tree-vs-trunk
basis, so the same entity legitimately present on two branches is never false-flagged. The
stable-id-from-creation model is unchanged.

- **New `aiwf add --fetch`** — opt-in, best-effort `git fetch --all` before allocating, so
  the id is computed against the freshest published view across all branches; a fetch
  failure (offline, unreachable remote) degrades to local-only allocation with a warning
  and never blocks the add.
- `aiwf reallocate` remains the backstop for the irreducible cross-machine race (a peer
  who allocated but has not pushed). The decision and its trade-offs are recorded in
  ADR-0025 (relating to the proposed ADR-0001 structural endpoint).

## [0.19.0] — 2026-06-29

### Added — statusline subscription-usage dots (G-0310)

The aiwf-aware statusline now renders weekly (7-day) and 5-hour subscription-usage dots — `● 7d` / `● 5h`, colored green / yellow / red on the same scale as the context ball — read live from `rate_limits.seven_day.used_percentage` and `rate_limits.five_hour.used_percentage` in the statusline's stdin JSON (the figures the `/usage` command shows; Claude.ai Pro/Max only, present after the first API response of a session). Each window is independently optional; an absent window renders nothing, exactly as the tree-health glyph degrades. Materialized into consumer repos on the next `aiwf update`. Resolves G-0310.

### Changed — E-0050: ritual wraps gate the terminal local sequence under one declared-sequence gate

The wf-patch-only "declared-sequence gate" is now a general capability for any sequence of *local, reversible* mutations — enumerated verbatim, subset-approvable, aborting and re-gating on deviation — with a bright line that excludes outward/irreversible actions (push, `gh pr create`, tag-push, remote-branch delete, `--force`) and timing-bearing ones (`tdd: required` phase promotes fire live). CLAUDE.md §"Gate discipline" and the embedded per-turn guidance are rewritten to match reality.

- **`aiwfx-release`:** the two origin pushes (commit, tag) are split into two separate push gates; the bundled "push the commit and the tag" prompt is gone.
- **`aiwfx-wrap-milestone` / `aiwfx-wrap-epic`:** the previously ungated promote / merge / cleanup steps now run under one declared-sequence gate over the terminal local sequence (merge → promote-done → cleanup), with push and origin-branch deletes kept as their own outward gates (no batch-approval of deletes).
- Each fix is pinned by a section-scoped structural test under `internal/policies/`. Materialized into consumer repos on the next `aiwf update`. Resolves G-0295.

## [0.18.0] — 2026-06-28

### Added — E-0044: path-backed `area` tags make `--area` filtering trustworthy in the 1:1 monorepo

E-0044 hardens the E-0043 label-only `area` tag into a path-anchored, verifiable grouping for the multi-project (1:1 project↔area) monorepo: each area can declare a `paths:` glob, giving the kernel an oracle to check tags against. `aiwf list --area <name>` becomes a reliable "all work for that project" rather than a convenience a silent mislabel could betray.

- **`paths:` per area + dual-form schema (M-0179, ADR-0020):** `areas.members` accepts the legacy bare-string form or a `{name, paths}` mapping; the custom unmarshaler is backward-compatible (zero migration).
- **Path-axis checks (M-0180, M-0185):** `area-dead-glob` (a declared glob matching nothing), `area-overlap` (two areas claiming one directory), and `area-unslotted` (within an opt-in `areas.coverage_roots`, a project directory no area claims — plus `area-coverage-root-missing` / `area-coverage-no-paths` for misconfigured coverage) — all warning by default, error under `areas.required`.
- **Mistag detection (M-0181):** a landed entity whose commits touched only another area's territory is flagged, with a sovereign acknowledge path.
- **`areas.required` knob (M-0178):** promotes untagged entities of self-tagging kinds to a blocking finding, with add-time refusal.
- **Verbs (M-0177, M-0183, M-0208):** `aiwf rename-area` (atomic cross-entity rewrite, comment- and sibling-key-preserving) and `aiwf set-area`.
- **Discoverability + safety (M-0182, M-0184, M-0176):** an `aiwf-area` topical skill + deterministic `--path-hint` area derivation at `aiwf add`; the reserved `global` cross-cutting sentinel (ADR-0021); and a partition-totality property test on `internal/areagroup`.

### Added — E-0046: in-repo worktrees are the default ritual-worktree placement

Worktrees the start rituals create now default to in-repo under `.claude/worktrees/<branch>/`, overriding the usual sibling-worktree convention — a sandboxed devcontainer session can only root its cwd in a worktree under the mounted workspace, and `$HOME`-placed worktrees are wiped on container rebuild (rationale in ADR-0023).

- **`worktree.dir` knob (M-0189):** `aiwf.yaml` gains an optional `worktree.dir` key (default `.claude/worktrees`), surfaced on a greppable `aiwf doctor` `worktree-dir:` line; an unset, empty, absolute, or repo-escaping value falls back to the default.
- **Ritual default (M-0190):** `aiwfx-start-epic` / `aiwfx-start-milestone` recommend in-repo placement as the default (reading the knob), with the per-invocation main-checkout / sibling override retained.
- **Loader guard (M-0188):** the loader and `aiwf check` are pinned (regression fixture) not to descend into `.claude/worktrees/`, so a nested in-repo checkout cannot surface phantom duplicate entities.

### Added — E-0047: the aiwf-aware Claude Code statusline, hardened and shipped

The aiwf-aware statusline now materializes through `aiwf init` / `aiwf update` (no separate install step) and is portable across checkouts (M-0194). It shows the in-flight epic(s) on every branch (M-0192) and a health glyph derived from a cached `aiwf check`-findings signal (M-0193); a behavioral test harness pins its rendering and fixed a stale-CI-after-push signal (M-0191).

### Security — the gitleaks secret / path-leak gate is now actually enforced (G-0291, G-0292)

The gitleaks gate (G-0103) had never run in practice — gitleaks was not installed by the devcontainer or in CI, so the pre-commit scan self-skipped silently, and 67 contributor-path occurrences had accumulated in git history undetected (HEAD is clean). It is now genuinely enforced:

- **CI chokepoint:** a new `gitleaks` workflow scans full history on every push and PR (pinned to gitleaks v8.30.1) and fails on any new finding — operator-independent, the piece that makes the guarantee real.
- **Accepted history:** a `.gitleaksignore` accepts the pre-enforcement findings by fingerprint (history rewrite is forbidden); a *new* `/Users/<name>/` leak still fails the gate.
- **Local gate:** the scan moves from pre-commit to pre-push (the real trust boundary), and the devcontainer now installs gitleaks so the local hook actually fires.

## [0.17.0] — 2026-06-24

### Added — E-0043: optional `area` tag for grouping entities by workstream

One repo can now hold more than one workstream via an optional, validated `area` tag — letting a co-developed internal tool or a monorepo of packages share a tree while the flat, globally-unique id space stays unchanged.

- **Field + config (M-0171):** an optional `area` frontmatter field on the five root kinds (epic, ADR, gap, decision, contract); milestones/ACs derive theirs from the parent epic. An `aiwf.yaml: areas` block declares the closed member set plus an optional `default:` label for the untagged complement. Inert when no block is declared.
- **`area-unknown` check (M-0172):** a present-but-undeclared `area` value is flagged; absence is never flagged.
- **Write path (M-0173):** `aiwf add --area <name>` writes, validates against the declared set, and tab-completes the value; a gap derives its area from `--discovered-in` when `--area` is omitted.
- **Read filter (M-0174):** an `--area` flag on `list`, `show`, and `status` scopes a view to one workstream (an undeclared value notes and yields empty — reads never reject).
- **Read grouping (M-0175):** `status`, `render roadmap`, and `render --format=html` group their epic sections per area when an `areas` block exists; with no block, all surfaces render exactly as before (zero migration).

## [0.16.0] — 2026-06-21

### Added — `wf-codebase-health` code-health rubric, shipped to consumers

`aiwf init` / `aiwf update` now materialize a new advisory engineering skill, `wf-codebase-health`, into `.claude/skills/` — a stack-agnostic code-health rubric (24 principles, A1–G3, spanning module boundaries, contracts, data discipline, tests, errors, reasoning aids, and operational properties). It has two faces: it **primes** code as it is written — the five highest-leverage forces (D1, C1, C3, B1/B2, E1) are injected into the per-turn guidance fragment, and the `builder`/`planner` agents and `wf-tdd-cycle` point to the full rubric at build time — and it **scores** an existing codebase Strong/Weak/Missing via `wf-review-code` and the `reviewer` agent. It is advisory, not a check: it prescribes nothing, and the consumer's own conventions win. Decision recorded in ADR-0019 (G-0265).

### Changed — stronger ritual review and design discipline

The embedded rituals (refreshed on `aiwf update`) gained: `wf-vacuity` as a required invocation step in the TDD cycle (G-0260); a defined auto-invoke trigger and an §Independence section for `wf-rethink` (G-0261); and a requirement to run an independent two-lens review before a commit or wrap (G-0263).

### Changed — kernel hardening: new mechanical chokepoints (internal)

No user-visible behavior change. New `internal/policies/` gates: mechanically-pinned import-direction layering (G-0227); a ban on ambient wall-clock reads in the domain core, a validate-never-writes guard, and single-source version stamping (G-0235); and a firing-fixture-presence meta-gate that fails CI for any policy lacking evidence it can fire (G-0259).

### Changed — E-0042: test-quality debt burned down across policies and the kernel corpus (internal)

No user-visible behavior change. The firing-fixture-presence meta-gate's `grandfatherDark` ledger went from 43 entries to its irreducible 1 (`fsm-invariants`) — every policy now carries mechanical evidence it can fire (M-0166). The dormant forbidigo lint enforcement was revived with an execution firing harness, and a redundant policy now covered by gocritic was removed (M-0167, M-0170). Two complementary probes ran over the kernel: a gremlins mutation sweep (M-0168) and a directed wf-vacuity assertion-shape audit (M-0169), killing 11 mutation survivors and strengthening 3 vacuous test assertions; per-package mutation-efficacy baselines (entity 85.5% / gitops 91.9% / verb 86.2% / check 88.5%) are recorded in `docs/pocv3/`.

## [0.15.1] — 2026-06-18

### Fixed — diff-scoped coverage gate marker placement (no functional changes)

The `//coverage:ignore` annotation on `readBuildInfoVersion`'s unreachable degenerate-build `return` was moved inline onto the statement so the diff-scoped coverage gate (G-0067) recognizes it within the statement's coverage block; the v0.15.0 push otherwise failed CI on that line. No functional or behavioral change versus v0.15.0 — the annotated line is the unreachable `runtime/debug.ReadBuildInfo` fallback, and the moved marker is a comment.

## [0.15.0] — 2026-06-18

### Added — three new engineering ritual skills (wf-rethink, wf-property-test, wf-vacuity)

`aiwf init`/`update` now materialize three more `wf-*` engineering rituals. **`wf-rethink`** (G-0256) re-evaluates one unit's design by reconstructing it from intent against a list of pinned obligations, then keeps or rewrites — biased to keep, with any rewrite gated behind explicit human approval. **`wf-property-test`** (G-0257) turns a unit's crisp invariant (conservation, round-trip, idempotence, monotonicity) into a generative or metamorphic property test instead of a single example — and unlike the design-quality ritual the artifact is a real CI gate. **`wf-vacuity`** (G-0258) adversarially audits whether a unit's existing tests can actually fail: a mutation probe (break the implementation, confirm a test goes red) plus a tautology/over-narrowing probe that flags assertions passing for the wrong reason.

### Added — G-0067: diff-scoped coverage gate for changed Go code

`wf-tdd-cycle`'s branch-coverage HARD RULE is now mechanical for aiwf's own Go code: every statement on a line changed since the base ref must be exercised by a test or annotated `//coverage:ignore <reason>`, else CI fails the job naming the `file:line`. The engine is `internal/policies/branch_coverage_audit.go` (`PolicyBranchCoverageAudit`), run in the CI coverage-gate step and locally via `make coverage-gate`. Honest limit: Go's `-cover` is statement coverage, so this is diff-scoped *statement* coverage with the `//coverage:ignore` escape — true per-arm branch correlation is tracked as a follow-up (G-0253).

### Fixed — G-0235 candidate B: single-source binary version

A `make install` / ldflags-stamped binary reported two different version strings — `aiwf version` printed the stamp while the JSON envelope and `aiwf doctor`'s binary row read buildinfo (`(devel)` for a working-tree build). The ldflags stamp moved from `internal/cli.Version` into `internal/version.Stamp` so every surface resolves through `version.Current()` and one binary reports one string. A new `version-single-source` policy test blocks a parallel version global from reappearing outside `internal/version`.

### Fixed — G-0255: `promote --superseded-by` writes the reciprocal supersedes link

`aiwf promote <old> superseded --superseded-by <new>` wrote `superseded_by` on the superseded ADR but never the reciprocal `supersedes` on the superseding ADR, and no other verb could. The two-sided `adr-supersession-mutual` check therefore fired permanently with no CLI path to clear it; the verb now writes both sides in the one commit.

### Fixed — G-0198: branch-id prefix coherence in `ParseEntityFromBranch`

The ritual-branch parser matched any `E-`/`M-`/`G-` id under any prefix, so a typo'd `epic/M-0001-foo` parsed to `M-0001` and silently miscorrelated in `aiwf status --worktrees`. The pattern now scopes each prefix to its own id family.

### Fixed — G-0247: `aiwf add ac` no longer duplicates AC body headings

On a milestone scaffolded from the ritual template (which ships placeholder `### AC-1`/`### AC-2` headings), `aiwf add ac` appended a second `### AC-N`; the `acs-body-coherence` check collapsed body headings to a set and passed the duplicate clean. The verb is now idempotent on headings and the check flags duplicates.

### Fixed — G-0250 / G-0251: git test-fixture hardening

Test fixtures that shell out to git inherited the ambient environment (a parent git hook's `GIT_DIR`/`GIT_INDEX_FILE` retargeted them at the parent repo) and allowed background auto-gc to race fixture commits and `t.TempDir` cleanup — both surfacing as the recurring "invalid object / Error building trees" / "directory not empty" flake. New `testsupport.HardenGitTestEnv()` scrubs the locator vars and disables auto-gc; `PolicyGitTestEnvHardened` enforces the call in every exec-bearing `internal/*` test package's `TestMain`.

### Fixed — `aiwf init` gitignore block label

The aiwf-managed `.gitignore` block is now labeled "marker-managed framework artifacts" — accurately covering the materialized agents, templates, and guidance fragment, not just skills.

## [0.14.0] — 2026-06-16

### Added — E-0040: per-turn LLM guidance auto-wired into the consumer's CLAUDE.md

`aiwf init`/`update` now materialize a version-pinned guidance fragment (`.claude/aiwf-guidance.md`) and automatically maintain a marker-wrapped `@.claude/aiwf-guidance.md` import in the consumer's root `CLAUDE.md` — so the advisory rules aiwf can't mechanically enforce (per-action gate discipline, never-suggest-pause, collision→`reallocate`, AC-evidence, …) load on every turn and survive `/compact`. The wiring is self-healing (re-added on the next `update` if removed), line-anchored (touches only its own marker block; surrounding content preserved verbatim), and default-on with an `aiwf.yaml` opt-out (`guidance.wire_claudemd: false`) — no CLI flag, mirroring how skills/hooks are materialized. An advisory `aiwf doctor` finding (`claudemd-guidance-unwired`) surfaces an unwired tree and names `aiwf update` as the fix. Ratified in ADR-0018 (risk-calibrated consent for user-owned file edits); closes G-0243. Delivers every milestone listed in `work/epics/E-0040-*/wrap.md`.

### Fixed — pre-push lint gate: per-working-tree golangci-lint cache

The G-0179 pre-push lint hook (and `make lint` / `make ci`) now scope `GOLANGCI_LINT_CACHE` to the checkout's own git dir (`.git/`, or `.git/worktrees/<name>/` for worktrees — removed automatically with the worktree) instead of golangci-lint's shared user-level cache. The shared cache stores raw issues keyed by package content hash but carrying the absolute paths of whichever checkout linted the package; a cache hit from a since-deleted worktree replays paths the nolint/filter processors can no longer read, so they fail open and leak suppressed findings — observed false-blocking a `main` push with `gosec` ghosts from a removed worktree. An operator-set `GOLANGCI_LINT_CACHE` is still respected. Contract pinned in `internal/policies/prepush_lint_hook_test.go`.

### Changed — G-0221: disk-level atomic writes via a central temp+fsync+rename helper

Every kernel write to a persistent file now routes through `pathutil.AtomicWriteFile` (sibling temp file → `fsync` → `os.Rename`), so an OS crash or hard kill mid-write can no longer leave a half-written entity file, `aiwf.yaml`, settings file, git hook, or rendered HTML page behind. Rerouted sites: the verb mutation writer (`verb.Apply`, including its rollback restore), the three `aiwf.yaml` rewrites in `internal/config`, the statusline settings/scaffold/gitignore writes, the skill/agent/template materialization and ownership manifests, `aiwfyaml.Doc.Write` (previously temp+rename without fsync), the htmlrender per-page emit (renders to memory first — a render killed mid-run no longer truncates pages), and the `aiwf init` artifact writes (`.gitignore`, CLAUDE.md template, all four git hooks). The new `atomic-write-chokepoint` policy test blocks future raw `os.WriteFile` / `os.Create` / write-mode `os.OpenFile` calls in production code; the two allowlisted exceptions are `aiwf doctor --self-check` (sandbox-confined writes) and the repo lockfile (fd carries flock only, never content). As a side effect of the buffer-first render, a template error during `aiwf render` no longer destroys the existing page it was about to replace.

## [0.13.0] — 2026-06-12

### Added — G-0179: pre-push golangci-lint boundary gate; rituals name the full local CI gate

Long-lived unpushed branches accumulated `golangci-lint` debt invisibly: CI only lints on push, and per-milestone validation as practiced ran `go vet` + `go test`, not the full lint set — the discovery evidence was 9 CI-blocking findings spanning three milestone wraps on E-0038's epic branch. Two layers close it. **Mechanical (kernel repo):** `scripts/git-hooks/pre-push` runs the same linter CI runs, locally, before any push whose range touches Go surfaces (`*.go`, `go.mod`, `go.sum`, `.golangci.yml`); planning-tree pushes short-circuit in ~25 ms, warm-cache code pushes pay ~2–3 s. Installed as the G45 chain target `.git/hooks/pre-push.local` via `make install-hooks`; a missing linter warns rather than blocks (CI remains the backstop); `git push --no-verify` is the deliberate escape hatch; the lint runs against the checked-out working tree (documented approximation — CI, which lints the pushed sha, remains authoritative). Decision logic is pinned branch-by-branch in `internal/policies/prepush_lint_hook_test.go` via the `AIWF_PREPUSH_LINT_CMD` override. **Ritual (consumer-facing):** `wf-patch`'s verify step, `aiwfx-wrap-milestone`'s verify-completion step, and a new `aiwfx-wrap-epic` precondition now name the project's full local CI gate (e.g. `make ci`), not a subset — the prior "any project-specific lint" phrasing was vague enough that `go vet` read as satisfying it. Per-wrap enforcement on a still-unpushed branch remains ritual-level; the hook guarantees the machine boundary.

### Changed — wf-patch gates consolidate to commit / wrap / push, with a declared-sequence wrap gate

A full `wf-patch` under per-action gating cost ~7 approvals (commit, branch push, merge, mainline push, promote, promote push, cleanup) — disproportionate for the low-stakes surface now that mechanical gates carry the safety load (full local CI gate at the verify step, the G-0179 pre-push lint hook, `aiwf check` pre-push). The skill restructures to three gates: **commit gate** (now preceded by an explicit self-review step in the `wf-review-code` checklist shape, so the gate presents a reviewed diff with green-gate evidence), **wrap gate** (one approval covering the patch's *enumerated* terminal sequence — local merge to mainline, tracker closure, cleanup — binding to exactly the verbatim list, with partial approval honored and any deviation re-gating), and **push gate** (push to origin is never part of the wrap sequence; it always stands alone). PR-flow projects keep the prior shape — the declared sequence assumes local merge. The kernel repo's CLAUDE.md gains the matching sanctioned exception, scoped to wf-patch only; milestone and epic wraps keep per-action gates.

### Fixed — G-0245: embedded ritual agents no longer instruct the retired work/tracking-doc convention

Thirteen stale lines across five embedded ritual artifacts (`builder` and `reviewer` agents, `aiwfx-record-decision`, `aiwfx-wrap-milestone` — including the `description:` line Claude Code surfaces in skill discovery — and `aiwfx-wrap-epic`) still instructed the v1 separate tracking-doc convention the snapshot itself had retired, so a builder agent following its own instructions recreated the retired `work/tracking/` directory and nothing mechanical objected. All thirteen now point at the in-spec replacements (frontmatter `acs[]`, the milestone spec's `## Work log` and `## Decisions made during implementation` sections). A new `internal/policies/` chokepoint (`embedded-rituals-no-retired-tracking-doc`) fails CI on any `work/tracking/` path reference, or any "tracking doc" phrasing outside explicit v1-historical context, anywhere in the embedded snapshot — the retired convention cannot be silently reintroduced by a future ritual edit.

### Fixed — G-0240 + G-0241: `body-prose-id` false-positive classes (CommonMark-aware mask, trunk resolution tier)

The rule's code-span stripper is now CommonMark-aware (multi-backtick spans, indented code blocks, link destinations, multi-line spans) per G-0240, so prose discussing id syntax inside those constructs no longer self-trips. Id resolution gains a trunk tier per G-0241, so trunk-only ids referenced in body prose no longer surface as `unresolved` on feature branches with stale trunk awareness.

### Fixed — G-0237: `aiwf acknowledge-illegal --for-entity` accepts composite AC ids

The flag previously rejected `M-NNNN/AC-N` composite ids. Companion hardening: archive-path resolution for `--for-entity` is pinned by test (G-0238), and the acks-helper-lift policy now also polices `WalkAcknowledgedSHAEntities` (G-0239).

### Changed — G-0244 follow-up: `aiwfx-release` CI-green check is path-filter-aware

The skill's Pre-release checks step now explains how to verify CI green when HEAD is a markdown-only commit excluded by workflow path filters: walk back to the most recent Go-affecting commit and verify that commit's run, rather than concluding from an empty run list.

## [0.12.0] — 2026-06-11

### Fixed — G-0244: aiwfx-release gains a CI-green precondition; vuln + lint findings cleared on main

Closes the gap where the `aiwfx-release` ritual's Constraints section asserted *"releases ride on green commits"* but the procedural Pre-release checks (step 1) never verified CI green on the target commit — only local test/build green. Discovery case: an earlier v0.12.0 tag was cut against pre-existing red CI on main (the `vuln` and `lint` jobs in `go.yml` had been failing across the last 10+ commits back to E-0030's wrap) because the operator (Claude in this session) confused locally-green with CI-green. The tag was yanked from origin and re-cut after this patch landed.

The fix carries three coordinated changes. **`aiwfx-release` skill** — Pre-release checks step 1 gains an explicit "CI is green on the target commit" sub-bullet pointing operators at `gh run list --workflow=go.yml --branch=main --limit 1`; the Constraints line strengthens to *"Green is CI-green, not just locally-green"* with the discovery-case citation. **`.github/workflows/go.yml`** — six `go-version: "1.25.10"` pins bumped to `"1.25.11"` to pick up the stdlib patches for `GO-2026-5039` (`net/textproto` error escaping) and `GO-2026-5037` (`crypto/x509` candidate hostname parsing); both were reachable from `gitops.BlobReader.Read` and `status.RenderWorktreeViews`. **Lint findings** — six pre-existing gocritic / gofumpt / govet findings cleared across five files (`authorize_scenarios_test.go` ×2 `appendAssign`, `branch_scenarios_helpers_test.go` `rangeValCopy`, `m0162_ac4_pin_call_shape_test.go` gofumpt, `trailer_order_matches_constants.go` gofumpt comment spacing, `m0162_ac2_build_tag_test.go` `shadow err`).

The closure evidence is the next release ritual exercising the new step — if the operator forgets the `gh run list` check, the local-vs-CI distinction is now explicit in the Constraints line they're reading at the Tag gate.

### Changed — G-0242: gate-discipline rule lifted into CLAUDE.md and the mutating-walker ritual skills

Closes the gap where the rule "each mutating action is its own approval gate" lived only in advisory-skill bodies (encoded as per-step 🛑 markers) and the agent's general-purpose system prompt — surfaces that either load only when the skill is invoked or remain general-purpose. Neither survived `/compact` cleanly: post-compaction summaries preserve *that* approvals were given but not the *granularity* at which they fired, and the agent reads the summary as cadence rather than history. Discovery case: the G-0163 wf-patch close-out bundled five distinct mutating actions (commit + push + merge + promote + archive) into a single approval prompt because that was the inherited shape from a prior session's summary.

The fix lifts the rule into surfaces that re-anchor it. **`CLAUDE.md`** gains a third bullet under "Working with the user" naming the rule as a standing invariant: per-action gating, no bundling, no inferring cadence from post-compaction summaries — re-injected every turn. **`wf-patch`** gains a `## Gate discipline` preamble at the top stating the invariant, and step 7 ("commit, push" — bundled) splits into a separate Commit gate (step 6, unchanged), a new Push gate (step 8), and a new "delete remote branch" gate (step 11) so the audit-trail steps each gate independently. **`aiwfx-release`** gains the same preamble and splits the old section 5 ("Tag as vX.Y.Z and push?" — bundled tag-creation + commit-push + tag-push) into a Tag gate (creation only, locally reversible) and a separate Push gate (the irreversible boundary). Steps 7–9 renumber accordingly; the Constraints lines update to name each gate.

Layer 3 (consumer CLAUDE.md materialization — aiwf today does not touch the consumer's CLAUDE.md, only `.claude/skills/aiwf-*` and `.git/hooks/`) tracked separately under a follow-up gap.

### Fixed — G-0163: `aiwf cancel` no longer routes ADR/Decision `accepted` through the FSM-illegal `rejected` target

`entity.CancelTarget(KindADR, StatusAccepted)` and `(KindDecision, StatusAccepted)` previously returned `StatusRejected` unconditionally. The verb's `Cancel` path applied the transition without an FSM legality check, but `accepted → rejected` is not in the FSM's allowed-transitions set — the only outgoing edge from `accepted` is `superseded` (via `promote --superseded-by`). The verb succeeded; the FSM-illegal `rejected` state landed in trunk on every `aiwf cancel ADR-NNNN` against an accepted ADR or Decision. `CancelTarget` is now state-aware for ADR and Decision (mirroring M-0131's Contract pattern): only `proposed` returns `rejected`; `accepted` returns `""` and the verb surfaces `<id> (kind "adr", status "accepted") has no cancel target`. The fsm-invariants drift mode 3 policy and `TestCancelTarget_AllKinds` property test were relaxed from "non-terminal must have a cancel target" to "if non-empty, must be legal+terminal" — the FSM may have no cancel-target from a particular non-terminal state, and the policy must reflect what the FSM actually permits. M-0125/AC-2's `adr-accepted-cancel` cell graduates from `ac2KnownImplGaps` to live end-to-end coverage (`errorSubstringsFor("fsm-transition-illegal")` matches the new "no cancel target" phrasing). R-RULE-021 in the legal-workflows audit catalog updated to describe the ADR/Decision state-aware branch alongside Contract's.

### Changed — G-0184 reviewer follow-throughs: line resolution, edge-case coverage, defensive tests, two filed gaps

Addresses items surfaced across the three G-0184 reviewer passes that were tracked but not fixed at the time. **(1) Line resolution** — `check.ScanBodyProseID` now computes the 1-based line number within the body from each match's byte offset (was hardcoded 1 via the `Field: "body"` resolution-fallback path); `bodyProseID` adjusts to file-relative by adding the body-start line. `resolveLines` no longer overwrites pre-set `Line` values, so the new resolution stays. **(2) Edge-case coverage** — `TestBodyProseID_EdgeCases` table (9 cases) pins the ASCII-only contract (Greek `M-α`, Cyrillic `M-АБВ` silent), HTML-tag prose, prefix-suffix concatenation (`M-0001prefix` fires malformed-shape), narrow-numeric conversational leak (`M-1` fires), and start/end-of-body tokens. `TestBodyProseID_ResolvesLineFromTokenOffset` pins the line-resolution contract. **(3) Defensive verb-time tests** — `TestImport_RefusesMalformedIDInManifestBody` and `TestReallocate_RefusesMalformedIDInProseRewrite` close the test-symmetry gap the second reviewer flagged (rewidth bug had escaped because its seam looked identical to add/edit-body and the symmetry argument was fragile). Both assert `EntityID` is the canonical id, not the file path. **(4) Messy-fixture coverage** — `G-001` body now exercises two body-prose-id subcodes (`M-foo` malformed-shape + `G-9999` unresolved); `TestFixture_Messy` expected-codes list extended; `TestBinary_Check*` baselines regenerated. **(5) `widenEntityID` bare-id contract** — docstring + 18-case test pin the helper's contract (below-grammar narrow widens, composite ids pass through, unknown shapes pass through). **(6) Const-string surgery cleanup** — `longEnrichedBodyAC2` in `trunk_rename_g0167_test.go` rewritten with `[BT...BT]` placeholders rendered via a small `bt()` helper; the raw-string stays clean. **(7) G-0237 retitled** to drop literal backticks from the title for cleaner render in `aiwf list` output.

Filed as follow-up gaps (architectural, not one-patch fixes): **G-0240** (`body-prose-id` stripper is not CommonMark-aware — multi-backtick spans, indented blocks, link URLs, multi-line spans) and **G-0241** (`BodyProseIDIndex` skips `TrunkIDs` — trunk-only ids in body prose surface as `unresolved` on feature branches with stale trunk awareness).

### Added — G-0184 follow-up: `body-prose-id` runs at verb time across body-supplying verbs

Strengthens the G-0184 chokepoint from "pre-push hook only" to "verb-time refusal." Previously a body containing a malformed or unallocated id-shaped token (`M-a`, `M-NNNN`, `M-9999`) supplied via `aiwf add --body-file`, `aiwf edit-body` (both bless and `--body-file` modes), `aiwf import`'s manifest `body:` field, `aiwf reallocate`'s prose rewrites, or `aiwf rewidth`'s body rewrites would land silently at write time; only the next `aiwf check` (in the pre-push hook or standalone) surfaced the bad content. The verb-time scan now catches this before any file is written: each affected verb calls `check.ScanBodyProseID` against the planned-write bytes and refuses to produce a `Plan` (returning `body-prose-id` findings instead) if any errors fire. The previously-named `skipDuringProjection` filter stays in place but is no longer load-bearing — verb-time scanning is the gate, the filter just suppresses noisy false-positives against stale on-disk bytes that the verb's planned writes will replace.

The refactor introduces `check.ScanBodyProseID(body, entityID, path, idx)` plus `check.BodyProseIDIndex(t)` as the shared scanner+index pair; the existing tree-walking `bodyProseID(t)` rule (run by `aiwf check`) now calls through the same helpers. The on-disk audit path is unchanged in behavior, so a body-prose-id finding that slips past a verb (via direct `git commit`, `--no-verify`, or a build that predates this change) still surfaces at pre-push.

### Added — G-0184: `body-prose-id` check rule pins id-shape chokepoint at the committed-body layer

Closes the gap where an LLM (or human) could write a malformed id-shaped token (`M-a`, `M-alpha`, `M-NNNN`) or an unallocated canonical-shape token (`M-9999`) into entity body prose and have it land in trunk silently — `refs-resolve` only covers structured frontmatter references. The new `internal/check/body_prose_id.go` rule scans every active entity's body prose for tokens shaped like aiwf ids and classifies each into `malformed-shape` (letter suffix, uppercase placeholder, or narrow-numeric like `M-1`), `unresolved` (well-formed canonical id that resolves to no entity), `unresolved-milestone` (composite id with missing parent), or `unresolved-ac` (composite id with present parent but missing AC). Inline code spans (`` `...` ``) and fenced code blocks (```` ``` ```` and `~~~`) are exempt so prose discussing id syntax does not self-trip. Archive entities are skipped, mirroring `refs-resolve` scoping. The advisory layer adds a CLAUDE.md standing rule against fabricated id-shapes plus the same guidance in `aiwfx-plan-epic` / `aiwfx-plan-milestones`: in conversation, narrow numeric labels (`M-1`, `M-2`) are acceptable conversational shorthand; in committed prose, use the allocator-assigned canonical id or backticks. The active-tree backfill wraps 30 pre-existing meta-syntax mentions (`M-NNNN`, `E-NN`, `D-NNN`, `ADR-shaped`, `C-option`, etc.) in backticks across active gaps, decisions, and ADR bodies. The verb-projection `projectionFindings` filter skips `body-prose-id` so `aiwf reallocate`'s prose-rewrite step isn't blocked by intermediate-state findings the verb itself fixes.

### Changed — G-0195: canonical trailer-key set derived from `trailerOrder`; const ↔ order drift policed

`internal/cli/integration/trailer_shape_test.go::canonicalTrailerKeys` was a hand-maintained mirror of `trailerOrder` in `internal/gitops/trailers.go`. The whole point of the mirror was to detect "new trailer landed without a `Trailer*` constant" — but the membership set itself drifted silently (G-0231 backfilled the specific gaps it had accumulated for `TrailerForceFor` / `TrailerBranchSHA`). This release closes the drift class structurally on both sides: `gitops.CanonicalTrailerKeys()` is the new accessor returning the membership view derived from `trailerOrder` at package init, and the integration test now reads through it. A new `internal/policies/trailer_order_matches_constants.go` AST policy asserts set-equality between the `Trailer*` const block and identifiers inside `trailerOrder` so the next-layer-up drift (a new constant added to the block but not appended to the slice) fails CI with the offending identifier named.

### Fixed — G-0236: `aiwf acknowledge-illegal` now accepts orphan SHAs

The verb's M-0136/AC-4 reachability check (`git merge-base --is-ancestor <sha> HEAD`) refused acks against `isolation-escape-orphaned-ai-commit` findings because the rule's offending SHAs are by construction unreachable from HEAD — they're force-pushed-away tips surfaced via the reflog walker. The asymmetry mirrors G-0214 (which closed the same shape for `forced-untrailered`): the rule consumed the ack-set map, but the verb refused to mint the ack commit. The fix adds a fallback path: when reachability fails, the verb checks `git rev-parse --verify <sha>^{commit}` and accepts if the SHA exists in the local object DB. Typo guard preserved — a SHA that resolves to no commit at all fails both checks. Per-SHA closed-set scoping unchanged. The `acknowledge-illegal --help` and skill body list every rule the ack-set now covers (FSM-history, isolation-escape, orphaned-ai-commit, promote-on-wrong-branch, id-rename-untrailered, trailer-verb-unknown).

### Added — G-0218: commit-msg hook + post-hook severity tightening for fabricated `aiwf-verb:` trailers

Closes the composition-time gap that let an operator (human or LLM) type any string into the `aiwf-verb:` slot of a hand-rolled commit message and have it land silently in trunk history. **Patch 1** materializes a `# aiwf:commit-msg` git hook via `aiwf init` / `aiwf update` (mirroring the existing pre-commit / pre-push hook pattern); the hook shells `aiwf check --commit-msg "$1"` and refuses values outside the closed registered-verbs set ∪ ritualVerbs allowlist. Body prose mentioning `aiwf-verb: X` is unaffected (the hook canonicalizes the trailer block via `git interpret-trailers --parse` first). **Patch 2** tightens the post-hoc `trailer-verb-unknown` rule from advisory warning to **error** for commits whose ancestry includes the hook-install SHA — landing a fabricated trailer past the hook required `--no-verify` or git plumbing, so the rule treats it as a policy violation rather than a historical inheritance. Pre-hook history (and any clone where the hook-install SHA is unreachable — shallow clone, fork divergence) stays at warning so `addressed_by_commit` references aren't retroactively broken. Sovereign-human override (`aiwf acknowledge-illegal <sha>`) continues to silence regardless of severity tier. Closes G-0218.

### Added — E-0030: Branch model chokepoint — `--branch` flag, sequencing, isolation-escape finding

Ratifies the ritualized branch model (ADR-0010): work happens on `epic/E-*` and `milestone/M-*` branches; author iteration lives on `main`. Delivers the mechanical enforcement on top of the existing verb surface — no new top-level verbs were introduced. `aiwf authorize` (pre-existing) gains a `--branch <ritual>` flag and emits `aiwf-branch` + `aiwf-branch-sha` trailers that couple a scope to its branch. `aiwf acknowledge-illegal` (pre-existing; from M-0136/E-0033) gains two additional silencing targets — `fsm-history-consistent/forced-untrailered` and `isolation-escape` — via the shared `aiwf-force-for: <sha>` trailer mechanism. Six new check-time findings catch AI-actor escapes across the matrix: `isolation-escape` (M-0106), `isolation-escape-oracle-failure` (M-0161/AC-3 — fail-shut on correctness, fail-open on coverage per D-0019), `isolation-escape-shallow-clone` (M-0161/AC-4), `isolation-escape-orphaned-ai-commit` (M-0161/AC-5), `id-rename-untrailered` (M-0160/AC-4), `promote-on-wrong-branch` (M-0161/AC-8). Two new verb-time typed errors carry the preflight-refusal surface: `branch-context-required` (M-0103) and `rung-pair-illegal` (M-0161/AC-2, subsuming the earlier `branch-not-found` per D-0018). The layer-4 branch-choreography spec catalog (M-0158, M-0162) names 129 cells whose 1:1 correspondence to tests is mechanically enforced at CI time by a bijection meta-test split across static AST scan (invariants 1/2/3) and runtime `branchtest.Pins()` post-hook (invariant 4) per D-0024. Skill-discipline fixes for `aiwfx-start-epic` (M-0104) and `aiwfx-start-milestone` (M-0105) close the ordering gaps that surfaced during epic execution. Closes G-0099, G-0210; addresses every milestone listed in `work/epics/E-0030-*/wrap.md`. See ADRs ratified there (-0010, -0011, -0012, -0013) for the durable architecture.

## [0.11.0] — 2026-05-31

### Added — E-0039: optional install path for the aiwf-aware statusline

The aiwf-aware Claude Code statusline (entity badges, token ball, CI state, sync indicators) ships as an optional install via `aiwf init/update --statusline [--scope project|user]`. The script is embedded in the binary (`go:embed`), scaffolded once (never clobbered by `aiwf update`), and activated via consent-gated settings wiring: interactive `[y/N]` prompt on a TTY, or explicit `--wire-settings` flag in non-TTY / CI contexts (ADR-0015). Project scope writes to `settings.local.json`; user scope writes to `~/.claude/settings.json`; a pre-existing `statusLine` key is never overwritten. `aiwf doctor` reports dep availability (`jq`, `gh` with platform-branched install hints), installed-but-not-wired state, embedded-vs-on-disk drift, and a container `--scope user` nudge — all advisory. The shipped script is portable (macOS `tail -r` + GNU `tac` fallback, default-IFS ahead/behind parse) and hardened against Git index-lock contention (`GIT_OPTIONAL_LOCKS=0`). Closes G-0183; see `work/epics/E-0039-*/wrap.md`.

### Fixed

- **`aiwf render` roadmap reconciles the on-disk `ROADMAP.md` filename**
  across case-sensitive and case-insensitive filesystems — a repo
  tracking lowercase `roadmap.md` gets that file updated, not a divergent
  second `ROADMAP.md`; new `roadmap-case-collision` check finding for the
  two-variants-present state. Closes G-0185.

- **`aiwf promote --by-commit`** now validates that each commit SHA
  resolves to a real commit, rejecting unresolvable SHAs (mirrors `--by`
  entity-id validation); `--force` bypasses for sovereign overrides.
  Closes G-0186.

- **Statusline HUD shows in-flight epics on every branch** with canonical
  status glyphs (`→` active, `○` proposed) and colors. On ritual branches,
  the current epic is accentuated (bold `▸`) with its milestone inline.
  Also adds effort level segment, branch truncation at 30 chars, dirty
  marker icon (`✎`), and CI glyphs (`✓`/`✗`/`→`) replacing text labels.
  Closes G-0188.

## [0.10.0] — 2026-05-30

### Changed — E-0038: rituals ship embedded; Claude marketplace retired

The companion rituals — planning/lifecycle skills (`aiwfx-*`), engineering skills (`wf-*`), the role agents (planner/builder/reviewer/deployer), and entity templates — are now **embedded in the `aiwf` binary** from a pinned upstream snapshot and materialized into `.claude/` by `aiwf init` / `aiwf update`, alongside the verb skills. There is no marketplace install and no `/plugin` step; the ritual version always equals the binary version. `aiwf doctor` now reports a `rituals:` line verifying the materialized artifacts (pointing at `aiwf update` if any are missing) and a `marketplace-rituals-overlap` de-dupe guard that instructs operators to disable a still-enabled `ai-workflow-rituals` plugin — without editing `settings.json`. The `doctor.recommended_plugins` config key is retired (old yamls still load; the key is ignored). The materializer is parameterized by agent target, so non-Claude targets (Codex `.agents/skills/`, etc.) become new writers behind the seam. Operator-setup docs (CLAUDE.md, README) are rewritten to the one-command flow. Closes G-0177; see `work/epics/E-0038-*/wrap.md`.

## [0.9.0] — 2026-05-28

### Added — `aiwf doctor` cross-platform plugin-index path-corruption advisory (closes G-0174)

When running in a Linux container, `aiwf doctor` scans the Claude Code plugin index (`known_marketplaces.json`, `installed_plugins.json`) for path values rooted at a foreign-OS prefix (e.g. macOS `/Users/...` inside a Linux container, or the inverse) and emits an advisory `plugin-paths:` line naming [anthropics/claude-code#31388](https://github.com/anthropics/claude-code/issues/31388) and pointing at the shadow-mount remediation. Complements the existing `plugin-mount:` line (which only checks that the in-container target exists and is populated, not that the paths *inside* the index are OS-correct). Advisory only — never increments doctor's problem count, since cached skills often still load while marketplace refresh fails.

### Added — E-0037: scope-reach as an executable legality precondition in the spec

`scope-reach` (D-0006's three-edge scope reachability) is now an executable, legality-classed predicate in the legal-workflow spec — the verb-time out-of-scope refusal, previously enforced only in hand-written Go (M-0141), now lives inside the spec's bidirectional drift net. **No runtime reachability behavior changed**; this completes the formal-model certification M-0141 deferred (closes G-0171).

- **M-0144 — ADR-0013: global-precondition representation + out-of-scope legality classification.** Decides how a cross-cutting precondition is represented in the spec and sizes the cellcoverage extension. (Amended at M-0147 to the separate-`GlobalRules()`-accessor mechanism after the originally-ratified `Global` flag proved to fan skip-exceptions across the per-cell meta-tests.)
- **M-0145 — `scope-reach` evaluable in `EvaluatePredicate`.** The spec predicate evaluates reachability by delegating to `tree.ReachesScope` (no re-derivation of D-0006), with `EvalContext` carrying the actor scope-entity + target. Provably agrees with the runtime gate.
- **M-0146 — authorized-scope cellcoverage fixtures.** `CellFixture.AuthorizeScope` stands up a real `aiwf authorize` scope so the driver path can exercise a scope-gated cell (in-scope succeeds; out-of-scope refused).
- **M-0147 — global `scope-reach` rule + legality reclassification.** A `spec.GlobalRules()` rule carries the precondition; `provenance-authorization-out-of-scope` is reclassified to a `codes.Code{ClassLegality}` descriptor (D-0011 pattern), so the AC-5 fourth arm covers it. Closes G-0171.

### Fixed

- **`aiwf status --worktrees` no longer reports merged worktrees as in-flight (G-0172).** A worktree whose branch is fully merged into trunk and whose driver entity is terminal on trunk now renders under the existing "SAFE TO REMOVE" path instead of as phantom in-flight work. `BuildWorktreeViews` resolves driver terminality against the main-checkout's tree (trunk) when the branch carries no ahead-of-trunk commits; the merged-branch gate and trunk-terminal check are layered so a freshly-forked worktree (also zero-ahead, but active on trunk) is never mis-flagged.

### Changed — E-0036: Reconcile impl to the legal-workflow spec

- **M-0138 — Typed `Coded` error pattern for legality-pertinent verb refusals.** Introduced `entity.Coded` (`interface { error; Code() string }`) + `entity.Code` (`errors.As`-based extraction) and the `codes.Code{ID, Class}` descriptor, piloted on `fsm-transition-illegal` (`FSMTransitionError`). Verb-time legality errors now carry a first-class structured code, mirroring `check.Finding{Code}`. ADR-0012 ratifies the pattern; D-0011 records the descriptor-class decision. Closes G-0142.
- **M-0139 — Refuse cancel of parents with non-terminal children/ACs, via coded errors.** `aiwf cancel` now refuses an epic with non-terminal child milestones (`epic-cancel-non-terminal-children`) or a milestone with `open` ACs (`milestone-cancel-non-terminal-acs`), each a `codes.ClassLegality` typed error (D-0003/D-0004). Closes G-0139.
- **M-0140 — Classify legality finding codes; close the AC-5 bidirectional arm.** The legality code set is now enumerable from the `codes.Code` descriptors themselves (no parallel allowlist); the AC-5 spec↔impl drift policy gained its fourth arm — every `ClassLegality` impl code must be named by an illegal-outcome spec rule. Closes G-0145.
- **M-0141 — Enforce three-edge scope reachability at verb-time.** Scope reachability (verb-time `verb.Allow` and check-time `provenance-authorization-out-of-scope`) narrowed from the full reference graph to D-0006's exact three edges (parent-forward, composite-id containment, `discovered_in`-reverse); governance edges (`depends_on`, `addressed_by`, `relates_to`, `supersedes`, `superseded_by`, `linked_adrs`) no longer cross a scope boundary — closing a scope-leak where an authorized agent could reach cross-epic entities. The out-of-scope refusal now carries the structured `provenance-authorization-out-of-scope` code (`errors.As`-able, surfaced as `error.code` under `--format=json`), distinct from no-active-scope. D-0014 records the reconcile + the split of the formal-model arm to G-0171. Closes G-0143.
- **M-0143 — Surface `Coded` verb refusals in the `--format=json` envelope.** Every mutating verb now accepts `--format`/`--pretty` (uniform with the read verbs). A verb-time legality refusal emits an additive `error: {code, message}` object under `status: "error"` — the structured code resolved via `entity.Code` (`errors.As`), not message-parsing. **Behavior change:** a `Coded` (legality) verb refusal now exits `1` (was `2`), in both text and JSON modes, unifying the exit code with the check-time exit for the same violation class; non-`Coded` verb errors still exit `2`. The envelope `error` slot is additive — existing `--format=json` consumers are unaffected. D-0013 records the decision (A2/representation/exit-code); `import`, `rewidth`, and the read-display commands route around the shared chokepoint and are tracked for JSON wiring in G-0169.
- **M-0142 — Rename finding code `gap-resolved-has-resolver` → `gap-addressed-has-resolver`.** Matches the gap FSM's `addressed` terminal; the old name referenced a `resolved` state the FSM no longer has. **Breaking change to the `aiwf check --format=json` `findings[].code` surface:** any downstream tool that pins the literal `gap-resolved-has-resolver` must refresh to `gap-addressed-has-resolver`. The break is narrow — no `aiwf.yaml` knob and no committed rendered artifact (`STATUS.md`, `ROADMAP.md`) references finding codes, so only a hand-written JSON-parsing script is affected, and the rename is upgrade-gated per consumer. D-0012 records the decision and the per-repo confirmation step; closes G-0144.

### Added — E-0033: Pin legal kernel-verb workflows mechanically

The kernel now commits to a spec table for legal and illegal verb workflows.
`internal/workflows/spec/rules.go` enumerates every (Kind, FromState, Verb)
cell with `Outcome ∈ {Legal, Illegal}`, an `ExpectedErrorCode` for illegals,
and a `RejectionLayer` (verb-time vs check-time) axis. Positive and negative
drivers under `internal/policies/` exercise every cell end-to-end against
the real `aiwf` binary; AC-4 meta-tests on both sides enforce coverage
parity with the spec, including an AST-based assertion-strength tooth on
the negative driver that catches silent-skip regressions on impl-gap cells.
ADR-0011 documents the methodology. Separately, M-0130 added the
`fsm-history-consistent` check rule (per-entity git history walk that emits
findings for FSM-illegal status transitions) and M-0136 added
`aiwf acknowledge-illegal` so kernel-repo legacy violations get explicit
ack commits instead of history rewrites; M-0131 fixed Contract's
`CancelTarget` mapping (`deprecated → retired`, not `accepted → retired`);
M-0137 closed the batched git-ops silent-swallow path that M-0130 surfaced.

- **M-0120 — Ratify legal-workflow spec methodology in ADR.** ADR-0011 ratifies the three-pass methodology (audit → first-principles → reconcile) and commits the kernel to Go-as-canonical-form for the spec table. Structural test pins the ADR's seven decision sections.
- **M-0121 — Pass A audit: catalog legal-workflow rules from existing surfaces.** Markdown catalog of every rule observed in the impl (FSM transitions, verb guards, check-rule findings) without first-principles reasoning. 191 rules catalogued under `docs/pocv3/design/legal-workflows-audit.md`.
- **M-0122 — Pass B first-principles: derive legal-workflow rules from entity model.** Independent first-principles derivation, blind to Pass A's output, surfacing 84 rules from the entity model. The blind-derivation discipline produced the cross-check that Pass C reconciles against.
- **M-0123 — Pass C reconcile to canonical Go spec table + drift policy.** `internal/workflows/spec/rules.go` lands as the closed-set spec table. Drift policies under `internal/policies/m0123_ac*` enforce: every FSM transition / verb / finding code is referenced; every illegal cell has either an impl-side `Code: "..."` literal or a `deferredImplErrorCodes` entry with a tracking gap. Six decisions captured: D-0002 through D-0007.
- **M-0124 — Positive cell coverage: legal workflows succeed with expected post-state.** Per-cell driver that enumerates every legal cell and drives the real `aiwf` binary against a per-cell fixture, asserting verb success + post-state matches the cell's contract. AC-4 meta-test (`TestM0124_AC4_*`) enforces full enumeration + name uniqueness + target-derivation invariants.
- **M-0125 — Negative cell coverage: illegal workflows rejected with named errors.** Per-cell drivers for both verb-time (≥27 cells) and check-time (≥2 cells) illegal cells. Two-way staleness teeth track impl-gap divergences (kernel under-rejects → assertion fires when kernel learns to reject; kernel over-rejects → assertion fires if kernel softens). Five meta-tests including an AST-based no-`t.Skip` tooth on the driver files. Authorize-kind allowlist guard (D-0007 verb-time refusal) landed as part of the milestone; G-0166 documents the spec/impl axis mismatch on the two check-time cells.
- **M-0130 — Implement `fsm-history-consistent` check rule for FSM tree-invariant.** New check rule under `internal/check/fsm_history_consistent.go` walks per-entity git history in DAG order (per-parent comparison, not linearization adjacency) and emits findings for status transitions that violate the per-kind FSM. Lives in the CLI layer (not `check.Run`) so the per-entity git walk doesn't stall the pre-commit hook's shape-only policy path.
- **M-0131 — State-aware `CancelTarget` for Contract: cancel deprecated targets retired.** `entity.CancelTarget(KindContract, "deprecated")` now returns `"retired"`. Previously returned `"retired"` only for `accepted`; the deprecated→retired transition is the operationally correct path (D-0002 codifies why operational kinds admit abrupt-stop).
- **M-0136 — `aiwf acknowledge-illegal`: retroactive force trailer for historical violations.** New verb that emits `aiwf-force-for: <sha>` trailers exempting specific historical commits from the `fsm-history-consistent` check rule. Kernel repo's 4 legacy squash-merge violations are now ack'd explicitly; future operators can ack their own legacy state without history rewrites or `aiwf.yaml` pollution.
- **M-0137 — `fsm-history-consistent`: batched git ops + silent-swallow fix.** Per-entity history walk now uses a single batched git invocation (one `git log` call per entity instead of one per entity-commit-pair) so the check rule is tractable on real kernel-sized trees; the silent-swallow path where a missing entity raised an error that the rule dropped instead of surfacing is now an explicit finding.

Five M-0123-era deferred-impl gaps remain open as a deliberate carry-forward: G-0139 (cancel refusal on non-terminal children/ACs per D-0003/D-0004), G-0140 (`--evidence` flag per D-0005), G-0141 Phase 2 (structured-code emission for verb errors per D-0007 follow-up — Phase 1 verb-time refusal landed in M-0125), G-0142 (structured `fsm-transition-illegal` error), G-0143 (scope-tree three-edge reachability per D-0006). Plus M-0125-session discoveries: G-0144 (rename `gap-resolved-has-resolver` semantics), G-0145 (legality-pertinent finding-code classifier), G-0160 (per-edge FSM coverage drift), G-0161 (antirules negative coverage), G-0166 (RejectionLayerCheckTime spec/impl axis mismatch), G-0167 (ids-unique trunk-collision false positive on retitle + body enrichment — fix in flight on `fix/trunk-collision-rename-threshold`), G-0168 (kernel missing mutation verbs for set-at-create frontmatter fields).

## [0.8.1] — 2026-05-21

### Added — E-0035: Devcontainer-based dev loop (dogfooded on this repo)

The devcontainer is now the default dev surface. `make ci` runs green from VS Code's "Reopen in Container" without macOS-specific setup; `CLAUDE.md` leads with the container-primary test-running path and demotes the macOS host wrapper (`scripts/sign-and-run.sh` + `-parallel 8` cap + G-0127/G-0128/G-0133 diagnostic discipline) to a clearly-labeled fallback. The kernel surfaces that broke under multi-context use (PATH-relative hook resolution, worktree-aware `aiwf update`, `aiwf doctor` reading `enabledPlugins` from `.claude/settings.json` instead of path-strict `installed_plugins.json`) now hold across worktrees, devcontainers, and re-clones. `aiwf doctor` gains two informational lines — `env:` (container vs host) and `plugin-mount:` (shadow-mount health) — so operators land on a quick "where am I + is the workaround healthy" signal. Cross-repo dogfooding (Liminara, FlowTime) deferred to G-0146 once the dogfooding loop proved itself on this repo.

- **M-0132 — Land `.devcontainer` skeleton.** Go-base devcontainer + project-scope plugin install + shadow-mount workaround for [claude-code#31388](https://github.com/anthropics/claude-code/issues/31388). `.devcontainer/initialize.sh` sets up the host-side `~/.claude-linux/plugins` symlink before the container starts; `devcontainer.json`'s mount entry backs the in-container `~/.claude/plugins` onto it so the Linux plugin index lives in a parallel store from the macOS host index. `make ci` runs green inside the container with no signing wrapper.
- **M-0133 — Multi-context kernel surfaces: portable hooks + doctor check.** Three coordinated fixes. AC-1 (G-0135): all three aiwf-installed hooks (`pre-push`, `pre-commit`, `post-commit`) resolve `aiwf` via PATH at hook-fire time (`command -v aiwf`) instead of a baked install-time path; doctor detects both the new and the pre-G-0135 shapes. AC-2 (G-0136): `aiwf update` from a worktree writes hooks to the shared `git rev-parse --git-common-dir/hooks` location, not the worktree-local `.git/hooks` (which doesn't exist in worktrees). AC-3 (G-0138): `aiwf doctor`'s recommended-plugin check reads `enabledPlugins` from the project-committed `<rootDir>/.claude/settings.json` (path-independent), not the machine-local `~/.claude/plugins/installed_plugins.json` (path-strict; produced false positives across worktrees and devcontainers).
- **M-0134 — `CLAUDE.md` test-running doctrine refresh.** The `## Go conventions → ### Testing` area now leads with `#### Running tests in the devcontainer (primary)` and demotes the macOS wrapper discipline to `#### Running tests on macOS host (fallback)`. The stale `"Structural fix (Linux devcontainer) is parked."` sentence is gone (it shipped). New policy `PolicyM0134ClaudeMdTestRunningSections` walks the markdown heading hierarchy and pins the structure mechanically (per CLAUDE.md *Substring assertions are not structural assertions*).
- **M-0135 — `aiwf doctor` containerized-env awareness.** New `InContainer()` probe in `internal/cli/doctor/env.go` checks `/.dockerenv` + `AIWF_DEVCONTAINER` and emits an `env:` line on doctor output. When in container, a `shadowMountStatus(home)` probe inspects `<home>/.claude/plugins/` and emits a `plugin-mount:` line reporting `ok (N plugin entries cached)` / `empty` / `missing` (100+ cap on the count). Both lines are read-only — never increment doctor's problem count.

One follow-up gap filed during the epic: G-0146 (cross-repo dogfooding hardening — Liminara, FlowTime — deferred until the in-repo loop proved its shape; survives the epic for the next forcing function).

### Changed — E-0025: Test-suite parallelism and fixture-sharing pass (closes G-0097)

`go test ./internal/... -count=1` now runs in 24.5s on a 20-core dev host, down from 53.6s baseline (~2.2× speedup at default parallelism). `cmd/aiwf/` tests see a ~47% wall-time reduction (174s → 87s on a clean run). The parallel-by-default convention is now documented under a new `### Test discipline` section in `CLAUDE.md` (*Go conventions*) and pinned mechanically: every `internal/*` test-bearing package fails CI unless it carries a `setup_test.go` with `func TestMain(m *testing.M)`, and every race-mode `go test` invocation across the Makefile + GitHub workflows fails CI unless it carries `-parallel 8`. The race-cap chokepoint already shipped in M-0091; M-0093 surfaced it in the *What's enforced and where* table and added the setup_test.go-presence chokepoint alongside.

- **M-0091 — TestMain + t.Parallel across `internal/*` test packages.** 24 packages converted (1 commit per package + a leading `-parallel 8` cap commit landing the cap in `Makefile`, `.github/workflows/go.yml`, and `.github/workflows/flake-hunt.yml`). `internal/policies/race_parallel_cap.go` pins the cap structurally; `internal/policies/shared_tree_test.go::sharedRepoTree` exposes a `sync.Once`-shared live-repo `*Tree` (read-only by convention; 5 consumers wired). Six helpers stripped of `t.Setenv` blocks (now redundant under TestMain); one serial test by design (`TestApply_RollsBackOnCommitFailure` deliberately clears GIT identity to provoke a commit failure). 10/10 clean under `go test -race -parallel 8 -count=1 ./internal/...`.
- **M-0092 — TestMain + t.Parallel + no-ldflags dedup in `cmd/aiwf/`.** 337 of 447 cmd-side Test* functions adopt `t.Parallel()`; 110 documented serial across four categories (integration_g37_test.go subprocess fan-out; captureStdout/Stderr/Run-caller stdout-mutation; t.Setenv callers; os.Chdir callers) in `cmd/aiwf/setup_test.go`'s skip-list comment. 6 no-ldflags `buildBinary` calls in `binary_integration_test.go` swapped to `aiwfBinary(t)` (already sync.Once-shared via `integration_test.go`). AC-4 (strict 10/10 `-race -parallel 8` reliability) deferred to G-0125: macOS dense subprocess fan-out produces 20–30% flake rate from `os/exec` deadlocks in `gitops.StagedPaths`; multiple tests participate, no single fixable culprit. First Linux CI run on the wrapped state was green.
- **M-0093 — Document test-discipline convention and lock its chokepoint.** New `### Test discipline` section under `## Go conventions` in CLAUDE.md covers the five load-bearing rules (setup_test.go per package, t.Parallel first-line, serial skip-list, sync.Once for shared fixtures, -parallel 8 cap). `internal/policies/test_setup_presence.go` is the AST-level chokepoint: walks every `internal/*` test-bearing directory and fails CI if `setup_test.go` is missing or its TestMain declaration has the wrong signature. `internal/policies/claude_md_test_discipline.go` is the belt-and-suspenders structural assertion that the CLAUDE.md section exists under the right parent heading. G-0097 closed in this milestone via `aiwf promote G-0097 addressed --by E-0025`.

Two follow-ups carried forward: G-0125 (the macOS subprocess fan-out reliability question; four remediation paths sketched in its body) and G-0104 (whether to ship the test-parallelism discipline to consumers via `wf-rituals` or stay BYO; decision becomes interesting once a second consumer hits the same wall).

### Changed — E-0029: Glanceable governance HTML render — layout, sidebar, chips (closes G-0114)

The rendered governance site (`aiwf render --format=html`) becomes usable for current-state synthesis at a glance. Body fills the viewport (no more `max-width: 78rem` cap) with 1rem uniform padding; sidebar widens to 285px and sits flush-left; prose blocks inside `main` cap at 50rem for readability while tables, code, and AC cards stretch with the panel (M-0098). Per-kind index pages (`gaps.html`, `decisions.html`, `adrs.html`, `contracts.html`) collapse from active/all-pair to a single file per kind with a `:target`-driven `[Active] [All]` chip strip at the top; archived rows are hidden by default and revealed via `#all`; `*-all.html` cousins no longer emit (M-0099). The sidebar gains a `Gaps (N)` entry (non-archived count) in its top section and its own `[Active] [All]` chip strip with the distinct `#sidebar-all` fragment so the sidebar archive filter and kind-index page filter toggle independently — archived epics hide by default, closing the "all 29 epics drown the in-flight ones" half of the glanceability issue (M-0100). Tab clicks (M-0098/AC-5) and chip clicks (M-0100/AC-4) no longer scroll the page on hash change — `scroll-margin-top: 100vh` clamps the page at top. Playwright e2e suite repaired across three independent rot layers (repo reorg paths, kernel `aiwf init` hook-installation change, ID width migration) and the G-0055 `--tdd` chokepoint — 55 passing tests covering layout, chip filters, sidebar, and no-scroll-on-click (M-0107, renumbered from M-0102 at wrap due to concurrent allocation on main). M-0101 (in-page status hierarchy in `gaps.html`) deferred: mechanism choice (server-side sort vs CSS `order:` vs grouped sections vs hybrid) needs more design thought; cancelled-milestone body preserved for a future iteration.

Two follow-up gaps filed during the epic: G-0115 (`aiwf render roadmap --write` rewrites entity refs in epic prose to broken paths — blocks the roadmap-regen step at wrap until fixed) and G-0116 (the rituals-plugin `aiwfx-start-epic` skill orders worktree creation before promote/authorize, producing the wrong commit topology for trunk-based projects). Both survive the epic for future attention.

### Added — `aiwf status --worktrees` worktree-aware view (closes G-0122)

`aiwf status --worktrees` lists every git worktree against the repo (including the main checkout) alongside the in-flight epics and milestones for each. Surfaces the "what am I working on in which worktree?" question for operators juggling multiple feature branches in sibling worktrees. Read-only.

### Added — `aiwf-show` embedded skill (closes G-0087)

The `aiwf show <id>` verb gains a same-named embedded skill so AI assistants reach for it on prompts like "show me M-NN" or "what's the body of G-NN?". Materializes via `aiwf init` / `aiwf update`. Closes the deferred follow-up flagged in E-18's M-074 allowlist rationale.

### Added — `make diag-aiwf` operator target for worktree binary discipline (closes G-0147)

New `Makefile` target builds `./bin/aiwf-diag` from the current worktree source and prints its absolute path so operators diagnose kernel behavior against the in-flight code, not against the stale `/go/bin/aiwf` they happened to install earlier. CLAUDE.md *Worktree binary discipline* documents the convention. Operator discipline only — nothing mechanically blocks a stale-PATH `aiwf` call in a worktree.

### Changed — `aiwf list` / `aiwf status` use bold labels + uniform status glyphs (partial G-0080)

Headers and section labels render bold when stdout is a TTY and `NO_COLOR` is unset; pipes and redirected output stay escape-free. The status palette is uniform across both verbs: `✓` for done/accepted/addressed, `→` for active/in_progress, `○` for draft/open/proposed, `✗` for cancelled/wontfix/rejected/retired/superseded. `aiwf list` gains a per-row glyph prefix on the `STATUS` column; `aiwf status`'s milestone marker extends to cover the previously-unmarked draft and cancelled states. Glyphs are content (always emitted); only the ANSI bold attribute is TTY-gated.

### Changed — `aiwf doctor` label-column alignment + `plugin-mount` rename (closes G-0130)

Doctor's per-line label column aligns visually. The container-only `plugin-index-mount:` line renames to `plugin-mount:` to match what the underlying mount actually is (a full plugin store, not just the index).

## [0.8.0] — 2026-05-11

### Added — E-0028: Start-epic ritual `aiwfx-start-epic` (closes G-0063 start-side)

Activating an aiwf epic is now a deliberate sovereign ritual. The rituals plugin's new `aiwfx-start-epic` skill orchestrates a 10-step workflow at activation time: preflight reads of the epic spec, drafted-milestone check (new kernel finding), `aiwf check` cleanliness, tests/build advisory pass, worktree-placement Q&A (three options: no-worktree on `main`, `.claude/worktrees/<branch>/`, or sibling `../aiwf-<branch>/`), branch-shape Q&A (placeholder pending G-0059), delegation prompt (in-loop vs. `aiwf authorize E-NN --to ai/<id>`), sovereign promotion via `aiwf promote E-NN active`, optional `aiwf authorize`, and hand-off to `aiwfx-start-milestone`. The promote verb refuses non-`human/` actors at runtime (mirroring the existing `--force` actor coherence rule); the standard `--force --reason "..."` override remains available for genuine sovereign-act-shaped exceptions. CI/script chokepoint added under `internal/policies/` to catch static `aiwf promote E-... active` invocations missing `--force`. Wrap-side concerns (`scope-end-before-done`, human-only on `done`, `aiwfx-wrap-epic` update) deliberately deferred to follow-up gap G-0111. Rituals-repo fixture lands at `ai-workflow-rituals/87fc790`.

- **M-0094 — `aiwf check` finding `epic-active-no-drafted-milestones`.** New warning fires when an `active` epic has zero `draft`-status milestones — the kernel signal feeding the skill's drafted-milestone preflight. Reading-A strict-literal semantics chosen over reading B/C in the planning conversation; rule scoped to `active` epics only. Documented in `internal/skills/embedded/aiwf-check/SKILL.md` per the AI-discoverability policy.
- **M-0095 — Sovereign-act enforcement on `aiwf promote E-NN active`.** New `requireHumanActorForEpicActivation` helper runs inside the existing `!force` block alongside `requireResolverForResolutionClass`. Refusal error explicitly names "sovereign", references the `human/` requirement, and points at the `--force --reason "..."` override path so a non-human actor reading the message understands both *why* and *how*. Scoped to `epic / proposed → active` only; other kinds and other epic transitions unaffected.
- **M-0096 — `aiwfx-start-epic` skill fixture + structural AC tests + drift-check.** Fixture authored at `internal/policies/testdata/aiwfx-start-epic/SKILL.md` per CLAUDE.md *Cross-repo plugin testing*; five structural AC tests pin frontmatter shape, the 10-step Workflow section, the three worktree-placement options, the G-0059 deferral note in the branch prompt, and the sovereign-promotion step's content (verb + `human/` + `--force --reason`). Rituals-repo copy committed at `87fc790`; drift-check test in this repo compares cache against fixture when present and skips cleanly when absent.
- **M-0097 — CI/script audit chokepoint and AC-5 drift comparator.** Late-added milestone closing two verification seams surfaced during M-0096's confidence audit. `auditUnforcedEpicActivate` helper + `TestPolicy_NoNonForcedEpicActivateInCIScripts` seam test convert M-0095's "we checked CI/scripts" paper trail into a permanent CI chokepoint; `compareSkillBytes` helper + `TestCompareSkillBytes_BranchCoverage` exercises M-0096/AC-5's drift comparator's two arms synthetically (independent of marketplace-cache state). Manual mutation review in place of `mutate-hunt` because `gremlins --diff <ref>` excludes new files in worktree configs (filed as G-0110).

### Changed — E-0027: Trailered merge commits from `aiwfx-wrap-epic` (closes G-0100)

The rituals plugin's `aiwfx-wrap-epic` skill now prescribes a *trailered* merge commit for the integration-target merge: `git merge --no-ff --no-commit <epic-branch>` followed by `git commit --trailer "aiwf-verb: wrap-epic" --trailer "aiwf-entity: E-NNNN" --trailer "aiwf-actor: human/<id>"`. Without `--no-commit`, git produces an untrailered merge commit and the kernel's existing `provenance-untrailered-entity-commit` finding fires once per entity file the merge touched (historical instances on E-0024 and E-0026 wrap commits remain as accepted artefacts; no history rewrite). The change is fixture-first per CLAUDE.md *Cross-repo plugin testing* — authoring at `internal/policies/testdata/aiwfx-wrap-epic/SKILL.md`, structural drift-check tests in `internal/policies/aiwfx_wrap_epic_test.go`, copy-to-rituals-repo at wrap. No kernel rule changes; the chokepoint stays strict.

- **M-0090 — `aiwfx-wrap-epic` emits trailered merge commits; fixture + drift-check tests.** Fixture body rewrites step 5 of the wrap-epic workflow (and tightens step 8's wrap-artefact commit to carry the same trailers). Six AC tests pin: frontmatter shape, trailered-sequence substring in the merge-step section, structural section-scoping per CLAUDE.md *Substring assertions are not structural assertions*, cache-vs-fixture parity against the active install resolved from `installed_plugins.json`, post-wrap rituals-repo SHA recording, and kernel-rule unchanged. Rituals-repo copy committed at `3faae39`. This epic's own merge commit is the dogfood — the first trailered-merge wrap under the new ritual.

### Changed — E-0026: `aiwf check` per-code summary by default (closes G-0098)

Default text output of `aiwf check` collapses warnings to one line per finding-code: `<code> (warning) × N — <representative message>`. Errors continue to print per-instance — each error is per-instance-actionable. A new `--verbose` flag restores the full pre-epic per-instance shape byte-for-byte. The JSON envelope is unchanged modulo `metadata.root` (which is environmental); machines still receive every finding via `--format=json` regardless of `--verbose`. On the kernel tree the post-E-0023 / post-E-0024 advisory state (~176 near-identical `terminal-entity-not-archived` lines + the paired `archive-sweep-pending` aggregate) shrinks from a ~180-line scroll to a 5-line scannable summary. Sort order is count-desc with alphabetic tie-break (pinned so golden files don't drift). No check rules, severities, or finding codes changed.

- **M-0089 — Per-code text-render summary with `--verbose` fallback.** New `render.TextSummary` partitions findings: errors flow through the existing per-instance path, warnings group by `Code` into per-code buckets. `Text` was refactored to share a `renderPerInstance` helper so the verbose path stays byte-identical to the pre-epic behaviour by construction, not just by golden file. Sample message per code is the first finding's `Message` verbatim. Binary integration tests at `cmd/aiwf/check_summary_binary_test.go` (kernel-tree ≤10-line bound, byte-identity against captured baselines for verbose text, structural-equal modulo `metadata.root` for JSON, `--help` documentation of `--verbose`). Discovered the friction post-E-0024 when the advisory paired-finding shape became the new normal; this milestone collapses the noise at the render layer alone.

### Added — E-0024: Uniform archive convention for terminal-status entities (ADR-0004)

Every entity kind now stores terminal-status files under a per-parent `archive/` subdirectory — `work/gaps/archive/`, `work/decisions/archive/`, `work/contracts/archive/`, `work/epics/archive/`, `docs/adr/archive/`. The active-directory listing reflects what is currently in-flight without filter ceremony. Movement is decoupled from FSM promotion: `aiwf promote` and `aiwf cancel` flip status only; the new `aiwf archive` verb sweeps qualifying entities into their archive subdirs as a single commit per invocation. The loader resolves ids across active and archive, so cross-references stay live indefinitely. Drift is policed via the new `archive-sweep-pending` advisory finding, with an opt-in `archive.sweep_threshold` knob in `aiwf.yaml` that flips the finding to blocking past the named count. Recorded as item 10 of CLAUDE.md *What aiwf commits to*.

### Fixed — G-0102: Title length cap at write-time

`aiwf add`, `aiwf retitle`, `aiwf import`, and `aiwf rename` now hard-reject titles exceeding `entities.title_max_length` (default 80 chars — the Conventional Commits subject-line convention so entity-touching commit subjects stay scannable in `git log`). The slug shares the same budget so filesystem and frontmatter stay in sync. Non-positive configured values fall back to the kernel default. Existing entities with pre-cap titles are grandfathered (write-time policy doesn't retroact); operators retitle them manually when convenient.

### Changed — G-0108: `aiwf retitle` syncs the on-disk slug

`aiwf retitle` now atomically renames the entity file's on-disk slug to match the new title in the same commit. Previously the slug stayed on the old form until a separate `aiwf rename` was run; the two-verb cleanup pass collapses to one verb per entity going forward.

### Fixed — G-0109: `aiwf check` trunk-collision recognizes branch renames

The `ids-unique/trunk-collision` rule now recognizes git renames since the merge-base with trunk and treats them as the same entity moved, not duplicate id allocations. Previously a slug-renamed entity on trunk plus the old-slug version on a feature branch fired as a hard collision; now the rename is detected and the check passes. Critical companion fix to the G-0102 / G-0108 work (renames on trunk while a branch is in flight would otherwise block the branch's wrap merge).

## [0.7.0] — 2026-05-10

### Changed (breaking) — Module path rename `github.com/23min/ai-workflow-v2` → `github.com/23min/aiwf` (closes G-0094)

The kernel's Go module path now matches its binary name. The GitHub repo is renamed from `23min/ai-workflow-v2` to `23min/aiwf`; the old repo is archived under the same owner and remains accessible as a historical record. Pre-rename tags (`v0.1.x` and earlier) continue to resolve at the old path until the Go module proxy expires them; post-rename releases ship at the new path only.

**Existing installs require manual reinstall.** `aiwf upgrade` from a binary built before this rename will keep querying the old proxy path and silently keep returning pre-rename tags. To migrate:

```bash
go install github.com/23min/aiwf/cmd/aiwf@latest
```

Clones of the repo: `git remote set-url origin git@github.com:23min/aiwf.git` (or HTTPS equivalent). GitHub's auto-redirect handles the URL change for already-cloned trees, but the new origin is the durable one.

### Changed — E-0023: Uniform 4-digit kernel ID width (closes G-0093)

Three milestones (M-0081, M-0082, M-0083) collapse the per-kind id-width policy (E-NN, M-NNN, ADR-NNNN, G-NNN, D-NNN, C-NNN) to a single canonical 4-digit form across every kernel id kind. Parsers tolerate narrower legacy widths on input so existing trees, branches, and commit trailers continue to validate without history rewrite; renderers and allocators always emit canonical width. Files **ADR-0008** (policy precedent for the entire epic; promoted from `proposed` to `accepted` at wrap). Closes **G-0093**.

- **M-0081 — Canonical 4-digit IDs in parser, renderer, and allocator.** Replaces the per-kind `canonicalPad` map with `const entity.CanonicalPad = 4`; consolidates the duplicate `canonicalPadFor` from `internal/verb/import.go` into the entity package. New `entity.Canonicalize(id)` left-pads any recognizable id to canonical width; `entity.IDGrepAlternation(id)` emits a regex matching both widths for `git log --grep` callers. Lookup-seam canonicalization threaded through `Tree.ByID` and friends; display surfaces (`aiwf list / status / show / history / render`) emit canonical ids regardless of on-disk filename. AC-5 mechanical chokepoint at `internal/policies/narrow_id_sweep_test.go` pins the test-fixture-sweep discipline.
- **M-0082 — `aiwf rewidth` verb + apply to this repo's tree.** Net-new top-level Cobra verb canonicalizes a consumer's narrow-width tree to 4-digit form: file renames per kind (active tree only; archives preserved per ADR-0004 forget-by-default) plus body-content reference rewrites (bare ids, composite ids, markdown links — code fences, inline backticks, URL fragments, archive paths excluded). Idempotent on canonical or empty trees; one commit per `--apply` with multi-entity-sweep trailer (`aiwf-verb: rewidth`, no `aiwf-entity:`). Applied to this repo's tree at wrap (200 file renames + 212 body rewrites in commit `f937288`).
- **M-0083 — Drift check, normative-doc amendments, skill content refresh.** New `entity-id-narrow-width` warning rule fires only on mixed-state active trees (some canonical alongside some narrow), staying silent on uniform-narrow, uniform-canonical, and empty trees — the on-demand-migration framing. ADR-0003 §"Id and storage" amended `F-NNN → F-NNNN` with cross-reference to ADR-0008; CLAUDE.md "What aiwf commits to" §2 collapses to a single uniform rule. Doc-tree narrow-id sweep over `docs/pocv3/design/` and `docs/pocv3/plans/` (~70 references) with allowlist for foreign-project / illustrative / historical mentions. Cross-repo skill refresh: kernel-embedded fixture at `internal/policies/testdata/aiwfx-whiteboard/SKILL.md` matches the rituals plugin commit `808ad70bb368c7d687a207cc7b749e0b11529323`.

A follow-up `wf-patch` (`fix/rewidth-preflight-checks`) hardens M-0082's verb with a default-on preflight: `aiwf rewidth --apply` runs `aiwf check` first and refuses to proceed on error-severity findings (`--skip-checks` opts out); missing expected kind directories emit advisory warnings; all-missing bails with `exitUsage`. Discovered during epic dogfooding when the first `--apply` attempt revealed the absence of any built-in readiness check beyond dry-run.

### Changed — Trunk promotion (poc/aiwf-v3 → main)

The `poc/aiwf-v3` branch graduates to `main` on 2026-05-08. After this point, the engine, planning state, and design research all live in a single trunk. Future releases tag on `main` (next: v0.7.0); the `poc/aiwf-v3` branch is preserved as a frozen historical reference for the PoC's full git history.

The merge brings the design research previously isolated on `main` into the same trunk as the implementation:

- **Research arc** at `docs/research/` — `KERNEL.md`, `0-introduction.md`, and thirteen numbered docs (`00`–`13`) tracing the project from the original event-sourced ambition through to policies-as-primitive.
- **Working paper** at `docs/working-paper.md` — thesis-style synthesis; one-document entry point for visitors.
- **Explorations** at `docs/explorations/` — `01`–`05` on policies as a primitive, plus mining-corpus surveys at `surveys/{flowtime,liminara}/` and landscape surveys at `docs/research/surveys/`.
- **Pre-PoC design archive** at `docs/archive/` — original `architecture.md` and `build-plan.md` preserved for archaeology.
- **Repo conventions** carried from main: `CONTRIBUTING.md`, `.github/ISSUE_TEMPLATE/`, `.github/pull_request_template.md`, `.github/workflows/pr-conventions.yml`. The trunk-based development model in `CLAUDE.md` is the primary workflow; PR ceremony applies to external contributions. `CONTRIBUTING.md` awaits a reconciliation pass.

### Added — E-21: Open-work synthesis: aiwfx-whiteboard skill replaces critical-path.md

Three milestones (M-078, M-079, M-080) graduate the open-work synthesis pattern from a one-off `critical-path.md` snapshot into the reproducible `aiwfx-whiteboard` skill. The skill ships in the `ai-workflow-rituals` plugin, materialises into the marketplace cache via `aiwf init` / `aiwf update`, and answers natural-language direction questions (*"what should I work on next?"*, *"draw the whiteboard"*, *"where should we focus?"*) by synthesising tree state into a tiered landscape, recommended sequence, first-decision fork, and Q&A-gated pending decisions. Files **ADR-0007** (placement, tiering, name rationale; status `proposed`). Adds two CLAUDE.md doctrines mid-flight: *AC promotion requires mechanical evidence* (born from M-078's "wrapped without tests" episode) and *Cross-repo plugin testing* (fixture-first authoring at `internal/policies/testdata/<skill>/SKILL.md`; deploy to rituals repo at wrap; drift-check test against marketplace cache). Retires `work/epics/critical-path.md` and the standing `unexpected-tree-file` warning it produced.

- **M-078 — Planning-conversation skills design ADR.** ADR-0007 captures placement (rituals plugin, not kernel), tiering (pure-skill first; kernel verb only when usage demands it), and name rationale (`aiwfx-whiteboard`; the deferred kernel-verb backing is `aiwf whiteboard`, not `aiwf landscape`).
- **M-079 — `aiwfx-whiteboard` skill: classification rubric, output template, Q&A gate.** Skill body covers input shape (which read verbs to call and in what order), tier classification rubric, output template, Q&A flow, and anti-patterns. Output ordering: action-shaped blocks (sequence / fork / pending) lead the rendered output; tiered landscape moves to last as supporting reference.
- **M-080 — Whiteboard skill fixture validation; retire `critical-path.md`; close E-21.** Fixture at `internal/policies/testdata/aiwfx-whiteboard/SKILL.md` is the canonical authoring location; `TestAiwfxWhiteboard_AC7_SkillCoveragePolicyEquivalent` re-applies the kernel skill-coverage invariants to the plugin skill (kernel policy walks `internal/skills/embedded/` only — see G-088), and `TestAiwfxWhiteboard_AC8_MaterialisationDriftCheck` guards against fixture/cache drift.

Three follow-up gaps carry loose ends forward: **G-088** (kernel skill-coverage policy doesn't police plugin skills), **G-089** (whiteboard gitignored cache anti-pattern revision — *addressed* mid-epic), **G-090** (drift-check test has three branches not unit-tested; refactor lookup to take cache root as parameter for hermetic testing).

### Added — E-22: Planning toolchain fixes (closes G-071, G-072, G-065)

Three milestones (M-075, M-076, M-077) close the Tier-1 planning-toolchain frictions whose cumulative tax on every multi-milestone planning session justified bundling them. Closes **G-071**, **G-072**, and **G-065**.

- **M-075 — Lifecycle-gate the `entity-body-empty` rule (closes G-071).** The check now skips pre-implementation drafts and post-terminal artifacts: per-kind status gating exempts entities still being scoped (e.g. `draft` epics) and entities past their useful life (e.g. `done` milestones, `cancelled` gaps). Drops the kernel repo's warning baseline from 46 to ~1. Adds the shared `entity.IsTerminal(kind, status)` helper used by E-20/M-072 as well.
- **M-076 — Writer surface for milestone `depends_on` (closes G-072).** Closes the kernel asymmetry where `depends_on` had six read sites and zero writers. New `--depends-on` flag on `aiwf add milestone` lands the field at create time; new dedicated verb `aiwf milestone depends-on M-NNN --on M-AAA --on M-BBB` (with `--clear` to drop the field) edits it post-creation. Both produce trailered atomic commits with referent validation. Verb shape is forward-compatible with G-073's eventual cross-kind generalisation. **G-079** filed for `aiwfx-plan-milestones` plugin-skill documentation update upstream.
- **M-077 — `aiwf retitle` verb for entities and ACs (closes G-065).** New verb `aiwf retitle <id> --to "<new title>"` corrects frontmatter `title:` for top-level kinds and composite-id ACs in a single trailered commit, so scope refactors no longer leave `title:` permanently misleading. Ships with a dedicated `aiwf-retitle` embedded skill plus a redirect from `aiwf-rename` (slug rename remains the rename verb's job). README.md updated to add the two new verbs and refresh the materialized-skills count to twelve.

### Added — E-20: Add list verb (closes G-061)

Three milestones (M-072, M-073, M-074) ship `aiwf list` as the AI's hot-path read primitive over the planning tree, route AI discovery to it via a split-skill design that demotes `aiwf status` to its real role (human-curated narrative), and lock the discoverability surface against drift via a kernel policy. Closes **G-061** and **G-085**. Files **ADR-0006** (skills policy: per-verb default, topical multi-verb when concept-shaped, no skill when `--help` suffices, discoverability priority justifies splitting). Adds CLAUDE.md *Skills policy* section.

- **M-072 — `aiwf list` verb + status filter-helper refactor + contract-skill drift fix.** New verb `aiwf list` with V1 flags `--kind`, `--status`, `--parent`, `--archived`, `--format=text|json`, `--pretty`. Default behavior: filter out terminal-status entities (forward-compatible with ADR-0004's archive convention). Default sort: id ascending. No-args invocation prints per-kind counts. `--format=json` emits the standard envelope with `result` as an array of `{id, kind, status, title, parent, path}` summaries. Closed-set completion wired for `--kind` and `--status` (kind-aware). Shared filter helper `tree.FilterByKindStatuses` extracted from `cmd/aiwf/status_cmd.go` so list and the *Open gaps* / *In-flight* / *Open-decisions* slices of `aiwf status` cannot drift. New `entity.IsTerminal(kind, status)` helper. Seven `aiwf list contracts` references in `docs/pocv3/plans/contracts-plan.md` and the `aiwf-contract` skill swept to `aiwf list --kind contract`; `TestNoReintroducedDeadVerbForms_ContractsAndSkill` is the future-drift guard.
- **M-073 — `aiwf-list` skill + `aiwf-status` skill tightening.** New embedded skill `internal/skills/embedded/aiwf-list/SKILL.md` with description densely populated by list-shaped natural-language phrasings; body covers filter recipes, output shape, JSON envelope, and when-to-use-list-vs-status criteria. The `aiwf-status` skill body opens with a bold-paragraph redirect to `aiwf list` for tree queries; description tightened to narrative-snapshot phrasings only. Both skills materialize via `aiwf init` and `aiwf update`.
- **M-074 — Skill-coverage policy + judgment ADR + CLAUDE.md skills section.** New kernel policy `internal/policies/skill_coverage.go` asserts every embedded skill has non-empty `name:`/`description:` frontmatter, skill `name:` matches its directory and the `aiwf-<topic>` convention, every top-level Cobra command is documented by some embedded skill or appears in the allowlist with one-line rationale, and every backticked `aiwf <verb>` mention inside a skill body resolves to a real registered verb. Subsumes G-061's `skill-references-unknown-verb` follow-up suggestion. ADR-0006 captures the judgment rule; CLAUDE.md *Skills policy* section points at the ADR (judgment) and the policy (mechanical companion); the *What's enforced and where* table gains a row pinning the policy to its CI test chokepoint. **G-087** filed as the deferred `aiwf-show` skill follow-up referenced by the allowlist's `show` entry rationale.

### Added — E-18: Operator-side dogfooding completion (closes G-062, G-064)

Two milestones (M-070, M-071) close the operator-side gap that G-038 left partial: the kernel repo's design assumed `aiwf-extensions` and `wf-rituals` were present, but neither plugin was installed for this project's scope, and there was no kernel mechanism to detect that. Closes **G-062** and **G-064**.

- **M-070 — `aiwf doctor` warning for missing recommended plugins.** Config-driven `doctor.recommended_plugins` check warns once per declared-but-missing plugin against `~/.claude/plugins/installed_plugins.json`. Generic mechanism — any consumer can declare expected plugins in `aiwf.yaml` and get the warning when state doesn't match.
- **M-071 — Install ritual plugins in kernel repo + document operator setup.** This repo declares both plugins in `aiwf.yaml`, project-scope-installs them, and CLAUDE.md gains an *Operator setup* section documenting the install path — including the project-scope-vs-user-scope nuance discovered during the install (the CLI form `claude /plugin install <name>@<marketplace>` defaults to user scope; only the interactive `/plugin` menu offers a project-scope choice).

Two deferrals filed as gaps: **G-069** (`aiwf init`'s `printRitualsSuggestion` hardcodes the user-scope CLI form) and **G-070** (`aiwf doctor` has no `--format=json` envelope).

### Added — E-17: Entity body prose chokepoint (closes G-058)

Three milestones (M-066, M-067, M-068) make non-empty body prose a kernel-enforced property across every entity kind, not just ACs. Closes **G-058**. Captures **D-001** (asymmetric semantics: top-level sections count sub-headings as content; AC bodies require non-heading prose).

- **M-066 — `aiwf check` finding `entity-body-empty`.** New rule lights up empty load-bearing body sections per kind: warning by default, error under `aiwf.yaml: tdd.strict: true`. Per-kind body-section dispatch with the asymmetric semantics call codified in D-001 — top-level sections count sub-headings as content, AC bodies require leaf prose.
- **M-067 — `aiwf add ac --body-file` for in-verb body scaffolding.** `aiwf add ac M-NNN` now accepts `--body-file <path>` (positional pairing for batched ACs, stdin shorthand for single ACs); leading `---` is refused across both forms. AC body content lands in the same atomic create commit as the heading, completing the body-file surface across every `aiwf add` shape.
- **M-068 — `aiwf-add` skill names "fill in the body" as required next step.** The embedded skill cross-references M-066 and M-067 so operators reading the skill alone get the full non-empty-body picture — rule, verb, workflow — without grepping source.

Two follow-up gaps survive the wrap: **G-067** (wf-tdd-cycle is LLM-honor-system advisory under load) and **G-068** (discoverability policy misses dynamic finding subcodes).

### Added — E-14: Cobra and completion

Eight milestones (M-049 through M-055 plus M-061) replace the stdlib-`flag` dispatch with [`github.com/spf13/cobra`](https://github.com/spf13/cobra), ship `aiwf completion bash|zsh|fish|powershell`, and wire shell tab-completion for every value-taking flag and id positional. New CLAUDE.md principle: **CLI surfaces must be auto-completion-friendly** — mechanically enforced by a drift test that fails CI when a flag lands without completion wiring or an opt-out entry.

- **M-049 — Bootstrap Cobra dispatch + migrate `version`.** `cmd/aiwf/main.go` becomes a Cobra root command tree; `version` is the first natively-Cobra subcommand. Other verbs continue through a `newPassthroughCmd` adapter until their own milestone migrates them. Exit codes 0/1/2/3 are preserved across Cobra's `Execute` boundary via a typed `*exitError` shuttle.
- **M-050 — Read-only verbs migrated.** `check`, `history`, `doctor`, `schema`, `template`, `render` are now native Cobra commands. `render` keeps its dual surface (`render roadmap` subcommand vs `render --format=html` parent flag) so the public CLI shape doesn't break consumer scripts.
- **M-051 — Mutating verbs migrated.** `add` (with `add ac` as a Cobra subcommand sharing PersistentFlags), `promote`, `cancel`, `rename`, `edit-body`, `move`, `reallocate`, `import`. Single-commit-per-verb invariant preserved; trailer keys (`aiwf-verb` / `aiwf-entity` / `aiwf-actor` plus the I2.5 provenance set) byte-identical; repo-lock contract unchanged.
- **M-052 — Setup verbs migrated.** `init`, `update`, `upgrade`. Marker-based artifact regeneration (skills under `.claude/skills/aiwf-*`, hooks under `.git/hooks/`) goes through the same `initrepo.Init` and `initrepo.RefreshArtifacts` entry points as before, so installed hooks stay byte-identical.
- **M-053 — `aiwf completion <bash|zsh|fish|powershell>` + static completion.** Cobra's auto-generated completion verb emits sourceable shell scripts; the README install one-liner is `source <(aiwf completion zsh)`. Static `--format=text|json` completion across read-only verbs; kind enumeration on `aiwf add`, `aiwf schema`, `aiwf template`; per-kind status enumeration on `aiwf promote <id> <TAB>` derived from the id's prefix without loading the tree; closed-set `--phase` (red|green|refactor|done) and `--on-collision` (fail|skip|update); `add ac M-NNN` filtered to milestone ids.
- **M-054 — Dynamic id completion + drift-prevention test.** `--epic`, `--discovered-in`, `--relates-to`, `--linked-adr`, `--by`, `--superseded-by` enumerate live entity ids; positionals on `history`, `promote`, `cancel`, `rename`, `edit-body`, `move`, `reallocate` likewise. Failures (no `aiwf.yaml`, malformed tree) collapse to an empty list rather than spamming the shell. The drift test in `cmd/aiwf/completion_drift_test.go` walks the Cobra tree and asserts every value-taking flag has either a completion function bound or an entry in the curated opt-out list with a one-line rationale.
- **M-055 — Documentation pass.** Every migrated verb's `--help` now carries a Cobra `Examples:` block with concrete copy-pastable invocations. CLAUDE.md § Go conventions § CLI conventions names Cobra as the standard CLI library and points to the `runXCmd` helper / drift-test chokepoint pattern.
- **Follow-up cleanup commit — `show`, `status`, `whoami`, `authorize` migrated** (the four verbs the epic Scope didn't enumerate). Each gains native Cobra dispatch + completion wiring; the drift test's opt-out list shrinks accordingly.
- **M-061 — Contract family migration + help-recursion regression test.** `aiwf contract` becomes a native Cobra command tree: `verify`, `bind <C-id>`, `unbind <C-id>`, `recipes`, plus the `recipe` sub-tree (`show`, `install`, `remove`). `--validator` completes from declared validators in `aiwf.yaml`; `recipe show|install` from the embedded recipe set; `recipe remove` from declared validators; `bind`/`unbind` positionals from contract entity ids. Subprocess integration test exercises every subcommand against the migrated binary. Bundled into this milestone: a regression test pinning the SetHelpFunc inheritance fix (a `c.Help()` re-entry that recursed to stack overflow on `aiwf <subverb> --help` until M-053 — the test caught a still-live instance of the same bug on `render roadmap --help` during authoring), and this very `[Unreleased]` retrofill.

User-visible behavior delta: `--help` output for every verb now uses Cobra's standard rendering (Long description + Examples + Usage + Flags blocks), replacing the hand-rolled per-verb usage strings. Exit codes, JSON envelope shape, single-commit-per-verb, and trailer-key behavior are byte-identical to pre-migration.

Auto-completion install (one line in shell rc):

```bash
# zsh
source <(aiwf completion zsh)

# bash (requires bash-completion v2)
source <(aiwf completion bash)
```

After sourcing, `aiwf <TAB>` lists the verb catalog; `aiwf promote E-01 <TAB>` lists the kind's allowed statuses; `aiwf check --format=<TAB>` lists `text|json`; `aiwf add milestone --epic <TAB>` enumerates live epic ids from the planning tree.

## [0.6.0] — 2026-05-06

### Added — E-15: Reduce planning-verb commit cardinality

Five milestones cumulatively cut a planning session's commit count by ~75% and remove the last skill/check policy contradictions around body editing. Closes **G-051**, **G-052**, **G-053**, and **G-054**.

- **M-056 — `--body-file` flag on `aiwf add` for all six kinds.** Pass `aiwf add <kind> --title "..." --body-file <path>` (or `--body-file -` for stdin) to land body prose in the same atomic commit as the new frontmatter, replacing the per-kind default template. Eliminates the create-then-hand-edit pattern that today triggers `provenance-untrailered-entity-commit` warnings on the body-edit commit. The file must contain body content only — leading `---` (frontmatter delimiter) is refused so the create commit can't accidentally produce a double-frontmatter file.
- **M-057 — Batched `--title` on `aiwf add ac`.** `aiwf add ac M-NNN --title "..." --title "..." --title "..."` now creates N acceptance criteria in one atomic commit instead of one commit per AC. The commit emits one `aiwf-entity:` trailer per created composite id (allocation order), so `aiwf history M-NNN/AC-X` finds the batch commit for any AC in the batch. Whole-batch validation: if any title is empty or prosey, the entire batch aborts before disk work. `--tests` is rejected when N>1 (a single test-metrics value can't apply unambiguously to multiple ACs). Single-`--title` invocation continues to work unchanged — same subject shape, same single trailer.
- **M-058 — `aiwf edit-body` verb + skill reconciliation.** New verb `aiwf edit-body <id> --body-file <path>` (or `--body-file -` for stdin) replaces the markdown body of an existing entity in a single atomic trailered commit. Frontmatter is left untouched — that stays the domain of `promote` / `rename` / `cancel` / `reallocate`. Refuses leading `---` content and composite ids (AC body sub-section editing deferred). The aiwf-add skill no longer carves out plain-git body edits; every entity-file mutation now goes through a verb route, and `provenance-untrailered-entity-commit` only fires on accidental hand-edits as designed.
- **M-059 — Resolver-pointer flags on `aiwf promote`.** New `--by`, `--by-commit`, and `--superseded-by` flags write the matching frontmatter field atomically with the status change, so `aiwf promote G-NNN addressed --by M-007` (or `--by-commit <sha>`) and `aiwf promote ADR-NNNN superseded --superseded-by ADR-MMMM` no longer require a follow-up hand-edit to satisfy the `gap-resolved-has-resolver` and `adr-supersession-mutual` checks. Flags reject mismatched kind/target-status combinations and are mutex with `--audit-only` (which is empty-diff by definition).
- **M-060 — Bless-current-edits mode for `aiwf edit-body`.** Running `aiwf edit-body <id>` with no `--body-file` flag now commits whatever the user has edited in the working copy of the entity file, with the standard `edit-body` trailer set. Refuses cleanly when there is no diff, when the diff includes frontmatter changes (pointer at `aiwf promote` / `aiwf rename` / `aiwf cancel` / `aiwf reallocate`), or when the file has no HEAD version (pointer at `aiwf add`). The existing `--body-file <path>` (and stdin) mode from M-058 stays exactly the same — same trailers, same atomicity, same rules; only difference is what happens when the flag is absent. AC body sub-section edits work for free via bless mode on the parent milestone — no composite-id resolver needed.

## [0.5.2] — 2026-05-06

### Fixed
- **G50 — Pre-commit hook tolerant of gitignored `STATUS.md`.** The hook regenerates `STATUS.md` and stages it via `git add`; when the consumer has gitignored the file (legitimate — it's regenerated every commit), `git add` exited non-zero and `set -e` aborted the entire hook, in violation of the hook header's "tolerant by design — never blocks commits" promise. The aborted commit also commonly orphaned `.git/index.lock`, masquerading as an aiwf bug on subsequent verbs. Fix: append `2>/dev/null || true` to the `git add` invocation. Consumer migration: run `aiwf update` after upgrading. (`572bc96`)
- **G48 — `aiwf init`, `aiwf update`, and `aiwf doctor` honor `core.hooksPath`.** A consumer who has set git's `core.hooksPath` (a tracked-hooks pattern via husky/lefthook or a home-grown convention) previously got hooks installed at `.git/hooks/` regardless — git's hook lookup missed them and the validation chokepoint silently disappeared. New `gitops.HooksDir` helper resolves the effective hooks directory once; init, update, and doctor read through it. Reports (`StepResult.What`, doctor lines, migration messages) reflect the actual install path. Consumer migration: run `aiwf update` after upgrading. (`6432f0f`)

## [0.5.1] — 2026-05-06

### Added
- **G49 — `addressed_by_commit:` field on the gap kind.** Optional multi-string list of commit SHAs that resolved a gap. The `gap-resolved-has-resolver` rule now passes when *either* `addressed_by:` (entity refs) or `addressed_by_commit:` (commit SHAs) is non-empty. Models the real semantic: a gap can be closed by a specific commit, not just a milestone. (`de39e01`)

### Internal
- **G38 — Kernel now dogfoods aiwf against itself.** The kernel repo became an aiwf consumer: 47 legacy gaps imported as `G-NNN` entities, 13 epics + 48 milestones imported from the historical PoC plan, `gaps.md` and `poc-plan.md` archived under `docs/pocv3/archive/`. The hook reshape (drop `core.hooksPath`, slim the kernel's policy-lint hook to `.git/hooks/pre-commit.local` via the G45 chain) treats the kernel like any consumer with pre-existing hooks. End-to-end exercise of `aiwf init`, `aiwf import`, `aiwf add gap`, `aiwf promote`, `aiwf promote --audit-only`, and the pre-commit/pre-push hook chains against real consumer-shaped state. New gaps surfaced and filed via the framework: G48 (`aiwf init` should honor `core.hooksPath`), G49 (above, fixed in this release).

## [0.5.0] — 2026-05-05

### Added
- **G46 — Structured remediation on `go install` package-path failures.** When a release relocates the cmd package within the module (as v0.4.0 did), `aiwf upgrade` now detects the Go toolchain's "module found but does not contain package" stderr and prints a hint pointing at the CHANGELOG plus the manual `go install <new-path>@<target>` recovery command. The v0.3.x → v0.4.0 transition pain that surfaced this gap is the canonical example; v0.5.0+ binaries handle the next path-change gracefully. (`93a3e2b`)

### Changed (breaking)
- **G47 — `aiwf_version` field retired from `aiwf.yaml`.** The field was a set-once pin that produced chronic doctor noise without serving its intended purpose. Removed via the same pattern as the I2.5 legacy-actor-strip: loader becomes tolerant (no longer required), `aiwf init` no longer writes it, `aiwf update` strips it on every refresh, doctor's `pin:` row goes away. Pre-G47 yamls load fine and surface a one-line deprecation note until `aiwf update` cleans them. The running binary's version is now the authoritative answer (`aiwf version`); newer-release detection lives at `aiwf doctor --check-latest`. (`25bf5ea`)

## [0.4.0] — 2026-05-05

### Changed (breaking)
- **Repo reorg to Go-standard layout.** `tools/cmd/aiwf` → `cmd/aiwf`, `tools/internal/...` → `internal/...`, `tools/e2e` → `e2e`. Module path unchanged at `github.com/23min/ai-workflow-v2` *(at the time of this release; subsequently renamed — see Unreleased)*. **Install path changed:** `go install github.com/23min/ai-workflow-v2/cmd/aiwf@latest` (previously `.../tools/cmd/aiwf@latest`). Existing tags resolve via the old path; new releases via the new path. `tools/CLAUDE.md` merged into root `CLAUDE.md` as a new "Go conventions" section so discovery semantics work post-reorg. (`a137132`)

### Added
- **G45 — Hook chaining via `.local` siblings.** aiwf-managed `pre-push` and `pre-commit` hooks now invoke `<hook-name>.local` (if present and executable) before running aiwf's own check. `aiwf init` auto-migrates a pre-existing non-marker hook to its `.local` sibling, preserving content byte-for-byte and exec bit. Non-executable `.local` fails loud (both at hook runtime and via `aiwf doctor`). New `ActionMigrated` step result; `HookConflict` now signals only the rare `.local`-already-exists collision. `aiwf doctor` reports chain shape per hook. Unblocks consumers with pre-existing hooks (husky, lefthook, hand-written) from `aiwf init` friction. (`49e7764`)

## [0.3.0] — 2026-05-05

### Added
- **G37** — Cross-branch id collisions are detectable and resolvable. Trunk-aware allocator + `prior_ids` lineage; `aiwf history` walks renamed entities through their full chain; `aiwf check` flags cross-tree collisions; `aiwf reallocate` handles the trunk-ancestry tiebreaker. (`271f514`, `b9d73d8`, `c5a98c1`, `a6e8067`, `685f288`)
- Three new policies + 14 backfilled subcode docs to broaden discoverability-lint coverage. (`2b094e3`)
- **G38** — Dogfooding gap filed: investigation of running aiwf against its own kernel repo. Open. (`dd25c06`)
- **G40** — `aiwf check` now reports `unexpected-tree-file` for stray files under `work/`. Tree-shape changes go through verbs; body-prose edits to existing entity files remain free-form. Configurable via `aiwf.yaml: tree.allow_paths` (glob exemptions) and `tree.strict: true` (promote warning to error). Files inside contract directories are auto-exempt. New design doc `docs/pocv3/design/tree-discipline.md`; rule folded into `aiwf-add` and `aiwf-check` skills (no new skill). (`bdd43c2`)
- **G41** — Tree-discipline now runs at pre-commit *and* pre-push. New `aiwf check --shape-only` flag runs only the tree-discipline rule (no trunk read, no provenance walk, no contract validation), wired into the aiwf-managed pre-commit hook. The LLM gets an in-loop signal when a stray file lands, regardless of which AI client it's using — git hooks are agent-agnostic. (`fb2e1e4`)
- **G42** — Pre-commit hook responsibilities decoupled. The tree-discipline gate now installs unconditionally when aiwf is adopted in the repo; `aiwf.yaml: status_md.auto_update` controls only whether the script body includes the STATUS.md regen step. Opting out of the regen no longer removes the gate. `aiwf doctor`'s pre-commit reporting updated with new "ok, gate-only" healthy state.

### Changed
- `aiwf upgrade` prints a concrete recovery path (`$GOBIN`, `$GOPATH/bin`, or `$HOME/go/bin`) when post-install binary lookup fails, instead of a generic "run aiwf update manually" message. (`9a06c74`)

### Fixed
- **G39** — `aiwf upgrade` mis-parsed `go env` output when GOBIN was unset (the default Go install setup), failing immediately after `go install` succeeded. The post-install lookup now queries GOBIN and GOPATH in separate calls so there is no multi-line shape to mis-parse. (`9a06c74`)

## [0.2.3] — 2026-05-04

### Fixed
- **G35 / G36** — HTML render now generates pages for every entity kind (gap, ADR, decision, contract — previously 404'd) and renders entity-body markdown as HTML instead of escaped raw text. (`d1bf1e1`)

## [0.2.2] — 2026-05-04

### Fixed
- **G30** — `aiwf status` and `aiwf history` no longer pick up prose-mention false positives from `git log --grep`. (`7141f2a`)
- **G31 / G32 / G33** — Squash-merge defeating the trailer-survival contract; merge commits bypassing the untrailered-entity audit; `aiwf doctor --self-check` not exercising the manual-commit-recovery path. (`ad1175c`)
- **G34** — Mutating verbs no longer sweep pre-staged unrelated changes into their commit (uses a stash for isolation). (`890ab01`)

## [0.2.1] — 2026-05-03

### Fixed
- `aiwf check` provenance UX: per-entity findings, defined audit scope, `--since` flag (#5). (`c5b6ab7`)

## [0.2.0] — 2026-05-03

### Added
- **HTML render (Iteration I3)** — `aiwf render --format=html` produces a static site with full per-kind templates (epic, milestone, gap, ADR, decision, contract), a Linear-leaning palette, dark mode, content-hashed CSS for cache-busting, sidebar with logo and wordmark, left-side navigation panel, and a render report under `aiwf doctor`. Playwright browser tests cover the end-to-end render. (`6730c1a`, `e3977ad`, `cce0c21`, `9b88108`, `d9183d8`, `606bfab`)
- **`aiwf-tests` commit trailer** — opt-in TDD enforcement for milestones; new `acs-tdd-tests-missing` warning. (`d7fd072`, `77ccfb1`)
- JSON-completeness on `aiwf show`. (`7fd6524`)
- Testing rules in `tools/CLAUDE.md`: substring-vs-structural assertions, human verification, untested-branches policy, no-workaround rule. (`a30c509`)

### Changed
- `aiwf init` / `aiwf update` reconcile `.gitignore` for the html `out_dir`. (`056139d`)
- Release-prep polish: legacy actor stripped on update; `aiwf render --help`; aiwf-render skill; menu reordering; README clarification. (`406ac48`)
- Integrated `aiwf status` as a rendered HTML page. (`44ea40b`)

### Fixed
- **G27 / G28 / G29** — Test-the-seam, contract-driven, and spec-sourced testing gaps closed; binary-level integration tests retrofitted across version-related verbs. (`f810a86`)
- I3 audit follow-up: three render bugs + structural test additions. (`f71949f`)

## [0.1.1] — 2026-05-03

### Fixed
- `aiwf version` verb now reflects `version.Latest()` proxy resolution — the v0.1.0 seam regression that motivated G27/G28/G29. (`32672cd`)

## [0.1.0] — 2026-05-03

Initial PoC release. Six entity kinds; stable ids that survive rename, cancel, and collision; `aiwf check` as the validation chokepoint; marker-managed framework artifacts; structured commit trailers; principal × agent × scope provenance.

### Added
- **`aiwf upgrade` verb** — one-command flow with skew detection, install via `go install`, and re-exec into `aiwf update`. Includes `--check`, `--version=`, and friendly messages on missing `go` or proxy-disabled. Wired into `aiwf doctor --self-check`. (`3e2d7ff`, `d1c4b1c`, `6136754`, `efa59c2`)
- **`version` package** — `Current()`, `Compare()`, `Latest()` against the Go module proxy. (`62928e5`, `05dd773`)
- **G1 – G26** resolved across iterations I0–I2. See [`docs/archive/pocv3/gaps-pre-migration.md`](docs/archive/pocv3/gaps-pre-migration.md) for the full matrix.
