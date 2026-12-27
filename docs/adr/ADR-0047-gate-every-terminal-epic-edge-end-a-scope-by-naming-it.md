---
id: ADR-0047
title: Gate every terminal epic edge; end a scope by naming it
status: accepted
---
> **Partly superseded by ADR-0059,** which removes `aiwf authorize` and its
> scopes and refuses a non-human actor at every verb. Retired: the three
> sections on ending a scope, from §"An operator ends a scope by naming it"
> through §"Nothing undoes an end", with the automatic end's change under
> §"Consequences" and §"Validation"; the refusal that §"The gate widens only
> alongside the call site that enforces it" adds to `aiwf cancel`, with its
> message under §"Consequences", which the refusal at every verb replaces; and
> the reason given for leaving milestones out, which rests on scopes.
> §"Every edge into a terminal epic status is a sovereign act" stands, and
> `fsm-history-consistent/forced-untrailered` judges those edges.

## Context

Two surfaces meet here, because both answer the same question: who may declare
that authorized work is over.

The kernel gates one sovereign transition — epic `proposed → active`, the single
entry in `sovereignActShapes`. No edge *into* a terminal epic status is gated.
Measured in a fixture repo against an `active` epic under a live delegated scope,
`aiwf promote <epic> done --actor ai/claude --principal human/fixture` exits 0,
flips the status, writes no force trailer, and leaves a tree `aiwf check` reports
clean. Commit `c030cb926` is such an act, already in this repo's history.

The epic FSM offers three edges into a terminal status: `proposed → cancelled`,
`active → done`, and `active → cancelled`. All three are irreversible. `done` and
`cancelled` have no outgoing edges, and the kernel answers an unwanted terminal
status with a new entity rather than a transition back.

The gate is also promote-only. `requireHumanActorForSovereignAct` has a single
call site, in `internal/verb/promote.go`, so `aiwf cancel` never consults the
closed set. The history audit that backstops the gate does not share that
limitation: it walks the file diff, comparing an entity's `status:` field at a
commit against its parent, so it observes a cancel exactly as it observes a
promote.

Separately, an authorization scope has one exit — the terminal promote or cancel
of its own entity, which stamps `aiwf-scope-ends:` as a side effect of the status
change. `AuthorizeMode` is a closed three-value set (open, pause, resume) with no
end, so withdrawing a delegation requires closing the work. G-0022 reserved a
trailer slot for a revoke verb that was never built.

The two mechanisms that already act on a scope address their targets differently.
`aiwf-scope-ends:` names a scope by its authorize-commit SHA and may repeat on one
commit to end several. A pause or resume names nothing: the commit records only
`aiwf-scope: paused`, and `scope.Replay` re-derives the target as the
most-recently-opened scope in the matching state. Pause can afford that, because a
scope paused in error is restored by a resume.

## Decision

### Every edge into a terminal epic status is a sovereign act

`proposed → cancelled`, `active → done`, and `active → cancelled` all require a
`human/` actor, joining `proposed → active` in `sovereignActShapes`.

Sovereignty tracks irreversibility, not effort. Cancelling a *proposed* epic
discards a plan that never became work, which invites treating it as the lesser
act — but `cancelled` is terminal whatever state it is reached from, so that
cancel is exactly as unrecoverable as one from `active`. Gating all three gives
the closed set a single reading: only a human puts an epic into a terminal
status. It also makes the existing activation gate coherent rather than merely
stricter, since an agent already cannot activate a proposed epic and now cannot
dispose of one either.

Milestones share the same terminal shape and are deliberately not included. An
epic is the unit a scope is opened on and whose closure ends delegation; a
milestone is work inside a scope someone already holds. Extending sovereignty
there is a separate decision needing its own authorizing record.

### The gate widens only alongside the call site that enforces it

`aiwf cancel` consults `requireHumanActorForSovereignAct` before writing. A
closed-set entry without that call site would leave the verb silent while the
history audit fired on the landed commit — refusal after the act, which is the
record ADR-0040 exists to prevent.

### An operator ends a scope by naming it, and `--end` defaults to the only candidate

`aiwf authorize` gains `--end`, a mode alongside `--to`, `--pause` and `--resume`
and mutually exclusive with them, plus `--scope <auth-sha>`, which modifies the
end mode rather than being a mode itself. `--end` ends the scope named by
`--scope`; with no `--scope` it ends the entity's sole non-ended scope; with more
than one candidate and no `--scope` it refuses, listing them.

Ending is terminal, so the target must be unambiguous. Copying pause's
convention — pick the most-recently-opened and record nothing — would convert a
re-derivation error into an unrecoverable one, and pause's safety net does not
exist here. Ending every candidate instead would borrow the automatic end's
justification without its premise: that end covers everything because the entity
reached a terminal status and no delegation on it can continue, which is a
complete argument at the entity level. An operator ending a delegation on a
living entity makes a narrower claim, and "all" coincides with it only while
there is exactly one candidate.

Defaulting to the sole candidate is not a guess: with one candidate it is the
only resolution available. The default therefore costs nothing in precision and
removes the lookup from the common path.

With no `--scope` and no candidate, the verb refuses rather than converging —
bare `--end` names no target, so there is nothing for R1 to resolve, and the
existing pause mode already refuses on the same ground when no scope qualifies.
Naming an already-ended scope with `--scope` does converge, because there the
target resolves and its ended state is exactly the effect asked for.

A reason is required. Not by analogy with pause and resume, whose reason is their
flag's own argument and so unavoidable by construction rather than by policy; and
not from irreversibility, which `aiwf cancel` disproves as the kernel's trigger by
taking an optional reason on a terminal act.

The ground is that nothing else in the tree records this one. Every other
irreversible act leaves a second trace that carries its own why: a cancel or a
terminal promote moves a status, and the automatic end rides that same commit, so
a reader who wants to know why a scope ended reads the transition it accompanied.
An operator end changes no status — the entity keeps living, and the commit is the
only artefact that changes. With no reason on it, the record says a delegation was
withdrawn and nothing at all about why, and no later reader can recover it.

The end commit carries the same `aiwf-scope-ends: <auth-sha>` the automatic end
writes, so the scope replay is unchanged. An operator end stays distinguishable
in history because it rides an `aiwf-verb: authorize` commit rather than a
`promote` or `cancel`; no additional trailer records what the verb already does.

### Ending covers every non-ended scope, paused ones included

Both the operator end and the automatic end target scopes in `active` *or*
`paused` state. `paused → ended` is legal in the scope FSM, and a delegation left
paused on a closed entity is stranded rather than finished — its own FSM permits
the exit that nothing fires.

### Nothing undoes an end

`ended` is terminal. The inverse of an end is a fresh grant: `aiwf authorize <id>
--to <agent>` opens a new scope with a new authorize-commit SHA, and the ended
scope's SHA stays valid forever as the `aiwf-authorized-by:` reference on commits
made under it. Re-authorizing therefore restores the delegation without
resurrecting the record of the one that ended.

## Consequences

Widening `sovereignActShapes` widens two consumers automatically, because both
derive from the closed set: the history audit in
`internal/check/fsm_history_consistent.go` and the static audit in
`internal/policies/` that builds one regex per entry.

That widening reaches commits already in the log. On the `done` edge, the audit
fires on any epic closed by a non-human actor without a force trailer; `c030cb926`
is the one such commit at the time of writing, and it is ratified by a human with
a written reason in the milestone that widens the set. The two cancel edges reach
nothing: every epic cancel in this repo's history was run by a human actor, so the
audit's predicate excludes them all. The count of qualifying commits is a function
of when the set widens, not a fixed number — deferring the gate can only raise it.

`--force` remains human-only and the coherence guard at `verb.Apply` is unchanged.
A sovereign-act refusal names the human-run path only: offering `--force` there
would be wrong every time it appeared, since the message is reachable only for a
non-human actor whose force trailer `verb.Apply` refuses anyway.

The automatic end's predicate changes from active-only to non-ended. That is a
real change to an existing invocation, and the only one on the scope-end side: an
entity carrying a paused scope reaches a terminal status and now ends that scope
where before it stranded it. No tree in this repo is affected, because no scope has
ever been paused here — but the claim the milestone specs must make is "no
invocation changes behaviour except on an entity carrying a paused scope", not the
absolute.

That scoping matters because this decision changes existing invocations on the
gating side too, deliberately and by its own Context: `aiwf promote <epic> done`
from a non-human actor exits 0 today and is refused once the closed set widens.
Nothing here is additive across the whole decision; only the end mode is additive
relative to the automatic end that precedes it.

## Validation

The `--scope` disambiguation exists because more than one non-ended scope per
entity is reachable. G-0460 asks whether that state should be legal at all. If it
resolves toward one live scope per entity and the kernel refuses to create a
second, the refusal branch becomes unreachable and this decision's targeting rule
should be revisited — the default would then be the whole behaviour, and `--scope`
a guard for a state nothing can produce.

## References

- ADR-0040 — prevention at the verb route, ratification at the history route; the
  source of the constraint that a widened closed set arrives with its call site
- [Verb-design guidance](../../.guidance/project/verb-design.md#same-state-convergence--resolve-then-converge) §"Same-state convergence — resolve, then converge" — the
  R1-before-R2 ordering the end mode's convergence rules follow. ADR-0036 settles
  the FSM-transition case specifically and does not reach a mode of `authorize`
- D-0008 — sovereign-act shape is a property over legal transitions, never below
  them
- E-0090 — the epic this serves; M-0324 carries the gating, M-0325 the end mode
- G-0646 — the closing edges left ungated, and the gate reaching only promote
- G-0022 — the revoke capability this builds. Its reserved `aiwf-revoked-by:`
  slot stays unused: the end writes `aiwf-scope-ends:`, which the replay already
  reads
- G-0460 — asks whether more than one live scope per entity should be legal; the
  signal named under Validation above
- G-0111 — the scope end welded to the terminal promote, which survives this
  decision
- docs/design/provenance-model.md §"Multiple parallel scopes" — a human may hold
  several active scopes at once, and the kernel resolves a verb against the
  most-recently-opened
