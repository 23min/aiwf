---
id: G-0801
title: Shipped skills call the untrailered-entity error a warning
status: open
discovered_in: M-0370
---
## What's missing

`provenance-untrailered-entity-commit` is an error, and it blocks a push. Shipped skills and
two documents call it a warning, and so do comments in the code. In a throwaway repository,
with the binary built from `15a393fb8` on Linux:

```
$ B=$(git rev-parse HEAD); echo more >> work/epics/E-0001-one/epic.md; git commit -qam "hand edit"
$ aiwf check --since $B | grep -o 'error provenance-untrailered-entity-commit'
error provenance-untrailered-entity-commit
$ aiwf check --since $B > /dev/null; echo $?
1
```

The code is right: `internal/check/provenance.go` sets `SeverityError`. The false sentences
are here:

- `internal/skills/embedded/`: the skills `aiwf-add`, `aiwf-check`, `aiwf-edit-body`,
  `aiwf-history`, `aiwf-retitle` and `aiwf-set-priority`. In `aiwf-check`, the paragraph above
  the table of provenance errors says the code is listed under warnings.
- `internal/skills/embedded-rituals/plugins/aiwf-extensions/skills/aiwfx-plan-milestones/SKILL.md`,
  where it covers `depends_on`.
- `docs/design/legal-workflows-audit.md`, in two places, and
  `docs/initiatives/adoption-maturity-advisor.md`, in two places.
- `internal/check/provenance.go`: the comment on the constant says "Warning, not error", and
  other comments in the file call the finding a warning.
- `internal/check/fsm_history_consistent.go` and `fsm_history_manual_edit_test.go`: the
  comments on the `manual-edit` rule say its warning severity is aligned with this rule's.
- `internal/cli/check/provenance.go`, in a comment, and `internal/cli/doctor/selfcheck.go`, in
  a message it prints when a step fails.
- Comments and failure messages in the tests `internal/check/provenance_test.go` and, in
  `internal/cli/integration/`, `provenance_check_test.go`, `edit_body_cmd_test.go` and
  `integration_scenarios_test.go`.

## Why it matters

An assistant that reads one of these skills expects a hand edit of an entity file to cost a
warning. It commits the edit, and the push is then refused. By that point the repair is a
second commit that a human has to make, `aiwf acknowledge illegal --for-entity` or an
`--audit-only` backfill, rather than using the verb in the first place.
