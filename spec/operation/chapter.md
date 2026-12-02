# operation: one aiwf operation, from the branch it is recorded on to main

aiwf tracks planning state as markdown files in a git repository. Each change it makes, an operation, is recorded as a commit whose trailers name the verb, the entity and the actor, and `aiwf history` lists an entity's operations from `git log`. This chapter says how the records of one operation, made on a branch, move between states as a person and git copy, merge, rebase, re-make and push them, and what `aiwf history` and `aiwf check` on `main` then show, as ADR-0057 has it for an operation recorded from its release on: every operation carries a random identity, `aiwf-op-id`, which each copy of its record keeps; readers read a repeated identity once; and `aiwf check` warns when `main` records one more than once where its upstream records it at most once.

It is taken from aiwf's records: ADR-0036, ADR-0056, ADR-0057, ADR-0058, CLAUDE.md, E-0100, the gaps it cites, and the maintainer's answers in `spec/operation/audit/decisions.md` (cited as Q1 and on), which settle where those records and aiwf's history disagree. The claims behind the answers are in `audit/docs.md` and `audit/history.md`. The answers to the questions the chapter's readings raised are in `spec/operation/answers.md`, cited as "answers.md, Q1" and on.

## 1. Glossary

The rest of this chapter uses only these names for the states and events.

Things:

- **person**: `human/t`, who runs every step.
- **main**: the repository's trunk. It is checked out when each step starts and ends, and the readers run on it.
- **the remote's main**: `main` on the remote as the last push left it. It is `main`'s upstream, and so the base of the range the warning reads (Q18.17).
- **side**: a branch cut from `main` before the first step. The person's verbs and rituals commit on it.
- **the operation**: the one operation the machine follows, recorded by the first record or ritual from none (Q5, Q8). A later step can record another operation, which changes none of the states.
- **a record**: a commit that records the operation: the first, and each copy made from it by a cherry-pick, a rebase or a recommit, which keeps its message and with it its identity (ADR-0057, Decision; Q17). "Recorded twice" means `main` holds two records (Q18.1).

States:

- **none**: no record exists.
- **aside**: `side` holds a record, and `main` holds none.
- **copied**: `main` holds one record, and `side` holds a record that `main`'s history lacks.
- **once**: `main` holds one record, and `side` holds none that `main`'s history lacks.
- **repeated**: `main` holds two or more records, and the remote's `main` at most one.
- **settled**: `main` and the remote's `main` each hold two or more records.

Every run starts in none. Settled is a fact: a record the remote holds stays there, since no step rewrites the remote's `main` (§6, force-push). The other states are policy: what `main`'s readers show in each is ADR-0057's choice, which a later decision can change.

Events. Each is one thing the person or git does:

- **record**: on `side`, the person runs `aiwf promote G-0001 addressed --by-commit <the repository's first commit>`, a status change of the gap (Q4).
- **ritual**: on `side`, the person adds a file of its own (Q18.11) and commits it with `git commit -m "chore(milestone): wrap M-0001 — First milestone" --trailer "aiwf-verb: wrap-milestone" --trailer "aiwf-entity: M-0001" --trailer "aiwf-actor: human/t"`, the message and trailers of a milestone wrap's commit.
- **pick**: `main` gains a commit that adds a file of its own (Q18.11), and then the commits `side` holds that `main`'s history lacks are cherry-picked onto `main` with `git cherry-pick --empty=drop`, which drops one whose change `main` already has. Where `side` holds none, nothing is picked (Q6).
- **merge**: on `main`, `git merge --no-edit side`: a fast-forward where git can make one, otherwise a merge commit with git's message (Q8; Q18.9).
- **rebase**: `side` is rebased onto `main` with `git rebase main`, which skips a commit whose change `main` already has (Q8).
- **recommit**: on `side`, the person re-makes the newest record in `side`'s history, its message and change kept and its SHA new, and the commits after it on `side` are re-made on top of it: with `git commit --amend --no-edit` where the record is `side`'s last commit, and otherwise as an interactive rebase that stops at the record and changes nothing. Where `side`'s history holds no record, nothing is re-made (Q7, Q18.6).
- **push**: on `main`, `git push origin main`, through aiwf's pre-push hook (Q2, Q18.15).

Variables: none. Outputs: none.

## 2. The process

Each event is one step. A step is allowed or refused; no step here is refused. An allowed step either moves to another state, or leaves the state as it is; one that leaves it because what it asks for already holds is a no-op, which succeeds, exits 0 and makes no commit (CLAUDE.md, commitment 7; ADR-0036).

### 2.1 Recording the operation

1. From none, record moves to aside: the verb commits the record on `side` and writes its identity itself (ADR-0057, Decision).
2. From none, ritual moves to aside: the commit-msg hook gives the ritual's message an identity, since it carries `aiwf-verb` and no `aiwf-op-id` (ADR-0057, Decision; Q5).
3. In every other state, record leaves the state as it is. Where the operation is the verb's, it is a no-op: G-0001 is already `addressed`. Where it is a ritual's, the first record finds G-0001 still `open` and commits its status change on `side`, which records another operation, and each later one is a no-op (Q4).
4. In every other state, ritual commits on `side` and records another operation, and the state stays as it is (Q5).

### 2.2 Copying to main

5. From aside, pick moves to copied: the copy on `main` keeps the record's message, and with it its identity (Q8).
6. In none, copied, once, repeated and settled, pick copies no record, and the state stays as it is: `side` holds no record `main`'s history lacks, or only records whose change `main` already has, which `--empty=drop` drops (Q6).

### 2.3 Merging side

7. From aside, merge moves to once, by a fast-forward or by a merge commit, which carries no aiwf trailer and records nothing (Q8).
8. From copied, merge moves to repeated: `main` gains `side`'s record beside its copy (ADR-0057, Consequences; Q1).
9. In none, once, repeated and settled, merge leaves the state as it is (Q3, Q8).

### 2.4 Rebasing side

10. From copied, rebase moves to once: git skips `side`'s record as already applied (Q8).
11. In none, aside, once, repeated and settled, rebase leaves the state as it is. In aside, where `main` has moved, the record gets a new SHA and keeps its message (Q8, Q12).

### 2.5 Re-making the record

12. From once, recommit moves to copied: the re-made commit is a record `main`'s history lacks (Q7).
13. In none, aside, copied, repeated and settled, recommit leaves the state as it is. In none there is no record to re-make (Q3, Q7).

### 2.6 Pushing main

14. From repeated, push moves to settled: the push goes through, and the remote's `main` gains `main`'s records (Q2).
15. In every other state, push leaves the state as it is, and the remote's `main` gains what `main` holds (Q8).

### 2.7 What main's readers show

16. In none and aside, `aiwf history` of the operation's entity, G-0001 for a record's and M-0001 for a ritual's, does not list the operation, and `aiwf check` gives no warning about it (Q8).
17. In copied and once, `aiwf history` lists the operation once, and `aiwf check` gives no warning about it (Q8).
18. In repeated, `aiwf history` lists the operation once, and `aiwf check` warns `operation-recorded-twice`, naming the identity and its commits (Q1).
19. In settled, `aiwf history` lists the operation once, and `aiwf check` gives no warning about it: the remote's `main`, the range's base, already holds two records (Q3, Q8).
20. In no state does `aiwf status` list the operation twice among its recent activity (Q18.18).

## 3. What must hold

- **O1. main lists the operation at most once.** In every state, `aiwf history` and `aiwf status` on `main` list the operation once or not at all.
- **O2. The warning shows only in repeated.** `aiwf check` warns `operation-recorded-twice` about the operation in repeated, and in no other state.
- **O3. Nothing is refused.** Every step is allowed in every state, and a push goes through in every state.
- **O4. No step takes a record away.** Once `main` holds a record, no step returns to none or aside; once it holds two, no step returns to copied or once; nothing leaves settled. A `git pull --rebase`, which is no step here, can take one away or re-make one before a push (§6). Settled is not final: §2 decides every step there, and each leaves settled as it is (answers.md, Q1).
- **O5. Asking for what already holds changes nothing.** Where the operation is the verb's, record in any state but none is a no-op.

## 4. Scenarios

Each starts in none. A note names the answer that decides a step.

| ID | Steps | The state after each step |
|---|---|---|
| P01 | record, pick, merge, push | aside, copied, repeated, settled (ADR-0057, Context; Q1, Q2) |
| P02 | record, merge, push | aside, once, once (Q8) |
| P03 | record, pick, rebase, merge | aside, copied, once, once (Q8) |
| P04 | record, merge, recommit, merge, push | aside, once, copied, repeated, settled (Q7) |
| P05 | ritual, pick, merge, push | aside, copied, repeated, settled (Q5, Q1, Q2) |
| P06 | record, record, merge | aside, aside (no-op), once (Q4) |
| P07 | record, ritual, pick, merge | aside, aside, copied, repeated (Q5) |
| P08 | pick, merge, rebase, recommit, push | none, none, none, none, none (Q6, Q7, Q8) |
| P09 | record, pick, pick, merge | aside, copied, copied, repeated (Q6) |
| P10 | record, pick, merge, recommit, merge | aside, copied, repeated, repeated, repeated (Q3) |
| P11 | record, pick, merge, push, recommit, merge, push | aside, copied, repeated, settled, settled, settled, settled (Q3) |
| P12 | record, rebase, merge | aside, aside, once (Q8) |
| P13 | record, pick, push, merge, push | aside, copied, copied, repeated, settled (Q1, Q2, Q8) |
| P14 | ritual, ritual, merge | aside, aside, once (Q5) |

## 5. Assumptions

- Each run starts in a fresh repository with a bare remote: `aiwf init` with its hooks installed, a gap G-0001 at `open`, an epic E-0001 and a milestone M-0001 under it at `draft`, committed on `main` and pushed with `git push -u`, so the remote's `main` is `main`'s upstream (Q18.15, Q18.17). `side` is cut from `main` after that push.
- Every aiwf that writes or reads a record is from ADR-0057's release on, so every record carries an identity: a verb writes it, and the commit-msg hook adds it to a ritual's message (ADR-0057, Decision; Q18.3). No step commits with `--no-verify` (Q15).
- The ritual's message carries the trailer keys exactly and a verb the commit-msg hook accepts (Q18.15).
- Each commit a step makes, but a merge's, either adds a file of its own, which only its copies add too, or is G-0001's status change, which every copy makes alike, so no merge, cherry-pick or rebase meets a conflict (Q18.11).
- Each git step takes git's defaults where its event names none: a merge keeps git's message, and a rebase runs without `--reapply-cherry-picks` or `--reset-author-date` (Q18.10).
- The clock moves between steps, so each commit a step makes is dated after the step before, and a recommit's SHA is new.
- One client plays one sequence of steps at a time, and nothing else pushes to the remote (E-0100, §"Out of scope"; Q18.17).

## 6. Not covered

Left out of the machine, each with the answer that leaves it out:

- **Records without an identity**, made before ADR-0057's release, by an older aiwf or with `--no-verify`, which aiwf reads as it did before that release. The epic that builds ADR-0057 adds a unit test that its readers still read such a record one event per commit, with no warning (Q1, Q15, Q18.3).
- **Other kinds of operation**: a verb that records an event rather than a status, such as `authorize`, `acknowledge mistag` or `--audit-only`, which commits again when re-run, a second operation (Q4; G-0459); a copy of an `authorize` commit, one scope and one operation (Q13); a copy of an `add`, which leaves the entity on two branches; and an exemption recorded by `aiwf acknowledge illegal`, which counts only where it sits in history. ADR-0057's rule is the same for each kind (Q18.5).
- **Two records of one identity whose changes differ**, after an amend that edited files or a cherry-pick whose conflict was resolved otherwise. Readers read the first's change alone, though the warning names both commits: a limit of ADR-0057 (Q18.2).
- **Commits that record several operations**: ADR-0058's verb amend, its `aiwf-op-time` and trailer groups, its rule for when a verb amends, and the routes by which its amend records an operation twice, which the verb commit output machine (M-0366) plays (Q14, Q18.6).
- **Squash** in every form, `git rebase -i` squash, fixup and `--autosquash`, `git merge --squash`, a host's squash merge and a squash that keeps only the title, which M-0366 takes, with G-0744 and G-0792 for how the readers treat the operations it drops (Q17, Q18.7).
- **Other git steps**: merging `main` into `side`, which changes nothing on `main`; a force-push, which rewrites the remote's `main` and can take records from the warning's base, and which aiwf never makes; a revert, a commit with no aiwf trailer that undoes the change while history still lists the operation; `aiwf reallocate`, after which history follows the entity's earlier ids; `git rebase --reset-author-date`; `git rebase --reapply-cherry-picks`, which keeps the copy git's default drops; `git rebase --rebase-merges`, which keeps the merges a branch holds, of which `side` holds none of its own here, so it moves the records as rebase does; `git cherry-pick -x`, which keeps every trailer; and `--ff-only` and `--no-ff` merges (Q17, Q18.9, Q18.10, Q18.13, Q21).
- **git stopping halfway**, with `CHERRY_PICK_HEAD` or `MERGE_HEAD` and `--continue`, `--skip` or `--abort`, while which aiwf refuses verbs that change something. No event leaves git so (Q18.11).
- **A wrap merge**, `git merge --no-ff --no-commit` and then `git commit` with a ritual's trailers, which brings `side`'s records in as merge does and records another operation of its own (Q18.14).
- **A repository without aiwf's hooks**, where a ritual's commit gets no identity and a push no check (Q18.15).
- **A branch cut from an unpushed commit** of `main` and rebased onto the remote's `main`, which copies a record where the remote's `main` has moved past the cut, a race here, or where the record came into `main` through a merge not yet pushed, which the rebase flattens; merging the branch back then records the operation twice, as pick and then merge do here (Q19).
- **A host's merge methods**: its `merge` is merge, and `direct`, pushing `main` itself, is push. `semi` and `ff` rebase the branch onto `main` before merging where `main` has moved, which copies its records as pick does, so a `side` that keeps going after such a merge is in copied. The `+utd` rule sets when a host merges, not what the merge does to the records, and the squash methods are M-0366's. No host is played here (Q20).
- **`git pull`**: a merging pull changes nothing here, since the remote's `main` holds nothing `main` lacks. A pull with rebase changes nothing either where `main` holds no merge it has not pushed; where it holds one, the rebase flattens it, keeping the commits in `main`'s own line and re-making the ones the merge brought in. In once, a record the merge brought in from `side` is re-made, which leaves copied, so merging `side` again records the operation twice; one in `main`'s own line stays, and so does once. In repeated git skips the record whose change `main` already has, which leaves copied too. `--rebase=merges` keeps the merge. A pull after another client's push is a race, and one after a lost push reply is M-0366's (Q22).
- **No upstream and no `--since`**, with which the warning is skipped (G-0679), and **another client's push** between steps, a race (Q18.17).
- **Commits on other branches** that `aiwf check` reports, such as an illegal status change (Q9; G-0795), and an `aiwf-verb` that is no verb's or ritual's (Q16; G-0794).
- **Who made a commit**, a person or an agent, the scope's states, and the isolation findings for an amended or copied agent commit, which are the scope machine's (Q18.4).
- **Names with no event behind them**: fold, submit, a side ref and batch, designs ADR-0058's alternatives reject, and the transactions model's marks (Q18.8).

## 7. What the lifecycle does not show

- Which record `aiwf history` shows. ADR-0057 counts the first in history order, which after a cherry-pick and a recommit can be the copy on `main`; every event here makes only identical copies, so which one history shows changes no state, and no run checks it (Q18.2).
- The identity, the trailers and what a warning prints beyond its name. The machine has no outputs.
- Whether an allowed step made a commit. A no-op makes none (§2), while ritual, and the first record where the operation is a ritual's, make one and leave the state as it is; `spine conform` sees a no-op and a step that stays alike, so no run checks which a step made.
- Readers other than `aiwf history`, `aiwf check` and `aiwf status`: `aiwf show`, the render pass, `STATUS.md`, the cross-branch views, the pre-commit shape check and the commit-msg check (Q18.18). ADR-0057 has every reader that lists operations read a repeated identity once; a run checks `aiwf history` for the state and `aiwf status` only for never listing the operation twice, since its recent activity holds only the latest events, so the operation can leave it, and the older copy of a repeat with it (Q18.18).
- Where this machine meets the others: an `authorize` commit opens a scope and is an operation; the scope machine's copy records each earlier agent act twice, which neither machine's run observes; and M-0366's amended commit carries both identities. M-0366 plays a copy of a commit that records an agent act (Q18.4).
