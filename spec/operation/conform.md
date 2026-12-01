# The operation spine against today's aiwf

`spine conform` played `spine.yaml` against the `aiwf` binary through `conformance/adapter_operation.py`, and the divergence it reported is classified below as the change ADR-0057 makes (M-0365/AC-4).

## The run

- **Date:** 2026-11-29, started 15:09:29 UTC; run time 1623 seconds.
- **verifier-kit:** v0.3.3 at `0952e0f`, a clone with `spine` built as `spec/README.md` says.
- **aiwf:** `(devel)`, built with `go build ./cmd/aiwf` from an export of `main` at `35356d4a4`, every file of which it holds unchanged. `main` was at `c26f69b65` when the run began. Outside `work/` that differs from `35356d4a4` only by G-0793's fix (`e9e12a712`), which refuses a trailer value that spans lines. Played the same day through this adapter, an `aiwf` built from `c26f69b65` gave the same answers and states as this one on the chapter's scenarios and on the sequences `audit/decisions.md` Q18 item 11 names.
- **Environment:** Linux devcontainer, git 2.51.1, Python 3.12.3; `aiwf` built by go1.25.12 and `spine` by go1.27.1.
- **Inputs (git hash-object):** `spec/operation/spine.yaml` `04752fa3bb06ceedd252f70598546b3e6b9d7811`, `conformance/adapter_operation.py` `5fb829669664c66dda0949a466c3cc42f49a4890`.
- **Command,** from the repository root, with `$VK` the verifier-kit checkout and its `tools/` and the folder holding that `aiwf` first on `PATH`, as `spec/README.md` gives it:

  ```
  "$VK/tools/bin/spine" conform spec/operation/spine.yaml --margin 2 \
    --adapter-cmd "adapter_shim.py conformance/adapter_operation.py"
  ```

- **Expected:** a divergence where the records first reach repeated, since today's aiwf lists an operation recorded twice as two events and has no `operation-recorded-twice` warning (ADR-0057, Context), and with it no case tried from repeated or settled: conform ends a sequence at its first divergence, and settled is reached only through repeated.
- **Observed:** exit 1:

```
error   diverges           copied/merge: after record() -> pick() -> merge(): spine expects ok in repeated, code gave ok in repeated; history lists it 2 times, check does not warn, status lists it 2 times
error   untried-case       repeated/record: not tried: the code diverged on the way to repeated
error   untried-case       repeated/ritual: not tried: the code diverged on the way to repeated
error   untried-case       repeated/pick: not tried: the code diverged on the way to repeated
error   untried-case       repeated/merge: not tried: the code diverged on the way to repeated
error   untried-case       repeated/rebase: not tried: the code diverged on the way to repeated
error   untried-case       repeated/recommit: not tried: the code diverged on the way to repeated
error   untried-case       repeated/push: not tried: the code diverged on the way to repeated
error   untried-case       settled/record: not tried: the code diverged on the way to settled
error   untried-case       settled/ritual: not tried: the code diverged on the way to settled
error   untried-case       settled/pick: not tried: the code diverged on the way to settled
error   untried-case       settled/merge: not tried: the code diverged on the way to settled
error   untried-case       settled/rebase: not tried: the code diverged on the way to settled
error   untried-case       settled/recommit: not tried: the code diverged on the way to settled
error   untried-case       settled/push: not tried: the code diverged on the way to settled
info    coverage           1344 sequences, margin 2: 28 of 42 state/event/variable cases exercised
-- 15 errors, 16 findings
```

## Classification

**The change ADR-0057 makes.** Its §Consequences: "A cherry-picked verb commit merged beside its original reads as one operation and draws a warning, where today it reads as two and draws nothing." Its Decision has `aiwf status` among the readers that read a repeated identity once.

| Case | What aiwf did | Recorded by |
|---|---|---|
| copied/merge | `aiwf history` and `aiwf status` list the operation twice, and `aiwf check` gives no `operation-recorded-twice` | ADR-0057 |

**Not tried.** The run's untried cases are every case of repeated and of settled: every path to repeated ends at the divergence above, and settled is reached only through repeated. A conform run reaches them once aiwf reads a repeat once, as ADR-0057 has it. The history reader's grid played every event from both states, with aiwf built from this branch at `1df524362` and with a pick and an amend that differ from the spine's pick and recommit (`audit/decisions.md`, Q6, Q7): record a no-op (H8), ritual a further commit on side (H21), pick an empty range (H24), merge and rebase leaving the state (H30, H38), amend a further record on side (H42), the push from repeated accepted (H49) and the one from settled sending nothing (H51).
