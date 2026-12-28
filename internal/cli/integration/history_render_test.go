package integration

import (
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/cli/history"
	"github.com/23min/aiwf/internal/entityview"
)

// TestRenderActor: the actor column shows `principal via agent`
// when the principal differs from the actor (the agent-acts-for-
// human pattern from I2.5). Direct human acts (no principal) render
// the actor verbatim.
func TestRenderActor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		e    entityview.HistoryEvent
		want string
	}{
		{"direct human", entityview.HistoryEvent{Actor: "human/peter"}, "human/peter"},
		{"agent for principal", entityview.HistoryEvent{Actor: "ai/claude", Principal: "human/peter"}, "human/peter via ai/claude"},
		{"principal == actor (defensive)", entityview.HistoryEvent{Actor: "human/peter", Principal: "human/peter"}, "human/peter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := history.RenderActor(tt.e); got != tt.want {
				t.Errorf("renderActor = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRenderScopeChips covers the three chip variants: scope
// lifecycle on authorize commits, the [<scope-entity> <sha>] chip on
// scope-authorized rows, and per-end chips on terminal-promote rows.
func TestRenderScopeChips(t *testing.T) {
	t.Parallel()
	scopeEntities := map[string]string{
		"4b13a0fdeadbeef": "E-0003",
		"abc1234deadbeef": "E-0009",
	}

	tests := []struct {
		name     string
		e        entityview.HistoryEvent
		showAuth bool
		want     string
	}{
		{
			name: "no chips",
			e:    entityview.HistoryEvent{Verb: "promote"},
			want: "",
		},
		{
			name: "authorize opened",
			e:    entityview.HistoryEvent{Verb: "authorize", Scope: "opened"},
			want: "  [scope: opened]",
		},
		{
			name: "authorize paused",
			e:    entityview.HistoryEvent{Verb: "authorize", Scope: "paused"},
			want: "  [scope: paused]",
		},
		{
			name: "scope-authorized agent verb",
			e:    entityview.HistoryEvent{Verb: "promote", AuthorizedBy: "4b13a0fdeadbeef"},
			want: "  [E-0003 4b13a0f]",
		},
		{
			name:     "scope-authorized with --show-authorization",
			e:        entityview.HistoryEvent{Verb: "promote", AuthorizedBy: "4b13a0fdeadbeef"},
			showAuth: true,
			want:     "  [E-0003 4b13a0fdeadbeef]",
		},
		{
			name: "terminal-promote ends one scope",
			e:    entityview.HistoryEvent{Verb: "promote", AuthorizedBy: "4b13a0fdeadbeef", ScopeEnds: []string{"4b13a0fdeadbeef"}},
			want: "  [E-0003 4b13a0f] [E-0003 ended]",
		},
		{
			name: "terminal-promote ends two scopes",
			e:    entityview.HistoryEvent{Verb: "promote", ScopeEnds: []string{"4b13a0fdeadbeef", "abc1234deadbeef"}},
			want: "  [E-0003 ended] [E-0009 ended]",
		},
		{
			name: "unknown auth-sha falls back to ?",
			e:    entityview.HistoryEvent{AuthorizedBy: "ffffffffeeeeeee"},
			want: "  [? fffffff]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := history.RenderScopeChips(tt.e, scopeEntities, tt.showAuth); got != tt.want {
				t.Errorf("renderScopeChips = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRenderHistory_AuthorizationFlow walks an end-to-end story:
// human authorizes ai/claude on E-01 → agent promotes M-001 inside
// scope → human terminal-promotes E-01 (which ends the scope). The
// resulting history rendering carries each chip.
func TestRenderHistory_AuthorizationFlow(t *testing.T) {
	t.Parallel()
	bin := testutil.AiwfBinary(t)
	binDir := strings.TrimSuffix(bin, "/aiwf")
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
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "milestone", "--tdd", "none", "--epic", "E-0001", "--title", "Cache"); err != nil {
		t.Fatalf("aiwf add milestone: %v\n%s", err, out)
	}
	// M-0103: open requires a ritual branch context. Move HEAD to a
	// ritual-shape branch so the implicit-current signal passes.
	if out, err := testutil.RunGit(root, "checkout", "-b", "epic/E-0001-engine"); err != nil {
		t.Fatalf("git checkout -b epic/E-0001-engine: %v\n%s", err, out)
	}
	// Open scope on E-01.
	if out, err := testutil.RunBin(t, root, binDir, nil, "authorize", "E-0001", "--to", "ai/claude"); err != nil {
		t.Fatalf("authorize: %v\n%s", err, out)
	}
	authSHA := mustHeadSHA(t, root)
	// M-0268/AC-1: draft -> in_progress now refuses a zero-AC
	// milestone; seed one so the agent's promote below exercises the
	// history-rendering chips, not the AC-completeness guard.
	// M-0268/AC-2: draft -> in_progress also refuses an empty AC
	// body; give it real prose.
	if out, err := testutil.RunBin(t, root, binDir, nil, "add", "ac", "M-0001", "--title", "Cache warmup AC", "--body-file", acBodyFixturePath(t, root)); err != nil {
		t.Fatalf("aiwf add ac M-001: %v\n%s", err, out)
	}
	// Agent promotes M-001 inside the scope.
	if out, err := testutil.RunBin(t, root, binDir, nil,
		"promote", "M-0001", "in_progress"); err != nil {
		t.Fatalf("promote M-001: %v\n%s", err, out)
	}
	amendAsAgent(t, root, authSHA)

	out, err := testutil.RunBin(t, root, binDir, nil, "history", "E-0001")
	if err != nil {
		t.Fatalf("history: %v\n%s", err, out)
	}
	if !strings.Contains(out, "[scope: opened]") {
		t.Errorf("expected [scope: opened] chip on the authorize event:\n%s", out)
	}

	mout, err := testutil.RunBin(t, root, binDir, nil, "history", "M-0001")
	if err != nil {
		t.Fatalf("history M-001: %v\n%s", err, mout)
	}
	if !strings.Contains(mout, "[E-0001 ") {
		t.Errorf("expected [E-0001 <sha>] chip on the agent's promote:\n%s", mout)
	}
	if !strings.Contains(mout, "human/peter via ai/claude") {
		t.Errorf("expected `human/peter via ai/claude` actor rendering:\n%s", mout)
	}

	// --show-authorization expands the SHA inline. The default chip
	// abbreviates to 7 chars; with the flag, the chip carries the
	// full 40-char SHA.
	mout2, err := testutil.RunBin(t, root, binDir, nil, "history", "--show-authorization", "M-0001")
	if err != nil {
		t.Fatalf("history --show-authorization: %v\n%s", err, mout2)
	}
	// Resolve the actual full SHA via git log so we can assert it
	// appears verbatim in the rendered output (proves the flag
	// switched on the long form rather than re-running the default).
	logSHA, gErr := testutil.RunGit(root, "log", "--reverse", "-E",
		"--grep", "^aiwf-verb: authorize$",
		"--grep", "^aiwf-scope: opened$",
		"--grep", "^aiwf-entity: E-0001$",
		"--all-match",
		"--pretty=tformat:%H")
	if gErr != nil {
		t.Fatalf("git log opener: %v\n%s", gErr, logSHA)
	}
	fullSHA := strings.Fields(strings.TrimSpace(logSHA))[0]
	if !strings.Contains(mout2, "[E-0001 "+fullSHA+"]") {
		t.Errorf("expected [E-0001 %s] chip with full SHA under --show-authorization; got:\n%s", fullSHA, mout2)
	}
	// And the abbreviated form should NOT appear as a standalone chip
	// (it's a substring of the full SHA, so we check the closing
	// bracket: with the flag, "[E-0001 <7chars>]" must not appear).
	if strings.Contains(mout2, "[E-0001 "+fullSHA[:7]+"]") {
		t.Errorf("--show-authorization still renders the abbreviated chip; got:\n%s", mout2)
	}
}

// TestRenderAbsentTrailerColumns pins one rule across the row: a trailer git's
// parser did not return renders as `-`, the marker RenderTo already uses for an
// absent target status in the same table.
//
// The rule matters because an event can now carry neither verb nor actor — a
// shipped-surface edit whose whole provenance is the entity trailer. Left
// blank, its row shows two empty columns and reads as a rendering fault rather
// than as an absent fact. A verb-shaped label is not the alternative: the
// column would then name something no aiwf verb did.
func TestRenderAbsentTrailerColumns(t *testing.T) {
	t.Parallel()

	t.Run("verb", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct{ in, want string }{
			{"promote", "promote"},
			{"", "-"},
		} {
			if got := history.RenderVerb(tt.in); got != tt.want {
				t.Errorf("RenderVerb(%q) = %q, want %q", tt.in, got, tt.want)
			}
		}
	})

	t.Run("actor", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			name string
			e    entityview.HistoryEvent
			want string
		}{
			{"absent", entityview.HistoryEvent{}, "-"},
			// A principal with no actor is not a shape any verb writes; it
			// must not render as " via " with an empty side.
			{"principal without actor", entityview.HistoryEvent{Principal: "human/peter"}, "human/peter"},
		} {
			if got := history.RenderActor(tt.e); got != tt.want {
				t.Errorf("%s: RenderActor = %q, want %q", tt.name, got, tt.want)
			}
		}
	})
}

// TestRun_HistoryRendersTheAbsentVerbMarker pins history.go's own row, which
// TestRenderAbsentTrailerColumns does not: that test calls the helpers
// directly, so the call site can revert with it green.
// Serial: CaptureStdout replaces os.Stdout, a process-level fd shared by every
// goroutine (see setup_test.go's skip-list).
func TestRun_HistoryRendersTheAbsentVerbMarker(t *testing.T) {
	root := setupCLITestRepo(t)
	if rc := cli.Execute([]string{"init", "--root", root, "--actor", "human/test", "--skip-hook"}); rc != cliutil.ExitOK {
		t.Fatalf("init: %d", rc)
	}
	if rc := cli.Execute([]string{"add", "epic", "--title", "Foundations", "--actor", "human/test", "--root", root}); rc != cliutil.ExitOK {
		t.Fatalf("add epic: %d", rc)
	}
	if out, err := testutil.RunGit(root, "commit", "--allow-empty", "-m",
		"fix(x): correct a shipped surface\n\naiwf-entity: E-0001\n"); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	out := string(testutil.CaptureStdout(t, func() {
		if rc := cli.Execute([]string{"history", "--root", root, "E-0001"}); rc != cliutil.ExitOK {
			t.Fatalf("history: %d", rc)
		}
	}))
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "fix(x): correct a shipped surface") {
			continue
		}
		// Fields, not Contains: the timestamp carries hyphens. history prints
		// date, actor, verb, to, detail — all three trailer columns render the
		// marker for an event carrying none of them.
		f := strings.Fields(line)
		if len(f) < 4 || f[1] != "-" || f[2] != "-" || f[3] != "-" {
			t.Errorf("absent-trailer columns not marked; fields = %q", f[:min(5, len(f))])
		}
		return
	}
	t.Fatalf("history did not list the entity-only commit:\n%s", out)
}
