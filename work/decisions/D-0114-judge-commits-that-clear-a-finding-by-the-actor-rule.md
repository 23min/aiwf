---
id: D-0114
title: Judge commits that clear a finding by the actor rule
status: accepted
relates_to:
    - E-0101
    - M-0370
    - ADR-0059
---
> **Date:** 2026-12-30 · **Decided by:** human/peter

## Question

ADR-0059 says that every commit carrying `aiwf-verb` or `aiwf-force` names a human in
`aiwf-actor`. Two other trailers make `aiwf check` stop reporting something: `aiwf-force-for`
clears the findings on another commit, and `aiwf-audit-only` clears an entity's untrailered
edits. A verb writes `aiwf-verb` beside each of them, so the rule judges every commit a verb
makes. Should it also judge a commit written by hand that carries one of the two without
`aiwf-verb`?

## Decision

Yes. A commit that carries `aiwf-force-for` or `aiwf-audit-only` must name a human by the same
rule, and is reported as `provenance-no-human-actor` when it does not. ADR-0059's rule is
otherwise unchanged, its exemption for a human `aiwf-principal` included.

## Reasoning

Only a human may accept another commit's findings or vouch for an edit made outside aiwf, and
the verbs refuse anyone else. Without this, an agent that writes such a commit by hand, and
names itself in it, clears an error and nothing says so.

The alternative was to follow ADR-0059's wording exactly and document the exception. It
leaves less to maintain, and the rule stops nobody who writes `human/<id>` falsely. It lost
because the rule is there for commits that name their actor honestly, and those are the ones it
would have missed.

## Consequences

- A commit written by hand with either trailer and no `aiwf-actor` is reported too.
- The cleared finding stays cleared. The push is blocked by the finding on the commit that
  cleared it, until a human ratifies that commit.
