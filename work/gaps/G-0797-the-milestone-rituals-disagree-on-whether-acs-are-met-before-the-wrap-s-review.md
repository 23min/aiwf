---
id: G-0797
title: The milestone rituals disagree on whether ACs are met before the wrap's review
status: open
discovered_in: M-0365
---
## What's missing

`aiwfx-start-milestone` promotes each AC to `met` as its cycle ends, step 6: "After the cycle ends green and clean, advance the AC status: `aiwf promote M-NNNN/AC-<N> met`". `aiwfx-wrap-milestone` agrees in step 1, "confirm every AC's `status` is terminal (`met`, `deferred`, or `cancelled`) — none `open`", and contradicts both in step 2, where the independent review's findings "become corrective commits on the milestone branch — before any AC flips to `met`". No step of `aiwfx-wrap-milestone` promotes an AC: its only promotes take a gap to `addressed` and the milestone to `done`. The texts are in `internal/skills/embedded-rituals/plugins/aiwf-extensions/skills/` on `main` at `c26f69b65`: `aiwfx-start-milestone/SKILL.md` lines 126 to 129, and `aiwfx-wrap-milestone/SKILL.md` lines 21 and 33.

Measured 2026-11-29 with aiwf built by `go build ./cmd/aiwf` from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, no global or system git config, in a scratch repository with epic `E-0001` active and milestone `M-0001` in progress on `epic/E-0001-e`, its one AC open with its body written. The setup's output is left out, and of the promote's output a `milestone-done-empty-release-note` warning and the error's hint:

```
$ aiwf promote M-0001 done; echo "exit=$?"
work/epics/E-0001-e/M-0001-m.md:4: error milestone-done-incomplete-acs: milestone M-0001 is done but 1 AC(s) still open: AC-1 — hint: …
2 findings (1 errors, 1 warnings)
exit=1
```

## Why it matters

A milestone run by the start ritual has every AC met before its wrap's review, which step 2 places ahead of any AC becoming met, and a met AC returns to `open` only by a human's override: `acTransitions` (`internal/entity/transition.go`, lines 214 to 219 on `main`) moves `met` only to `deferred` or `cancelled`, and `aiwf promote --force --reason` is what lifts that. When the review finds a criterion unmet, the record keeps it met while the corrective commits land, descopes it, or carries a forced reopening in its history.

A wrap that follows step 2 holds its ACs open, so the wrap ritual's own "When to use" (line 14, "unmet ACs … stop and report") and its step 1 tell it to stop; past them, `aiwf promote M-NNNN done` refuses while any AC is open, as measured above, and no step marks the ACs met in between.

## Related

G-0263, archived, whose requirement brought step 2's "before any AC flips to `met`" into the wrap ritual (`0fabc0b5a`).
