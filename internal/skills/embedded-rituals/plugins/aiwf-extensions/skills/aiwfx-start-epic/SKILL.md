---
name: aiwfx-start-epic
description: Activates an aiwf epic — runs the preflight checks (epic body complete, drafted-milestone present, kernel `aiwf check` clean), defaults the worktree placement to in-repo (overridable) and cuts the epic branch, and lands the sovereign `aiwf promote E-NNNN active` commit. Use when the user says "start E-NNNN", "activate the auth epic", or "let's begin work on the auth epic". The promote step requires explicit human approval.
---

# aiwfx-start-epic

Activates an epic. Activation is a sovereign moment — the kernel treats `aiwf promote E-NNNN active` as a human-only act per the kernel's sovereignty rule, and the skill makes the surrounding deliberation explicit: preflight checks against the epic's readiness, and a worktree-placement step that defaults to in-repo (the in-repo placement convention) with the per-invocation override retained.

## Principles

- **Activation is sovereign.** The sovereign act is the operator's explicit approval, not who types the command: the skill presents the exact command as an approve/deny gate, and the AI assistant orchestrating the conversation runs it directly once the operator approves — no `--actor` override, so the commit resolves to the operator's own identity exactly as if they had typed it.
- **Promote on `main`; branch cut afterwards.** The promote at step 5 lands on `main` BEFORE the epic branch is cut at step 6. The kernel refuses to activate an epic on any other branch.
- **Preflight uses kernel signals.** Body completeness, drafted-milestone presence, and `aiwf check` cleanliness all surface through existing kernel rules (`entity-body-empty`, `epic-active-no-drafted-milestones`, the standard refusal-severity findings). The skill reads — it does not duplicate the rule.
- **Worktree placement defaults to in-repo.** The recommended placement is in-repo under the configured `worktree.dir` — reachable as a sandboxed devcontainer session's cwd and persistent under the mounted workspace. The default is a recommendation, not a lock: the per-invocation override (main-checkout / sibling) stays a Q&A choice, since each option still trades off parallel work, IDE state, and `aiwf check` blast radius.

## Precondition

1. The epic spec exists at `work/epics/E-NNNN-<slug>/epic.md` with status `proposed`.
2. At least one milestone under the epic has status `draft` (the kernel's `epic-active-no-drafted-milestones` warning fires otherwise; the skill's step 2 surfaces it).
3. Working tree clean.

If any precondition fails, stop and report. Do not improvise around a half-planned epic.

## Workflow

### 1. Preflight: read the epic spec

Open `work/epics/E-NNNN-<slug>/epic.md`. Confirm the Goal, Scope, Out of scope, and Constraints sections are concrete prose, not template placeholders. The kernel's `entity-body-empty` finding catches the worst case (all-template body); this step catches the in-between case (body present but vague).

If any section is template-shaped, stop and return the operator to `aiwfx-plan-epic` to flesh it out.

### 2. Drafted-milestone check

Run `aiwf check` and look for the `epic-active-no-drafted-milestones` warning targeting this epic. If it fires, the epic has no `draft`-status milestone yet — the skill cannot proceed because there is nothing queued to start.

If it fires, hand the operator to `aiwfx-plan-milestones E-NNNN` to allocate at least one milestone, then re-enter `aiwfx-start-epic`.

### 3. `aiwf check` clean of refusal-level findings

The drafted-milestone check (step 2) is a warning; this step is the broader pass. Run `aiwf check` and confirm no error-severity findings touch this epic, its milestones, or files the operator is about to commit.

If error-severity findings exist, the skill stops. Resolve them before activation.

### 4. Project tests/build advisory pass

Run the project's tests and build. This step is advisory — a red baseline does not block activation, but the operator should know the state before committing to the work.

Report the result. If red, ask the operator whether to proceed or to fix the baseline first.

### 5. 🛑 Sovereign promotion (approve/deny gate)

Confirm with the operator that the epic is on `main`. This step runs with the operator's HEAD on `main` — the epic branch is cut afterwards at step 6.

Activation is the sovereign moment. Present the exact command and wait for explicit approval — never run it unprompted:

```bash
aiwf promote E-NNNN active
```

> Promote `E-NNNN` to active? (Y/n)

On approval, run it directly with no `--actor` override. The bare command resolves the actor from the operator's own `git config user.email`, exactly as if they had typed it themselves. A general "go ahead" from earlier in the conversation is not this gate — ask again, right before running it.

The override path exists for genuine sovereign-act-shaped exceptions (a recovery flow after a half-applied prior promote) — not for the ordinary gated case above, which never needs it:

```bash
aiwf promote E-NNNN active --force --reason "<one-sentence justification>"
```

Every verb refuses an actor that is not `human/<id>`, so the override remains a person's act. Use it sparingly; the default gated path above is the right one.

The verb writes exactly one commit on `main` with the standard `aiwf-verb: promote`, `aiwf-entity: E-NNNN`, `aiwf-actor: human/<id>` trailers.

### 6. Worktree placement and branch creation (Q&A)

Lead with the default: **in-repo placement under the configured `worktree.dir`** (default `.claude/worktrees/<branch>/`). {{aiwf:fragment:epic_worktree_placement}}

The default is a recommendation, not a lock — the per-invocation override stays. The choice still matters (parallel work, IDE state, `aiwf check` blast radius), so surface the three placements and let the operator override:

1. **`.claude/worktrees/<branch>/` (in-repo worktree — the default).** Created with `aiwf worktree add epic/E-NNNN-<slug>` — the verb resolves the path from the same `worktree.dir` knob rather than hardcoding it, and materializes rituals (skills, agents, templates, guidance) into the new worktree atomically, in one step. Survives `git checkout` on the main worktree; gitignored; reachable as a sandboxed session's cwd. Recommended placement (see the in-repo placement convention).
2. **No worktree, work directly on the epic branch in the main checkout.** The operator's existing checkout switches to `epic/E-NNNN-<slug>` via `git checkout -b`. Simplest; no extra checkout state to manage. Trade-off: no isolated playground if the epic gets contentious.
3. **`../aiwf-<branch>/` (sibling-directory worktree).** Created with `aiwf worktree add epic/E-NNNN-<slug> ../aiwf-<branch>` — an explicit path is honored verbatim, never redirected back in-repo. Fully isolated path. {{aiwf:fragment:epic_external_worktree}}

The branch shape follows the branch-model convention: ritualized work on `epic/E-NNNN-<slug>`.

Execute the branch cut against the chosen placement: `aiwf worktree add --print-path` for placements 1 and 3 — confirm materialization afterward with `aiwf doctor --root <path>`, which reports rituals as materialized with no separate `aiwf update` step needed — or plain `git checkout -b` for placement 2 (no new worktree, nothing to materialize; the current checkout already has its skills, agents, templates, and guidance). The branch operation itself does not produce an aiwf commit; it is plain git plumbing. {{aiwf:fragment:epic_worktree_entry}}

### 7. Hand-off

The epic is now `active`, the branch is cut, and the operator's HEAD is on `epic/E-NNNN-<slug>` (in the chosen worktree). The natural next step is `aiwfx-start-milestone <first-M>` (typically the lowest-numbered `draft` milestone under this epic).

## Constraints

- 🛑 **Never commit or push without explicit human approval.** Step 5's promotion requires human confirmation.
- 🛑 **Sovereign promotion requires the operator's explicit per-invocation approval.** Present the exact command as an approve/deny gate; run it directly on approval with no `--actor` override — never on a standing "go ahead" from earlier in the conversation.
- 🛑 **The promote lands on `main` before the branch cut.** Step 5 runs with HEAD on `main`; step 6 cuts the epic branch afterwards. The kernel refuses the promote on any other branch.
- Worktree placement defaults to in-repo under the configured `worktree.dir` (the in-repo placement convention), but the default is a recommendation, not a lock — the per-invocation override (main-checkout / sibling) stays a Q&A choice. The branch shape follows the branch model — `epic/E-NNNN-<slug>` — and is not surfaced as a prompt.

## Anti-patterns

- *Skipping the drafted-milestone check.* The epic activates with nothing queued; the next thing that happens is friction.
- *Running `aiwf promote E-NNNN active` without the operator's explicit per-invocation approval.* The approve/deny gate is the sovereign act; treating an earlier "go ahead" as standing approval defeats the point.
- *Passing `--actor` on the gated path.* The bare command already resolves to the operator's own identity, and every verb refuses an actor that is not `human/<id>`, whatever its flags.
- *Hardcoding the worktree directory instead of reading `worktree.dir`.* The default is in-repo (the in-repo placement convention), but the resolved directory comes from the `worktree.dir` knob via `aiwf doctor` — baking `.claude/worktrees` into the prompt silently ignores a consumer's override.
- *Dropping the override to force in-repo.* In-repo is the default, not a lock; the sibling and main-checkout placements stay selectable (a bare host with no sandbox confinement may legitimately prefer a sibling).

## Next step

→ `aiwfx-start-milestone <M-NNNN>` for the first drafted milestone in the epic.
