package integration

import (
	"context"
	"path/filepath"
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
	bin := testutil.AiwfBinary(t)
	binDir := filepath.Dir(bin)

	root := t.TempDir()
	if out, err := testutil.RunGit(root, "init", "-q", "-b", "main"); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	for _, args := range [][]string{
		{"config", "user.email", "peter@example.com"},
		{"config", "user.name", "Peter Test"},
	} {
		if out, err := testutil.RunGit(root, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if out, err := testutil.RunBin(t, root, binDir, nil, "init"); err != nil {
		t.Fatalf("aiwf init: %v\n%s", err, out)
	}
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "epic", "--title", "Engine"); err != nil {
		t.Fatalf("aiwf add epic: %v\n%s", err, out)
	}
	if out, err := testutil.RunBin(t, root, binDir, nil, "promote", "E-0001", "active"); err != nil {
		t.Fatalf("aiwf promote E-01 active: %v\n%s", err, out)
	}
	// M-0103: ritual branch satisfies AI-target preflight.
	if out, err := testutil.RunGit(root, "checkout", "-b", "epic/E-0001-engine"); err != nil {
		t.Fatalf("git checkout -b: %v\n%s", err, out)
	}
	if out, err := testutil.RunBin(t, root, binDir, nil,
		"authorize", "E-0001", "--to", "ai/claude", "--reason", "implement E-01"); err != nil {
		t.Fatalf("aiwf authorize: %v\n%s", err, out)
	}
	scopes, err := cliutil.LoadEntityScopes(context.Background(), root, "E-0001")
	if err != nil {
		t.Fatalf("cliutil.LoadEntityScopes (pre): %v", err)
	}
	if len(scopes) != 1 {
		t.Fatalf("expected 1 scope; got %d", len(scopes))
	}
	authSHA := scopes[0].AuthSHA

	// Human terminal-promotes E-01 directly.
	out, runErr := testutil.RunBin(t, root, binDir, nil, "promote", "E-0001", "done")
	if runErr != nil {
		t.Fatalf("aiwf promote E-01 done: %v\n%s", runErr, out)
	}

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
