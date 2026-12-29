package integration

import (
	"context"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
)

// TestProvenance_TerminalPromoteEmitsScopeEnds: when the scope-
// entity itself is promoted to a terminal state, the commit carries
// `aiwf-scope-ends: <auth-sha>` per active scope on that entity.
// Subsequent cliutil.LoadEntityScopes calls report the scope as ended.
func TestProvenance_TerminalPromoteEmitsScopeEnds(t *testing.T) {
	t.Parallel()
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--skip-hook")
	mustRun(t, "add", "epic", "--title", "Engine", "--root", root)
	mustRun(t, "promote", "E-0001", "active", "--root", root)
	// A ritual branch satisfies the branch check authorize makes for an agent.
	if out, err := testutil.RunGit(root, "checkout", "-b", "epic/E-0001-engine"); err != nil {
		t.Fatalf("git checkout -b: %v\n%s", err, out)
	}
	mustRun(t, "authorize", "E-0001", "--to", "ai/claude", "--reason", "implement E-0001", "--root", root)
	scopes, err := cliutil.LoadEntityScopes(context.Background(), root, "E-0001")
	if err != nil {
		t.Fatalf("cliutil.LoadEntityScopes (pre): %v", err)
	}
	if len(scopes) != 1 {
		t.Fatalf("expected 1 scope; got %d", len(scopes))
	}
	authSHA := scopes[0].AuthSHA

	mustRun(t, "promote", "E-0001", "done", "--root", root)

	tr, err := gitops.HeadTrailers(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	hasTrailer(t, tr, "aiwf-verb", "promote")
	hasTrailer(t, tr, "aiwf-entity", "E-0001")
	hasTrailer(t, tr, "aiwf-to", "done")
	hasTrailer(t, tr, "aiwf-scope-ends", authSHA)

	// Scope is now ended.
	scopes, err = cliutil.LoadEntityScopes(context.Background(), root, "E-0001")
	if err != nil {
		t.Fatalf("cliutil.LoadEntityScopes (post): %v", err)
	}
	if len(scopes) != 1 || scopes[0].State != scope.StateEnded {
		t.Errorf("expected one ended scope; got %+v", scopes)
	}
}
