# The scope spine against today's aiwf

## The run

- **Date:** 2026-12-13, started 21:11:50 UTC; run time 1 h 47 min 8 s.
- **verifier-kit:** v0.5.0 at `cafe2ef1bed6845de7f01e1b8c4cfe842821a9fa`, `spine` built from a
  checkout outside this repository, as `spec/README.md` says.
- **The code:** `aiwf`, built with `go build ./cmd/aiwf` from an export of `main` at
  `80062c7ca`; it reports its version as `(devel)`.
- **Environment:** Linux devcontainer (kernel 7.0.14-linuxkit), git 2.51.1, Python 3.12.3;
  `aiwf` built by go1.25.12 and `spine` by go1.27.4.
- **Inputs (git hash-object):** `spec/scope/spine.yaml` `a59a43ec317fd87a55d40a7e5e10407df22913f5`,
  `conformance/adapter_scope.py` `7134133e9ed50dbe52c7f5066aba054943faff92`.
- **Command,** from the root of an export of this branch at `4f6a76f06`, with the verifier-kit
  checkout's `tools/` and the folder holding that `aiwf` first on `PATH`:
  `"$VK/tools/bin/spine" conform spec/scope/spine.yaml --adapter-cmd "adapter_shim.py conformance/adapter_scope.py" --margin 3`.
  The margin chosen is 3, in `conformance/margin_scope`: `./verify` passes at margin 3, and at
  margins 1 and 2 reports lines of this record it does not reproduce.
- **Expected,** written before the run: every divergence of the margin 2 runs, the 14 that
  margin 1 gives and the ones at active/check (G-0751) and paused/rebase (G-0752), each the
  change ADR-0056 makes or a defect a gap records; whatever further divergence only a third
  step past each state reaches, unknown; and no untried case, since margin 1 already tries every
  case.
- **Observed:** exit 1,
  `info    coverage           6280 sequences, margin 3: 50 of 50 state/event/variable cases exercised`.
