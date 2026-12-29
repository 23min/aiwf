---
id: G-0796
title: Verbs write aiwf-principal without the write-time human/<id> shape check
status: addressed
addressed_by_commit:
    - f98c5bdb6
---
## What's missing

`docs/design/provenance-model.md:104-109` lists `aiwf-principal:` among the trailers
"Validated at write time by the verb (refuse on shape mismatch)", with the rule "Same regex.
Role must start with `human/`." No verb applies it. The trailer is written in three places,
each of which appends the trimmed `--principal` value after checking only that one is present
for a non-human actor:

- `gateAndDecorate` (`internal/cli/cliutil/provenance.go:108-111`), which every other verb
  taking `--principal` reaches through `DecorateAndFinish`;
- `aiwf archive --apply` (`internal/cli/archive/archive.go:186-191`);
- `aiwf import` (`internal/cli/importcmd/importcmd.go:174-180`).

The rule exists in `gitops.ValidateTrailer` (`internal/gitops/trailers.go:231`), and `aiwf
check` enforces its own copy of it only when it reads history
(`internal/check/provenance.go:146`). The policy that guards these write sites
(`internal/policies/principal_write_sites.go:15-17`) says `CheckTrailerCoherence` "already
enforce[s] this at runtime"; that function checks only that the principal is present and
paired correctly, not its shape.

Measured 2026-11-29 with a binary built from `main` at `da2c357c7`, git 2.51.1, in a fresh git
repo with one initial commit: `aiwf init --actor human/test --skip-hook`; `aiwf add epic
--actor human/test --title Alpha`; `aiwf promote E-0001 active --actor human/test`; `git
checkout -b epic/E-0001-alpha`; `aiwf authorize E-0001 --to ai/claude --actor human/test
--reason probe`. Then:

```
$ aiwf retitle E-0001 "Title nobody" --actor ai/claude --principal nobody
aiwf retitle E-0001 -> "Title nobody"
$ echo $?
0
$ git log -1 --format='%(trailers:key=aiwf-actor,key=aiwf-principal,key=aiwf-on-behalf-of)'
aiwf-actor: ai/claude
aiwf-principal: nobody
aiwf-on-behalf-of: human/test
```

`--principal ai/other` behaves the same: exit 0 and `aiwf-principal: ai/other`. `aiwf check
--since main` then reports both commits (warnings trimmed):

```
error provenance-principal-non-human: commit 89b1f19: aiwf-principal: "nobody" must be human/<id> ...
error provenance-principal-non-human: commit e530aec: aiwf-principal: "ai/other" must be human/<id> ...
```

The other two write sites, in a second fresh repo with a cancelled gap to sweep:
`aiwf archive --apply --actor ai/claude --principal nobody` exits 0 and commits
`aiwf-principal: nobody`; `aiwf import <manifest> --actor ai/claude --principal ai/other`, on a
one-epic manifest, exits 0 and commits `aiwf-principal: ai/other`. `aiwf check` reports
`provenance-principal-non-human` for both.

A malformed actor, by contrast, is refused before any commit: `aiwf retitle E-0001 Contrast
--actor nobody --principal human/test` prints `--actor "nobody" must match
<role>/<identifier> (single '/', no whitespace)` and exits 2.

## Why it matters

An agent's verb run with a malformed or non-human `--principal` reports success and commits,
and the error appears only when the pre-push `aiwf check` refuses the push; the pre-commit
hook runs check shape-only and passes it. By then the commit is in history, so the verb
cannot simply be re-run: the commit is amended while it is the last one, and otherwise a human
ratifies it with `aiwf acknowledge illegal`. A script or agent that branches on the verb's
exit code reads the act as done.

## Related

D-0112's freeze covers the code that writes this trailer ("how verb commits and their
trailers are written").
