---
id: ADR-0059
title: Remove aiwf authorize; record only human actors
status: accepted
supersedes:
    - ADR-0056
    - ADR-0013
---
> **Date:** 2026-12-27 · **Decided by:** human/peter

> **Revised by D-0113 and D-0114.** D-0113: a non-human actor is refused as
> invalid input, with exit 2 and no finding code; and this decision supersedes
> ADR-0013 instead of keeping it in force, so the `GlobalRules()` accessor goes
> too. D-0114: the actor rule also judges a commit that carries
> `aiwf-force-for` or `aiwf-audit-only`.

## Context

`aiwf authorize` opens a scope on an epic or milestone, within which a non-human
actor such as `ai/claude` runs verbs on a human principal's behalf. Each such
commit carries its principal and names the opening `authorize` commit in
trailers, and `aiwf check` judges it against the scope: whether a scope is
active, whether the entity is within the scope's reach, and whether the commit
sits on the branch the scope is bound to.

The actor role those rules judge is a claim, not an identity. `--actor` accepts
any `<role>/<id>`, `aiwf import` also takes one from its manifest, and without
either the actor is `human/` followed by the local part of
`git config user.email`. Nothing establishes that an `ai/` actor is
an agent or that a `human/` actor is a person, so the scope rules check that a
commit's claims agree with each other and with an earlier claim, the
`authorize` commit.

The way assistants work in aiwf does not use scopes. An assistant directed in
conversation is the human's tool: it runs verbs under the human's own identity,
and its commits record `human/<id>`. D-0032 has it run a sovereign act once the
human approves. Scopes serve another case: an agent running a series of verbs
without approval of each. That case has seldom arisen, which predicts few
`authorize` commits and none recent. Measured on 2026-12-27 with git 2.51.1 at
`800e8ef4e` on `main`, printing the count, the first date and the last date:

```
$ git log main --date=short --format='%ad %(trailers:key=aiwf-verb,valueonly,separator=%x2c)' | awk '$2=="authorize"' | sort | awk 'NR==1{f=$1} {n++; l=$1} END {print n, f, l}'
6 2026-05-06 2026-07-21
$ git log main --date=short --format='%ad %(trailers:key=aiwf-actor,valueonly,separator=%x2c)' | awk '$2 ~ /^ai\//' | sort | awk 'NR==1{f=$1} {n++; l=$1} END {print n, f, l}'
92 2026-05-11 2026-05-18
```

The exemption in the Decision needs every one of those agent commits to carry a
human `aiwf-principal`; each also carries an `aiwf-on-behalf-of` and an
`aiwf-authorized-by`:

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
- **Judge actors only in a recent range.** `@{u}..HEAD` is unresolved on a
  branch's first push, and the range from the merge base with trunk, which the
  id-rename rule uses, is unresolved in a repo with no remote; in either case the
  rule skips. `--since` with an older ref flags agent commits aiwf itself wrote.
- **Judge all of history with no exemption.** Every repo that used agent actors
  would need one `aiwf acknowledge illegal` commit for each old agent commit.
- **Remove `forced-untrailered` with the other actor checks.** A sovereign status
  change made by a plain `git commit` would then be an error only where the
  untrailered audit reaches, and that audit skips a range it cannot resolve, such
  as a branch's first push. `manual-edit` skips sovereign transitions (D-0008),
  and widening it would report them as a warning.
- **Supersede the records only partly about scopes**, restating what survives.
  This record would then carry decisions it does not make: the branch model
  (ADR-0010), the global-rule accessor (ADR-0013), and refusing at the verb while
  ratifying in history (ADR-0040), which is also the shape of the actor refusal
  and the actor rule.

Identity for an agent that acts without a human directing it is not decided
here.

## Decision

- **aiwf records only human actors.** Every verb accepts only a `human/<id>`
  actor, whether it comes from `--actor` or from an `aiwf import` manifest, and
  refuses any other before anything is written. `--principal` is removed.
- **`aiwf authorize` and scopes are removed.** No verb writes `aiwf-principal`,
  `aiwf-on-behalf-of`, `aiwf-authorized-by`, `aiwf-scope`, `aiwf-scope-ends`,
  `aiwf-branch` or `aiwf-branch-sha`.
- **An actor rule judges aiwf commits.** Every commit reachable from HEAD that
  carries `aiwf-verb` or `aiwf-force` carries `aiwf-actor: human/<id>`. A commit
  with a non-human actor passes when it also carries a human `aiwf-principal`, the
  shape aiwf wrote for agent commits until this decision. A commit with no
  `aiwf-actor` is reported. `aiwf acknowledge illegal` ratifies a reported commit.
  The rule and the refusal at `--actor` replace every rule and verb check that
  judges a scope, a principal or a non-human actor, except
  `fsm-history-consistent/forced-untrailered`; E-0101 lists them.
- **Old history stays readable.** Readers keep parsing the removed trailers and
  show the principal of an old agent commit. `authorize` stays a verb recognized
  in history, so `trailer-verb-unknown` does not flag an old `authorize` commit;
  the commit-msg hook refuses it in a new commit.
- **Kept:** `--force`, `aiwf acknowledge`, the untrailered-entity audit with its
  `provenance-untrailered-scope-undefined` warning, and
  `fsm-history-consistent/forced-untrailered` with the sovereign transitions it
  judges. That rule reports a sovereign status change carrying neither
  `aiwf-force` nor a human actor; once every verb records a human actor, the new
  commits it reports are ones no verb wrote, such as an epic activated by a plain
  `git commit`.
- **Records.** This decision supersedes ADR-0056, and the decisions D-0006,
  D-0014, D-0017, D-0018, D-0019, D-0059, D-0060, D-0061, D-0111 and D-0112, and
  rejects ADR-0001. These stay in force, each with a note added by
  `aiwf edit-body` that names what this decision retires from it and leaves the
  original text in place:
  - ADR-0010: the `aiwf authorize` entry in Tier 1, scope `--pause` and
    `--resume` in Tier 2, the `authorize` step in the epic-opening sequence, the
    "AI chokepoint" section, and the follow-up chokepoint epic;
  - ADR-0013: the `scope-reach` rule and the `authorize` verb-coverage example in
    its global-rule subsection, the out-of-scope classification, and the
    cellcoverage sizing; the `GlobalRules()` accessor stays;
  - ADR-0025: ADR-0001 as the deferred design and the next step on its axis;
  - ADR-0040: the rules on a non-human actor's `--force` and `--audit-only` and
    on `aiwf-on-behalf-of`, which the refusal at `--actor` replaces, the rule
    order chosen among them, and the `authorize` path; the guard at `verb.Apply`
    stays for `audit-only-with-force`;
  - ADR-0047: ending a scope by naming it, the automatic end's reach to paused
    scopes, the reason it gives for leaving milestones out, which rests on
    scopes, and the sovereign-act refusal it adds to `aiwf cancel`, which the
    refusal at `--actor` replaces; its terminal epic edges stay sovereign, and
    `forced-untrailered` judges them;
  - D-0037: its deferral of ADR-0001; G-0281 and the ephemeral-mutation-branch
    design stay deferred on its trigger;
  - D-0077: the ruling that `authorize` leaves the cell table;
  - D-0096: the premise that `aiwf-actor` records the agent that ran a verb.

  D-0032 and ADR-0012 stand. D-0032 names `aiwf authorize` only to leave
  delegated work outside its scope and in an alternative it rejects. ADR-0012
  names it only through `AuthorizeKindError` and its code, one of the two typed
  errors it records M-0138 building.

## Consequences

- CLAUDE.md's commitment on principal, agent and scope,
  `docs/design/design-decisions.md` and `docs/design/provenance-model.md` change
  to: the actor is a human, and an assistant directed in conversation is that
  human's tool. `--force` still requires a human actor, which every actor now is.
- No commit records that an assistant ran it. Conversational work recorded the
  human already; what goes is recording delegated work as an agent's.
- A repo whose history holds agent commits aiwf wrote keeps passing
  `aiwf check`. The check accepts that shape from any author: from history, from
  an aiwf built before this decision, or typed by hand.
- A commit carrying `aiwf-verb` or `aiwf-force` with no `aiwf-actor` is reported
  wherever it sits in history, which closes G-0550. aiwf writes an actor with
  both, so the expectation is none on `main`. Measured as above, at
  `3092dfa38`:

  ```
  $ git log main --format='%(trailers:key=aiwf-verb,valueonly,separator=%x2c)|%(trailers:key=aiwf-force,valueonly,separator=%x2c)|%(trailers:key=aiwf-actor,valueonly,separator=%x2c)' | awk -F'|' '($1!="" || $2!="") && $3==""' | wc -l
  0
  ```

- ADR-0057 leans on ADR-0056 for its id shape, its generator and two of its
  rejected alternatives, and states that ADR-0056 stands; it is revised to stand
  without ADR-0056. ADR-0058 makes ADR-0056's scope ids a precondition for amend,
  requires HEAD's operations to share the new operation's principal, and relies
  on the orphan walk for agent commits; it is revised to drop all three.
- Superseding D-0112 ends its holds. Its rule protects an E-0100 milestone's
  audit until that milestone's conform run. E-0100 is done, and M-0366, the one
  milestone its last hold names, moved to E-0102 with no audit run; E-0102
  revises it to the aiwf of its own time before modelling it.
- ADR-0001 is rejected. Its id-minting commit records the actor
  `framework/aiwf-mint`, which this decision refuses. D-0037 kept it `proposed`
  because nothing in its design had been found wrong; the research it cites has
  since found that its design and one other "carry more than they give"
  (`docs/research/id-allocation-under-concurrent-work.md` §10).
- E-0019 is cancelled: its Context names `aiwf authorize` among the primitives
  its parallel subagents rely on. The gaps E-0101 lists close. E-0100's scope
  model under `spec/scope/` is deleted.
- The `aiwf-authorize` skill is deleted.

## Validation

Revisit when a person needs aiwf to record work an agent did without them
directing each step, such as an agent that runs on a schedule and commits aiwf
verbs. A commit in such a workflow refused at `--actor` or reported by the actor
rule is the signal.

## References

- ADRs: ADR-0001, ADR-0010, ADR-0012, ADR-0013, ADR-0025, ADR-0040, ADR-0047,
  ADR-0056, ADR-0057, ADR-0058
- Decisions: D-0006, D-0008, D-0014, D-0017, D-0018, D-0019, D-0032, D-0037,
  D-0059, D-0060, D-0061, D-0077, D-0096, D-0111, D-0112
- Epics and gaps: E-0101, E-0100, E-0102, E-0019, G-0281, G-0550
- Design: `docs/design/provenance-model.md`
- Research: `docs/research/id-allocation-under-concurrent-work.md`
