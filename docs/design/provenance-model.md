# Provenance model (I2.5)

This is the canonical writeup of aiwf's provenance model: who acts, on whose authority, within what scope. It is the design context that the `provenance-model-plan.md` build plan implements.

The model is added in iteration **I2.5**, which sits between I2 (acceptance criteria + TDD) and I3 (governance HTML render). The I3 render's Provenance tab consumes this model directly; without it, the tab can render only single-actor history and loses the "implement E-0003" autonomous-scope use case entirely.

If a proposed change conflicts with anything below, treat it as a kernel-level decision and surface it explicitly.

---

## Why a model

Today's aiwf records a single `aiwf-actor:` trailer per commit. That works for direct human acts and breaks for everything else:

- **Human directs LLM to run a verb.** The trailer says `ai/claude` (the operator). The human (the accountability-bearer) is invisible.
- **Bulk import.** One commit, N entities, one actor. Per-entity authorship is collapsed.
- **Authorized autonomous work.** A human says "implement E-0003 end-to-end"; the LLM runs many verbs without per-verb approval. The authorization itself isn't recorded; subsequent commits can't be distinguished from interactive ones.
- **Pivots and pauses.** Mid-implementation the human pauses E-0003 to address a blocker on E-0009; later they resume. The pivot is invisible in trailers.

The model below addresses all four. It is not a generalization of "actor" into a richer field — it is an **accountability layer** layered on top of operator identity, plus a **scope FSM** with explicit authorization commits. The two components are orthogonal but compose cleanly.

The model draws on well-trodden patterns: kernel-style commit trailers (multiple roles per commit), git's author/committer split, OAuth's principal/agent/scope/expiry tokens, Kubernetes RBAC (RoleBinding × Namespace × suspend), and Linux capabilities + cgroups. The shared shape across all of them: **principal/agent identity + scope/permission lifecycle + per-action gating that composes them.** This document instantiates that shape for aiwf's domain (entities, references, verbs).

---

## Identity: where it comes from

### `aiwf-actor:` is runtime-derived, not stored

Per [`design-decisions.md`](design-decisions.md) §"Layered location-of-truth," aiwf separates project policy (in `aiwf.yaml`, committed) from per-developer identity (per-checkout). The pre-I2.5 `aiwf.yaml.actor` field violated this separation: it was committed, so every developer cloning the repo got whoever-ran-`aiwf-init`'s identity unless they remembered `--actor`.

I2.5 removes `aiwf.yaml.actor` entirely. Actor identity is derived at runtime:

| Source | Precedence | Result |
|---|---|---|
| `--actor <role>/<id>` flag on the verb | highest | overrides everything; LLM harnesses use this to set `ai/claude` |
| `git config user.email` | default | `human/<localpart>`, read in the resolved target repository (including `--root`), with Git's normal global fallback |
| (no source) | n/a | verb refuses with usage error; `aiwf doctor` flags this as misconfiguration |

`aiwf doctor` validates that `git config user.email` is set and well-formed (`<role>/<id>` derivable). The `<role>/<id>` regex is the same as today: `^[^\s/]+/[^\s/]+$` (exactly one `/`, no whitespace, neither side empty).

This decoupling fixes the multi-clone bug for free: each developer's checkout uses their own git config; worktrees inherit the parent repo's config; CI bots use whatever identity the runner is configured with.

### Roles by convention

Roles are freeform but conventional:

- `human/<id>` — a human individual.
- `ai/<id>` — an AI agent (e.g., `ai/claude`, `ai/cursor`).
- `bot/<id>` — an unattended automated process (e.g., `bot/ci`, `bot/github-actions`).

The kernel makes one structural distinction: **`human/...` vs. everything else.** Specific rules below depend on whether the role starts with `human/`.

### When the LLM is a tool vs. an agent

A practical clarification, codified in CLAUDE.md:

> When the human directs the LLM in conversation ("add a gap that says X"), the LLM is a *tool*, not a co-author. The principal is the human; the agent is the LLM. There is no separate "co-actor."

The principal/agent split below captures this without inflating tool use into authorship.

---

## Trailer set

New trailers, layered on the existing set:

| Trailer | Meaning | When written |
|---|---|---|
| `aiwf-actor:` | Operator (existing) — who ran the verb. | Always. |
| `aiwf-principal:` | Accountability-bearer. The person whose judgment authorizes this. | Required when `aiwf-actor:` starts with `ai/`. Forbidden when `aiwf-actor:` starts with `human/`. |
| `aiwf-on-behalf-of:` | The principal whose authorized scope this commit is acting under. Equal to or attributable-to a principal of an `aiwf-verb: authorize` commit. | Only inside an authorized scope. Required-with `aiwf-authorized-by:`. |
| `aiwf-authorized-by:` | Git SHA of the `aiwf-verb: authorize` commit that opened the scope. | Only inside an authorized scope. Required-with `aiwf-on-behalf-of:`. |
| `aiwf-scope:` | Scope state event marker on the authorize verb itself. Closed-set: `opened \| paused \| resumed`. (No `ended` — termination is recorded by `aiwf-scope-ends:` alone, whichever route ends the scope.) | Only on `aiwf-verb: authorize` commits. |
| `aiwf-branch:` | Ritual branch the scope is bound to (ADR-0010, M-0102). The kernel finding `isolation-escape` (M-0106) reads this value when checking whether an AI-actor commit drifted off the recorded branch. | Optional on `aiwf-verb: authorize` commits; emitted only when the operator passes `--branch <name>` (backward-compatible no-op when absent). |
| `aiwf-scope-ends:` | Lists the SHAs of authorize commits whose scope this commit ends. Repeatable (one trailer per ended scope). | On any commit taking the scope-entity of one or more non-ended scopes to a terminal status, and on an `aiwf authorize --end` commit, which ends one named scope and leaves the entity alone. |
| `aiwf-reason:` | Free-text rationale for verbs that require one. Non-empty after trim. | Required on `aiwf authorize --pause`, `--resume` and `--end`; optional on `aiwf authorize --to`. Distinct from `aiwf-force:` (sovereign override) and `aiwf-audit-only:` (G24 backfill rationale) — each reason-bearing trailer carries its own semantic. |

The pre-I2.5 trailers (`aiwf-verb`, `aiwf-entity`, `aiwf-actor`, `aiwf-to`, `aiwf-force`, `aiwf-prior-entity`, `aiwf-tests`) keep their existing semantics. `aiwf-actor:` specifically retains its meaning: **whoever ran the verb**, consistent with current PoC behavior.

### Required-together and mutually-exclusive rules

**Required-together** (both present or both absent — verb refuses partial; `aiwf check` flags partial as `provenance-trailer-incoherent`, error):

- `aiwf-on-behalf-of:` ↔ `aiwf-authorized-by:` — both signal scope membership.
- `aiwf-principal:` ↔ a non-`human/` `aiwf-actor:` — the principal slot is defined by the agent-acts-for-principal split. A principal without a non-human actor is incoherent; a non-human actor without a principal is unaccountable.

**Mutually exclusive** (verb refuses; `aiwf check` flags as `provenance-trailer-incoherent`, error):

- `aiwf-force:` + `aiwf-on-behalf-of:` — force is human-only (see below); on-behalf-of implies an agent operator. The two cannot coexist.
- `aiwf-principal:` + `aiwf-actor: human/...` — the human is acting directly; no second-actor split applies.
- `aiwf-on-behalf-of:` + `aiwf-actor: human/...` — same reason; a direct human act has no on-behalf-of.
- `aiwf-audit-only:` + `aiwf-force:` — distinct intents. Force makes a transition the FSM refuses; audit-only records one that already happened outside the kernel. A commit claiming both says it is doing and not-doing the same act.

**Sovereign, human-only** (verb refuses a non-`human/` actor):

- `aiwf-force:` — the override is the human's, never an agent's. Reported by `provenance-force-non-human`.
- `aiwf-audit-only:` — same rationale: recording that an unverbed act happened is an assertion about history that a human owns. Reported by `provenance-audit-only-non-human`.

**Deferred to G22** (sub-agent delegation): `aiwf-verb: authorize` + `aiwf-on-behalf-of:`. Whether an authorize commit may itself be inside a scope (i.e., an agent authorizing a sub-agent) is the policy question G22 reserves; the I2.5 kernel does not enforce a rule either way.

### Closed-set constraints on values

Validated at write time by the verb (refuse on shape mismatch):

| Trailer | Shape rule |
|---|---|
| `aiwf-actor:` | `<role>/<id>` regex (existing). |
| `aiwf-principal:` | Same regex. Role must start with `human/`. |
| `aiwf-on-behalf-of:` | Same regex. Role must start with `human/`. |
| `aiwf-authorized-by:` | 7–40 hex characters (matches `git rev-parse` output). |
| `aiwf-scope:` | Closed set: `opened`, `paused`, `resumed`. |
| `aiwf-branch:` | `^[A-Za-z0-9._/-]+$` plus no leading slash and no embedded `..` (M-0102). Permissive subset of git's refname grammar; the additional constraints are checked separately so the error messages are targeted. |
| `aiwf-scope-ends:` | Same shape as `aiwf-authorized-by:` — 7–40 hex. |

Every trailer value, listed here or not, is one line. A verb whose trailer value would span lines refuses it and makes no commit, because git does not read such a value back as written, and can lose the commit's other trailers with it.

**SHA-points-to-real-authorize-commit is verified at read time, not write time.** Reasons:

- A SHA that exists at write time can become stale later (rebase, force-push, branch-prune). Write-time validation gives only weak guarantees and costs a per-verb log walk.
- Read-time validation, run on every `aiwf check`, catches both the typo case and the later-rewrite case with one mechanism.
- The standing rule already runs in the same pass as the rest of `aiwf check`'s read-time invariants.

The standing-check codes for stale references are below.

---

## The `--force` rule

**`--force` is a sovereign act. Only humans wield it. The kernel refuses `--force` from any `aiwf-actor:` whose role does not start with `human/`.**

This is a kernel-level rule. The trailer on a forced act is the existing `aiwf-force: <reason>` (reason required, non-empty after trim, per I2). The rule is enforced in two places: by the verb (refuses with usage error if `--force` is set and actor is not human) and by `aiwf check` (standing rule; finding code `provenance-force-non-human`, error).

If an LLM operating in a scope hits a kernel refusal that should genuinely be overridden, the path is: tell the human what would be forced and why; the human invokes `aiwf <verb> --force --reason "..."` directly. The trailer then says `aiwf-actor: human/peter`, no principal, no on-behalf-of — the human is operating without delegation.

A future delegated-force flag (`aiwf authorize --allow-force`) is filed as **G23** and intentionally deferred. When/if it ships, the rule extends to: `--force` requires either `aiwf-actor: human/...` *or* an active scope with `--allow-force` set, in which case the trailer must still carry `aiwf-principal: human/...` (the human who authorized force-permitted scope).

---

## Scope as a first-class FSM

A scope is the kernel's unit of "this work is authorized." It is *not* a structural property of the entity tree (despite drawing on the reference graph for reachability — see "Scope check"); it is an **intentional grant** with its own lifecycle.

### Scope states

Closed set: `active`, `paused`, `ended`. One Go function for legal transitions, mirroring the existing entity-FSM pattern.

```
authorize commit lands → state: active
   ↓
active ──pause──→ paused ──resume──→ active ──...
   ↓                              ↓
ended ←──── (auto: scope-entity reaches terminal)
                 (or: aiwf authorize <id> --end)
```

Legal transitions:
- `active → paused` via `aiwf authorize <id> --pause "<reason>"`
- `paused → active` via `aiwf authorize <id> --resume "<reason>"`
- `active → ended` and `paused → ended`, by either of two routes, both recorded by an `aiwf-scope-ends: <auth-sha>` trailer: automatically, when the scope-entity reaches a terminal status (entity FSM says `done` or `cancelled`), one trailer per non-ended scope on the closing commit; or deliberately, via `aiwf authorize <id> --end`, which ends one named scope and leaves the entity's status untouched
- `ended` is terminal. Un-canceling a scope-entity does not resurrect a previously-ended scope; the human must issue a new authorization (Q3.5: strict end-on-terminal).

Scope state at any commit is computed by walking from the authorize commit forward through history, applying transitions in commit order. The scope's "frontmatter" is its trailer set on the original authorize commit; transitions are themselves commits with trailers. This means **`aiwf history <auth-sha>` works on scopes the same way it works on entities** — no new storage primitive.

Tombstone semantics for ended scopes: same as cancelled entities. The authorize commit stays in history forever; subsequent reads can always render the scope's full lifecycle. `aiwf history`, `aiwf check`, and the Provenance tab treat ended scopes as queryable historical objects.

### Scope check (the gating function)

A scope authorizes acts that are *intentional* about its scope-entity, not acts that are merely *under* its tree. The check answers: "given an active scope opened for entity S, is verb V on entity E permitted under this scope?"

```go
func scopeAllows(scope Scope, verb Verb, target Entity) bool {
    if scope.State != "active" {
        return false
    }
    // Creation acts: check the new entity's references reach the scope-entity.
    if verb.IsCreation() {
        return referenceGraph.Reaches(verb.NewEntity.References(), scope.Entity.ID)
    }
    // Move acts (strict): both endpoints must be in scope.
    if verb.IsMove() {
        return referenceGraph.Reaches(verb.From, scope.Entity.ID) &&
               referenceGraph.Reaches(verb.To, scope.Entity.ID)
    }
    // All other acts: target must reach scope-entity.
    return referenceGraph.Reaches(target.ID, scope.Entity.ID)
}
```

Reachability uses the **reference-graph index** built at tree-load time (the I2 step 11 deliverable; also used by `aiwf show`'s `referenced_by` field). An entity E reaches scope-entity S iff there exists a chain of frontmatter references (`parent`, `depends_on`, `addressed_by`, `relates_to`, `discovered_in`, etc., as defined in the schema) from E to S. The chain is bounded by the existing kind reference grammar.

### Composition with entity FSMs

Entity FSMs and scope FSMs are **orthogonal axes**, not nested:

```go
allow(verb v on entity e by actor a) =
    legalEntityTransition(e, v.target_state)         // existing entity FSM check
    AND scopeAllows(a, v, e)                          // new scope check (only for non-human actors)
```

For a `human/...` actor with no `--principal` flag, `scopeAllows` returns `true` unconditionally — the kernel does not require humans to be inside a scope to act. Scopes constrain *agents acting on a human's behalf*; humans need no such constraint.

For any actor that is not `human/...`, `scopeAllows` checks the union of all currently-active scopes attached to that actor. If at least one active scope grants the action, the verb proceeds and writes `aiwf-on-behalf-of:` + `aiwf-authorized-by:` for the matching scope. If none grants it, the verb refuses with finding `provenance-no-active-scope` (error).

### Multiple parallel scopes

A human can authorize the same agent for multiple scopes simultaneously. Example: `aiwf authorize E-03 --to ai/claude` and `aiwf authorize E-09 --to ai/claude`. The agent can be working on either at any moment. Each commit picks the matching scope at write time (the first active scope whose `scopeAllows` returns true) and writes its SHA to `aiwf-authorized-by:`.

If multiple active scopes match the same verb (rare but possible — overlapping reference paths), the kernel picks the *most-recently-opened* scope deterministically and records that one. The other(s) are not touched.

---

## The `aiwf authorize` verb

```
aiwf authorize <id> --to <agent> [--reason "<text>"]
aiwf authorize <id> --pause "<reason>"
aiwf authorize <id> --resume "<reason>"
aiwf authorize <id> --end [--scope <auth-sha>] --reason "<text>"
```

Read-only on file content (no entity is modified); however, the verb writes a commit, so it goes through the existing `Apply` orchestrator and lock (G4) like other mutating verbs. Trailers on the authorize commit:

```
aiwf-verb: authorize
aiwf-entity: <id>                 # the scope-entity
aiwf-actor: <role>/<id>           # always human/...; verb refuses non-human
aiwf-to: <agent role>/<id>        # the agent being authorized; reuses aiwf-to:
aiwf-scope: opened                # or paused / resumed; absent on --end, as is aiwf-to:
aiwf-scope-ends: <auth-sha>       # only on --end; names the scope being ended
aiwf-reason: <text>               # required on --pause / --resume / --end; optional on --to
aiwf-force: <reason>              # only if the human used --force to override an end
```

`--end` writes `aiwf-scope-ends:` rather than a fourth `aiwf-scope:` value, which is the same trailer the automatic end at terminal-promote emits — so the replay needs no case for it, and one fact is recorded by one key. The two ends stay distinguishable by the commit each rides: an operator end carries `aiwf-verb: authorize`, an automatic one the `promote` or `cancel` whose status change triggered it.

### Why `aiwf-to:` for the agent

The kernel already uses `aiwf-to:` to record the *target state* of a `promote` event. For `authorize`, the target state is "scope opened with this agent." Reusing `aiwf-to:` for the agent identity is consistent with the existing trailer schema (the scope is the "entity" being acted on; its target state encodes who can act under it). No new trailer key for the agent.

### Verb behavior

- **`--to <agent>`**: opens a new scope. Verb refuses if `<id>` is in a terminal status (you cannot authorize work on a `done` epic). Verb refuses if `<actor>` is not `human/...` (only humans authorize).
- **`--pause "<reason>"`**: pauses the *most-recently-opened active scope* for `<id>`. If none active, refuses; the refusal carries no code. Reason required, non-empty.
- **`--resume "<reason>"`**: resumes the *most-recently-opened paused scope* for `<id>`. If none paused, refuses; the refusal carries no code. Reason required, non-empty.
- **`--end [--scope <auth-sha>] --reason "<text>"`**: ends one scope on `<id>` without changing the entity's status (ADR-0047) — the way a human withdraws a delegation from work that is still going. `--scope` names the target by authorize-commit SHA or an unambiguous prefix of at least four characters — the floor git holds an abbreviated revision to, and for the same reason: a shorter prefix that is unique by accident is not a name the operator meant, and this act has no inverse. Omitted, it resolves to the entity's sole non-ended scope, and refuses listing the candidates when there is more than one. Reason required, non-empty: an end moves no status, so its commit is the only artefact recording that the delegation was withdrawn.

Unlike pause and resume, which re-derive their target from the FSM, `--end` names the scope it ends. Ending is terminal, so a target picked wrongly is not recoverable the way a wrong pause is: further pauses and resumes can reverse a wrong pause, though a single resume may bring back a different scope, and nothing undoes an end.

Each invocation produces exactly one commit, preserving the one-commit-per-verb rule — or none, when the request already holds: `--scope` naming an already-ended scope converges at exit 0 without a commit, while a `--scope` matching no scope refuses. Resolution precedes convergence, so those two are distinguishable.

### Ending covers paused scopes

Both ends — the operator's and the automatic one at terminal promote or cancel — target every scope in `active` *or* `paused` state. `paused → ended` is legal in the scope FSM, and once the entity is terminal no verb will act on it again, so a paused scope there can never be resumed: leaving it paused strands a delegation in a state its own FSM offers an exit from.

### Scope id

A scope is addressed by the SHA of its `authorize` commit. There is no separate "scope id" namespace. SHAs are stable in the absence of force-pushes; force-push handling falls under the read-time stale-SHA detection (`provenance-authorization-missing`).

### `--force` on authorize

`aiwf authorize <id> --to <agent>` against a terminal scope-entity refuses by default. The human can override with `--force --reason "..."` per the existing kernel pattern. The `aiwf-force:` trailer lands on the authorize commit. The override is meaningful because it lets a human resurrect work on a cancelled entity by issuing a fresh authorization (the original ended scope stays ended; this is a new scope on the now-revived entity).

---

## `aiwf check` rules

New finding codes added in I2.5. All error severity unless noted; all run as standing rules on every push.

| Code | Trigger |
|---|---|
| `provenance-trailer-incoherent` | Required-together pair partial, or mutually-exclusive pair both present (per "Required-together and mutually-exclusive rules"). |
| `provenance-force-non-human` | `aiwf-force:` present and `aiwf-actor:` does not start with `human/`. |
| `provenance-audit-only-non-human` | `aiwf-audit-only:` present and `aiwf-actor:` does not start with `human/`. |
| `provenance-actor-malformed` | `aiwf-actor:` does not match `<role>/<id>` regex. |
| `provenance-principal-non-human` | `aiwf-principal:` present and its role does not start with `human/`. |
| `provenance-on-behalf-of-non-human` | `aiwf-on-behalf-of:` present and its role does not start with `human/`. |
| `provenance-authorized-by-malformed` | `aiwf-authorized-by:` does not match the SHA shape (7–40 hex). |
| `provenance-authorization-missing` | `aiwf-authorized-by:` SHA does not resolve, or resolves to a commit whose `aiwf-verb:` is not `authorize`. |
| `provenance-authorization-out-of-scope` | `aiwf-authorized-by:` SHA resolves to a real authorize commit, but the referenced scope-entity has no reference path to the verb's target entity. |
| `provenance-authorization-ended` | `aiwf-authorized-by:` SHA resolves to a real authorize commit whose scope has reached `ended` state at the time of the referencing commit. |
| `provenance-authorization-paused` | `aiwf-authorized-by:` SHA resolves to a real authorize commit whose scope is `paused` at the time of the referencing commit. |
| `provenance-no-active-scope` | An actor that is not `human/...` (`ai/...`, `bot/...`) produced a commit with no `aiwf-on-behalf-of:` (caught at verb time; this code surfaces it on hand-edited or externally-authored commits). |

The pairing of write-time-refuse + standing-rule (Q3.6a/b) means each rule is enforced twice: once as the verb's pre-commit check (the chokepoint), once as the standing audit. The standing rule catches commits that bypassed the kernel verb (hand-edited, imported, pre-I2.5 history).

### Ratification

A commit the standing rules flag cannot be repaired by re-running the verb — it is already in history, and the alternatives are rewriting it or leaving the push blocked indefinitely. `aiwf acknowledge illegal <sha> --reason "<why>"` is the third option: a human records a separate, current-day empty commit carrying `aiwf-force-for: <sha>`, and the standing rules stop reporting the named commit.

The exemption covers every rule in this family against that commit, with one exception: `provenance-untrailered-entity-commit` is cleared only by the narrower `--for-entity <id>` shape, whose `(commit, entity)` binding the verb verifies against the commit's own diff before recording it. Everything else in the table above clears on the blanket form.

Three properties make this a ratification rather than a mute switch. It is **human-only** — the verb refuses a non-human actor, so the actor whose act is in question cannot clear it. It **carries a written reason**, recorded in the acknowledging commit's `aiwf-reason:` trailer. And it **appends**: the acknowledged commit keeps its author, its trailers, and its SHA, so the record of what happened and the record of who accepted it both stay in history.

An acknowledgment is a judgment about a commit rather than about one of the rules it trips, which is the same scoping the SHA-keyed rules outside this family already use — and it is why the exemption is not per-code. Per-code was considered and rejected: `aiwf-force` on a non-human actor raises `provenance-force-non-human`, and the same trailer beside the `aiwf-on-behalf-of` an authorized agent's commit carries independently raises `provenance-trailer-incoherent`, whose message restates the same rule. Clearing one without the other leaves the push blocked by the same objection under a second name.

That breadth is the cost side, and it is worth stating plainly: a reason written about one finding retires the commit's others too. An acknowledgment recorded for a stray force trailer also retires an out-of-scope authorization finding on the same commit, if there is one. The bound is that it reaches exactly one commit and no other.

Reading an acknowledgment back is `git log --grep` or `git show` on the acknowledging commit — a blanket acknowledgment carries no `aiwf-entity:` trailer, so `aiwf history <id>` does not render it, and `aiwf history` does not take a SHA. Only the `--for-entity` shape appears in an entity's timeline.

No verb undoes an acknowledgment, deliberately: it is an audit record, and retracting it would rewrite the trail it exists to preserve.

### Backwards compatibility

Pre-I2.5 commits do not carry the new trailers. The standing rules treat absence as benign for pre-I2.5 commits: a commit with `aiwf-actor: human/peter` and no `aiwf-principal:` is fine (Q3.6b: principal forbidden when actor is human). A commit with `aiwf-actor: ai/claude` and no principal *would* fire `provenance-trailer-incoherent` — but in practice no pre-I2.5 commits had `ai/...` as the actor, so no false positives are expected.

---

## Render-side (governance HTML)

The HTML render's Provenance tab consumes the model directly (per [`governance-html-plan.md`](../archive/pocv3/governance-html-plan.md) §3.3, decision Q3.3):

- **Top section: scopes that touched this entity.** A table listing each authorization that ever applied to this entity: scope id (auth SHA short form), authorization actor (the human), opened date, current state (`active` / `paused` / `ended`), end date if ended, event count.
- **Below: chronological event timeline.** Each row carries a scope-id chip when authorized (`[E-03]`, `[E-09]`, etc.), no chip when direct. Pause / resume / end events appear on the timeline as scope-state changes with their own chips (`[E-03 paused]`, `[E-03 resumed]`, `[E-03 ended]`).

Reading "what happened to this milestone under what authorization" is one glance at the top section; reading the chronological detail is the timeline below.

### `aiwf history` text rendering

Default text output (per Q3.4):

```
2026-04-30  promote   M-007/AC-2 → met       human/peter via ai/claude  [E-03]
2026-04-30  authorize E-03                   human/peter             [E-03 opened]
2026-05-02  authorize E-03                   human/peter             [E-03 paused]
2026-05-04  authorize E-03                   human/peter             [E-03 resumed]
```

Actor column shows `principal via agent` syntax when they differ; just `actor` when they don't. Trailing `[scope-id]` chip when the row is scope-authorized. Authorization SHA hidden by default; `--show-authorization` flag adds a column. Full trailer set always available via `--format=json`.

---

## Worked examples

**Example 1: Solo human, direct verb.**
```
$ aiwf add gap --title "validators leak temp files"
```
Trailers: `aiwf-actor: human/peter`. No principal, no scope. The simplest case.

**Example 2: Human directs LLM in a Claude Code session.**
```
> "add a gap that says validators leak temp files"
[Claude runs:]
$ aiwf add gap --actor ai/claude --principal human/peter --title "..."
```
Trailers: `aiwf-actor: ai/claude`, `aiwf-principal: human/peter`. No scope (the conversation is turn-by-turn HITL; the LLM isn't operating autonomously).

**Example 3: Authorized autonomous work.**
```
[Human:]   $ aiwf authorize E-03 --to ai/claude --reason "implement the engine"
           # commits: aiwf-verb: authorize, aiwf-actor: human/peter,
           #          aiwf-to: ai/claude, aiwf-scope: opened
           # SHA: 4b13a0f

[Claude:]  $ aiwf promote M-007 --phase green --actor ai/claude --principal human/peter
           # commits: aiwf-actor: ai/claude, aiwf-principal: human/peter,
           #          aiwf-on-behalf-of: human/peter, aiwf-authorized-by: 4b13a0f
```

**Example 4: Pivot to another epic mid-flight.**
```
[Human:]   $ aiwf authorize E-03 --pause "blocked by E-09 fixture work"
[Human:]   $ aiwf authorize E-09 --to ai/claude --reason "unblock fixtures"

[Claude operates on E-09 verbs, all carry aiwf-authorized-by: <E-09's auth SHA>]

[Human:]   $ aiwf authorize E-09 --pause "fixture work landed"
[Human:]   $ aiwf authorize E-03 --resume "back to engine work"

[Claude resumes operating on E-03, all carry aiwf-authorized-by: <E-03's original SHA>]
```

The two scopes are independent. Each pause/resume is a distinct commit, recoverable from `aiwf history`.

**Example 5: Scope ends when epic completes.**
```
[Claude:]  $ aiwf promote E-03 done --actor ai/claude --principal human/peter
           # Allowed: E-03 reaches itself trivially via the reference graph,
           # so scopeAllows returns true. Because the target state (`done`) is
           # terminal for the entity kind, the trailer-writer additionally
           # writes aiwf-scope-ends: 4b13a0f into this same commit.
           # Trailers: aiwf-actor: ai/claude, aiwf-principal: human/peter,
           #          aiwf-on-behalf-of: human/peter, aiwf-authorized-by: 4b13a0f,
           #          aiwf-scope-ends: 4b13a0f.
```
After this commit, scope `4b13a0f` is `ended` and authorizes nothing: an agent verb that no other active scope of the agent reaches is refused with no commit written. Here the agent's only other scope, `E-09`'s, is paused, so its next verb is refused with `provenance-no-active-scope`. A commit made by hand that cites `aiwf-authorized-by: 4b13a0f` draws `provenance-authorization-ended` from `aiwf check`, unless it is a `wrap-epic` or `wrap-milestone` commit on `E-03`, which the check still counts inside the scope its promote ended.

The agent can close its own scope by design: scopes constrain *what* an agent can do, not *which step within scope* requires synchronous human ratification. The auto-end is mechanical and recoverable from `aiwf history`; the human's ratification opportunity moves from synchronous-at-close to post-hoc via the audit trail. If the human wants a synchronous handoff at the close, the path is to authorize a narrower scope (e.g., the milestones inside E-0003 individually) and invoke the epic-level `done` directly.

**Example 6: Forced override by the human.**
```
[Human directly:]
$ aiwf cancel M-007 --force --reason "scope was wrong from the start"
# Trailers: aiwf-actor: human/peter, aiwf-force: scope was wrong from the start
# No principal, no on-behalf-of. The human is acting directly.
# --force is permitted (actor is human/...).
```

If an LLM tried the same with `--force`, the verb refuses with `provenance-force-non-human`. The LLM would need to prompt the human to invoke directly.

---

## Open extensions

Documented as known-incomplete; deferred from I2.5 by design:

- **G22 — provenance model extension surface.** Future verbs and flags: time-bound scopes (`--until <date>`); verb-set restrictions (`--verbs add,promote`); pattern scopes (`--pattern "M-007/*"`); sub-agent delegation (whether an agent can authorize a sub-agent — the policy question reserved by Q3.6b's deferred mutually-exclusive pair).
- **G23 — delegated `--force` via `aiwf authorize --allow-force`.** A future flag on `aiwf authorize` letting the agent invoke `--force` within scope, while still writing the human as `aiwf-principal:`. YAGNI for the PoC; revisit if real friction shows up.
- **Bulk-import per-entity attribution.** When `aiwf import` ingests data with per-row author info, the importer should write per-entity `aiwf-actor:` pairs instead of one collapsed trailer. Bundled into G22.

---

## Summary

| Axis | Pre-I2.5 | I2.5 |
|---|---|---|
| Identity source | `aiwf.yaml.actor` (committed) | `git config user.email` (per-checkout, runtime) |
| Operator | `aiwf-actor:` | `aiwf-actor:` (unchanged semantics) |
| Accountability | conflated with operator | `aiwf-principal:` (separate; human-only) |
| Authorized scope | implicit / undefined | `aiwf-on-behalf-of:` + `aiwf-authorized-by:` referencing an authorize commit |
| Authorization verb | n/a | `aiwf authorize <id> --to <agent>` (with `--pause` / `--resume`) |
| Scope lifecycle | n/a | First-class FSM: `active \| paused \| ended` |
| Composition | entity FSMs only | entity FSM × scope FSM (gating, not containment) |
| `--force` | any actor | `human/...` only |
| Standing audit | per-entity findings | + `provenance-*` finding family |
| Render | single-actor timeline | scope-as-section + chronological timeline with chips |

The model is a kernel-level commitment: every property above is enforceable mechanically, and the LLM's correctness is gated by the same checks that gate any other actor.
