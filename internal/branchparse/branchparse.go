// Package branchparse holds the canonical ritual-shape branch grammar
// defined by ADR-0010: `epic/E-NNNN-<slug>`, `milestone/M-NNNN-<slug>`,
// `patch/g-NNNN-<slug>` (case-insensitive id segment). Every reader of a
// branch name's shape goes through it, so they share one regex set.
package branchparse

import (
	"regexp"
	"strings"
)

// branchEntityPattern matches the conventional ritual-branch prefixes,
// enforcing prefix-id coherence (G-0198): each prefix accepts only its
// own id kind.
//
//	epic/E-NNNN-<slug>          → E-NNNN
//	milestone/M-NNNN-<slug>     → M-NNNN
//	patch/g-NNNN-<slug>         → G-NNNN (id segment is case-insensitive)
//
// Incoherent combinations (epic/M-..., milestone/E-..., patch/E-...) and
// other shapes (fix/*, chore/*, patch/<topic-without-id>) yield "" — the
// prefix and the id kind must agree. The three alternation groups are
// mutually exclusive, so exactly one is non-empty on a match.
// Narrow-legacy id widths (E-01, M-007) are preserved as-typed on output;
// canonicalization is a downstream concern handled by entity.Canonicalize
// at the consumer's discretion (e.g. when stamping a trailer).
var branchEntityPattern = regexp.MustCompile(`^(?:epic/([Ee]-\d+)|milestone/([Mm]-\d+)|patch/([Gg]-\d+))(?:-|$)`)

// ParseEntityFromBranch tries to derive an entity id from a ritual-shape
// branch name, requiring the prefix and id kind to agree:
// `epic/E-NNNN-...`, `milestone/M-NNNN-...`, `patch/g-NNNN-...`. Returns
// "" on no match or on a prefix-id mismatch (G-0198) — the caller treats
// that as "not a ritual branch."
func ParseEntityFromBranch(branch string) string {
	m := branchEntityPattern.FindStringSubmatch(branch)
	if m == nil {
		return ""
	}
	// Exactly one of the three alternation groups (epic/E-, milestone/M-,
	// patch/G-) matched; the other two are empty, so concatenation yields
	// the single id segment.
	return strings.ToUpper(m[1] + m[2] + m[3])
}

// branchRungPattern recognizes the kind segment of a ritual-shape
// branch name. Requires an id segment after the kind prefix (matching
// branchEntityPattern's stricter shape), so non-ritual branches under
// the same prefix (e.g., `patch/some-topic` without an id) don't
// falsely classify as a ritual rung.
var branchRungPattern = regexp.MustCompile(`^(epic|milestone|patch)/[EeMmGg]-\d+`)

// RungOf classifies a branch name into its ritual rung:
//
//   - "trunk"     if branch equals trunkShort (config-driven trunk detection).
//   - "epic"      if branch matches `epic/...`.
//   - "milestone" if branch matches `milestone/...`.
//   - "patch"     if branch matches `patch/...`.
//   - ""          on no match (non-ritual branch; detached HEAD; degenerate input).
//
// trunkShort is the consumer's configured trunk short-name as sourced
// from Config.TrunkBranchShortName() (M-0161/AC-1). When trunkShort is
// the empty string, no branch can be classified as "trunk" — the
// empty-guard prevents silent coincidence with an empty CurrentBranch
// (detached-HEAD state).
//
// Trunk detection is config-driven so a repo using `master` (or any
// other operator-chosen trunk) gets the right rung classification
// without regex hardcoding. The ritual-prefix detection (epic/
// milestone/ patch/) is independent of trunkShort — both predicates
// are checked in sequence.
func RungOf(branch, trunkShort string) string {
	if branch == "" {
		return ""
	}
	if trunkShort != "" && branch == trunkShort {
		return "trunk"
	}
	m := branchRungPattern.FindStringSubmatch(branch)
	if m == nil {
		return ""
	}
	return m[1]
}

// epicWorktreePathPattern matches an `epic/E-NNNN-<slug>` segment pair
// anywhere within a worktree's filesystem path. The in-repo ritual
// placement (`.claude/worktrees/epic/E-NNNN-<slug>/`, ADR-0023) embeds
// the branch shape directly into the directory path — a signal
// distinct from, and more stable than, whichever branch happens to be
// checked out inside that worktree at any given moment (G-0332).
var epicWorktreePathPattern = regexp.MustCompile(`(?:^|/)epic/([Ee]-\d+)(?:-|/|$)`)

// ParseEpicFromWorktreePath tries to derive an epic id from a
// worktree's filesystem path. Returns "" when the path carries no
// `epic/E-NNNN-...` segment. G-0332.
func ParseEpicFromWorktreePath(path string) string {
	m := epicWorktreePathPattern.FindStringSubmatch(path)
	if m == nil {
		return ""
	}
	return strings.ToUpper(m[1])
}
