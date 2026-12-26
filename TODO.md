# TODO

Personal scratchpad. Two sections, two disciplines:

- **Don't forget** — append one line; delete when done. Never reordered.
- **Next, in order** — dated, and **replaced wholesale** on each refresh, never
  appended to. An ordering that can only grow stops being an index. It orders and
  names; it does not size. Whether something is a patch, a milestone or an epic
  is a planning judgment that churns with membership, and belongs where the
  planning happens.

Nothing here is a record. A decision goes to a `D-NNNN` entity, a declined gap
to that gap's own disposition, an operating rule to the shipped guidance — each
queryable, diffable, and reachable by someone who never opens this file. What
belongs here is ordering and recall: what to do next, and what not to lose
before it becomes an entity.

Claude may reconcile *Next, in order* against live tree state and propose a
delta — terminal entries dropped, new entities placed, moves justified — and
writes only what you accept. A cluster's thesis is the stable part; membership
churns beneath it. Each cluster leads with what it is about; each gap gets one
line saying what it is.

## Don't forget

- any more tdd related?
- Area skill perhaps too big?
- Do we have anything in CLAUDE.md that really should belong in shipped surfaces?
- E-0019 and ADR-0001 both still `proposed` — deferred, no forcing function yet
- `readStatusAt` and the walker's path-resolving fallback arm are dead in
  production — reachable only through conditions no BulkRevwalk flag produces.
  Annotated rather than deleted, deliberately; nothing tracks the choice

## Next, in order (2026-12-26)

The defect clusters are not reconciled into this ordering; they interleave as
patches. The last ordering that placed them is at `git show 417f992f7:TODO.md`.

1. **Wrap E-0100** once M-0367's review passes. M-0366, the amend model, is
   placed at the wrap: it is only worth modeling if step 5 still wants amend.
2. **Epic: remove `aiwf authorize` and scopes.** An agent is gated only when it
   declares itself with `--actor`, so scopes guarantee nothing mechanically, and
   none has been opened since July. Keep actor identity, `--force` requiring a
   human, and the untrailered-entity audit. Cancels ADR-0056 and E-0019; the
   open scope gaps close with the feature.
3. **Epic: evidence for acceptance criteria replaces TDD phases.** A test prints
   `aiwf:pins M-NNNN/AC-N`; `aiwf check` refuses a met criterion with no pinned
   test; criteria are accepted at wrap in one commit; `tdd_phase`, `--phase`,
   `acs-tdd-audit` and the `aiwf-tests:` trailer retire. The ADR also records
   the later steps: test evidence keyed to the tested tree and checked at
   pre-push (decided after timing `make test`), and mutation runs at wrap only
   if a pinned test that cannot fail gets through.
4. **Measure** planning commits per milestone on a milestone or two run under
   the new flow.
5. **Decide** whether to build ADR-0057 (operation ids) and ADR-0058 (amend).
   Both name ADR-0056, so both are revised after step 2.

Open, not yet decided:

- whether accepting criteria must be a commit signed with a key that needs
  physical presence;
- whether aiwf is next used on another project, so that project's friction
  decides what aiwf needs.
