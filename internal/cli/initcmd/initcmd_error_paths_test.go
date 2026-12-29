package initcmd_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/cli/initcmd"
	"github.com/23min/aiwf/internal/skills"
)

// M-0256/AC-1 backfill (folded in after initcmd wasn't assigned to any
// milestone during planning): Run's resolveInitRoot guard is
// `//coverage:ignore`d in initcmd.go itself — unlike cliutil.ResolveRoot,
// it only wraps filepath.Abs (explicit --root) or os.Getwd (no --root),
// neither portably triggerable. Every other flagged branch below is
// genuinely triggerable.
//
// Serial: TestRun_NeedsAnIdentityOnlyToCreateTheConfig uses
// testutil.BrokenGitIdentity, which uses t.Setenv, which panics under
// t.Parallel.

// TestRun_NeedsAnIdentityOnlyToCreateTheConfig: with no usable git identity, a
// first init names the email it could not use and exits 2 before it takes the
// repo lock, so .git is left as it was, on a dry run too. Once aiwf.yaml
// exists, init has no identity to check and runs again without one.
func TestRun_NeedsAnIdentityOnlyToCreateTheConfig(t *testing.T) {
	testutil.BrokenGitIdentity(t)
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	run := func(actor string, dryRun bool) int {
		return initcmd.Run(root, actor, dryRun, true, false, "", false, false, true, nil, nil)
	}
	for _, dryRun := range []bool{false, true} {
		rc, stdout, stderr := testutil.CaptureRun(t, func() int { return run("", dryRun) })
		if rc != cliutil.ExitUsage || !strings.Contains(stderr, "no-at-sign") {
			t.Errorf("dryRun=%v: rc = %d, want ExitUsage and the unusable email named\n%s%s", dryRun, rc, stdout, stderr)
		}
		for _, written := range []string{"aiwf.yaml", ".git/aiwf.lock"} {
			if _, err := os.Stat(filepath.Join(root, written)); !os.IsNotExist(err) {
				t.Errorf("dryRun=%v: the refused init left %s (stat: %v)", dryRun, written, err)
			}
		}
	}
	if rc := run("human/test", false); rc != cliutil.ExitOK {
		t.Fatalf("init with --actor: rc = %d, want ExitOK", rc)
	}
	if rc := run("", false); rc != cliutil.ExitOK {
		t.Errorf("init over an existing aiwf.yaml: rc = %d, want ExitOK", rc)
	}
}

// TestRun_InitFailure: a failure inside initrepo.Init, here an aiwf.yaml that
// does not parse, exits as an internal error.
func TestRun_InitFailure(t *testing.T) {
	t.Parallel()
	root := freshGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte("hosts: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := initcmd.Run(root, "", false, true, false, "", false, false, true, nil, nil); rc != cliutil.ExitInternal {
		t.Errorf("rc = %d, want ExitInternal", rc)
	}
}

// TestRun_HookMigrationCollision covers the res.HookConflict branch
// (G45): an alien pre-existing commit-msg hook AND its `.local`
// sibling both present makes the migration refuse to pick a side,
// mirroring internal/initrepo/commitmsg_test.go's own
// TestEnsureCommitMsgHook_MigrationCollision fixture at the initcmd
// entry point.
func TestRun_HookMigrationCollision(t *testing.T) {
	t.Parallel()
	root := freshGitRepo(t)
	hooksDir := filepath.Join(root, ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	alien := []byte("#!/bin/sh\n# alien commit-msg\nexit 0\n")
	if err := os.WriteFile(filepath.Join(hooksDir, "commit-msg"), alien, 0o755); err != nil {
		t.Fatal(err)
	}
	prior := []byte("#!/bin/sh\n# prior commit-msg.local\nexit 0\n")
	if err := os.WriteFile(filepath.Join(hooksDir, "commit-msg.local"), prior, 0o755); err != nil {
		t.Fatal(err)
	}
	rc := initcmd.Run(root, "", false, false, false, "", false, false, false, nil, skills.ShippedHooks)
	if rc != cliutil.ExitFindings {
		t.Errorf("rc = %d, want ExitFindings", rc)
	}
}

// TestRun_StatuslineDryRun covers the statusline-scaffold dry-run
// branch: --statusline combined with --dry-run reports without
// scaffolding.
func TestRun_StatuslineDryRun(t *testing.T) {
	t.Parallel()
	root := freshGitRepo(t)
	rc := initcmd.Run(root, "", true, false, true, string(skills.StatuslineScopeUser), false, false, false, nil, nil)
	if rc != cliutil.ExitOK {
		t.Errorf("rc = %d, want ExitOK", rc)
	}
}

// TestRun_StatuslineFailureSetsExitCode pins that a failed statusline
// scaffold is init's exit code while the guidance report still ends the run.
// An unknown scope fails before anything is written, and disabled guidance
// maintenance keeps the run away from personal configuration.
//
// Serial: captures process stdout.
func TestRun_StatuslineFailureSetsExitCode(t *testing.T) {
	root := freshGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte("guidance:\n  enabled: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := cliutil.ExitOK
	output := string(testutil.CaptureStdout(t, func() {
		rc = initcmd.Run(root, "", false, true, true, "no-such-scope", false, true, true, nil, nil)
	}))
	if rc != cliutil.ExitUsage {
		t.Errorf("rc = %d, want ExitUsage", rc)
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	heading := slices.Index(lines, "Guidance:")
	if heading < 0 || !strings.HasPrefix(lines[len(lines)-1], "  ") || slices.ContainsFunc(lines[heading+1:], func(line string) bool { return !strings.HasPrefix(line, "  ") }) {
		t.Errorf("output does not end with the guidance section:\n%s", output)
	}
}

// TestRun_LaterFailureStillReportsGuidance makes the hook step fail after
// guidance ran: init exits with an internal error and still prints the
// guidance section. Disabled maintenance keeps the run hermetic.
//
// Serial: captures process stdout.
func TestRun_LaterFailureStillReportsGuidance(t *testing.T) {
	root := freshGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte("hosts: [codex]\nguidance:\n  enabled: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(root, ".git", "hooks")
	if err := os.RemoveAll(hooks); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hooks, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := cliutil.ExitOK
	output := string(testutil.CaptureStdout(t, func() {
		rc = initcmd.Run(root, "", false, false, false, "", false, false, true, nil, nil)
	}))
	if rc != cliutil.ExitInternal || !strings.Contains(output, "\nGuidance:\n") {
		t.Fatalf("rc = %d, want ExitInternal with the guidance section:\n%s", rc, output)
	}
}

// TestRun_HookSyncFailureStillReportsGuidance consents to a Claude hook while
// .claude/settings.json is malformed, so wiring the hook fails after guidance
// ran: init exits with an internal error and still prints the guidance
// section. Disabled maintenance keeps the run hermetic.
//
// Serial: captures process stdout.
func TestRun_HookSyncFailureStillReportsGuidance(t *testing.T) {
	root := freshGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte("hosts: [claude-code]\nguidance:\n  enabled: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := cliutil.ExitOK
	output := string(testutil.CaptureStdout(t, func() {
		rc = initcmd.Run(root, "", false, true, false, "", false, false, true, []string{skills.ShippedHooks[0].Name}, skills.ShippedHooks)
	}))
	if rc != cliutil.ExitInternal || !strings.Contains(output, "\nGuidance:\n") {
		t.Fatalf("rc = %d, want ExitInternal with the guidance section:\n%s", rc, output)
	}
}

// TestRun_HookConsentFailureStillReportsGuidance gives aiwf.yaml a hooks block
// the consent gate cannot decode: init exits with an internal error rather than
// success and still prints the guidance section.
//
// Serial: captures process stdout.
func TestRun_HookConsentFailureStillReportsGuidance(t *testing.T) {
	root := freshGitRepo(t)
	if err := os.WriteFile(filepath.Join(root, "aiwf.yaml"), []byte("hosts: [claude-code]\nguidance:\n  enabled: false\nhooks:\n  bad-hook:\n    unknown_field: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := cliutil.ExitOK
	output := string(testutil.CaptureStdout(t, func() {
		rc = initcmd.Run(root, "", false, true, false, "", false, false, true, nil, skills.ShippedHooks)
	}))
	if rc != cliutil.ExitInternal || !strings.Contains(output, "\nGuidance:\n") {
		t.Fatalf("rc = %d, want ExitInternal with the guidance section:\n%s", rc, output)
	}
}
