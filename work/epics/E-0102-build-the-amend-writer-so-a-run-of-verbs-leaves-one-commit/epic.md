---
id: E-0102
title: Build the amend writer, so a run of verbs leaves one commit
status: proposed
---
## Goal

A run of verbs leaves one commit in history instead of one per verb: a verb amends the operator's
own unpushed verb commit, as ADR-0058 decides.

## Context

- ADR-0058 is proposed, and so is ADR-0057, whose operation ids an amended commit carries. Both
  name ADR-0056's scope ids, which E-0101 removes, so both are revised after E-0101.
- `M-0366` models what a verb commits under ADR-0058. E-0100 planned it and closes without it.
- Work here waits for E-0101, for the epic that replaces TDD phases with test evidence, and for a
  measurement of planning commits per milestone under the flow those two leave (`TODO.md`). That
  measurement decides whether this epic starts.

## Scope

- The ratified spine of what a verb commits under ADR-0058, and its conform record: `M-0366`,
  revised first to the `aiwf` and the verifier-kit release of that time.
- The amend writer and the readers ADR-0058 asks for.

## Out of scope

- Building ADR-0057's operation ids. ADR-0058 lets no release write an amended commit without
  them, so they are built before the writer.

## Constraints

- Every mutating verb still makes exactly one commit, or none.
- No verb rewrites a pushed commit, or one a verb did not make.

## Success criteria

- [ ] ADR-0058 is accepted, revised where E-0101 or the measurement changes it.
- [ ] Consecutive verbs on an unpushed branch leave one commit, and `aiwf history` lists each
      operation it records.
- [ ] `spine conform` reports no divergence between the ratified spine and `aiwf`.

## Open questions

| Question | Blocking? | Resolution path |
|---|---|---|
| Is amend still worth building once the two epics before it have landed? | yes | the measurement of planning commits per milestone |

## Milestones

- `M-0366` — The model of what a verb commits · depends on: `M-0364`, `M-0365`, `M-0367`

The milestones that build it are planned once the measurement says to start.

## References

- ADR-0058: when a verb amends, and what the amended commit records.
- ADR-0057: the operation ids an amended commit carries.
- `docs/research/fewer-planning-commits.md`: what amend saves, replayed over past history.
