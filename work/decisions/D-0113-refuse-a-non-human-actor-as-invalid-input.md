---
id: D-0113
title: Refuse a non-human actor as invalid input
status: accepted
relates_to:
    - E-0101
    - ADR-0059
    - ADR-0012
    - ADR-0013
    - ADR-0040
    - D-0013
    - M-0368
    - M-0369
---
> **Date:** 2026-12-27 · **Decided by:** human/peter

## Question

ADR-0059 has every verb refuse an actor that is not `human/<id>`. Two accepted
records describe refusals differently. D-0013 gives a legality refusal a finding
code and exit 1, matching `aiwf check`, and ADR-0040 applies that to a refused
act: "one violation class, one exit". ADR-0012 keeps malformed input out of the
coded errors, because "a malformed argument is an operator mistake, not an
FSM-legality refusal the spec enumerates". Which of these is a non-human actor?

## Decision

- A non-human actor is invalid input. Its refusal carries no finding code and
  exits 2, as a malformed `--actor` does, whether the actor comes from `--actor`
  or an `aiwf import` manifest. The legal-workflow spec does not model it.
- M-0368 removes the sovereign-act global rule from
  `internal/workflows/spec/rules.go`, and
  `internal/policies/m0324_spec_sovereignty_test.go`, which pins it.
- `GlobalRules()` goes when its last rule does, in M-0369. The drift tests and
  the reference generator that also read it keep reading `Rules()`.
- M-0369 promotes ADR-0013 to `superseded` by ADR-0059 and removes
  `internal/policies/adr_0013_test.go`, which requires ADR-0013 to be `accepted`.
- This revises ADR-0059, which keeps ADR-0013 in force and says the
  `GlobalRules()` accessor stays. M-0369 adds a note to ADR-0059 and leaves its
  text in place; the promotion adds ADR-0013 to its `supersedes` list. D-0077's
  note, which names `GlobalRules()`, is corrected with it.

## Reasoning

A legality refusal depends on state: the same command is legal from another
status. No state makes `ai/claude` acceptable once ADR-0059 is in force, so the
argument itself is wrong, as `nonsense` is. That is ADR-0012's boundary, and
D-0013 likewise leaves usage errors caught before the verb runs at exit 2.

ADR-0040's rule does not carry over. It gives the verb and `aiwf check` one
identifier because both judge the same act. Here the verb judges an argument and
writes nothing, while the actor rule judges a commit already made: by hand, by
another tool or by an older aiwf.

The alternative was a legality code shared by the refusal and the actor rule's
finding. It would keep exit 1 for callers that pass a non-human actor today, but
those callers fail under either exit code. It would also need a global rule kept
only to bind the code.

Measured on 2026-12-27 with aiwf built from `main` at `b91522673`, git 2.51.1, on
Linux, in a scratch repository:

| Command | Exit | Code |
|---|---|---|
| `aiwf retitle E-0001 Renamed --actor nonsense` | 2 | none |
| the same with `--actor ai/claude` | 1 | none |
| the same with `--actor ai/claude --principal human/probe` | 1 | `provenance-no-active-scope` |
| `aiwf promote E-0001 active --actor ai/claude --principal human/probe` | 2 | none |
| `aiwf archive --actor ai/claude` | 2 | none |

## Consequences

- A verb that exits 1 for a non-human actor today exits 2.
- `aiwf retitle --actor ai/claude --format=json` prints an error envelope today.
  Verbs that resolve the actor through `ResolvePrelude` print a malformed actor's
  refusal as plain text on stderr, so they will print this one the same way.
- The actor rule M-0370 adds to `aiwf check` takes its own finding code.
- G-0483, on uncoded errors defaulting to exit 2, is unaffected: this refusal
  exits 2 because it rejects input, not by that default.
