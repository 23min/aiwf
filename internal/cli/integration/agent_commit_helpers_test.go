package integration

import (
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
)

// amendAsAgent turns HEAD, a commit a verb just made as human/peter, into the
// shape an agent commit has in history: the actor is ai/claude, and the human
// principal, the human it acted on behalf of and the authorize commit that
// opened its scope follow the verb's own trailers. No verb writes that shape
// (ADR-0059), and the readers and aiwf check still meet it. Returns the new
// HEAD.
func amendAsAgent(t *testing.T, root, authSHA string) string {
	t.Helper()
	const human, agent = "aiwf-actor: human/peter", "aiwf-actor: ai/claude"
	msg, err := testutil.RunGit(root, "log", "-1", "--format=%B")
	if err != nil {
		t.Fatalf("git log -1: %v\n%s", err, msg)
	}
	if !strings.Contains(msg, human) {
		t.Fatalf("HEAD carries no %q:\n%s", human, msg)
	}
	msg = strings.TrimSpace(strings.Replace(msg, human, agent, 1)) +
		"\naiwf-principal: human/peter" +
		"\naiwf-on-behalf-of: human/peter" +
		"\naiwf-authorized-by: " + authSHA + "\n"
	if out, err := testutil.RunGit(root, "commit", "--amend", "--no-verify", "-m", msg); err != nil {
		t.Fatalf("git commit --amend: %v\n%s", err, out)
	}
	return mustHeadSHA(t, root)
}
