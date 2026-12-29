---
id: G-0800
title: The policy against a second identity regex misses most copies
status: open
discovered_in: M-0368
---
## What's missing

`PolicyRoleIDRegexCentralized` (`internal/policies/no_role_id_regex.go`) is there to report
a regex for the `<role>/<id>` shape built outside `internal/gitops`, where `roleIDPattern`
(`internal/gitops/trailers.go`) is the one copy. It matches three spellings of source text,
and only one of them, `^[^\\s/]+/[^\\s/]+` inside a double-quoted string, excludes
whitespace as the real pattern does. The same regex in a raw string passes, and so does a
copy of `roleIDPattern` as it is written today.

Measured 2026-12-29 at `791d82843` (Go 1.25.12, Linux) by saving this as
`internal/policies/zz_probe_test.go` in a clone and running
`go test ./internal/policies -run '^TestZZ$' -v -count=1`. Each of the three should report
one violation. The lines come in any order, since the test ranges over a map:

```go
package policies

import (
	"os"
	"path/filepath"
	"testing"
)

func TestZZ(t *testing.T) {
	for name, src := range map[string]string{
		"old, double-quoted": "regexp.MustCompile(\"^[^\\\\s/]+/[^\\\\s/]+$\")",
		"old, raw string":    "regexp.MustCompile(`^[^\\s/]+/[^\\s/]+$`)",
		"today's pattern":    "regexp.MustCompile(`^[^\\s\\p{Z}\\p{Cc}/]+/[^\\s\\p{Z}\\p{Cc}/]+$`)",
	} {
		d := t.TempDir()
		os.MkdirAll(filepath.Join(d, "internal/x"), 0o755)
		os.WriteFile(filepath.Join(d, "internal/x/x.go"),
			[]byte("package x\nimport \"regexp\"\nvar r = "+src+"\n"), 0o644)
		v, err := PolicyRoleIDRegexCentralized(d)
		t.Logf("%s: %d violations, err=%v", name, len(v), err)
	}
}
```

```
    zz_probe_test.go:20: old, double-quoted: 1 violations, err=<nil>
    zz_probe_test.go:20: old, raw string: 0 violations, err=<nil>
    zz_probe_test.go:20: today's pattern: 0 violations, err=<nil>
```

## Why it matters

Someone who adds a second copy of the shape gets a green policy run. The copies can then
disagree about which identities are valid, so one part of aiwf writes an actor that another
part reports as malformed, or refuses one that is already in history.

At `cf2f03b2f` two raw-string copies stood beside the original, in
`internal/cli/cliutil/actor.go:13` and `internal/config/config.go:61`, and the policy
passed.
