package integration

import (
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/gitops"
)

// commitOldAuthorize makes the commit an older release's `aiwf authorize` wrote
// on entity, with the given trailers after the verb, the entity and the actor,
// and returns its SHA. aiwf has no such command, and its commit-msg hook refuses
// the verb, so the hook is skipped; the scope views still read the commits.
func commitOldAuthorize(t *testing.T, root, entity string, trailers ...string) string {
	t.Helper()
	email, err := testutil.RunGit(root, "config", "user.email")
	if err != nil {
		t.Fatalf("git config user.email: %v\n%s", err, email)
	}
	user, _, _ := strings.Cut(strings.TrimSpace(email), "@")
	lines := append([]string{"aiwf-verb: authorize", "aiwf-entity: " + entity, "aiwf-actor: human/" + user}, trailers...)
	msg := "aiwf authorize " + entity + "\n\n" + strings.Join(lines, "\n") + "\n"
	if out, err := testutil.RunGit(root, "commit", "--no-verify", "--allow-empty", "-m", msg); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	return mustHeadSHA(t, root)
}

// openOldScope makes the commit that opened a scope for agent on entity, and
// returns its SHA, which names the scope.
func openOldScope(t *testing.T, root, entity, agent string) string {
	t.Helper()
	return commitOldAuthorize(t, root, entity, "aiwf-to: "+agent, "aiwf-scope: opened")
}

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

// hasTrailer asserts that trailers holds key with value.
func hasTrailer(t *testing.T, trailers []gitops.Trailer, key, value string) {
	t.Helper()
	for _, tr := range trailers {
		if tr.Key == key && tr.Value == value {
			return
		}
	}
	t.Errorf("trailer %s=%q not found in %+v", key, value, trailers)
}
