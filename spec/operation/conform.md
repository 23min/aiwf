# The operation spine against today's aiwf

## The run

- **Date:** 2026-12-13, started 21:11:53 UTC; run time 2 h 35 min 44 s.
- **verifier-kit:** v0.5.0 at `cafe2ef1bed6845de7f01e1b8c4cfe842821a9fa`, `spine` built from a
  checkout outside this repository, as `spec/README.md` says.
- **The code:** `aiwf`, built with `go build ./cmd/aiwf` from an export of `main` at
  `80062c7ca`; it reports its version as `(devel)`.
- **Environment:** Linux devcontainer (kernel 7.0.14-linuxkit), git 2.51.1, Python 3.12.3;
  `aiwf` built by go1.25.12 and `spine` by go1.27.4.
- **Inputs (git hash-object):** `spec/operation/spine.yaml`
  `5697047898c2946a1b99a974dc458b7eb6f3623b`, `conformance/adapter_operation.py`
  `5fb829669664c66dda0949a466c3cc42f49a4890`.
- **Command,** from the root of an export of this branch at `4f6a76f06`, with the verifier-kit
  checkout's `tools/` and the folder holding that `aiwf` first on `PATH`:
  `"$VK/tools/bin/spine" conform spec/operation/spine.yaml --adapter-cmd "adapter_shim.py conformance/adapter_operation.py" --margin 3`.
  The margin chosen is 1, so there is no `conformance/margin_operation`: `./verify` passes at
  margin 1.
- **Expected,** written before the run: the one divergence at copied/merge, the change ADR-0057
  makes, since today's `aiwf` lists an operation recorded twice as two events and gives no
  `operation-recorded-twice` warning, and every case of repeated and settled untried, as at
  margins 1 and 2.
- **Observed:** exit 1,
  `info    coverage           8981 sequences, margin 3: 28 of 42 state/event/variable cases exercised`.
