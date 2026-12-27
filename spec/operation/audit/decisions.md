# Decisions on the operation machine's audit

The maintainer's answers to the questions raised by lining up `docs.md` and `history.md` (verifier-kit guide, step 3, prompt B3), in the form verifier-kit's `docs/reference/records.md` gives. Each answer gives its date, the cases it decides, its reason, the sources it makes wrong and the claims it settles. Claim ids C-n are rows of `docs.md`, H-n rows of `history.md`. Every claim of both is settled by some answer, so no last question asks whether the rest stand.

## Q1. `repeated`: what `aiwf history` and `aiwf check` on `main` show

- **Date:** 2026-11-27.
- **Answer:** `aiwf history` on `main` lists the operation once, and `aiwf check` warns `operation-recorded-twice`, naming the identity and its commits.
- **Cases:**
  - copied/merge: to repeated
  - repeated: `aiwf history` on `main` lists the operation once, and `aiwf check` warns `operation-recorded-twice`
- **Reason:** the machine models an operation's identity as ADR-0057 has it (M-0365, Goal). Its Decision has every reader that lists operations read a repeated identity once, and `aiwf check` warn when the identity is recorded more than once in HEAD's history and at most once in the history of the range's base; in `repeated` the remote's `main`, the base, holds at most one record.
- **Applies to:** records that carry an identity. Records made before ADR-0057's release keep none and read as they do today (ADR-0057, Decision; C48).
- **When the docs are corrected:** ADR-0057's "What changes" names neither of the two docs below, and its revision before acceptance (E-0100, Success criteria) adds both, so the epic that builds it meets them there; no gap is filed, since until that build they describe aiwf correctly.
- **Sources this makes wrong:**
  - the `aiwf-history` skill, "Renders one event per line" for each matching commit (C43): stays, true of aiwf until ADR-0057 is built
  - `docs/design/design-lessons.md` §6, "*event* means *trailer-bearing commit*" (C44): stays, true of aiwf until ADR-0057 is built
  - the code, `ReadHistoryChain`, which returns one event per matching commit, so ADR-0057's Context and the history reader's runs measure two events and no finding (H55; C29, 2026-11-08; H29, 2026-11-27): conform shows it
- **Claims settled:** C29–C34, C43–C45; H29, H55, H59, H60.

## Q2. `repeated`, then `push`

- **Date:** 2026-11-27.
- **Answer:** the push goes through, and `repeated, push` moves to `settled`. `main` and the remote's `main` keep both records, which readers read once (Q1).
- **Cases:**
  - repeated/push: to settled
  - settled: `main` and the remote's `main` keep both records, which readers read once
- **Reason:** ADR-0057 decides it: "It never refuses a push." Its alternatives weigh refusing a push that adds a repeat and reject it, because a repeat that readers read once harms nothing, each of this repository's cherry-pick repeats would have refused a push until someone acknowledged it, and under amend the copy sits inside a commit no verb can split, so an acknowledgment, which needs a new `aiwf acknowledge` subverb, would be the only way past. ADR-0058 agrees (C72). What refusing would add is the model's guarantee that `main` holds each operation once (C75); readers reading the repeat once is taken instead.
- **Sources this makes wrong:**
  - `docs/research/fewer-planning-commits.md`, its working answer and §5 item 3, "a check that refuses one recorded twice" (C73): stays, a dated draft whose recommendation ADR-0057 records as an alternative it rejected
  - `docs/research/collaborative-state-and-commit-granularity.md` §4.2, the fold design (C74): stays, a dated draft whose recommendation ADR-0057 records as an alternative it rejected
  - `docs/research/transactions/model/RESULTS.md`, Headline item 3 (C75): stays, it models a design that was not taken
- **Claims settled:** C30, C72–C75; H49.

## Q3. A third record: `amend` while `main` holds two

- **Date:** 2026-11-28.
- **Answer:** ADR-0057's warning rule stands: `aiwf check` warns when the identity is recorded more than once in HEAD's history and at most once in the history of the range's base, so it warns when an operation first becomes recorded twice, and a further copy of an operation the remote's `main` already holds twice draws no warning. `repeated` and `settled` count two or more records on `main` and say nothing about `side`: `amend` in either stays, though `side` then holds another record (H42), and merging that record in stays too.
- **Cases:**
  - repeated/recommit: stay
  - settled/recommit: stay
  - repeated/merge: stay
  - settled/merge: stay
- **Reason:** a repeat makes no reader's data wrong, since readers read it once (Q1), and once pushed it is never removed, so the warning only informs. The rule already reports each operation's first repeat, whatever route made it; what a count-based rule would add is a further copy of an operation already reported and pushed, which needs two repeat routes to hit one operation. That gain does not pay for the states the machine would need to tell a waiting copy on `side` apart.
- **Sources this makes wrong:**
  - ADR-0057, the Decision bullet title "`aiwf check` warns of a repeat the checked range adds", which promises more than the rule under it (C30, C71): corrected by E-0100, whose revision of ADR-0057 before acceptance rewords it to say the warning reports an operation first recorded twice in the range
- **Claims settled:** C30, C71; H42; `docs.md` §3, `repeated, amend`, `settled, amend`.

## Q4. `record` once the operation is recorded

- **Date:** 2026-11-28.
- **Answer:** in every state but `none`, `record` leaves the state as it is. The machine's `record` is a status change, `aiwf promote <gap> addressed` on `side`. Where the operation is the verb's, `record` is accepted as a no-op: the gap is already `addressed`, and it records nothing. Where the operation is a ritual's, the first `record` finds the gap still `open` and commits its status change on `side`, another operation, and each later one is a no-op. The machine's states do not say which kind of operation a run follows, so its rule for both is one that stays.
- **Cases:**
  - aside/record: stay
  - copied/record: stay
  - once/record: stay
  - repeated/record: stay
  - settled/record: stay
- **Reason:** ADR-0036 decides the verb's case: a request already satisfied converges to a no-op at exit 0 with no commit, which CLAUDE.md's commitment 7 states ("exactly one git commit, or none"; C1, C2). The history reader's runs show today's binary doing so in every state after `none` (H8). After a ritual the promote is a request not yet satisfied, and commits as a first promote does. `spine conform` sees a no-op and a step that stays alike, so a rule that stays loses nothing a run checks, where one that ignores would call that commit a no-op.
- **Measured 2026-11-28,** aiwf built with `go build ./cmd/aiwf` from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, a scratch repository with a bare remote and no global or system config, set up and played as the history reader's runs are: `ritual`, then `record`. Expected, if `record` were a no-op whatever made the operation: no commit. Observed: "aiwf promote G-0001 open -> addressed", and the ritual's records unchanged, main 0 and side 1.
- **Outside the machine:** a verb that records an event rather than a status, such as `authorize`, `acknowledge mistag` or an `--audit-only` form, commits again when re-run (G-0459, C12; H11). Under ADR-0057 each run generates its own identity, so the second commit records a second operation, not a repeat of the first, and ADR-0057 leaves G-0459 as it is.
- **Sources this makes wrong:** none
- **Claims settled:** C1, C2, C12; H8, H11; `docs.md` §3, `copied, record`, `once, record`, `repeated, record`, `settled, record`.

## Q5. `ritual` once the operation is recorded

- **Date:** 2026-11-28.
- **Answer:** a second ritual commit records a second operation, and this one stays: `ritual` is allowed and changes nothing in every state but `none`. In `none` it records the operation, and the state moves to `aside` (C13; H14).
- **Cases:**
  - none/ritual: to aside
  - aside/ritual: stay
  - copied/ritual: stay
  - once/ritual: stay
  - repeated/ritual: stay
  - settled/ritual: stay
- **Reason:** ADR-0057 decides it: the commit-msg hook gives a message that carries `aiwf-verb` and no `aiwf-op-id` an identity of its own (C13), and a second ritual commit is a new message. The machine follows one operation, so a record of another changes none of its states. Today's binary lands the second commit in every state (H20, H21), with trailers identical to the first's, so its readers cannot tell it from a copy.
- **Sources this makes wrong:** none
- **Claims settled:** C13; H14, H20, H21; `docs.md` §3, `aside, ritual`, `copied, ritual`, `once, ritual`, `repeated, ritual`, `settled, ritual`; `history.md` §5 States and values, "two records on `side`" and "two records in `main`, one more on `side`".

## Q6. `pick` with nothing new to copy

- **Date:** 2026-11-28.
- **Answer:** `pick` copies onto `main` the records on `side` whose change `main` lacks, after `main` gains its commit. Where there are none, it copies nothing and the state stays: in `none` and `once`, where `side` holds no record `main`'s history lacks, and in `copied`, `repeated` and `settled`, where any record `side` holds that `main`'s history lacks carries a change `main` already has.
- **Cases:**
  - none/pick: stay
  - copied/pick: stay
  - once/pick: stay
  - repeated/pick: stay
  - settled/pick: stay
- **Reason:** the event is the copy of what `main` lacks; where nothing is lacking, nothing is copied, and no case here is aiwf's to decide. git's own handling is not the operation's: cherry-picking an empty range fails with "empty commit set passed" (H24), and a pick whose change is already upstream stops half done by default, leaving `CHERRY_PICK_HEAD` while aiwf refuses verbs that change something (H23, H10). `git cherry-pick --empty=drop` drops such a pick instead.
- **Measured 2026-11-28,** git 2.51.1, Linux devcontainer, a scratch repository with no global or system config: a commit on `side` cherry-picked onto `main` after `main` moved, then `git cherry-pick --empty=drop side`. Expected: the second pick dropped, no pick left in progress. Observed: "dropping 318d31a… op -- patch contents already upstream", exit 0, no `.git/CHERRY_PICK_HEAD`.
- **Sources this makes wrong:** none
- **Claims settled:** H10, H23, H24; `docs.md` §3, `none, pick`, `copied, pick`, `once, pick`, `repeated, pick`, `settled, pick`.

## Q7. `amend` in `once` and in `none`, and where it stays

- **Date:** 2026-11-28.
- **Answer:** `amend` re-makes the newest record in `side`'s history, its message and change kept, and re-makes the commits after it on `side` on top of it: `git commit --amend --no-edit` where the record is `side`'s last commit, and otherwise an interactive rebase that stops at the record and changes nothing. In `once` it moves to `copied`: the re-made commit is a record `main`'s history lacks (H41). In `none` it stays: `side`'s history holds no record, so nothing is re-made. In `aside` and `copied` it stays, the record on `side` getting a new SHA and keeping its identity (C60; H39, H40), and in `repeated` and `settled` it stays (Q3).
- **Cases:**
  - none/recommit: stay
  - aside/recommit: stay
  - copied/recommit: stay
  - once/recommit: to copied
  - repeated/recommit: stay
  - settled/recommit: stay
- **Reason:** a record re-made on `side` is one of the routes by which an operation comes to be recorded twice, which ADR-0057's warning reports (Q3), and an `amend` that acted only on a record `main` lacks would leave that route out of the machine. `git commit --amend` alone acts on `side`'s last commit, which the states do not hold: in `once` that commit is the record after `record` and `merge`, and another commit after a further `ritual`, or after `pick` and `rebase`, so `once, amend` would have no one answer. Re-making the record wherever it sits gives one, and where the record is the last commit it is `git commit --amend --no-edit`.
- **Measured 2026-11-28,** aiwf built with `go build ./cmd/aiwf` from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, scratch repositories with a bare remote and no global or system config, set up and played as the history reader's runs are, the operation's records counted on `main` and on `main..side`. Expected, if `side`'s last commit decided nothing: `git commit --amend --no-edit` of it giving `copied` after each path. Observed: after `record, merge`, main 1 and side 1, `copied` (H41); after `record, merge, ritual` and after `record, merge, pick, rebase`, main 1 and side 0, `once`, the amended commit being the ritual's and `chore: main moves`. Re-making the newest record in `side`'s history instead, by checking it out, `git commit --amend --no-edit` and `git rebase --onto <the re-made commit> <the record> side`, gives main 1 and side 1 after both paths, exit 0; after `record, pick, merge, rebase`, main 2 and side 1, `repeated`; in `none` it finds no record.
- **Read as not applying:** the wrap-milestone skill's "amend is blocked by the trunk-aware push model" (C63) is about rewriting commits already on `main`, which takes a force-push; this `amend` rewrites only `side`.
- **Sources this makes wrong:** none
- **Claims settled:** C60, C63; H39–H41, H43; `docs.md` §3, `none, amend`, `once, amend`.

## Q8. The cases only the history reader's runs settle, and what `main`'s readers show

- **Date:** 2026-11-28.
- **Answer:** the remaining cases are as the runs show:
  - `none, record` moves to `aside` (C5; H7); `none, merge`, `none, rebase` and `none, push` stay (H30, H37, H51).
  - `aside, pick` moves to `copied`, the copy keeping the record's message and so its identity (C20; H22). `aside, merge` moves to `once`, by a fast-forward or by a merge commit that carries no aiwf trailer and so records nothing (C38; H27, H28). `aside, rebase` stays, the record getting a new SHA and keeping its message (C50; H36), and `aside, push` stays (H51).
  - `copied, rebase` moves to `once`: git skips `side`'s record as previously applied (H35). `copied, push` stays, the remote's `main` gaining `main`'s one record (H50).
  - `once, merge`, `once, rebase` and `once, push` stay (H30, H37, H50); `repeated, merge` and `repeated, rebase` stay (H30, H38); `settled, merge`, `settled, rebase` and `settled, push` stay (H30, H38, H51).
  - What `main`'s readers show: in `none` and `aside`, `aiwf history` lists no event of the operation and `aiwf check` gives no warning about it (H58); in `copied` and `once`, one event and no warning; in `repeated`, one event and `operation-recorded-twice` (Q1); in `settled`, one event and no warning, since the remote's `main` already holds both records (C71).
- **Cases:**
  - none/record: to aside
  - none/merge: stay
  - none/rebase: stay
  - none/push: stay
  - aside/pick: to copied
  - aside/merge: to once
  - aside/rebase: stay
  - aside/push: stay
  - copied/rebase: to once
  - copied/push: stay
  - once/merge: stay
  - once/rebase: stay
  - once/push: stay
  - repeated/merge: stay
  - repeated/rebase: stay
  - settled/merge: stay
  - settled/rebase: stay
  - settled/push: stay
  - none: `aiwf history` on `main` lists no event of the operation, and `aiwf check` gives no warning about it
  - aside: `aiwf history` on `main` lists no event of the operation, and `aiwf check` gives no warning about it
  - copied: one event, and no warning
  - once: one event, and no warning
  - repeated: one event, and `operation-recorded-twice`
  - settled: one event, and no warning
- **Reason:** no source disagrees with these, and each follows from what git does with the record and from the answers above.
- **Sources this makes wrong:** none
- **Claims settled:** C5, C20, C38, C50, C71; H7, H22, H27, H28, H30, H35–H38, H50, H51, H58; `docs.md` §3, `none, merge`, `none, rebase`, `aside, push`, `copied, rebase`, `copied, push`, `once, merge`, `once, rebase`, `repeated, merge`, `repeated, rebase`, `settled, merge`, `settled, rebase`, `settled, push`.

## Q9. `aiwf check` on `main` and commits that exist only on `side`

- **Date:** 2026-11-28.
- **Answer:** `fsm-history-consistent` keeps reading every ref, so an illegal status change on any branch is reported wherever `aiwf check` runs. Its `illegal-transition` and `forced-untrailered` findings on a commit outside HEAD's history are warnings, and errors once that commit is in HEAD's history, so a push is refused only over what it pushes. Acknowledgments stay read from HEAD's history alone: an acknowledged commit on another branch leaves a warning on `main` until it merges, and its acknowledgment with it. None of the machine's states depends on this: its records are legal status changes, which the rule does not report.
- **Cases:** none
- **Reason:** the walk over every ref is deliberate: the rule catches an illegal change "on any branch … at the original commit" (`internal/check/fsm_history_consistent.go`, the illegal-transition predicate's comment), and the walk reads every ref "so feature-branch history is observed" (`gitops.BulkRevwalk`), which in a repository worked through several worktrees reports a bad commit before it merges. What is wrong is that a commit the push does not publish refuses it. Reading acknowledgments from HEAD's history alone is deliberate too: "a cherry-picked acknowledgment on a branch that doesn't include the original violation must not exempt findings on this branch" (`internal/check/acks.go`, M-0136), and the same set exempts findings of the other rules that file lists. Lowering the severity is enough to stop the refusal, and leaves that design alone. ID allocation draws the line between reading and judging the same way: it reads every local and remote-tracking ref so a new id cannot collide (M-0212, M-0214), and that wider view is allocation-only, the `ids-unique` check keeping its own basis (E-0052; `tree.Tree.LocalRefIDs`).
- **Measured 2026-11-28,** aiwf built with `go build ./cmd/aiwf` from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, scratch repositories with a bare remote and no global or system config, epic E-0001 and milestone M-0001 at `draft` pushed on `main`. On a branch `side`, M-0001's status hand-edited to `done` and committed, then `main` checked out. Expected, if only what is pushed could refuse a push: no error on `main`. Observed: `aiwf check` on `main` (`c20fdb5`), "error fsm-history-consistent/illegal-transition: entity M-0001 status changed draft → done", "7 findings (1 errors, 6 warnings)", exit 1; `git push origin main` refused, "failed to push some refs"; in a fresh clone of the remote, `main` at the same `c20fdb5`, `aiwf check` "6 findings (0 errors, 6 warnings)", exit 0. With `aiwf acknowledge illegal <sha>` committed on `side` the error on `main` and the refused push stay, measured the same day. The history reader's run V9 shows the push refused (H53).
- **Sources this makes wrong:**
  - the code, `fsm-history-consistent`, whose `illegal-transition` and `forced-untrailered` findings on a commit outside HEAD's history are errors (H53, H62): corrected by G-0795
- **Not wrong:** the pre-push hook's comment, "`aiwf check` judges the checked-out branch's commit range" (H54), and G-0685's (H47) hold for what refuses a push once the code follows this answer.
- **Claims settled:** H47, H53, H54, H61, H62, H64; `history.md` §3, conflicts 1 and 2.

## Q10. ADR-0056's "no other verb's commit gains an identity" and ADR-0057

- **Date:** 2026-11-28.
- **Answer:** every operation carries an identity of its own, as ADR-0057 has it (C5), and ADR-0056's scope id stands beside it: an `authorize` commit carries both.
- **Cases:** none
- **Reason:** ADR-0057 takes up the alternative ADR-0056 rejected and says why that rejection no longer holds. Its Context quotes ADR-0056's reason, "with one commit per verb nothing but the scope readers would read such an identity", and names the two readers that would read one now, the readers that list operations and a report of a repeat; its Decision says "ADR-0056 stands" and keeps the two identities apart. Read in its context, ADR-0056's sentence (C7) is about the scope id. The research's design gives every verb's commit an identity too (C6).
- **Sources this makes wrong:**
  - ADR-0056, Decision, "no other verb's commit gains an identity", read literally (C7): stays, an accepted decision, which is not rewritten (the `aiwfx-record-decision` skill, Constraints); ADR-0057's Context is the record of the change
- **Claims settled:** C5–C7; `docs.md` §2, conflict 6.

## Q11. ADR-0058's Validation and the cherry-pick route

- **Date:** 2026-11-28.
- **Answer:** a cherry-picked verb commit merged beside its original draws `operation-recorded-twice` (C31), and that warning is ADR-0057's to report, not a reason to revisit ADR-0058. ADR-0058's Validation is narrowed to repeats of operations an amended commit holds.
- **Cases:** none
- **Reason:** ADR-0058's Validation is there to catch its amend leaving a repeat by a route its Consequences do not name ("a push that leaves no remote-tracking ref, followed by a merging pull; a clone made from the working repository; a branch created while a verb amends"). Read as written, "every `operation-recorded-twice` warning traces to a route the Consequences name" and "Revisit it if … a repeat arrives by another route" (C37) also take in the repeats git makes without any amend, cherry-pick and merge first among them, and those would bury the signal it is for.
- **Sources this makes wrong:**
  - ADR-0058, Validation, the two sentences quoted (C37): corrected by E-0100, which revises the proposed ADR-0058 before acceptance; its machine is M-0366's
- **Claims settled:** C31, C37; `docs.md` §2, conflict 9.

## Q12. The provenance model's "SHAs are stable in the absence of force-pushes"

- **Date:** 2026-11-28.
- **Answer:** a rebase gives a record a new SHA with no push at all, and the record keeps its message (Q8, `aside, rebase`).
- **Cases:**
  - aside/rebase: stay
- **Reason:** measured by ADR-0056's Context (C50), by G-0751 (C52) and by the history reader (H36).
- **Sources this makes wrong:**
  - the provenance model, §"Scope id", "SHAs are stable in the absence of force-pushes" (C51): stays, until ADR-0056 is built; the paragraph that holds it is rewritten in the epic that builds ADR-0056, which `spec/scope/audit/decisions.md` Q12 gives every passage naming a scope by its opening commit's SHA, and its search finds this one. G-0751 cites the sentence (its "What's missing", "on the ground that 'SHAs are stable in the absence of force-pushes' (§"Scope id", line 257)").
- **Claims settled:** C50–C52; `docs.md` §2, conflict 8.

## Q13. A copy of an `authorize` opening commit: one scope or two

- **Date:** 2026-11-28.
- **Answer:** one scope, as ADR-0056 has it: "One id is one scope … The first in history order is its opener, and a later copy changes nothing" (C36). An `authorize` commit also carries an operation identity (Q10), so its copy is one operation, read once.
- **Cases:** none
- **Reason:** the scope machine settles it: `spec/scope/audit/decisions.md` Q3 has a copy of the opening commit change nothing in every state, from ADR-0056, and `spec/scope/spine.yaml` has every `copy` stay.
- **Sources this makes wrong:**
  - the code, which opens two scopes after a copy (G-0755, 2026-11-01; C35, C54): conform shows it, in the scope machine's run
- **Claims settled:** C35, C36, C54; `docs.md` §2, conflict 7.

## Q14. ADR-0058's verb amend: one commit per verb, the rule against amend, and the step audit

- **Date:** 2026-11-28.
- **Answer:** this machine's `record` makes one commit of its own, as today's verbs do (C1–C3), and the conflicts ADR-0058's amend raises are answered in the audit of the verb commit output machine (M-0366), which plays the amend: a verb amending HEAD (C8) against one commit per verb and against the audit catalog's rule on history rewriting (C9); `fsm-history-consistent`'s "No deduplication" across SHAs (D-0010, C46) against ADR-0058's step audit skipping an operation an ancestor records (C47); and ADR-0058's other claims the docs reader lists (C19, C28, C57, C61, C62).
- **Cases:** none
- **Reason:** none of them changes a state of this machine. Its record is one legal status change, so the two copies a repeat brings are observed by `fsm-history-consistent` as two legal transitions, or as one, and give no finding either way; the difference shows only for an illegal change or a commit holding several operations, which M-0366 models.
- **Sources this makes wrong:** none
- **Left to M-0366:** its audit answers what these claims make wrong.
- **Claims settled:** C3, C8, C9, C19, C28, C46, C47, C57, C61, C62; `docs.md` §2, conflicts 4 and 5.

## Q15. An amend of a record that carries no identity

- **Date:** 2026-11-28.
- **Answer:** the commit-msg hook gives the amended commit an identity, as it does any message that carries `aiwf-verb` and no `aiwf-op-id` (C13); git runs the hook on `git commit --amend` (H39). ADR-0057's "Operations recorded before this release keep no identity … nothing rewrites history to add one" (C48) is read as aiwf adding none on its own; an amend is the user's rewrite. An amend made with `--no-verify` skips the hook and keeps none (C14).
- **Cases:** none
- **Reason:** the usual such amend fixes up a commit just made with `--no-verify`, such as a wrap merge, and replaces it; with an identity it becomes an ordinary record, whose later copies are read once and warned of. Where the commit amended is already merged or pushed, the original, without an identity, and the amended commit, with one, read as two operations and draw no warning, as both would today; leaving the amended commit without an identity gives the same there and keeps it outside the identity everywhere else, so no case favours it. Tying the two together would take an identity derived from the original's content, which ADR-0057 rejects.
- **Outside the machine:** records without an identity are not among its states (they read as today, Q1).
- **Sources this makes wrong:** none
- **Not wrong:** ADR-0057's two rules, read together here, where `docs.md` finds them unclear (C64).
- **Claims settled:** C13, C14, C48, C64; H39; `docs.md` §2, conflict 10.

## Q16. The unknown-verb error, keyed to aiwf's own hook-install commit

- **Date:** 2026-11-28.
- **Answer:** an `aiwf-verb` that is neither a verb nor a ritual's, on a commit in the range a push publishes, is an error in every repository, and the cutoff at aiwf's own hook-install commit (`HookInstallSHA`) goes. Outside the machine: the verb a record carries is not among its states.
- **Cases:** none
- **Reason:** the rule reads only the push range, `@{u}..HEAD`, and leaves history already on trunk out of scope (`internal/cli/check/provenance.go`, the G-0150 comment: "historical fabrications already on trunk stay out of scope"), which is what the cutoff was for (G-0218, "historical fabricated trailers stay at warning to avoid retroactive breakage"; H68). The cutoff is a commit in aiwf's own history, so in any other repository no commit descends from it and every finding stays a warning (`internal/check/trailer_verb_unknown.go`, `HookInstallSHA`; H52). The history reader measured that: a ritual stamped `aiwf-verb: merge`, committed with `--no-verify` and cherry-picked onto `main`, was pushed with a warning (H25). A commit that cannot be rewritten has `aiwf acknowledge illegal <sha>`, which silences the finding whatever its severity (934e59c6a).
- **Sources this makes wrong:**
  - the code, `trailer-verb-unknown`, whose error is keyed to `HookInstallSHA` (H52): corrected by G-0794
  - the `aiwf-check` skill's `trailer-verb-unknown` row, "Error for commits whose ancestry includes the commit-msg-hook-install SHA", which changes with the code (H52): corrected by G-0794
- **Claims settled:** H12, H13, H15, H25, H52, H66–H68; `history.md` §3, conflict 3.

## Q17. git runs no commit-msg hook on a cherry-pick or a rebase

- **Date:** 2026-11-28.
- **Answer:** a copy made by a cherry-pick, with or without `-x`, or by a rebase keeps its message as git wrote it, and with it its identity or its lack of one; no hook adds or changes either. The composition-time hook never sees a copy, so the push-time rules are what check one.
- **Cases:** none
- **Reason:** a copy is the same operation moved, and git copies the message byte for byte, which is all ADR-0057 relies on ("as a cherry-pick or a rebase keeps the whole message"). git does run prepare-commit-msg on both, but a hook there could only give an identity to the copy of a record that has none, which pairs an original without one with a copy carrying one and reads twice all the same (Q15), and a rebase over old history would then add identities to every commit it rewrote, which ADR-0057 rules out ("nothing rewrites history to add one").
- **Measured 2026-11-28,** git 2.51.1, Linux devcontainer, a scratch repository with no global or system config and a hook at each of pre-commit, prepare-commit-msg, commit-msg, post-commit, pre-rebase and post-rewrite that logs its name; each commit carries `aiwf-verb`, `aiwf-entity`, `aiwf-actor` and `aiwf-op-id` trailers. Expected: no commit-msg on a copy, the trailers kept. Observed:
  - `git cherry-pick`, `-x` and `-e`: prepare-commit-msg and post-commit; the trailers kept, `-x` putting its "(cherry picked from commit …)" line inside the trailer block.
  - `git rebase`: pre-rebase, prepare-commit-msg, post-commit, post-rewrite; the trailers kept.
  - `git revert --no-edit`, prepare-commit-msg and post-commit; `git merge --no-ff`, prepare-commit-msg and commit-msg; `git commit --amend`, and an interactive reword, every commit hook and post-rewrite.
  - An interactive squash with git's default message: no commit-msg, and git parses only the last commit's trailers, the first's `aiwf-op-id` left in the body. `git merge --squash` and `git commit --amend -m "<text>"` leave no aiwf trailer git parses.
- **Outside the machine, where a message is rewritten:** a squash that folds verb commits together leaves git parsing only the last one's trailers. `aiwf check`'s untrailered-entity audit skips a commit that carries an `aiwf-verb`, so it does not report the entity changes of the operations whose trailers git no longer parses (G-0744); the scope replay behind `aiwf show` and the verbs matches the earlier trailers as body lines and replays the commit as the entity they name (G-0792). Squash is the verb commit output machine's (M-0366; M-0364, §Deferrals). `git commit --amend -m` drops the record: measured 2026-11-29 with aiwf built from `main` at `35356d4a4`, in the adapter's repository, an `aiwf promote G-0001 addressed --by-commit <the first commit>` on `main` amended with `git commit --amend -m "chore: address G-0001"`; expected, no aiwf trailer left and `aiwf check` refusing the commit; observed, `git log -1 --format=%(trailers)` empty, and `aiwf check` "error provenance-untrailered-entity-commit: commit 222c0d3 touched G-0001 with no aiwf-verb: trailer", "10 findings (1 errors, 9 warnings)", exit 1. A reword that deletes the `aiwf-op-id` line gets a new identity from the hook, as Q15's amend does.
- **How often here:** in the history report's window, 2026-08-26 to 2026-11-05, of 1,883 planning commits, 1,769 kernel and 114 ritual, 14 verb commits were cherry-picked onto `main` with their originals merged, 12 commits were rebased and one docs commit amended (`docs/research/fewer-planning-commits/reports/02-history-measurements.md`); this repository merges a milestone or an epic with `git merge --no-ff --no-commit`, not by squash (the `aiwfx-wrap-milestone` and `aiwfx-wrap-epic` skills).
- **Sources this makes wrong:**
  - G-0218, which counts `git rebase` among the operations whose composed messages the commit-msg hook would gate (H69): stays, archived and dated
- **Claims settled:** C21, C22, C26, C27, C79; H12, H22, H25, H36, H69; `history.md` §3, conflict 4.

## Q18. The names that do not fit, and where each goes

- **Date:** 2026-11-28.
- **Answer:** each name the two audit files list as not fitting is used, mapped to the machine's own, or kept out with where it belongs:
  1. "Recorded twice", "repeat", "duplicate", "copy" and "lands twice": the chapter keeps the machine's states and gives two words one meaning. "Recorded twice" is `main` holding two records, in `repeated` or in `settled`; "a copy" is a commit made from another by a cherry-pick, a rebase or a recommit (item 6). `operation-recorded-twice` stays the warning's name; "duplicate" and "lands twice" are not used. The sources' accounts of a copy nothing reports describe today's binary (C24, C25; Q1), and a retry that would apply a change again converges (C49; Q4).
  2. "The first in history order is the one that counts": `aiwf history` shows that record's commit. The first is not always the original: after `side`'s record is cherry-picked and then recommitted, the copy on `main` is the first. The machine's events make only identical copies, so which one history shows changes no state, and observe does not check it, which would be a content check. Two records with one identity whose changes differ, after an amend that edited files or a cherry-pick whose conflict was resolved otherwise, read as the first's change alone, though the warning names both commits: a limit of ADR-0057, named in the chapter's §6. `aiwf-tests`' "first commit returned … carrying the trailer is authoritative" reads the same way (C59).
  3. Records with no identity, made before ADR-0057's release, by an older release or with `--no-verify`, are not among the machine's states; they read as today (Q1, Q15). The epic that builds ADR-0057 gets a unit test that its readers read such a record as today, one event per commit and no warning (M-0365, §Deferrals), as `spec/scope/audit/decisions.md` Q16 did for a scope opened before ADR-0056's release.
  4. Who made a commit, a person or an agent, and the scope's states belong to the scope machine; the machine's record is the human's, and the isolation findings for an amended or copied agent commit (C62, C26) are named in the chapter's §6, with G-0752's scope read as active after a rebase (C53). The chapter's §7 names where the machines meet: an `authorize` commit opens a scope and is an operation; the scope machine's `copy` records each earlier agent act twice, which neither machine's run observes; the verb commit output machine (M-0366) carries both identities in its amended commit. M-0366 gets the item of playing a copy of a commit that records an agent act (M-0365, §Deferrals).
  5. Other kinds of operation: `record` stays one status change (Q4); a copy of an `authorize` commit is Q13's, a commit recording several operations M-0366's. A copy of an `add` reads once under ADR-0057, where today history lists it twice (C32), and a cherry-picked create commit leaves the entity on two branches (C23, C42); an exemption recorded by `aiwf acknowledge illegal` counts only where it sits in history (C27); an `--audit-only` re-run is a second operation (Q4). ADR-0057's rule is the same for each kind; the chapter's §6 names them.
  6. ADR-0058's names go to M-0366: `aiwf-op-time` and a trailer group per operation, its rule for when a verb amends (the reflog clause, with `reset`, `checkout` and `stash`), and the routes by which its amend records an operation twice: a push that leaves no remote-tracking ref and then a merging pull, a clone of the working repository, a branch cut while a verb amends, or from an unpushed commit the verb then amends (C28, C57, C76–C78). Each route exists only because a verb rewrites its own commit ("the failures it leaves", ADR-0057's Context). The routes that record an operation twice with no amend, a branch cut from an unpushed commit (C55) and a branch that keeps going after a host's rebasing merge (C58), are Q19's and Q20's. So that "amend" keeps ADR-0058's meaning, a verb folding a new operation into its previous commit, the machine's event `amend` is called `recommit`: a person re-makes the operation's newest record on `side`, its message and change kept and its SHA new, as Q7 has it. `docs.md`, `history.md`, Q3 and Q7 keep the name they were written with.
  7. Squash in every form, `git rebase -i` squash, fixup and `--autosquash`, `git merge --squash`, a host's squash merge and a squash that keeps only the title (C79), goes to M-0366 (M-0364, §Deferrals), with G-0744 and G-0792 for how the readers treat the operations it drops (Q17).
  8. Fold, submit, a side ref and batch are designs ADR-0058's alternatives reject ("Fold before push", "Batch, with verbs not committing"), and T1, T4 and T6 are the transactions model's marks: not used.
  9. A fast-forward and a merge commit are both `merge` (Q8); `--no-ff` and `--ff-only` force one or the other. A merge commit with git's message carries no aiwf trailer and records nothing (H28), and the rules that skip a merge's own observations (C39, C40; H63) skip only that commit. The warning counts records over HEAD's whole history through every parent (`check.WalkHeadCommits`, H60), so a record that arrives through a merge counts; G-0765's first-parent walk is other rules'.
  10. Not in the machine, each named in the chapter's §6 with what it does: merging `main` into `side`, which changes nothing on `main` (C41); a force-push, which rewrites the remote's `main` and can take records from the warning's base, and which aiwf never makes; a revert, a commit with no aiwf trailer that undoes the change while history still lists the operation (Q17), what `aiwf check` then reports being unmeasured; `aiwf reallocate`, after which history follows the entity's earlier ids; `git rebase --reset-author-date`, which keeps the trailers (ADR-0056) but gives the record a new author date, by which the adapter tells the operation's records apart while today's binary writes no identity, so the machine's `rebase` is plain; and `git rebase --reapply-cherry-picks`, which keeps the copy git's default drops (Q8).
  11. git stopping halfway, `CHERRY_PICK_HEAD` or `MERGE_HEAD` with `--continue`, `--skip` and `--abort`: no event leaves git so. Each commit an event makes, but a merge's, adds a file of its own, which only its copies add too, or is G-0001's status change, which every copy makes alike, so no merge, cherry-pick or rebase meets a conflict; measured 2026-11-29 with aiwf built from `main` at `35356d4a4` and git 2.51.1, with the adapter changed only where each pick's commit on `main` and each ritual append to one shared file, `NOTES.md` and M-0001's file, against the adapter where each writes a file of its own: expected, git stopping on a conflict with the shared files only; observed, `ritual, pick, ritual, merge`, `record, ritual, pick, ritual, merge` and `record, ritual, merge, ritual, recommit, merge` stopping on a merge conflict in M-0001's file, and `record, merge, pick, rebase, recommit, pick` and `record, merge, pick, rebase, pick, recommit, merge` on `NOTES.md`, while with a file of its own each reaches the state the chapter gives, and the chapter's scenarios give the same states either way. `pick` drops a pick whose change is upstream (Q6), and `merge` takes git's message, which the hook accepts, where a merge stamped `aiwf-verb: merge` is refused and left uncommitted (H31). While git is halfway aiwf refuses verbs that change something (C11; H9, H10), named in the chapter's §6.
  12. "Nothing to change" (H8) is the verb's no-op (ADR-0036), which the machine's rule for `record` writes as one that stays (Q4).
  13. `git cherry-pick -x` is a form of `pick` and keeps every trailer (Q17); the isolation check's reading of its line (C26; H26) is the scope machine's.
  14. A wrap merge, `git merge --no-ff --no-commit` and then `git commit` with a ritual's trailers, brings `side`'s records in as `merge` does and records another operation of its own (H32, H33); the machine's `merge` stays plain. A wrap merge committed with `--no-verify` gets no identity (ADR-0057, Consequences). Named in the chapter's §6.
  15. aiwf's hooks are assumed installed (the chapter's §5): each run starts from `aiwf init` in a fresh repository, so the commit-msg and pre-push hooks run the aiwf under test (C65–C68; H44–H46, H48). A verb's own commit fires no commit-msg hook (C10; H1–H6), so a verb writes its identity itself (ADR-0057). A repository without the hooks gives a ritual's commit no identity and a push no check, named in the chapter's §6. The ritual writes a commit the hook accepts, the verb and keys exact (C15–C18; H16–H19).
  16. `HookInstallSHA` is Q16's (G-0794). Finding and refusal codes are what aiwf reports, not states; observe reads only `operation-recorded-twice` (Q1), and the chapter names others where an answer does.
  17. The warning's base is `main`'s upstream, the remote's `main` as the last push left it, which is what "the remote's `main`" means in the states; the setup pushes `main` with `-u` (C69). With no upstream and no `--since` the warning is skipped (C70), named in the chapter's §6 with G-0679; another client's push between steps is a race, which E-0100 leaves out.
  18. Readers observe does not read for the state: `aiwf show`, which reads through history's `entityview.ReadHistory`; the render pass, which builds its own index from one walk of HEAD (H59); `STATUS.md` (H34); the cross-branch views; the pre-commit shape check (H65); and the commit-msg check, which writes the identity (Q5, Q15). History admits a commit by its entity trailer (C4; H56, H57). Observe also reads `aiwf status`'s recent activity, which runs its own `git log`, and reports a divergence when it lists the operation twice; its absence says nothing, since the activity holds only the latest events (`RecentActivityLimit`), so an event can leave it, and the older copy of a repeat with it. The chapter's §7 says ADR-0057 has every reader that lists operations read a repeat once, and that a run checks history for the state and status only for never listing the operation twice.
- **Cases:** none
- **Reason:** each name either follows from an answer above, or names something this machine does not hold, kept out with where it is held: a later machine, the scope machine, the build epic's tests, or the chapter's §6 and §7.
- **Sources this makes wrong:** none
- **Claims settled:** C4, C10, C11, C15–C18, C23–C28, C32, C39–C42, C49, C53, C55–C59, C62, C65–C70, C76–C79; H1–H6, H8–H10, H16–H19, H26, H28, H31–H34, H44–H46, H48, H56, H57, H59, H60, H63, H65; `docs.md` §4 States and values, `docs.md` §4 Events, `docs.md` §4 Readers, `history.md` §5 States and values, `history.md` §5 Events, `history.md` §5 Readers.

## Q19. A branch cut from an unpushed commit

- **Date:** 2026-11-29.
- **Answer:** a branch cut from a commit `main` has not pushed, then rebased onto the remote's `main`, carries a copy of a record only where the rebase re-makes it: where the remote's `main` has moved past the cut, which here only another client's push does, the race E-0100 leaves out (Q18 item 17), or where `main` holds a merge it has not pushed, which the rebase flattens, re-making a record or not according to where it sits beside that merge, as Q22 measures for a pull. Merging a branch that carries such a copy back can record the operation twice with no amend (C55). It is ADR-0057's route: the copy keeps the identity, so it reads once and draws the warning, as any repeat does. The machine does not play it, and the chapter's §6 names it. Q18 item 6 keeps the route where a verb amends the commit the branch was cut from (C76).
- **Cases:** none
- **Reason:** whether the rebase copies depends on whether `main` holds a merge it has not pushed and where the record sits beside it, which no state records, so as an event its result would depend on history; and the route ends where `pick` and then `merge` already go, in `repeated`.
- **Measured 2026-12-02,** aiwf built from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, the adapter's repository: on `main`, `aiwf promote G-0001 addressed --by-commit <the first commit>`, left unpushed, then `git branch b`, on `b` `git rebase origin/main`, and on `main` `git merge --no-ff --no-edit b`. Expected, if such a branch always carried a copy: two records on `main`. Observed: "Current branch b is up to date.", and one record on `main`. After `pick, record, merge` instead, which leaves `main` an unpushed merge: "Successfully rebased and updated refs/heads/b.", and two records on `main` after the merge back. After `record, merge, ritual, pick, merge`, which leaves `main` an unpushed merge with the record in `main`'s own line below it: "Successfully rebased and updated refs/heads/b.", and one record on `main` after the merge back. After `pick, ritual, merge`, then the same promote on `main`, above the unpushed merge: "Successfully rebased and updated refs/heads/b.", and two records of the promote's operation on `main` after the merge back.
- **Sources this makes wrong:** none
- **Claims settled:** C55.

## Q20. A host's merge methods

- **Date:** 2026-11-29.
- **Answer:** each method the transactions model names (`docs/research/transactions/model/RESULTS.md`, "Host settings") acts on the records as one of the machine's events does, or as an earlier answer leaves out. `merge` is the machine's `merge`, and `direct`, which pushes `main` itself, is its `push`. `semi` and `ff` rebase the branch onto `main` before merging where `main` has moved (`docs/research/transactions/model/model.py`, line 1240), which copies its records with their messages, as `pick` does, so a `side` that keeps going after such a merge holds the originals `main`'s history lacks, in `copied`, and its next merge leads to `repeated` (C58). The `+utd` rule sets when a host merges, not what the merge does to the records. The squash methods are Q18 item 7's. No host is played; the chapter's §6 names them.
- **Cases:** none
- **Reason:** a host event would play what `pick` and `merge` already play, at the cost of new readings, and its rebasing merge could only be faked with local git commands.
- **Sources this makes wrong:** none
- **Claims settled:** C58; `docs.md` §4 Events.

## Q21. `git rebase --rebase-merges`

- **Date:** 2026-11-29.
- **Answer:** it keeps the merge commits a plain rebase flattens. `side` holds none of its own here, since merges happen on `main` and `side` gains commits only from `record`, `ritual`, `rebase` and `recommit`, so the machine's `rebase` moves the records the same with it or without. The chapter's §6 names it.
- **Cases:** none
- **Reason:** with nothing to keep, the option cannot change a state.
- **Measured 2026-11-29,** aiwf built from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, the adapter with each event writing a file of its own, played once with `git rebase main` and once with `git rebase --rebase-merges main`. Expected: the same result at every step. Observed: over 92 sequences that hold a `rebase`, the chapter's paths among them and some where `main` holds merge commits, the same answer, state and record counts on `main`, `main..side` and `origin/main` at every step.
- **Sources this makes wrong:** none
- **Claims settled:** `docs.md` §4 Events.

## Q22. `git pull`

- **Date:** 2026-11-29.
- **Answer:** with one client the remote's `main` holds nothing `main` lacks, so a merging `git pull` changes nothing in any state. `git pull --rebase` changes nothing where `main` holds no merge it has not pushed. Where it holds one, the rebase flattens it and can re-make a record, which keeps its identity; which records it re-makes depends on where they sit beside that merge. From `once`, a re-made record leaves `side`'s record one that `main`'s history lacks, in `copied`, and merging `side` again records the operation twice; where the record is not re-made, `once` stays. From `repeated`, git skips a re-made record whose change `main` already has, so `main` is back to one record, in `copied`. `--rebase=merges` keeps the merge, and with it every record. A pull after another client's push is the race E-0100 leaves out (Q18 item 17), and one after a lost push reply is M-0366's (Q18 item 6). The commit C56 has replayed, which records the operation together with other changes, is M-0366's commit that records several operations, or Q18 item 2's two records whose changes differ. The chapter's §6 names it, and its O4 notes that the pull can take a record away or re-make one.
- **Cases:** none
- **Reason:** whether the pull acts depends on whether `main` holds a merge it has not pushed and where the records sit beside it, which no state records, so as an event its result would depend on history, as an amend of `side`'s last commit alone would (Q7). Under ADR-0057 a re-made record keeps its identity, so it reads once and draws the warning, as any repeat does, and a record the pull takes away leaves the operation recorded once.
- **Measured 2026-11-29,** aiwf built from `main` at `35356d4a4`, git 2.51.1, Linux devcontainer, the adapter with each event writing a file of its own. After each of `record`; `record, pick`; `record, merge`; `record, merge, push`; `record, pick, merge`; `record, pick, merge, push`; `record, merge, recommit`; `record, pick, push`; and `pick, merge`: `git pull --rebase -q`, then `git pull --no-rebase --no-edit -q`. Expected: `main` unchanged. Observed: every pull exited 0 and left `main` unchanged, except `git pull --rebase` after `record, pick, merge`, in `repeated`, which moved `main` and left `copied`. After `record, pick, merge`, `record, merge, recommit, merge` and `record, pick, push, merge`, each in `repeated` with one unpushed merge, `git pull --rebase` left one record, the one in `main`'s own line, and `git pull --rebase=merges` left both.
- **Measured 2026-12-02,** the same build and adapter, in `once`: after `record, merge`, with no unpushed merge, `git pull --rebase -q` exited 0 and left `once`; after `pick, record, merge` and after `pick, ritual, merge`, each with one unpushed merge, it exited 0 and left `copied`, the records on `main`, `main..side` and `origin/main` going from 1, 0 and 0 to 1, 1 and 0, and a following `merge` left `repeated`; after `pick, record, merge` it re-made the record, `0b7ce71` becoming `e2c0a78`, and kept `main`'s own `018f8cd`. After `record, merge, ritual, pick, merge` and after `ritual, merge, ritual, pick, merge`, each with one unpushed merge and the record in `main`'s own line below it, it exited 0, kept the record's SHA, and left `once`, as did a following `merge`. After `pick, ritual, merge, record, pick, rebase`, following the record's operation, picked onto `main` above the unpushed merge, it left `copied`, the counts going from 1, 0 and 0 to 1, 1 and 0, and a following `merge` left two records on `main`.
- **Sources this makes wrong:** none
- **Claims settled:** C56.
