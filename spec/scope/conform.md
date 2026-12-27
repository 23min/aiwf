# The scope spine against today's aiwf

## The run

- **Date:** 2026-12-26, started 10:09:04 UTC; run time 2 h 23 min 22 s.
- **verifier-kit:** v0.5.0 at `cafe2ef1bed6845de7f01e1b8c4cfe842821a9fa`, `spine` built from a
  checkout outside this repository, as `spec/README.md` says.
- **The code:** `aiwf`, built with `go build ./cmd/aiwf` from an export of `main` at
  `80062c7ca`; it reports its version as `(devel)`.
- **Environment:** Linux devcontainer (kernel 7.0.14-linuxkit), git 2.51.1, Python 3.12.3;
  `aiwf` built by go1.25.12 and `spine` by go1.27.4.
- **Inputs (git hash-object):** `spec/scope/spine.yaml` `a59a43ec317fd87a55d40a7e5e10407df22913f5`,
  `conformance/adapter_scope.py` `55581ec26aa222dd13cf043b9b0b7136c81da245`.
- **Command,** from the root of an export of this branch at `9ebe43a1c`, with the verifier-kit
  checkout's `tools/` and the folder holding that `aiwf` first on `PATH`:
  `"$VK/tools/bin/spine" conform spec/scope/spine.yaml --adapter-cmd "adapter_shim.py conformance/adapter_scope.py" --margin 3`.
  The margin chosen is 3, in `conformance/margin_scope`: `./verify` passes at margin 3, and at
  margins 1 and 2 reports lines of this record it does not reproduce.
- **Expected,** written before the run: exactly the error lines `conform.expected` held from the
  run of 2026-12-13, as the adapter has changed since only in the environment it gives git and
  `aiwf`.
- **Observed:** exit 1,
  `info    coverage           6280 sequences, margin 3: 50 of 50 state/event/variable cases exercised`.
