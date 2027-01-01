---
name: aiwfx-start-milestone
description: Sets up and begins an aiwf milestone — preflight checks, branch setup, status promotion to in_progress, then iterative TDD via wf-tdd-cycle. Use when the user says "start milestone M-NNNN" or "implement M-NNNN" and a draft milestone spec exists. Commits and pushes require explicit human approval.
---

# aiwfx-start-milestone

Begins implementation of an existing milestone. Per the branch-model sequencing rule, the promote at step 2 lands on the parent epic branch BEFORE the milestone branch is cut at step 3. AC progress lives in the milestone spec's frontmatter `acs[]` (kernel-validated via `aiwf check`).

## When to use

A milestone spec exists at `work/epics/E-NNNN-<slug>/M-NNNN-<slug>.md` with status `draft`, AND the parent epic is `active` with its `epic/E-NNNN-<slug>` branch existing locally and currently checked out. The user says: *"start M-NNNN"*, *"implement the cache milestone"*, *"begin the auth milestone"*.

If the spec doesn't exist or isn't ready, use `aiwfx-plan-milestones` first. If the parent epic isn't active or its branch doesn't exist locally, use `aiwfx-start-epic E-NNNN` first.

## Workflow

### 1. Preflight

- Read the milestone spec. Confirm every AC is concrete, and either testable or observational — an AC that claims someone ran a command beyond the tests' reach is met by the record of it, not by a test, and restating it as something testable substitutes a claim it never made. If any AC is vague, stop and ask the user to refine before starting work.
- Read the parent epic's spec for context.
- Read prior milestone specs in the same epic if this milestone builds on them.
- **Record what this milestone closes, now.** When the work sets out to resolve a tracked gap, list that id under the spec's `## Closes` section while the reason for starting is still in front of you. `aiwfx-wrap-milestone` reads that section and closes each id it names; a gap named only in running prose is read by nothing, so at wrap it is reconstructed by hand or missed. List a gap only when this work is expected to resolve it — one it merely touches, or punts, belongs under `## Deferrals`. One line per gap: the id, then what this milestone resolves in it. Delete the section when the milestone closes nothing.
- **ACs are expected to already exist.** `aiwfx-plan-milestones` creates and body-fills each AC at plan time, so a milestone normally reaches this preflight with `acs[]` populated and its `### AC-N — <title>` bodies filled — confirm they are present and filled (the first bullet already covers whether each is concrete). **Recovery fallback only** — a hand-written spec whose `acs[]` is empty: add them now and fill each body before proceeding, rather than deferring the contract into implementation:

  ```bash
  aiwf add ac M-NNNN --title "<observable behavior>"
  ```

  Each invocation appends one AC and scaffolds the body heading; `aiwf check` surfaces drift between frontmatter and body, and the `milestone-draft-incomplete-acs` warning already flagged the empty contract at plan time. What the title claims and what the body holds is stated in `aiwf-add` §"What to write per kind". This on-the-spot creation is the exception — the default is that plan time already produced the ACs.

- Confirm the milestone's `tdd:` policy is intentional. `tdd: required` makes the audit `met requires phase: done` an error (blocks pre-push); `tdd: advisory` makes it a warning; `tdd: none` or absent skips it. If the user wants TDD discipline tracked mechanically, set `tdd: required` in the spec's frontmatter before starting.
- **Parent epic branch must exist locally and be the operator's current checkout.** The promote at step 2 lands on the parent epic branch BEFORE the milestone branch is cut at step 3. If the parent epic branch does not exist locally, the parent epic has not been activated yet — stop and run `aiwfx-start-epic E-NNNN` first; do NOT improvise by creating the branch here. If the parent epic branch exists but is not currently checked out, switch to it before continuing (`git checkout epic/E-NNNN-<slug>`).
- Run the project's build. **Confirm green** before introducing any change.
- Run the project's tests. **Confirm green.**

If anything is red before you start, stop. Don't begin a milestone on a broken baseline.

### 2. Sovereign promote on parent epic branch

Confirm the operator is on the parent epic branch (per step 1's preflight). The promote lands here:

```bash
aiwf promote M-NNNN in_progress
```

aiwf validates the transition (`draft → in_progress` is legal), rewrites frontmatter, produces one commit on the parent epic branch with `aiwf-verb: promote` trailers.

If the promote needs to land via a sovereign-act override (e.g. a recovery flow after a half-applied prior promote), the override path is:

```bash
aiwf promote M-NNNN in_progress --force --reason "<one-sentence justification>"
```

Every verb refuses an actor that is not `human/<id>`, so the override remains a person's act. Use sparingly; the default path is the right one.

### 3. Cut the milestone branch

Now that the promote (step 2) has landed on the parent epic branch, cut the milestone work branch off it:

```bash
git checkout -b milestone/M-NNNN-<slug>
```

The branch operation does not produce an aiwf commit; it is plain git plumbing.

**Worktree placement.** By default the milestone branch is cut in the parent epic's worktree, which is already in-repo under the configured `worktree.dir` (default `.claude/worktrees/`) when the epic was activated via `aiwfx-start-epic`'s default. {{aiwf:fragment:milestone_worktree_placement}}

If you instead isolate this milestone in its own worktree (e.g. for parallel milestone work), use `aiwf worktree add` in place of the plain `git checkout -b` above — it creates the linked worktree and materializes rituals (skills, agents, templates, guidance) into it atomically, in one step, in-repo under the same `worktree.dir` by default:

```bash
aiwf worktree add milestone/M-NNNN-<slug> --base epic/E-NNNN-<slug> --print-path
```

{{aiwf:fragment:milestone_worktree_entry}}

Pass an explicit path as the verb's second argument for a sibling-directory placement instead. {{aiwf:fragment:milestone_external_worktree}} The per-invocation override (main-checkout / sibling) stays available; in-repo is the recommendation, not a lock. See the `aiwf-worktree` skill for the full verb reference.

### 4. Implementation — iterate via `wf-tdd-cycle`

AC progress lives in the milestone spec's frontmatter `acs[]`; what each criterion produced lives in `aiwf history M-NNNN/AC-<N>`, which the commit below makes reachable. The sections a spec gains after it is authored divide between this ritual and the wrap, each stating when its own are written and what they hold:

- `aiwfx-start-milestone` — `## Closes`, `## Decisions made during implementation`, `## Deferrals`
- `aiwfx-wrap-milestone` — `## Release note`, `## Validation`, `## Reviewer notes`

`## Closes` is covered at step 1, the rest here. The template carries every heading and restates neither set.

For each AC, in sequence:

- Invoke `wf-tdd-cycle` (red → green → refactor → done). When the milestone is `tdd: required`, `wf-tdd-cycle` drives `aiwf promote M-NNNN/AC-<N> --phase <p>` at each phase transition — **live, the moment each transition happens, never deferred or bursted at wrap.** The timeline in `aiwf history M-NNNN/AC-<N>` is the evidence the test came before the code; a phase ladder stamped in a batch later is indistinguishable from one back-stamped after the fact.
- After the cycle ends green and clean, advance the AC status:

  ```bash
  aiwf promote M-NNNN/AC-<N> met
  ```

  Under `tdd: required`, the kernel audit refuses `met` without `phase: done` — keep them in this order. The kernel records both events in `aiwf history`.

- 🛑 **Commit the AC's implementation code now** — the changed source and test files, on the milestone branch — before starting the next AC. This is a real commit, not deferred to wrap:

  ```bash
  git commit -m "feat(<scope>): <AC summary> (M-NNNN/AC-<N>)" \
    --trailer "aiwf-entity: M-NNNN/AC-<N>"
  ```

  The subject names the criterion; the trailer is what makes the commit reachable from it, because `aiwf history M-NNNN/AC-<N>` selects by trailer and never reads a subject. Work on the milestone that no criterion covers carries `aiwf-entity: M-NNNN` and an unscoped subject instead, which reaches the milestone's own history. A subject carrying the scope without the matching trailer is refused at commit-msg. No `aiwf-verb` is added — no aiwf verb commits source, and the closed set carries no value for it. Every commit is the human's gate; wait for explicit approval.
- At this AC boundary, if the user asks for a handoff or context is getting long before the next AC, invoke `aiwfx-handoff` to emit a paste-ready `/compact` prime block. Emission here is on-demand — every-AC is noise.

If a decision surfaces mid-implementation that wasn't pre-locked in the spec's `## Design notes`, invoke `aiwfx-record-decision` to capture it. Mirror it under the spec's `## Decisions made during implementation` section as the id and one line naming what it settles; the reasoning lives in the record the id names, never a second time here. Where no new decision arose, the section says so rather than standing empty — "None — all decisions are pre-locked above."

`## Deferrals` holds the work this milestone deliberately punted, each item surviving as a gap entity rather than as a bullet nothing else points at. If a piece of work surfaces that's deferred, apply the **cheap-fix test** first: if the change is small, lands in a file this milestone already touches, and is covered by a test you are already writing, make it now rather than filing it. Otherwise open a gap — invoke `aiwfx-record-gap`, naming this milestone as where the gap was discovered — and mirror the resulting `G-NNNN` id under the spec's `## Deferrals` section.

The cheap-fix test also runs the other way. When a change made under it resolves a gap this milestone never set out to close, add that id to `## Closes` in the same breath. An opportunistic fix is exactly what a start-time list cannot anticipate, so it is recorded as it happens or not at all.

### 5. Readiness check before handoff

Before invoking `aiwfx-wrap-milestone`, confirm the change is *ready to be reviewed* — not that it *has been* reviewed. These are gates you clear yourself so a broken or noisy diff never reaches an independent reviewer; none of them is the review:

- Re-read the milestone spec; confirm every AC has at least one passing test — or, where the AC claims an observation rather than a standing property, the record that makes it re-runnable: the command, the result expected, the output observed, and the environment it ran in.
- Run `aiwf check` (or `aiwf show M-NNNN`); confirm zero error-severity findings on the milestone. The `acs-tdd-audit`, `milestone-done-incomplete-acs`, and `acs-shape` codes are the AC-related ones to watch for.
- Run the **branch-coverage audit** from `wf-tdd-cycle` — every reachable conditional branch in the diff has an explicit test. This is a hard rule.
- Tidy the diff: remove debug output, unrelated changes, and stale comments so the reviewer's attention lands on substance, not lint. Reading your own code for correctness catches little — which is exactly why the review that follows is *independent*, not another pass by you.
- If the project has its own end-to-end smoke procedure, run it.

Fix anything you find before handing off. **The review itself runs at `aiwfx-wrap-milestone`: an independent, fresh-context pass — code quality (`wf-review-code`), design quality (`wf-rethink`) and subtraction (`wf-trim`) — dispatched before the milestone closes. It is the authoritative check; this readiness pass never stands in for it.**

### 6. Hand off to wrap

When the readiness checks are clean, declare:

> *"Implementation complete. <N> tests passing, build green, branch-coverage audit clean, diff tidied. Ready for `aiwfx-wrap-milestone` — which runs the independent review before closing."*

The implementation is already committed, per-AC, from step 4 — there is nothing left to bundle. `aiwfx-wrap-milestone` brings the spec's evidence sections up to date, dispatches the independent review over them and the code, then commits the remaining wrap-side prose and closes the milestone via its own declared-sequence gate.

## Constraints

- 🛑 **Never commit or push without explicit human approval.** Every commit gate is the human's, not the AI's.
- 🛑 **Branch-coverage hard rule** (see `wf-tdd-cycle`). Audit runs before declaring complete, not after the human asks.
- 🛑 **The promote lands on the parent epic branch before the milestone-branch cut.** Step 2 runs with HEAD on `epic/E-NNNN-<slug>`; step 3 cuts `milestone/M-NNNN-<slug>` afterwards. The kernel refuses the promote on any other branch.
- 🛑 **Parent epic branch must exist locally and be the current checkout before this skill runs.** If it doesn't exist, the parent epic has not been activated — `aiwfx-start-epic E-NNNN` is the right entry point, not this skill. No silent fallthrough that materializes the parent branch on the operator's behalf.
- Tests must be deterministic. No clock, no network, no flakes shipped.
- Build must be green before declaring done.
- Follow existing code conventions. Prefer minimal changes — don't refactor unrelated code along the way.

## Anti-patterns

- *Promoting to `in_progress` before preflight passes.* If the baseline is broken, fix it under a `wf-patch` first, then start the milestone.
- *Improvising the parent epic branch when it doesn't exist.* Running `git checkout -b epic/E-NNNN-<slug> origin/main` here masks the precondition failure (the parent epic wasn't activated) and produces a parent branch with no `aiwf promote E-NNNN active` commit on it. Stop and run `aiwfx-start-epic` instead.
- *Cutting the milestone branch before the promote.* From the milestone branch, the kernel refuses step 2's promote, which must land on the parent epic branch. Branch cut belongs at step 3, after the promote has landed there.
- *Hand-editing `acs[]` in frontmatter.* Use `aiwf add ac` / `aiwf promote M-NNNN/AC-<N>` / `aiwf rename M-NNNN/AC-<N>` instead — the verbs preserve position-stability and the body-coherence pairing.
- *Mixing milestones.* One milestone per branch. Don't fold "while I was here" work into the diff.
- *Skipping the branch-coverage audit.* "I'll catch it in review" doesn't catch it.

## Next step

→ `aiwfx-wrap-milestone M-NNNN` after the readiness check is clean.
