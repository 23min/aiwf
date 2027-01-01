package branchparse

import "testing"

// TestParseEntityFromBranch covers the ritual-shape branch grammar
// defined by ADR-0010: `epic/E-NNNN-<slug>`, `milestone/M-NNNN-<slug>`,
// `patch/g-NNNN-<slug>` (case-insensitive id segment). The prefix and
// the id kind must agree (G-0198) — `epic/M-...`, `milestone/E-...`,
// `patch/E-...` and other incoherent or non-ritual shapes yield "".
func TestParseEntityFromBranch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, branch, want string
	}{
		{"epic branch with slug", "epic/E-0010-cobra-and-completion", "E-0010"},
		{"epic branch id-only", "epic/E-0010", "E-0010"},
		{"milestone branch with slug", "milestone/M-0007-cache", "M-0007"},
		{"milestone branch id-only", "milestone/M-0007", "M-0007"},
		{"patch branch lowercase id", "patch/g-0099-isolation", "G-0099"},
		{"patch branch uppercase id", "patch/G-0099-isolation", "G-0099"},
		{"narrow-legacy id width preserved on output", "epic/E-01-old", "E-01"},
		{"main branch returns empty", "main", ""},
		{"empty branch returns empty", "", ""},
		{"fix prefix returns empty", "fix/something", ""},
		{"chore prefix returns empty", "chore/something", ""},
		{"patch without id segment returns empty", "patch/some-topic", ""},
		{"epic without id segment returns empty", "epic/no-id-here", ""},
		// G-0198: prefix and id kind must agree. Incoherent
		// combinations parse to "" so the status --worktrees correlator
		// surfaces the typo instead of silently miscorrelating a
		// hand-created branch to the wrong entity.
		{"milestone/ with E- id rejected (prefix-id mismatch)", "milestone/E-0010-mismatch", ""},
		{"epic/ with M- id rejected (prefix-id mismatch)", "epic/M-0001-foo", ""},
		{"patch/ with M- id rejected (prefix-id mismatch)", "patch/M-0042-foo", ""},
		{"patch/ with E- id rejected (prefix-id mismatch)", "patch/E-0042-foo", ""},
		{"epic/ with G- id rejected (prefix-id mismatch)", "epic/G-0001-foo", ""},
		{"milestone/ with G- id rejected (prefix-id mismatch)", "milestone/G-0001-foo", ""},
		// Per-prefix case-insensitivity of the id segment is preserved
		// (G-0198 constrains the kind letter, not its case).
		{"epic/ lowercase e- id still accepted (case-insensitive)", "epic/e-0001-x", "E-0001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ParseEntityFromBranch(tc.branch); got != tc.want {
				t.Errorf("ParseEntityFromBranch(%q) = %q, want %q", tc.branch, got, tc.want)
			}
		})
	}
}

// TestParseEpicFromWorktreePath covers the G-0332 path-based epic
// signal: the in-repo ritual worktree placement
// (`.claude/worktrees/epic/E-NNNN-<slug>/`, ADR-0023) embeds the
// `epic/E-NNNN-...` shape directly into the worktree's filesystem
// path, independent of whichever branch is currently checked out
// inside it.
func TestParseEpicFromWorktreePath(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, path, want string
	}{
		{"in-repo ritual placement with slug", "/repo/.claude/worktrees/epic/E-0048-skill-drift", "E-0048"},
		{"in-repo ritual placement id-only", "/repo/.claude/worktrees/epic/E-0048", "E-0048"},
		{"epic segment mid-path with trailing segment", "/repo/.claude/worktrees/epic/E-0048-skill-drift/sub", "E-0048"},
		{"epic segment at path root", "epic/E-0007-x", "E-0007"},
		{"narrow-legacy id width preserved on output", "/repo/.claude/worktrees/epic/E-01-old", "E-01"},
		{"lowercase e- id still accepted (case-insensitive)", "/repo/.claude/worktrees/epic/e-0001-x", "E-0001"},
		{"sibling-style path with no epic segment returns empty", "/workspaces/aiwf-epic-E-0048-slug", ""},
		{"milestone worktree path returns empty", "/repo/.claude/worktrees/milestone/M-0197-pass-c", ""},
		{"patch worktree path returns empty", "/repo/.claude/worktrees/patch/G-0332-fix", ""},
		{"epic without id segment returns empty", "/repo/.claude/worktrees/epic/no-id-here", ""},
		{"epic as a substring of another segment returns empty", "/repo/myepic/E-0048-x", ""},
		{"empty path returns empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ParseEpicFromWorktreePath(tc.path); got != tc.want {
				t.Errorf("ParseEpicFromWorktreePath(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

// TestIsRitual: a prefix of each ritual kind counts, and only with an id.
func TestIsRitual(t *testing.T) {
	t.Parallel()
	cases := []struct {
		branch string
		want   bool
	}{
		{"epic/E-0001-engine", true},
		{"milestone/M-0007-cache", true},
		{"patch/g-0099-fix", true},
		{"patch/some-topic", false},
		{"main", false},
		{"", false},
	}
	for _, tc := range cases {
		t.Run(tc.branch, func(t *testing.T) {
			t.Parallel()
			if got := IsRitual(tc.branch); got != tc.want {
				t.Errorf("IsRitual(%q) = %v, want %v", tc.branch, got, tc.want)
			}
		})
	}
}
