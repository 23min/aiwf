package integration

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/gitops"
)

// fakeValidatorCLI writes the same fake validator the contractverify
// tests use into dir and returns the absolute path. Skips on Windows.
func fakeValidatorCLI(t *testing.T, dir string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("contract verify CLI tests use a /bin/sh script; skipping on Windows")
	}
	path := filepath.Join(dir, "fake-validator.sh")
	body := `#!/bin/sh
fixture="$1"
[ -f "$fixture" ] || { echo "fixture not found: $fixture" >&2; exit 2; }
case "$(head -c 4 "$fixture")" in
  PASS) exit 0 ;;
  *) echo "rejected: $fixture" >&2; exit 1 ;;
esac
`
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("writing fake validator: %v", err)
	}
	return path
}

// TestRun_ContractVerifyClean exercises the `aiwf contract verify`
// dispatcher end-to-end: init the repo, register a contract entity,
// write a `contracts:` block + on-disk fixtures, and assert exit
// status is cliutil.ExitOK with no findings.
func TestRun_ContractVerifyClean(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	writeFixtureFile(t, root, "fixtures/v1/valid/a.json", "PASS")
	writeFixtureFile(t, root, "fixtures/v1/invalid/b.json", "FAIL")
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")

	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    fake:
      command: `+script+`
      args:
        - "{{fixture}}"
  entries:
    - id: C-001
      validator: fake
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitOK {
			t.Errorf("got rc=%d, want %d", rc, cliutil.ExitOK)
		}
	})
	out := string(captured)
	if !strings.Contains(out, "ok") {
		t.Errorf("expected an 'ok' line; got:\n%s", out)
	}
}

// TestRun_ContractVerifyReportsFixtureRejected exercises the failure
// path: a valid fixture that the fake validator rejects produces an
// error-severity finding and a non-zero exit code.
func TestRun_ContractVerifyReportsFixtureRejected(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	// Two valid fixtures: one passes, one fails. (Both failing would
	// trigger the validator-error reclassification, which we cover
	// in the contractverify package tests.)
	writeFixtureFile(t, root, "fixtures/v1/valid/good.json", "PASS")
	writeFixtureFile(t, root, "fixtures/v1/valid/bad.json", "FAIL")
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")

	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    fake:
      command: `+script+`
      args:
        - "{{fixture}}"
  entries:
    - id: C-001
      validator: fake
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStderr(t, func() {
		_ = testutil.CaptureStdout(t, func() {
			if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitFindings {
				t.Errorf("got rc=%d, want %d (findings)", rc, cliutil.ExitFindings)
			}
		})
	})
	_ = captured
}

// TestRun_CheckIncludesContractFindings: `aiwf check` (the entity-tree
// validator) must also surface contract-config and verify-pass
// findings when bindings exist. This is the pre-push integration:
// the same hook fires both kinds of validation.
func TestRun_CheckIncludesContractFindings(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	// One valid PASS, one valid FAIL → fixture-rejected expected.
	writeFixtureFile(t, root, "fixtures/v1/valid/good.json", "PASS")
	writeFixtureFile(t, root, "fixtures/v1/valid/bad.json", "FAIL")
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")

	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    fake:
      command: `+script+`
      args:
        - "{{fixture}}"
  entries:
    - id: C-001
      validator: fake
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"check", "--root", root}); rc != cliutil.ExitFindings {
			t.Errorf("got rc=%d, want %d (findings)", rc, cliutil.ExitFindings)
		}
	})
	out := string(captured)
	if !strings.Contains(out, "fixture-rejected") {
		t.Errorf("expected `fixture-rejected` finding from `aiwf check`:\n%s", out)
	}
}

// TestRun_CheckSkipsTerminalContracts: a rejected/retired contract
// is excluded from verify, so a binding pointing at a fixture that
// would otherwise fail does not block `aiwf check`.
func TestRun_CheckSkipsTerminalContracts(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Old API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}
	if rc := cli.Execute([]string{"cancel", "--root", root, "--actor", "human/test", "C-0001"}); rc != cliutil.ExitOK {
		t.Fatalf("cancel C-001: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	writeFixtureFile(t, root, "fixtures/v1/valid/bad.json", "FAIL")
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")

	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    fake:
      command: `+script+`
      args:
        - "{{fixture}}"
  entries:
    - id: C-001
      validator: fake
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"check", "--root", root}); rc != cliutil.ExitOK {
			t.Errorf("got rc=%d, want %d (terminal contract skipped)", rc, cliutil.ExitOK)
		}
	})
	out := string(captured)
	if strings.Contains(out, "fixture-rejected") {
		t.Errorf("terminal contract should not produce fixture findings:\n%s", out)
	}
}

// TestRun_ContractVerifyReportsConfigMissingSchema verifies the
// contract-config check fires for a binding whose schema path
// doesn't resolve.
func TestRun_ContractVerifyReportsConfigMissingSchema(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	if err := os.MkdirAll(filepath.Join(root, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	// schema.cue intentionally not created.

	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    fake:
      command: `+script+`
      args:
        - "{{fixture}}"
  entries:
    - id: C-001
      validator: fake
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitFindings {
			t.Errorf("got rc=%d, want %d (findings)", rc, cliutil.ExitFindings)
		}
	})
	out := string(captured)
	if !strings.Contains(out, "contract-config") || !strings.Contains(out, "schema") {
		t.Errorf("expected a contract-config/missing-schema finding in output:\n%s", out)
	}
}

// TestRun_ContractVerify_ValidatorUnavailableIsWarning is the
// load-bearing test for G3: a binding whose validator binary is
// missing must NOT block `aiwf contract verify` (and therefore
// must not block the pre-push hook). The output must contain a
// validator-unavailable warning, and the exit code must be cliutil.ExitOK.
func TestRun_ContractVerify_ValidatorUnavailableIsWarning(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")
	if err := os.MkdirAll(filepath.Join(root, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Bind to a deliberately-missing validator binary.
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  validators:
    cue-missing:
      command: /nonexistent/cue-12345
      args: []
  entries:
    - id: C-001
      validator: cue-missing
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitOK {
			t.Errorf("got rc=%d, want %d (warning should NOT block)", rc, cliutil.ExitOK)
		}
	})
	out := string(captured)
	if !strings.Contains(out, "validator-unavailable") {
		t.Errorf("expected validator-unavailable in output:\n%s", out)
	}
	if !strings.Contains(out, "cue-missing") {
		t.Errorf("expected validator name in message:\n%s", out)
	}
}

// TestRun_ContractVerify_StrictValidators_IsError: opt-in strict
// mode upgrades validator-unavailable from warning to error, so
// teams that DO want to enforce validator presence on every
// machine can keep that behavior.
func TestRun_ContractVerify_StrictValidators_IsError(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")
	if err := os.MkdirAll(filepath.Join(root, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte(`aiwf_version: 0.1.0
actor: human/test
contracts:
  strict_validators: true
  validators:
    cue-missing:
      command: /nonexistent/cue-12345
      args: []
  entries:
    - id: C-001
      validator: cue-missing
      schema: schema.cue
      fixtures: fixtures
`), 0o644); err != nil {
		t.Fatal(err)
	}

	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitFindings {
			t.Errorf("got rc=%d, want %d (strict mode must block)", rc, cliutil.ExitFindings)
		}
	})
	out := string(captured)
	if !strings.Contains(out, "validator-unavailable") {
		t.Errorf("expected validator-unavailable in output:\n%s", out)
	}
	if !strings.Contains(out, "error") {
		t.Errorf("expected error severity in output:\n%s", out)
	}
}

// TestRun_ContractEndToEnd_FullChain exercises the documented
// onboarding flow as one end-to-end test:
//
//  1. init the repo
//  2. install a custom validator via `recipe install --from <path>`
//  3. add a contract atomically with --validator/--schema/--fixtures
//     (so the entity creation and the binding land in one commit)
//  4. write the schema and fixture files
//  5. verify (clean)
//  6. corrupt a fixture so the validator rejects it
//  7. verify (findings) and confirm `aiwf check` also reports them
//     (pre-push integration parity)
//  8. unbind and verify clean again
func TestRun_ContractEndToEnd_FullChain(t *testing.T) {
	t.Parallel()
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}

	// --- Step: install a custom validator from a YAML file. ---
	script := fakeValidatorCLI(t, root)
	customPath := filepath.Join(root, "fake.yaml")
	if err := os.WriteFile(customPath, []byte(`name: fake
command: `+script+`
args:
  - "{{fixture}}"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := cli.Execute([]string{"contract", "recipe", "install", "--from", customPath, "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("recipe install --from: %d", rc)
	}

	// --- Step: prepare schema + valid fixture on disk. ---
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")
	writeFixtureFile(t, root, "fixtures/v1/valid/good.json", "PASS")

	// --- Step: atomic add+bind. The verb must produce a single
	// commit that creates the contract entity AND adds the binding
	// to aiwf.yaml. We verify both artifacts after the run.
	if rc := cli.Execute([]string{
		"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "Public API", "--root", root, "--actor", "human/test",
		"--validator", "fake", "--schema", "schema.cue", "--fixtures", "fixtures",
	}); rc != cliutil.ExitOK {
		t.Fatalf("add contract atomic: %d", rc)
	}
	if _, err := os.Stat(filepath.Join(root, "work", "contracts", "C-0001-public-api", "contract.md")); err != nil {
		t.Errorf("contract entity file missing: %v", err)
	}
	yamlBytes, err := os.ReadFile(filepath.Join(root, "aiwf.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(yamlBytes), "C-0001") {
		t.Errorf("aiwf.yaml does not carry the new binding:\n%s", yamlBytes)
	}

	// --- Step: verify is clean. ---
	if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitOK {
		t.Errorf("verify (initial clean): rc=%d", rc)
	}
	if rc := cli.Execute([]string{"check", "--root", root}); rc != cliutil.ExitOK {
		t.Errorf("check (initial clean): rc=%d", rc)
	}

	// --- Step: corrupt the fixture so the validator rejects it. ---
	writeFixtureFile(t, root, "fixtures/v1/valid/good.json", "FAIL")

	if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitFindings {
		t.Errorf("verify after corrupt: rc=%d, want %d", rc, cliutil.ExitFindings)
	}
	if rc := cli.Execute([]string{"check", "--root", root}); rc != cliutil.ExitFindings {
		t.Errorf("check after corrupt (pre-push integration): rc=%d, want %d", rc, cliutil.ExitFindings)
	}

	// --- Step: unbind. The contract entity stays; verification stops. ---
	if rc := cli.Execute([]string{"contract", "unbind", "--root", root, "--actor", "human/test", "C-0001"}); rc != cliutil.ExitOK {
		t.Fatalf("unbind: %d", rc)
	}
	if rc := cli.Execute([]string{"contract", "verify", "--root", root}); rc != cliutil.ExitOK {
		t.Errorf("verify after unbind: rc=%d (binding gone, should be silent)", rc)
	}

	// Confirm the entity still exists despite the unbind.
	if rc := cli.Execute([]string{"check", "--root", root}); rc == cliutil.ExitInternal {
		t.Errorf("check after unbind returned internal error rc=%d", rc)
	}
}

// TestRun_ContractRecipeInstallIsIdempotent: running install twice
// with the same recipe must succeed both times, with the second run
// printing a no-op message and not creating a second commit.
func TestRun_ContractRecipeInstallIsIdempotent(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}

	script := fakeValidatorCLI(t, root)
	customPath := filepath.Join(root, "fake.yaml")
	if err := os.WriteFile(customPath, []byte(`name: fake
command: `+script+`
args:
  - "{{fixture}}"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if rc := cli.Execute([]string{"contract", "recipe", "install", "--from", customPath, "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("recipe install (first): %d", rc)
	}
	captured := testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"contract", "recipe", "install", "--from", customPath, "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
			t.Errorf("recipe install (second, idempotent): %d", rc)
		}
	})
	if !strings.Contains(string(captured), "unchanged") {
		t.Errorf("idempotent install did not print no-op message:\n%s", captured)
	}
}

// TestRun_ContractRecipeRemoveRefuses_WhenBindingExists: the verb
// must error out (exit 2) and name the offending binding.
func TestRun_ContractRecipeRemoveRefusesWhenBindingExists(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	script := fakeValidatorCLI(t, root)
	customPath := filepath.Join(root, "fake.yaml")
	if err := os.WriteFile(customPath, []byte(`name: fake
command: `+script+`
args: ["{{fixture}}"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := cli.Execute([]string{"contract", "recipe", "install", "--from", customPath, "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("recipe install: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "API", "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("add contract: %d", rc)
	}
	mustWriteFile(t, filepath.Join(root, "schema.cue"), "")
	writeFixtureFile(t, root, "fixtures/v1/valid/a.json", "PASS")
	if rc := cli.Execute([]string{
		"contract", "bind", "--root", root, "--actor", "human/test", "C-0001",
		"--validator", "fake", "--schema", "schema.cue", "--fixtures", "fixtures",
	}); rc != cliutil.ExitOK {
		t.Fatalf("bind: %d", rc)
	}

	// Now try to remove the validator. Must refuse, naming C-001.
	captured := testutil.CaptureStderr(t, func() {
		if rc := cli.Execute([]string{"contract", "recipe", "remove", "--root", root, "--actor", "human/test", "fake"}); rc != cliutil.ExitUsage {
			t.Errorf("recipe remove with binding: rc=%d, want %d", rc, cliutil.ExitUsage)
		}
	})
	if !strings.Contains(string(captured), "C-0001") {
		t.Errorf("remove error did not name the binding:\n%s", captured)
	}
}

// TestRun_ContractBindForceReplacesABinding: binding a contract that is already
// bound to something else is refused, and --force replaces the binding in one
// commit. Here --force means overwrite, not a sovereign act, so the commit
// carries no aiwf-force trailer.
func TestRun_ContractBindForceReplacesABinding(t *testing.T) {
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--actor", "human/test", "--skip-hook")
	mustRun(t, "contract", "recipe", "install", "jsonschema", "--root", root, "--actor", "human/test")
	mustRun(t, "add", "contract", "--title", "API", "--root", root, "--actor", "human/test",
		"--body", "## Purpose\n\nPin the shape.\n\n## Stability\n\nStable.\n")
	mustWriteFile(t, filepath.Join(root, "schema.json"), "{}")
	writeFixtureFile(t, root, "first/v1/valid/a.json", "{}")
	writeFixtureFile(t, root, "second/v1/valid/a.json", "{}")
	bind := func(fixtures string, extra ...string) []string {
		return append([]string{
			"contract", "bind", "C-0001", "--root", root, "--actor", "human/test",
			"--validator", "jsonschema", "--schema", "schema.json", "--fixtures", fixtures,
		}, extra...)
	}
	mustRun(t, bind("first")...)

	before := headSHA(t, root)
	if rc := cli.Execute(bind("second")); rc != cliutil.ExitUsage || headSHA(t, root) != before {
		t.Fatalf("rebinding without --force: rc = %d, want %d and no commit", rc, cliutil.ExitUsage)
	}
	mustRun(t, bind("second", "--force")...)
	if parent := strings.TrimSpace(gitOutput(t, root, "rev-parse", "HEAD~1")); parent != before {
		t.Errorf("bind --force made more or less than one commit: parent of HEAD is %s, want %s", parent, before)
	}
	cfg, err := os.ReadFile(filepath.Join(root, "aiwf.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(cfg); !strings.Contains(got, "fixtures: second") || strings.Contains(got, "fixtures: first") {
		t.Errorf("bind --force did not replace the binding; aiwf.yaml:\n%s", got)
	}
	trailers, err := gitops.HeadTrailers(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range trailers {
		if tr.Key == gitops.TrailerForce {
			t.Errorf("bind --force recorded a sovereign act: %+v", tr)
		}
	}
}

// TestRun_ContractAddPartialBindFlagsRejected: --validator alone (or
// any 1-of-3 / 2-of-3 of the bind flags) must error out as a usage
// problem and leave no entity behind.
func TestRun_ContractAddPartialBindFlagsRejected(t *testing.T) {
	t.Parallel()
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	script := fakeValidatorCLI(t, root)
	customPath := filepath.Join(root, "fake.yaml")
	if err := os.WriteFile(customPath, []byte(`name: fake
command: `+script+`
args: ["{{fixture}}"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := cli.Execute([]string{"contract", "recipe", "install", "--from", customPath, "--root", root, "--actor", "human/test"}); rc != cliutil.ExitOK {
		t.Fatalf("recipe install: %d", rc)
	}
	if rc := cli.Execute([]string{
		"add", "contract", "--body", "## Purpose\n\nFixture prose for test setup; not the subject under test.\n\n## Stability\n\nFixture prose for test setup; not the subject under test.\n", "--title", "API", "--root", root, "--actor", "human/test",
		"--validator", "fake",
	}); rc != cliutil.ExitUsage {
		t.Errorf("partial-triplet add: rc=%d, want %d", rc, cliutil.ExitUsage)
	}
	// Confirm no entity was created.
	if _, err := os.Stat(filepath.Join(root, "work", "contracts", "C-0001-api", "contract.md")); err == nil {
		t.Errorf("contract entity created despite usage error")
	}
}

// writeFixtureFile creates a fixture file at <root>/<rel> with the
// given content, making any parent directories as needed.
func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mustWriteFile writes content to path, creating parent dirs.
func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
