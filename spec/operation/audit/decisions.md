# Decisions on the operation machine's audit

The maintainer's answers to the questions raised by lining up `docs.md` and `history.md`
(verifier-kit guide, step 3, prompt B3). Each answer gives its date, its reason, the sources it
makes wrong and the claims it settles. Claim ids C-n are rows of `docs.md`, H-n rows of
`history.md`.

## Q1. `repeated`: what `aiwf history` and `aiwf check` on `main` show

- **Date:** 2026-11-27.
- **Answer:** `aiwf history` on `main` lists the operation once, and `aiwf check` warns
  `operation-recorded-twice`, naming the identity and its commits.
- **Reason:** the machine models an operation's identity as ADR-0057 has it (M-0365, Goal). Its
  Decision has every reader that lists operations read a repeated identity once, and `aiwf
  check` warn when the identity is recorded more than once in HEAD's history and at most once in
  the history of the range's base; in `repeated` the remote's `main`, the base, holds at most one
  record.
- **Applies to:** records that carry an identity. Records made before ADR-0057's release keep
  none and read as they do today (ADR-0057, Decision; C48).
- **Sources this makes wrong:** once ADR-0057 is built, the `aiwf-history` skill, "Renders one
  event per line" for each matching commit (C43), and `docs/design/design-lessons.md` §6,
  "*event* means *trailer-bearing commit*" (C44); ADR-0057's "What changes" names neither.
  Today's binary differs: ADR-0057's Context (C29, 2026-11-08) and the history reader's runs
  (H29, 2026-11-27) measure two events and no finding, because `ReadHistoryChain` returns one
  event per matching commit (H55).
- **Claims settled:** C29–C34, C43–C45; H29, H55, H59, H60.

## Q2. `repeated`, then `push`

- **Date:** 2026-11-27.
- **Answer:** the push goes through, and `repeated, push` moves to `settled`. `main` and the
  remote's `main` keep both records, which readers read once (Q1).
- **Reason:** ADR-0057 decides it: "It never refuses a push." Its alternatives weigh refusing a
  push that adds a repeat and reject it, because a repeat that readers read once harms nothing,
  each of this repository's cherry-pick repeats would have refused a push until someone
  acknowledged it, and under amend the copy sits inside a commit no verb can split, so an
  acknowledgment, which needs a new `aiwf acknowledge` subverb, would be the only way past.
  ADR-0058 agrees (C72). What refusing would add is the model's guarantee that `main` holds each
  operation once (C75); readers reading the repeat once is taken instead.
- **Sources this makes wrong:** `docs/research/fewer-planning-commits.md`, its working answer and
  §5 item 3, "a check that refuses one recorded twice" (C73), and the fold design of
  `docs/research/collaborative-state-and-commit-granularity.md` §4.2 (C74). Both are dated drafts
  whose recommendation ADR-0057 records as an alternative it rejected, so they are not corrected.
  The transactions model (C75) models a design that was not taken.
- **Claims settled:** C30, C72–C75; H49.

## Q3. A third record: `amend` while `main` holds two

- **Date:** 2026-11-28.
- **Answer:** ADR-0057's warning rule stands: `aiwf check` warns when the identity is recorded
  more than once in HEAD's history and at most once in the history of the range's base, so it
  warns when an operation first becomes recorded twice, and a further copy of an operation the
  remote's `main` already holds twice draws no warning. `repeated` and `settled` count two or
  more records on `main` and say nothing about `side`: `amend` in either stays, though `side` then
  holds another record (H42), and merging that record in stays too.
- **Reason:** a repeat makes no reader's data wrong, since readers read it once (Q1), and once
  pushed it is never removed, so the warning only informs. The rule already reports each
  operation's first repeat, whatever route made it; what a count-based rule would add is a
  further copy of an operation already reported and pushed, which needs two repeat routes to hit
  one operation. That gain does not pay for the states the machine would need to tell a waiting
  copy on `side` apart.
- **Sources this makes wrong:** ADR-0057's Decision bullet title, "`aiwf check` warns of a repeat
  the checked range adds", promises more than the rule under it; it is reworded to say the
  warning reports an operation first recorded twice in the range, when ADR-0057 is revised
  before acceptance (E-0100, Success criteria).
- **Claims settled:** C30, C71; H42; `docs.md` §3, `repeated, amend`, `settled, amend`.

## Q4. `record` once the operation is recorded

- **Date:** 2026-11-28.
- **Answer:** in every state but `none`, `record` is accepted as a no-op: it records nothing and
  the state does not change. The machine's `record` is a status change, `aiwf promote <gap>
  addressed` on `side`.
- **Reason:** ADR-0036 decides it: a request already satisfied converges to a no-op at exit 0
  with no commit, which CLAUDE.md's commitment 7 states ("exactly one git commit, or none"; C1,
  C2, C3). The history reader's runs show today's binary doing so in every state after `none`
  (H8).
- **Outside the machine:** a verb that records an event rather than a status, such as
  `authorize`, `acknowledge mistag` or an `--audit-only` form, commits again when re-run (G-0459,
  C12; H11). Under ADR-0057 each run generates its own identity, so the second commit records a
  second operation, not a repeat of the first, and ADR-0057 leaves G-0459 as it is.
- **Sources this makes wrong:** none.
- **Claims settled:** C1–C3, C12; H8, H11; `docs.md` §3, `copied, record`, `once, record`,
  `repeated, record`, `settled, record`.

## Q5. `ritual` once the operation is recorded

- **Date:** 2026-11-28.
- **Answer:** a second ritual commit records a second operation, and this one stays: `ritual` is
  allowed and changes nothing in every state but `none`. In `none` it records the operation, and
  the state moves to `aside` (C13; H14).
- **Reason:** ADR-0057 decides it: the commit-msg hook gives a message that carries `aiwf-verb`
  and no `aiwf-op-id` an identity of its own (C13), and a second ritual commit is a new message.
  The machine follows one operation, so a record of another changes none of its states. Today's
  binary lands the second commit in every state (H20, H21), with trailers identical to the
  first's, so its readers cannot tell it from a copy.
- **Sources this makes wrong:** none.
- **Claims settled:** C13; H14, H20, H21; `docs.md` §3, `aside, ritual`, `copied, ritual`,
  `once, ritual`, `repeated, ritual`, `settled, ritual`; `history.md` §5 States and values, "two
  records on `side`" and "two records in `main`, one more on `side`".

## Q6. `pick` with nothing new to copy

- **Date:** 2026-11-28.
- **Answer:** `pick` copies onto `main` the records on `side` whose change `main` lacks, after
  `main` gains its commit. Where there are none, it copies nothing and the state stays: in
  `none`, `once`, `repeated` and `settled`, where `side` holds no record `main`'s history lacks,
  and in `copied`, where `side`'s record carries a change `main` already has.
- **Reason:** the event is the copy of what `main` lacks; where nothing is lacking, nothing is
  copied, and no case here is aiwf's to decide. git's own handling is not the operation's:
  cherry-picking an empty range fails with "empty commit set passed" (H24), and a pick whose
  change is already upstream stops half done by default, leaving `CHERRY_PICK_HEAD` while aiwf
  refuses verbs that change something (H23, H10). `git cherry-pick --empty=drop` drops such a
  pick instead.
- **Measured 2026-11-28,** git 2.51.1, Linux devcontainer, a scratch repository with no global or
  system config: a commit on `side` cherry-picked onto `main` after `main` moved, then
  `git cherry-pick --empty=drop side`. Expected: the second pick dropped, no pick left in
  progress. Observed: "dropping 318d31a… op -- patch contents already upstream", exit 0, no
  `.git/CHERRY_PICK_HEAD`.
- **Sources this makes wrong:** none.
- **Claims settled:** H10, H23, H24; `docs.md` §3, `none, pick`, `copied, pick`, `once, pick`,
  `repeated, pick`, `settled, pick`.

## Q7. `amend` in `once` and in `none`, and where it stays

- **Date:** 2026-11-28.
- **Answer:** `amend` amends `side`'s last commit with its message kept, whatever that commit is.
  In `once` it moves to `copied`: `side`'s last commit is the record `main` holds, and the amended
  commit is a record `main`'s history lacks (H41). In `none` it stays: `side`'s last commit is
  another operation's record, and amending it copies that operation, not this one (H43). In
  `aside` and `copied` it stays, the record on `side` getting a new SHA and keeping its identity
  (C60; H39, H40), and in `repeated` and `settled` it stays (Q3).
- **Reason:** that is what git does, and the copy it makes in `once` is one of the routes by
  which an operation comes to be recorded twice, which ADR-0057's warning reports (Q3). An
  `amend` that acted only on a record `main` lacks would leave that route out of the machine.
- **Read as not applying:** the wrap-milestone skill's "amend is blocked by the trunk-aware push
  model" (C63) is about rewriting commits already on `main`, which takes a force-push; this
  `amend` rewrites only `side`.
- **Sources this makes wrong:** none.
- **Claims settled:** C60, C63; H39–H41, H43; `docs.md` §3, `none, amend`, `once, amend`.

## Q8. The cases only the history reader's runs settle, and what `main`'s readers show

- **Date:** 2026-11-28.
- **Answer:** the remaining cases are as the runs show:
  - `none, record` moves to `aside` (C5; H7); `none, merge`, `none, rebase` and `none, push`
    stay (H30, H37, H51).
  - `aside, pick` moves to `copied`, the copy keeping the record's message and so its identity
    (C20; H22). `aside, merge` moves to `once`, by a fast-forward or by a merge commit that
    carries no aiwf trailer and so records nothing (C38; H27, H28). `aside, rebase` stays, the
    record getting a new SHA and keeping its message (C50; H36), and `aside, push` stays (H51).
  - `copied, rebase` moves to `once`: git skips `side`'s record as previously applied (H35).
    `copied, push` stays, the remote's `main` gaining `main`'s one record (H50).
  - `once, merge`, `once, rebase` and `once, push` stay (H30, H37, H50); `repeated, merge` and
    `repeated, rebase` stay (H30, H38); `settled, merge`, `settled, rebase` and `settled, push`
    stay (H30, H38, H51).
  - What `main`'s readers show: in `none` and `aside`, `aiwf history` lists no event of the
    operation and `aiwf check` gives no warning about it (H58); in `copied` and `once`, one event
    and no warning; in `repeated`, one event and `operation-recorded-twice` (Q1); in `settled`,
    one event and no warning, since the remote's `main` already holds both records (C71).
- **Reason:** no source disagrees with these, and each follows from what git does with the
  record and from the answers above.
- **Sources this makes wrong:** none.
- **Claims settled:** C5, C20, C38, C50, C71; H7, H22, H27, H28, H30, H35–H38, H50, H51, H58;
  `docs.md` §3, `none, merge`, `none, rebase`, `aside, push`, `copied, rebase`, `copied, push`,
  `once, merge`, `once, rebase`, `repeated, merge`, `repeated, rebase`, `settled, merge`,
  `settled, rebase`, `settled, push`.

## Q9. `aiwf check` on `main` and commits that exist only on `side`

- **Date:** 2026-11-28.
- **Answer:** `fsm-history-consistent` keeps reading every ref, so an illegal or hand-made status
  change on any branch is reported wherever `aiwf check` runs. A finding on a commit outside
  HEAD's history is a warning, and becomes an error once that commit is in HEAD's history; and an
  acknowledgment counts from whichever ref holds it. So a push is refused only over what it
  pushes. None of the machine's states depends on this: its records are legal status changes,
  which the rule does not report.
- **Reason:** the walk over every ref is deliberate: the rule catches an illegal change "on any
  branch … at the original commit" (`internal/check/fsm_history_consistent.go`, the
  illegal-transition predicate's comment), and the walk reads every ref "so feature-branch
  history is observed" (`gitops.BulkRevwalk`), which in a repository worked through several
  worktrees reports a bad commit before it merges. What is wrong is two mismatches around it:
  the rule observes every ref but reads acknowledgments only from HEAD's history, and a commit
  that is not pushed can refuse a push. ID allocation draws the same line: it reads every local
  and remote-tracking ref so a new id cannot collide (M-0212, M-0214), and that wider view is
  allocation-only, the `ids-unique` check keeping its own basis (E-0052; `tree.Tree.LocalRefIDs`).
- **Measured 2026-11-28,** aiwf built with `go build ./cmd/aiwf` from this branch at `9a8323c3f`,
  git 2.51.1, Linux devcontainer, a scratch repository with a bare remote and no global or system
  config, epic E-0001 and milestone M-0001 at `draft` pushed on `main`. On a branch `side`:
  M-0001's status hand-edited to `done` and committed, then `aiwf acknowledge illegal <sha>
  --reason "…"`. Expected, if the acknowledgment were read from every ref as the finding is: no
  error on either branch. Observed: `aiwf check` on `side`, "6 findings (0 errors, 6 warnings)";
  on `main`, "error fsm-history-consistent/illegal-transition: entity M-0001 status changed draft
  → done in commit c2e8ef70", "7 findings (1 errors, 6 warnings)"; `git push origin main` refused,
  "failed to push some refs". The history reader's run V9 shows the push refused without an
  acknowledgment (H53).
- **Sources this makes wrong:** none of the docs: the pre-push hook's comment, "`aiwf check`
  judges the checked-out branch's commit range" (H54), and G-0685's (H47) hold for what refuses a
  push once the code follows this answer. The code differs, and the gap drafted for it names the
  acknowledgment read and the severity.
- **Claims settled:** H47, H53, H54, H61, H62, H64; `history.md` §3, conflicts 1 and 2.

## Q10. ADR-0056's "no other verb's commit gains an identity" and ADR-0057

- **Date:** 2026-11-28.
- **Answer:** every operation carries an identity of its own, as ADR-0057 has it (C5), and
  ADR-0056's scope id stands beside it: an `authorize` commit carries both.
- **Reason:** ADR-0057 takes up the alternative ADR-0056 rejected and says why that rejection no
  longer holds. Its Context quotes ADR-0056's reason, "with one commit per verb nothing but the
  scope readers would read such an identity", and names the two readers that would read one now,
  the readers that list operations and a report of a repeat; its Decision says "ADR-0056 stands"
  and keeps the two identities apart. Read in its context, ADR-0056's sentence (C7) is about the
  scope id. The research's design gives every verb's commit an identity too (C6).
- **Sources this makes wrong:** read literally, ADR-0056's Decision, "no other verb's commit gains
  an identity" (C7). ADR-0056 is accepted, and an accepted decision is not rewritten (the
  `aiwfx-record-decision` skill, Constraints); ADR-0057's Context is the record of the change.
- **Claims settled:** C5–C7; `docs.md` §2, conflict 6.

## Q11. ADR-0058's Validation and the cherry-pick route

- **Date:** 2026-11-28.
- **Answer:** a cherry-picked verb commit merged beside its original draws
  `operation-recorded-twice` (C31), and that warning is ADR-0057's to report, not a reason to
  revisit ADR-0058. ADR-0058's Validation is narrowed to repeats of operations an amended commit
  holds.
- **Reason:** ADR-0058's Validation is there to catch its amend leaving a repeat by a route its
  Consequences do not name ("a push that leaves no remote-tracking ref, followed by a merging
  pull; a clone made from the working repository; a branch created while a verb amends"). Read as
  written, "every `operation-recorded-twice` warning traces to a route the Consequences name" and
  "Revisit it if … a repeat arrives by another route" (C37) also take in the repeats git makes
  without any amend, cherry-pick and merge first among them, and those would bury the signal it
  is for.
- **Sources this makes wrong:** ADR-0058's Validation, the two sentences quoted (C37). ADR-0058 is
  proposed, and is revised before acceptance (E-0100, Success criteria); its machine is M-0366's.
- **Claims settled:** C31, C37; `docs.md` §2, conflict 9.

## Q12. The provenance model's "SHAs are stable in the absence of force-pushes"

- **Date:** 2026-11-28.
- **Answer:** a rebase gives a record a new SHA with no push at all, and the record keeps its
  message (Q8, `aside, rebase`).
- **Reason:** measured by ADR-0056's Context (C50), by G-0751 (C52) and by the history reader
  (H36).
- **Sources this makes wrong:** the provenance model, §"Scope id", "SHAs are stable in the
  absence of force-pushes" (C51). G-0751 cites the sentence (its "What's missing", "on the ground
  that 'SHAs are stable in the absence of force-pushes' (§"Scope id", line 257)"), and the
  paragraph that holds it is rewritten in the epic that builds ADR-0056, which
  `spec/scope/audit/decisions.md` Q12 gives every passage naming a scope by its opening commit's
  SHA; its search finds this one. No further item is drafted.
- **Claims settled:** C50–C52; `docs.md` §2, conflict 8.

## Q13. A copy of an `authorize` opening commit: one scope or two

- **Date:** 2026-11-28.
- **Answer:** one scope, as ADR-0056 has it: "One id is one scope … The first in history order is
  its opener, and a later copy changes nothing" (C36). An `authorize` commit also carries an
  operation identity (Q10), so its copy is one operation, read once.
- **Reason:** the scope machine settles it: `spec/scope/audit/decisions.md` Q3 has a copy of the
  opening commit change nothing in every state, from ADR-0056, and `spec/scope/spine.yaml` has
  every `copy` stay.
- **Sources this makes wrong:** none of the docs. Today's binary differs: G-0755 (2026-11-01)
  measures two scopes after a copy (C35, C54), and records that divergence.
- **Claims settled:** C35, C36, C54; `docs.md` §2, conflict 7.

## Q14. ADR-0058's verb amend: one commit per verb, the rule against amend, and the step audit

- **Date:** 2026-11-28.
- **Answer:** this machine's `record` makes one commit of its own, as today's verbs do (C1–C3),
  and the conflicts ADR-0058's amend raises are answered in the audit of the verb commit output
  machine (M-0366), which plays the amend: a verb amending HEAD (C8) against one commit per verb
  and against the audit catalog's rule on history rewriting (C9); `fsm-history-consistent`'s "No
  deduplication" across SHAs (D-0010, C46) against ADR-0058's step audit skipping an operation an
  ancestor records (C47); and ADR-0058's other claims the docs reader lists (C19, C28, C57, C61,
  C62).
- **Reason:** none of them changes a state of this machine. Its record is one legal status
  change, so the two copies a repeat brings are observed by `fsm-history-consistent` as two legal
  transitions, or as one, and give no finding either way; the difference shows only for an
  illegal change or a commit holding several operations, which M-0366 models.
- **Sources this makes wrong:** none here; M-0366's audit answers what these make wrong.
- **Claims settled:** C8, C9, C19, C28, C46, C47, C57, C61, C62; `docs.md` §2, conflicts 4 and 5.

## Q15. An amend of a record that carries no identity

- **Date:** 2026-11-28.
- **Answer:** the commit-msg hook gives the amended commit an identity, as it does any message
  that carries `aiwf-verb` and no `aiwf-op-id` (C13); git runs the hook on `git commit --amend`
  (H39). ADR-0057's "Operations recorded before this release keep no identity … nothing rewrites
  history to add one" (C48) is read as aiwf adding none on its own; an amend is the user's
  rewrite. An amend made with `--no-verify` skips the hook and keeps none (C14).
- **Reason:** the usual such amend fixes up a commit just made with `--no-verify`, such as a wrap
  merge, and replaces it; with an identity it becomes an ordinary record, whose later copies are
  read once and warned of. Where the commit amended is already merged or pushed, the original,
  without an identity, and the amended commit, with one, read as two operations and draw no
  warning, as both would today; leaving the amended commit without an identity gives the same
  there and keeps it outside the identity everywhere else, so no case favours it. Tying the two
  together would take an identity derived from the original's content, which ADR-0057 rejects.
- **Outside the machine:** records without an identity are not among its states (they read as
  today, Q1).
- **Sources this makes wrong:** none; this reads ADR-0057's two rules together, where `docs.md`
  finds them unclear (C64).
- **Claims settled:** C13, C14, C48, C64; H39; `docs.md` §2, conflict 10.

## Q16. The unknown-verb error, keyed to aiwf's own hook-install commit

- **Date:** 2026-11-28.
- **Answer:** an `aiwf-verb` that is neither a verb nor a ritual's, on a commit in the range a
  push publishes, is an error in every repository, and the cutoff at aiwf's own hook-install
  commit (`HookInstallSHA`) goes. Outside the machine: the verb a record carries is not among its
  states.
- **Reason:** the rule reads only the push range, `@{u}..HEAD`, and leaves history already on
  trunk out of scope (`internal/cli/check/provenance.go`, the G-0150 comment: "historical
  fabrications already on trunk stay out of scope"), which is what the cutoff was for (G-0218,
  "historical fabricated trailers stay at warning to avoid retroactive breakage"; H68). The
  cutoff is a commit in aiwf's own history, so in any other repository no commit descends from
  it and every finding stays a warning (`internal/check/trailer_verb_unknown.go`,
  `HookInstallSHA`; H52). The history reader measured that: a ritual stamped `aiwf-verb: merge`,
  committed with `--no-verify` and cherry-picked onto `main`, was pushed with a warning (H25). A
  commit that cannot be rewritten has `aiwf acknowledge illegal <sha>`, which silences the finding
  whatever its severity (934e59c6a).
- **Sources this makes wrong:** the `aiwf-check` skill's `trailer-verb-unknown` row, "Error for
  commits whose ancestry includes the commit-msg-hook-install SHA", which changes with the code;
  the gap drafted for the code names both.
- **Claims settled:** H12, H13, H15, H25, H52, H66–H68; `history.md` §3, conflict 3.
