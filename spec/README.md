# spec/

Models of aiwf's state machines, made with [verifier-kit](https://github.com/23min/verifier-kit) (E-0100). Each machine has a folder, `spec/<machine>/`, holding its audit, its chapter, its readings and the answers to their questions, the ratified `spine.yaml` with its drawing, and the record of a comparison with the `aiwf` binary: `conform.expected`, the run's error lines, each divergence classified, and `conform.md`, the facts of the run. `spine conform` makes that comparison through `conformance/adapter_<machine>.py` at the repository root, which plays each event against `aiwf` and is started by the line in `conformance/adapter_<machine>.cmd`. A machine's state and event names are its own; the glossary in §1 of its chapter says what each is in aiwf's and git's terms.

`spec/operation/` models the records of one operation. Its audit also cites `spec/scope/`, a model of the scopes that `aiwf authorize` opened; ADR-0059 removed both, and git history keeps the model.

## Running verifier-kit

verifier-kit is not installed in this repository. It runs from a checkout outside it, at the release E-0100 pins, v0.5.0 (E-0100, §Constraints), and needs Go 1.27. The container pins every `go` command to CI's Go, so the `verify` command below sets `GOTOOLCHAIN=auto`, which lets the image's newer Go build verifier-kit. With `$VK` the checkout's absolute path:

```sh
git clone -q https://github.com/23min/verifier-kit.git "$VK"
git -C "$VK" checkout -q v0.5.0
```

The adapters play `aiwf` as they find it on `PATH`, so build the one to compare into a folder of its own, `$AIWF_BIN` here; each `spec/<m>/conform.md` names the commit its run used. Then, from this repository's root:

```sh
GOTOOLCHAIN=auto PATH="$AIWF_BIN:$PATH" "$VK/verify" "$PWD"
python3 spec/check.py <m> "$VK"
```

`verify` builds `spine` and itself into the checkout, then, for each machine under `spec/`, checks that the spine is sound, plays it against `aiwf` through `conformance/adapter_<m>.py` at the margin in `conformance/margin_<m>` (1 without the file) and compares the run's error lines with `spec/<m>/conform.expected`, and checks the drawing. Each machine passes on a line `ok    <m>: code matches its record at margin <K>, …`. `verify` still exits 1, on its content checks, as this repository has no `checks/run.cmd`; writing content checks is outside E-0100. A machine at margin 3 takes hours; each `spec/<m>/conform.md` gives its run's time. The adapter's header says what it needs from `aiwf`, and where it puts its throwaway repositories.

A record is made from one deep run, from the repository's root:

```sh
PATH="$VK/tools:$AIWF_BIN:$PATH" "$VK/tools/bin/spine" conform spec/<m>/spine.yaml \
  --adapter-cmd "$(cat conformance/adapter_<m>.cmd)" --margin 3 > run.out; echo "exit $?" >> run.out
grep '^error' run.out
```

`run.out` keeps the coverage line and the exit code `conform.md` records; its `error` lines are the record.

`check.py` checks what `verify` leaves unchecked in a machine's records: the forms verifier-kit's `docs/reference/records.md` gives them, and the rules E-0100 adds, as its header lists. It exits 1 when one fails. After a change to `check.py` or to a record's text, `python3 spec/check_test.py "$VK"` breaks the records one at a time on a throwaway clone and exits 1 unless each break fails the check it names; a new check gets a break there, and a break whose text a record no longer holds stops the test with an error, at the break after the last one it printed, to be given the record's new text. E-0100 owns `check.py`, `check_test.py` and the adapters, and then the first build epic that makes `spine conform` its done-check (M-0365 and M-0367, Reviewer notes); that epic takes up installing verifier-kit (E-0100, §"Open questions"). `check.py` and `check_test.py` retire when that epic closes, unless it keeps them and names their next owner and what retires them.
