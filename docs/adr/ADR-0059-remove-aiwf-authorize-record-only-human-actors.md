---
id: ADR-0059
title: Remove aiwf authorize; record only human actors
status: proposed
---
> **Date:** 2026-12-27 · **Decided by:** human/peter

## Context

`aiwf authorize` opens a scope on an epic or milestone, within which a non-human
actor such as `ai/claude` runs verbs on a human principal's behalf. Each such
commit carries the principal and the scope in trailers, and `aiwf check` judges
it against the scope: whether a scope is active, whether the entity is within the
scope's reach, and whether the commit sits on the branch the scope is bound to.

The actor role those rules judge is a claim, not an identity. `--actor` accepts
any `<role>/<id>`, and without the flag the actor is `human/` followed by the
local part of `git config user.email`. Nothing establishes that an `ai/` actor is
an agent or that a `human/` actor is a person, so the scope rules check that a
commit's claims agree with each other and with an earlier claim, the
`authorize` commit.

The way assistants work in aiwf does not use scopes. An assistant directed in
conversation runs each verb under the human's own identity once the human
approves it (D-0032), and its commits record `human/<id>`. Scopes serve another
case: an agent running a series of verbs without approval of each. That case has
seldom arisen. Measured on 2026-12-27 with git 2.51.1 at `800e8ef4e` on `main`,
printing the count, the first date and the last date:

```
$ git log main --date=short --format='%ad %(trailers:key=aiwf-verb,valueonly,separator=%x2c)' | awk '$2=="authorize"' | sort | awk 'NR==1{f=$1} {n++; l=$1} END {print n, f, l}'
6 2026-05-06 2026-07-21
$ git log main --date=short --format='%ad %(trailers:key=aiwf-actor,valueonly,separator=%x2c)' | awk '$2 ~ /^ai\//' | sort | awk 'NR==1{f=$1} {n++; l=$1} END {print n, f, l}'
92 2026-05-11 2026-05-18
```

Every one of those agent commits also carries a human `aiwf-principal`, an
`aiwf-on-behalf-of` and an `aiwf-authorized-by`:

```
$ git log main --format='%(trailers:key=aiwf-actor,valueonly,separator=%x2c)|%(trailers:key=aiwf-principal,valueonly,separator=%x2c)|%(trailers:key=aiwf-on-behalf-of,valueonly,separator=%x2c)|%(trailers:key=aiwf-authorized-by,valueonly,separator=%x2c)' | awk -F'|' '$1 ~ /^ai\// && $2 ~ /^human\// && $3!="" && $4!=""' | wc -l
92
```

Against that use stands the surface scopes need: the verb, its trailers, a scope
state machine, rule families for authorization, for principal and force
coherence and for isolation escape (with a branch oracle and a reflog walk),
readers in history, show, render and status, a skill, rows in the legality spec,
and a scope model in E-0100's specs. E-0101 lists the open gaps filed against it.

Alternatives considered:

- **Keep `authorize` behind a setting.** The verb, its rules and their tests stay
  to maintain, and every rule gains a second path to test.
- **Keep non-human actors and drop scopes.** Without the scope rules a non-human
  actor is a label no rule checks against anything; with them it is the surface
  this decision removes.
- **Judge actors only in the pushed range** (`@{u}..HEAD`, or `--since`). A
  branch's first push has no upstream, so the range is unresolved and the rule
  skips; `--since` with an older ref flags agent commits aiwf itself wrote.
- **Judge all of history with no exemption.** Every repo that used agent actors
  would need one `aiwf acknowledge illegal` commit for each old agent commit.
- **Supersede the records only partly about scopes**, restating what survives.
  This record would then carry decisions it does not make: the branch model, the
  global-rule accessor, prevent-then-ratify.

Identity for an agent that acts without a human directing it is not decided
here.

## Decision

- **aiwf records only human actors.** `--actor` accepts only `human/<id>` and
  refuses any other role before anything is written. `--principal` is removed.
- **`aiwf authorize` and scopes are removed.** No verb writes `aiwf-principal`,
  `aiwf-on-behalf-of`, `aiwf-authorized-by`, `aiwf-scope`, `aiwf-scope-ends`,
  `aiwf-branch` or `aiwf-branch-sha`.
- **One check rule judges actors.** Every commit reachable from HEAD that carries
  `aiwf-verb` carries `aiwf-actor: human/<id>`. A commit with a non-human actor
  passes when it also carries a human `aiwf-principal`, the shape aiwf wrote for
  agent commits until this decision. A commit with no `aiwf-actor` is reported.
  `aiwf acknowledge illegal` ratifies a reported commit. The rule and the refusal
  at `--actor` replace every rule and verb check that judges a scope, a principal
  or a non-human actor; E-0101 lists them.
- **Old history stays readable.** Readers keep parsing the removed trailers and
  show the principal of an old agent commit. `authorize` stays a recognized verb,
  so `trailer-verb-unknown` does not flag an old `authorize` commit.
- **Kept:** `--force`, `aiwf acknowledge`, and the untrailered-entity audit with
  its `provenance-untrailered-scope-undefined` warning.
- **Records.** This decision supersedes ADR-0047 and ADR-0056, and the decisions
  D-0006, D-0014, D-0017, D-0018, D-0019, D-0059, D-0060, D-0061, D-0081, D-0111
  and D-0112. ADR-0010, ADR-0013 and ADR-0040 stay in force, each with a note
  naming what this decision retires from it:
  - ADR-0010: the `aiwf authorize` step in the epic-opening sequence, and the
    "AI chokepoint" section;
  - ADR-0013: the out-of-scope classification and the cellcoverage sizing;
  - ADR-0040: the guard on forced commits by non-human actors. Its shape, refuse
    at the verb and ratify in history, is the shape of the `--actor` refusal and
    the actor rule.

  D-0032 and ADR-0012 are unaffected.

## Consequences

- CLAUDE.md's commitment on principal, agent and scope,
  `docs/design/design-decisions.md` and `docs/design/provenance-model.md` change
  to: the actor is a human, and an assistant directed in conversation is that
  human's tool. `--force` still requires a human actor, which every actor now is.
- No commit records that an assistant ran it. Conversational work recorded the
  human already; what goes is recording delegated work as an agent's.
- A repo whose history holds agent commits aiwf wrote keeps passing
  `aiwf check`. A commit in that shape written by an aiwf built before this
  decision passes too: the check cannot tell it from history, and the machine
  that wrote it runs that older aiwf in its own push hook.
- A commit carrying `aiwf-verb` with no `aiwf-actor` is reported wherever it sits
  in history, which closes G-0550. Measured as above, `main` holds none:

  ```
  $ git log main --format='%(trailers:key=aiwf-verb,valueonly,separator=%x2c)|%(trailers:key=aiwf-actor,valueonly,separator=%x2c)' | grep -c '^[^|]\+|$'
  0
  ```

- ADR-0057 takes its id shape and generator from ADR-0056 and states that
  ADR-0056 stands; it is revised to define them itself. ADR-0058 makes ADR-0056's
  scope ids a precondition for amend; that precondition is dropped.
- Superseding D-0112 ends its hold on changes to what a verb commits and what
  check reads, which runs until M-0366 wraps. E-0101 changes both. The hold keeps
  E-0100's audits stable while they run, and E-0101 starts after E-0100 wraps.
- E-0019, which builds parallel agent work on scopes, is cancelled. The gaps
  E-0101 lists close. E-0100's scope model under `spec/scope/` is deleted.
- The `aiwf-authorize` skill is deleted. Whether `aiwf update` removes it from a
  consumer repo is read from `internal/skills/ownership.go` and not yet run;
  E-0101 settles it.

## Validation

Revisit when a person needs aiwf to record work an agent did without them
directing each step, such as an agent that runs on a schedule and commits aiwf
verbs. A commit in such a workflow refused at `--actor` or reported by the actor
rule is the signal.

## References

- ADRs: ADR-0010, ADR-0012, ADR-0013, ADR-0040, ADR-0047, ADR-0056, ADR-0057,
  ADR-0058
- Decisions: D-0006, D-0014, D-0017, D-0018, D-0019, D-0032, D-0059, D-0060,
  D-0061, D-0081, D-0111, D-0112
- Epics and gaps: E-0101, E-0100, E-0019, G-0550
- Design: `docs/design/provenance-model.md`
