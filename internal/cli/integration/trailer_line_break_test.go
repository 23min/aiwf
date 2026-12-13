package integration

import (
	"testing"

	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
)

// TestTrailerLineBreak_ReportsUsageNotInternal pins G-0793 through the
// CLI: a --reason that spans lines, on a verb that writes it into a
// trailer, exits as a usage error.
//
// The refusal comes from verb.Apply, whose failures the CLI reports as
// internal unless it maps their type to another code. This one is the
// operator's input, so scripts branching on the exit code must see it as
// usage, and that distinction has to survive the seam into the CLI.
func TestTrailerLineBreak_ReportsUsageNotInternal(t *testing.T) {
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--actor", "human/test", "--skip-hook")

	// --force --reason writes the reason into aiwf-force.
	rc := cli.Execute([]string{
		"add", "gap", "--root", root, "--actor", "human/test",
		"--title", "Forced through", "--force", "--reason", "deferring the writeup\nuntil Monday",
	})
	if rc != cliutil.ExitUsage {
		t.Errorf("rc = %d, want ExitUsage (%d): a reason that spans lines is the operator's to fix",
			rc, cliutil.ExitUsage)
	}
}
