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

// TestProvenance_ScopeEntityFollowsPriorEntityChain: scenario #8
// from docs/archive/pocv3/provenance-model-plan.md §"Test scenarios".
// Open a scope on a milestone; reallocate that milestone (renumber
// it). The historical authorize commit's aiwf-entity still points
// at the old id, but the scope-entity resolver walks forward through
// the aiwf-prior-entity chain to the id the milestone has now.
func TestProvenance_ScopeEntityFollowsPriorEntityChain(t *testing.T) {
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
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "milestone", "--tdd", "none", "--title", "First", "--epic", "E-0001"); err != nil {
		t.Fatalf("aiwf add M-001: %v\n%s", err, out)
	}
	// M-0103: ritual branch satisfies AI-target preflight.
	if out, err := testutil.RunGit(root, "checkout", "-b", "epic/E-0001-engine"); err != nil {
		t.Fatalf("git checkout -b: %v\n%s", err, out)
	}
	// Authorize the agent on M-001.
	if out, err := testutil.RunBin(t, root, binDir, nil,
		"authorize", "M-0001", "--to", "ai/claude", "--reason", "scoped to M-001"); err != nil {
		t.Fatalf("aiwf authorize: %v\n%s", err, out)
	}
	// Reallocate M-001 → M-002 (or whatever the renumber target is).
	if out, err := testutil.RunBin(t, root, binDir, nil, "reallocate", "M-0001"); err != nil {
		t.Fatalf("aiwf reallocate: %v\n%s", err, out)
	}

	// The new id is whatever reallocate picked. Read it from the
	// most-recent commit's aiwf-entity trailer.
	tr, err := gitops.HeadTrailers(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	var newID string
	for _, x := range tr {
		if x.Key == "aiwf-entity" {
			newID = x.Value
			break
		}
	}
	if newID == "" || newID == "M-0001" {
		t.Fatalf("reallocate did not produce a new id; head trailers: %+v", tr)
	}

	// Verify cliutil.ResolveCurrentEntityID walks the chain.
	resolved, err := cliutil.ResolveCurrentEntityID(context.Background(), root, "M-0001")
	if err != nil {
		t.Fatalf("cliutil.ResolveCurrentEntityID: %v", err)
	}
	if resolved != newID {
		t.Errorf("cliutil.ResolveCurrentEntityID(M-001) = %q, want %q", resolved, newID)
	}
}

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
