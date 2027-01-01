---
id: G-0651
title: Backticked prose in a flag usage string renders as its value placeholder
status: open
priority: low
discovered_in: M-0325
---
## What's missing

Cobra reads a backtick-quoted span inside a flag's usage string as the name of that
flag's *value placeholder*. Several `aiwf` flags quote a command or an example value
that way, so `--help` prints the quoted phrase where the value's type should be.

Measured against `aiwf` built from `6a7be3aab`:

```
$ aiwf add --help
      --fetch git fetch --all   before allocating the id, ...
      --title aiwf add ac       entity title (required; ...
$ aiwf promote --help
      --reason aiwf history    free-form prose explaining why; ...
```

Expected `--title stringArray`, `--reason string` and a bare `--fetch`, the type names
pflag prints for a usage string with no backticks. Observed the phrase from the usage
text instead. The `--reason` of `cancel`, `edit-body`, `retitle`, `milestone depends-on` and
`milestone tdd` is affected the same way. The registrations are in each verb's package
under `internal/cli/`; each offender is a usage string containing a backticked span.

## Why it matters

`--help` is one of the four channels the kernel's AI-discoverability rule names, and
here it states something false about the interface it documents: a reader — human or
assistant — sees `--fetch git fetch --all` and has no way to tell that the flag takes
no value. `--title aiwf add ac` reads as though the title flag accepts a command. Nothing
detects the class: the help-banner drift test checks that a flag is *mentioned* in
the hand-written banner, and the completion drift test checks that a completion
function is *registered*; neither reads the rendered flag table.
