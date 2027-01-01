---
id: G-0638
title: Forcing past the epic branch guard leaves no record
status: open
priority: medium
---
## What's missing

`aiwf add epic --force` creates an epic on a ritual branch past the epic branch guard, and
the commit does not say so. `refuseEpicCreationOnRitualBranch`
(`internal/verb/add_branch_guard.go`) returns early when `opts.Force` is set, so the flag
bypasses a real refusal. `internal/verb/add.go` writes `aiwf-force:` and the reason only
when `gateBypassed` is true, and `requireCompleteBody` sets that only when the body would
have failed the body-completeness gate. An epic created from its scaffold passes that gate.

Measured 2026-12-31 with `aiwf` built from `15a393fb8` (git 2.51.1, Linux), in a throwaway
repository on the ritual branch `patch/G-0001-x`, where `aiwf add epic --title T` exits 2
with the guard's refusal:

- `aiwf add epic --title T --force --reason R` exits 0, and its commit carries only
  `aiwf-verb`, `aiwf-entity` and `aiwf-actor`: no `aiwf-force:`, and no reason in the body.
- The same command with a `--body-file` holding only `## Goal` exits 0 with
  `aiwf-force: R` and the reason in the body, because that body fails the
  body-completeness gate, which `--force` then bypasses.

These texts say otherwise:

- The guard's comment calls the bypass "already sovereign". Nothing records it.
- The `Force` field's comment in `add.go` calls the flag inert for "every create that takes
  the kind's scaffold", and the `--force` help in `internal/cli/add/add.go` says the same. On
  a ritual branch a forced epic creation from its scaffold is not inert.
- The comment on the trailer decision in `add.go` names epic and milestone as kinds with no
  gate to bypass, although `requireCompleteBody` refuses an absent section for every kind.
- The comment on `requireCompleteBody` calls `--force` a no-op whenever the body passes. For
  an epic on a ritual branch it is not.
- `docs/design/design-decisions.md` says the `aiwf-force:` trailer records an override that
  happened. This override happens and is not recorded.

## Why it matters

The guard exists because an epic created on a ritual branch cannot be activated, short of a
forced promote, until that branch merges. Overriding it has consequences for whoever finds
the epic later, and `aiwf history` cannot show that it happened. The command requires a
reason (`aiwf add epic --title T --force` exits 2 without one) and then discards it.

A reader deciding whether the bypass needs a record finds the comment saying it already is a
sovereign act, and stops.
