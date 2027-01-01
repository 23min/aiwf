# Provenance model

This document says whom a commit names as having acted, and how aiwf knows. The `aiwf-actor:` trailer names the human whose act the commit is. Every verb refuses an actor that is not `human/<id>` before it writes ([ADR-0059](../adr/ADR-0059-remove-aiwf-authorize-record-only-human-actors.md)).

Commits that older releases wrote for an agent also name the human it acted for and the scope it worked in. No verb writes those trailers now. [Commits older releases wrote](#commits-older-releases-wrote) describes them, because aiwf still reads them.

If a proposed change conflicts with anything below, treat it as a kernel-level decision and surface it explicitly.

---

## Identity: where it comes from

### `aiwf-actor:` is runtime-derived, not stored

Per [`design-decisions.md`](design-decisions.md) §"Layered location-of-truth," aiwf separates project policy (in `aiwf.yaml`, committed) from per-developer identity (per-checkout). An identity committed in `aiwf.yaml` would give every developer who clones the repo the identity of whoever ran `aiwf init`, so aiwf derives it at runtime:

| Source | Precedence | Result |
|---|---|---|
| `--actor human/<id>` flag on the verb | highest | overrides the git identity for this invocation; any other role is refused |
| `git config user.email` | default | `human/<localpart>`, read in the resolved target repository (including `--root`), with Git's normal global fallback |
| (no source) | n/a | verb refuses with usage error; `aiwf doctor` flags this as misconfiguration |

`aiwf doctor` validates that `git config user.email` is set and well-formed (`<role>/<id>` derivable). The shape is exactly one `/`, neither side empty, and no whitespace or control character, Unicode's included; `roleIDPattern` in `internal/gitops/trailers.go` holds the pattern.

Each developer's checkout therefore uses its own git config, a worktree inherits the parent repo's, and a CI runner uses whatever identity it is configured with.

### An LLM is the human's tool

When a human directs an LLM in conversation ("add a gap that says X"), the LLM is that human's tool, not a co-author. The actor is the human, and no trailer names the LLM.

---

## Trailer set

These trailers say who acted and why an unusual act was made:

| Trailer | Meaning | When written |
|---|---|---|
| `aiwf-actor:` | The human whose act this is. | Always. |
| `aiwf-force:` | The reason for overriding a refusal. | On an act that `--force` let through. |
| `aiwf-reason:` | The reason a human gave for accepting a commit or a finding. | By `aiwf acknowledge`. |
| `aiwf-audit-only:` | The reason for recording a transition that already happened outside aiwf. | By `--audit-only`. |
| `aiwf-force-for:` | The SHA of the commit a human accepted, as 7–40 hex characters. | By `aiwf acknowledge illegal`. |

Each reason is non-empty after trim. The other trailers, such as `aiwf-verb:`, `aiwf-entity:` and `aiwf-to:`, say what was done.

Every trailer value, listed here or not, is one line. A verb whose trailer value would span lines refuses it and makes no commit, because git does not read such a value back as written, and can lose the commit's other trailers with it.

### Trailers that exclude each other

A commit carries `aiwf-audit-only:` or `aiwf-force:`, never both. Force makes a transition the FSM refuses; audit-only records one that already happened outside the kernel. `verb.Apply` refuses a commit that carries both, with `provenance-trailer-incoherent`. No other pair excludes each other.

Both trailers belong to a human: an override is a person's to make, and so is a claim about what happened outside the kernel. Every verb refuses any other actor, and `aiwf check` reports a commit that carries either trailer and names no human.

---

## The `--force` rule

**`--force` is a sovereign act. Only humans wield it. The kernel refuses `--force` from any `aiwf-actor:` whose role does not start with `human/`.**

This is a kernel-level rule. The trailer on a forced act is `aiwf-force: <reason>`, with a reason that is non-empty after trim. A verb refuses any actor but a human before anything is written. In history, `aiwf check` reports a forced commit that names no human as `provenance-no-human-actor`.

If an LLM working for a human hits a kernel refusal that should genuinely be overridden, the path is: tell the human what would be forced and why; the human invokes `aiwf <verb> --force --reason "..."` directly. The trailer then says `aiwf-actor: human/peter`.

---

## `aiwf check` rules

The two rules below are errors, and judge every commit reachable from HEAD on every push. A shallow clone holds only part of that history, and `aiwf check` then says so with a `shallow-history` warning.

| Code | Trigger |
|---|---|
| `provenance-actor-malformed` | `aiwf-actor:` does not match `<role>/<id>`. |
| `provenance-no-human-actor` | A commit carrying `aiwf-verb:`, `aiwf-force:`, `aiwf-force-for:` or `aiwf-audit-only:` has no `aiwf-actor:`, or has one that is not `human/<id>` while no `aiwf-principal:` names a human. |

No verb writes a commit that draws either. They catch one made by hand or by another tool.

### Ratification

A commit the standing rules flag cannot be repaired by re-running the verb — it is already in history, and the alternatives are rewriting it or leaving the push blocked indefinitely. `aiwf acknowledge illegal <sha> --reason "<why>"` is the third option: a human records a separate, current-day empty commit carrying `aiwf-force-for: <sha>`, and the standing rules stop reporting the named commit.

The exemption covers every rule in this family against that commit, with one exception: `provenance-untrailered-entity-commit` is cleared only by the narrower `--for-entity <id>` shape, whose `(commit, entity)` binding the verb verifies against the commit's own diff before recording it. Everything else in the table above clears on the blanket form.

Three properties make this a ratification rather than a mute switch. It is **human-only**, as every verb is. It **carries a written reason**, recorded in the acknowledging commit's `aiwf-reason:` trailer. And it **appends**: the acknowledged commit keeps its author, its trailers, and its SHA, so the record of what happened and the record of who accepted it both stay in history.

An acknowledgment is a judgment about a commit rather than about one of the rules it trips, which is the same scoping the SHA-keyed rules outside this family use. A per-code exemption would leave the push blocked when a commit draws a second finding for the act a human has already accepted.

That breadth is the cost side: a reason written about one finding retires the commit's others too. An acknowledgment recorded for an unknown `aiwf-verb:` value also retires a missing human actor on the same commit. The bound is that it reaches exactly one commit and no other.

Reading an acknowledgment back is `git log --grep` or `git show` on the acknowledging commit — a blanket acknowledgment carries no `aiwf-entity:` trailer, so `aiwf history <id>` does not render it, and `aiwf history` does not take a SHA. Only the `--for-entity` shape appears in an entity's timeline.

No verb undoes an acknowledgment, deliberately: it is an audit record, and retracting it would rewrite the trail it exists to preserve.

---

## Commits older releases wrote

Older releases let an agent run verbs for a human. The human opened a *scope* on an entity with `aiwf authorize`, naming the agent, and the agent's verbs then ran on that entity and the work under it. The command is gone; its commits, and the agents' commits, stay in history.

### Their trailers

In an agent's commit, `aiwf-actor:` is the agent: `ai/<id>` for an AI agent, `bot/<id>` for an unattended process.

| Trailer | Meaning | Found on |
|---|---|---|
| `aiwf-principal:` | The human the agent acted for, as `human/<id>`. | An agent's commit, except one a contract command made. |
| `aiwf-on-behalf-of:` | The human who opened the scope the act came under. | An agent's commit inside a scope. |
| `aiwf-authorized-by:` | The SHA of the commit that opened that scope. Where several scopes allowed the act, it names the most recently opened. | An agent's commit inside a scope. |
| `aiwf-scope:` | `opened`, `paused` or `resumed`. | An `authorize` commit, except one that ended a scope. |
| `aiwf-branch:` | The branch the scope was bound to. | An `authorize` commit that opened a scope bound to a branch. |
| `aiwf-branch-sha:` | That branch's tip when the scope opened. | The same commit, when the branch existed. |
| `aiwf-scope-ends:` | The SHA of the commit that opened the scope this commit ended. Repeats, once per scope. | A `promote` or `cancel` that closed the scope's entity, or an `authorize` commit that ended one scope. |

On an `authorize` commit, `aiwf-entity:` names the scope's entity. `aiwf-to:` names the agent, on the commit that opened the scope only. `aiwf-reason:` says why the human opened, paused, resumed or ended the scope; an opening commit may lack it.

A human opens a scope, and the agent then promotes a criterion inside it:

```
aiwf-verb: authorize                 aiwf-verb: promote
aiwf-entity: E-NNNN                  aiwf-entity: M-NNNN/AC-N
aiwf-actor: human/peter              aiwf-actor: ai/claude
aiwf-to: ai/claude                   aiwf-to: green
aiwf-scope: opened                   aiwf-principal: human/peter
                                     aiwf-on-behalf-of: human/peter
                                     aiwf-authorized-by: <SHA of the first commit>
```

### The state of a scope

A scope is `active`, `paused` or `ended`. aiwf stores the state nowhere: it reads the commits on the scope's entity in order and applies what each records.

- An opening commit makes a scope `active`, and the scope is named by that commit's SHA. A rebase that rewrites the commit changes the SHA, and the trailers that name the scope then no longer find it.
- A pause or a resume names no scope. It moves the most recently opened scope that can make the move.
- `aiwf-scope-ends:` names the scope it ends, whether that was `active` or `paused`. `ended` is final.

Closing an entity today records nothing about scopes, so a scope that no older release ended still reads as `active` or `paused`.

### What aiwf does with these commits

- **`aiwf check`** judges none of them by its scope. An agent's commit passes `provenance-no-human-actor` when `aiwf-principal:` names a human. Two kinds are still reported: one a contract command made, which recorded no principal, and one that made a sovereign status change such as closing an epic, which `fsm-history-consistent/forced-untrailered` reports unless the actor is human. `trailer-verb-unknown` accepts `authorize` in a commit already made, and the `commit-msg` hook refuses it in a new one.
- **`aiwf history`** shows the actor as `human/peter via ai/claude`, with a chip for the scope: `[scope: opened]` on the commit that opened it, `[E-NNNN 4b13a0f]` on an act inside it, and `[E-NNNN ended]` on the commit that closed the entity and ended it. `--show-authorization` prints the full SHA, and `--format=json` carries every field.
- **`aiwf show`** and the Provenance tab of the HTML render list the scopes that touched an entity, with each one's agent, principal, dates, state and number of events.
