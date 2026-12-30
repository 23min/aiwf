package check

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/tree"
)

// TestRunUntrailedAudit_AuditOnlyClearsWarning covers the
// "warning clears on the next push" promise: a manual commit
// touching an entity file is followed in the same range by an
// audit-only commit on that entity. The warning is suppressed.
func TestRunUntrailedAudit_AuditOnlyClearsWarning(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA:   "manual1",
			Paths: []string{"work/gaps/G-001-leak.md"},
		},
		{
			SHA: "audit01",
			Trailers: []gitops.Trailer{
				{Key: gitops.TrailerVerb, Value: "cancel"},
				{Key: gitops.TrailerEntity, Value: "G-0001"},
				{Key: gitops.TrailerAuditOnly, Value: "manual flip recovery"},
			},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if len(got) != 0 {
		t.Errorf("warning should clear after audit-only on G-001; got %v", findingCodes(got))
	}
}

// TestRunUntrailedAudit_AuditOnlyDoesNotCoverPriorManual covers the
// ordering rule: an audit-only commit BEFORE a manual commit does
// not retroactively cover later manual commits. The warning fires.
func TestRunUntrailedAudit_AuditOnlyBeforeManualStillFires(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA: "audit01",
			Trailers: []gitops.Trailer{
				{Key: gitops.TrailerVerb, Value: "cancel"},
				{Key: gitops.TrailerEntity, Value: "G-0001"},
				{Key: gitops.TrailerAuditOnly, Value: "earlier recovery"},
			},
		},
		{
			SHA:   "manual1",
			Paths: []string{"work/gaps/G-001-leak.md"},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if !hasFinding(got, CodeProvenanceUntrailedEntityCommit) {
		t.Errorf("manual commit AFTER audit-only must still fire; got %v", findingCodes(got))
	}
}

// TestRunUntrailedAudit_AuditOnlyOnDifferentEntityDoesNotCover
// covers the per-entity matching: an audit-only on G-001 does not
// suppress a manual commit on G-002.
func TestRunUntrailedAudit_AuditOnlyOnDifferentEntityDoesNotCover(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA:   "manual1",
			Paths: []string{"work/gaps/G-002-other.md"},
		},
		{
			SHA: "audit01",
			Trailers: []gitops.Trailer{
				{Key: gitops.TrailerVerb, Value: "cancel"},
				{Key: gitops.TrailerEntity, Value: "G-0001"},
				{Key: gitops.TrailerAuditOnly, Value: "different entity"},
			},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if !hasFinding(got, CodeProvenanceUntrailedEntityCommit) {
		t.Errorf("audit-only on G-001 must not cover G-002; got %v", findingCodes(got))
	}
}

// TestRunUntrailedAudit_G0231_PerSHAEntityAckSuppresses is the
// per-(SHA, entity) ack consumer test added by G-0231 item 3.
// When the audit sees a (commit, entity) finding for which the
// ackedSHAEntities map carries an entry, the finding is
// suppressed. SHA-only acks (the legacy per-SHA blanket via
// WalkAcknowledgedSHAs) do NOT suppress this rule — the suppression
// requires the BOTH-trailers shape (aiwf-force-for + aiwf-entity)
// that WalkAcknowledgedSHAEntities builds.
//
// Three flavors:
//   - per-(SHA, entity) ack present → finding suppressed.
//   - per-(SHA, entity) ack present for a DIFFERENT entity → finding fires.
//   - nil/empty ack map → finding fires (the unsuppressed baseline).
func TestRunUntrailedAudit_G0231_PerSHAEntityAckSuppresses(t *testing.T) {
	t.Parallel()
	manualCommit := UntrailedCommit{
		SHA:        "abcdef1234567890abcdef1234567890abcdef12",
		ParentSHAs: []string{"baseparent00000000000000000000000000000000"},
		Subject:    "manual: edit G-001",
		Paths:      []string{"work/gaps/G-0001-leak.md"},
	}

	t.Run("ack for the right entity suppresses the finding", func(t *testing.T) {
		t.Parallel()
		acked := map[string]map[string]bool{
			manualCommit.SHA: {"G-0001": true},
		}
		got := RunUntrailedAudit([]UntrailedCommit{manualCommit}, acked)
		if len(got) != 0 {
			t.Errorf("per-(SHA, entity) ack must suppress the (SHA, entity) finding; got %v", got)
		}
	})

	t.Run("ack for a different entity does not suppress", func(t *testing.T) {
		t.Parallel()
		acked := map[string]map[string]bool{
			manualCommit.SHA: {"G-0002": true}, // wrong entity
		}
		got := RunUntrailedAudit([]UntrailedCommit{manualCommit}, acked)
		if len(got) != 1 {
			t.Errorf("ack for wrong entity must not suppress; got %d findings (%v)", len(got), got)
		}
	})

	t.Run("nil ack map leaves the finding firing", func(t *testing.T) {
		t.Parallel()
		got := RunUntrailedAudit([]UntrailedCommit{manualCommit}, nil)
		if len(got) != 1 {
			t.Errorf("nil ack map must leave the finding intact; got %d findings (%v)", len(got), got)
		}
	})
}

// TestRunUntrailedAudit_NoFFMergeCommitSkipped is the carveout
// for G-0231 item 3. An ordinary `git merge` (non-squash, multi-
// parent) is skipped — its content traces back to feature-branch
// commits reachable via the second parent that carry their own
// `aiwf-verb:` trailers and were audited by the feature branch's
// own pre-push hook. Auditing the merge on first-parent ancestry
// just double-counts those events; the trunk window was
// ~86% merge-commit noise before this carveout landed.
//
// Three orthogonal flavors are checked: a real `--no-ff` merge
// (no finding), a squash-merge whose subject ends in `(#NNN)`
// (still fires — GitHub strips trailers, so the squash commit is
// the only audit-trail event the integration branch holds), and
// a single-parent direct edit (still fires).
func TestRunUntrailedAudit_NoFFMergeCommitSkipped(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA:        "merge001",
			ParentSHAs: []string{"main001", "feat001"},
			Subject:    "merge: bring M-0091 onto main",
			Paths:      []string{"work/epics/E-0001/M-0091-x.md"},
		},
		{
			SHA:        "sqsh002",
			ParentSHAs: []string{"main002", "feat002"},
			Subject:    "feat(api): add caching (#42)",
			Paths:      []string{"work/gaps/G-0002-y.md"},
		},
		{
			SHA:        "direct3",
			ParentSHAs: []string{"main003"},
			Subject:    "manual: flip G-003 wontfix",
			Paths:      []string{"work/gaps/G-0003-z.md"},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	// Expect exactly two findings: the squash and the direct edit.
	// Merge commit must NOT appear.
	if len(got) != 2 {
		t.Fatalf("findings = %d, want 2 (squash + direct, merge skipped); got %+v", len(got), got)
	}
	wantSHAs := map[string]string{"sqsh002": "squash-merge", "direct3": ""}
	for _, f := range got {
		want, ok := wantSHAs[shaFromMessage(f.Message)]
		if !ok {
			t.Errorf("unexpected finding from %s (Subcode=%q): %s", shaFromMessage(f.Message), f.Subcode, f.Message)
			continue
		}
		if f.Subcode != want {
			t.Errorf("finding from %s: subcode = %q, want %q", shaFromMessage(f.Message), f.Subcode, want)
		}
	}
	// Defensive: explicitly assert the merge commit's SHA does not appear.
	for _, f := range got {
		if strings.Contains(f.Message, "merge00") {
			t.Errorf("merge commit must not produce a finding; got %q", f.Message)
		}
	}
}

// shaFromMessage extracts the 7-char short SHA the finding embeds
// in its Message ("commit <short> touched <id>..."). Returns "" on
// shape mismatch; tests using this helper assert via map lookup so
// "" never collides with a real SHA prefix.
func shaFromMessage(msg string) string {
	const tag = "commit "
	i := strings.Index(msg, tag)
	if i < 0 {
		return ""
	}
	rest := msg[i+len(tag):]
	if len(rest) < 7 {
		return ""
	}
	return rest[:7]
}

// TestRunUntrailedAudit_SquashMergeSubcode covers G31: when the
// offending untrailered commit's subject matches GitHub's default
// squash-merge pattern (ends in ` (#NNN)`), the finding fires
// with subcode `squash-merge`. A subject without that suffix
// produces the bare code only.
func TestRunUntrailedAudit_SquashMergeSubcode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		subject     string
		wantSubcode string
	}{
		{"github default", "feat(api): add caching (#42)", "squash-merge"},
		{"plain hand-edit", "manual: flip G-001 wontfix", ""},
		{"prose with parens", "fix bug (the second one)", ""},
		{"single-digit PR", "chore: minor tweak (#1)", "squash-merge"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := RunUntrailedAudit([]UntrailedCommit{
				{
					SHA:     "abc1234",
					Subject: tt.subject,
					Paths:   []string{"work/gaps/G-001-leak.md"},
				},
			}, nil)
			if len(got) != 1 {
				t.Fatalf("findings = %d, want 1; got %v", len(got), got)
			}
			if got[0].Code != CodeProvenanceUntrailedEntityCommit {
				t.Errorf("code = %q, want %q", got[0].Code, CodeProvenanceUntrailedEntityCommit)
			}
			if got[0].Subcode != tt.wantSubcode {
				t.Errorf("subcode = %q, want %q", got[0].Subcode, tt.wantSubcode)
			}
		})
	}
}

// TestRunUntrailedAudit_PerEntityFindings: a single manual commit
// touching three entity files emits three findings, one per
// entity. Each finding carries the entity id; messages are short
// (no embedded path list).
func TestRunUntrailedAudit_PerEntityFindings(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA: "manual1",
			Paths: []string{
				"work/gaps/G-001-leak.md",
				"work/gaps/G-002-other.md",
				"work/decisions/D-005-yaml.md",
			},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if len(got) != 3 {
		t.Fatalf("findings = %d, want 3 (one per entity); got %v", len(got), got)
	}
	wantIDs := map[string]bool{"G-0001": true, "G-0002": true, "D-0005": true}
	for _, f := range got {
		if f.Code != CodeProvenanceUntrailedEntityCommit {
			t.Errorf("code = %q, want %q", f.Code, CodeProvenanceUntrailedEntityCommit)
		}
		if !wantIDs[f.EntityID] {
			t.Errorf("EntityID = %q, want one of G-001/G-002/D-005", f.EntityID)
		}
		if strings.Contains(f.Message, ",") || strings.Contains(f.Message, "entity files") {
			t.Errorf("per-entity message should be short, no path list; got %q", f.Message)
		}
	}
}

// TestRunUntrailedAudit_AuditOnlyClearsPerEntity: a manual commit
// touches G-001 and G-002; a later audit-only commit covers only
// G-001. Result: one finding remaining (G-002), not zero, not two.
// This is the load-bearing fix from issue #5 sub-item 1 — the
// previous all-or-nothing suppression left BOTH warnings flagged
// in this scenario.
func TestRunUntrailedAudit_AuditOnlyClearsPerEntity(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA: "manual1",
			Paths: []string{
				"work/gaps/G-001-leak.md",
				"work/gaps/G-002-other.md",
			},
		},
		{
			SHA: "audit01",
			Trailers: []gitops.Trailer{
				{Key: gitops.TrailerVerb, Value: "cancel"},
				{Key: gitops.TrailerEntity, Value: "G-0001"},
				{Key: gitops.TrailerAuditOnly, Value: "manual flip recovery"},
			},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if len(got) != 1 {
		t.Fatalf("findings = %d, want 1 (only uncovered entity); got %v", len(got), got)
	}
	if got[0].EntityID != "G-0002" {
		t.Errorf("remaining finding EntityID = %q, want G-002", got[0].EntityID)
	}
}

// TestRunUntrailedAudit_CompositeAuditCoversParentManual: an
// `aiwf <verb> --audit-only` on `M-001/AC-1` rolls up to M-001 for
// matching, so a manual mutation of the M-001 file before it is
// covered.
func TestRunUntrailedAudit_CompositeAuditCoversParentManual(t *testing.T) {
	t.Parallel()
	commits := []UntrailedCommit{
		{
			SHA:   "manual1",
			Paths: []string{"work/epics/E-01-foo/M-001-cache.md"},
		},
		{
			SHA: "audit01",
			Trailers: []gitops.Trailer{
				{Key: gitops.TrailerVerb, Value: "promote"},
				{Key: gitops.TrailerEntity, Value: "M-0001/AC-1"},
				{Key: gitops.TrailerAuditOnly, Value: "AC backfill"},
			},
		},
	}
	got := RunUntrailedAudit(commits, nil)
	if len(got) != 0 {
		t.Errorf("composite-id audit-only on M-001/AC-1 should cover manual on M-001; got %v", findingCodes(got))
	}
}

// TestRunUntrailedAudit covers step 7b: a commit touching entity
// files without an aiwf-verb: trailer should fire one warning. A
// commit with the trailer is silent; a commit touching only
// non-entity files is silent.
func TestRunUntrailedAudit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		commits   []UntrailedCommit
		wantCount int
	}{
		{
			name: "manual commit touching milestone fires",
			commits: []UntrailedCommit{
				{
					SHA:   "abc1234",
					Paths: []string{"work/epics/E-01-foo/M-001-bar.md"},
				},
			},
			wantCount: 1,
		},
		{
			name: "trailered verb commit is silent",
			commits: []UntrailedCommit{
				{
					SHA: "def5678",
					Trailers: []gitops.Trailer{
						{Key: gitops.TrailerVerb, Value: "promote"},
						{Key: gitops.TrailerEntity, Value: "M-0001"},
					},
					Paths: []string{"work/epics/E-01-foo/M-001-bar.md"},
				},
			},
			wantCount: 0,
		},
		{
			name: "non-entity-only commit is silent",
			commits: []UntrailedCommit{
				{
					SHA:   "999aaaa",
					Paths: []string{"STATUS.md", "aiwf.yaml", ".claude/skills/x.md"},
				},
			},
			wantCount: 0,
		},
		{
			name: "mixed commit fires once for the entity path",
			commits: []UntrailedCommit{
				{
					SHA:   "555ccc1",
					Paths: []string{"STATUS.md", "work/gaps/G-001-leak.md"},
				},
			},
			wantCount: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := RunUntrailedAudit(tt.commits, nil)
			if len(got) != tt.wantCount {
				t.Fatalf("findings = %d (%v), want %d", len(got), findingCodes(got), tt.wantCount)
			}
			if tt.wantCount == 1 && got[0].Code != CodeProvenanceUntrailedEntityCommit {
				t.Errorf("finding code = %q, want %q", got[0].Code, CodeProvenanceUntrailedEntityCommit)
			}
			if tt.wantCount == 1 && got[0].Severity != SeverityError {
				t.Errorf("severity = %q, want %q (G-0231 item 3 bumped this from warning)", got[0].Severity, SeverityError)
			}
		})
	}
}

// TestRoleIDOK covers the role/id shape predicate (mirrors the
// ValidateTrailer regex, exposed here for the in-package shape
// checks).
func TestRoleIDOK(t *testing.T) {
	t.Parallel()
	tests := []struct {
		s    string
		want bool
	}{
		{"", false},
		{"human/peter", true},
		{"ai/claude", true},
		{"bot/ci", true},
		{"human", false},        // no slash
		{"/peter", false},       // empty role
		{"human/", false},       // empty id
		{"a/b/c", false},        // two slashes
		{"human peter", false},  // no slash
		{"human /peter", false}, // whitespace
		{"human\tpeter", false}, // tab
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			if got := roleIDOK(tt.s); got != tt.want {
				t.Errorf("roleIDOK(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

// TestWalkRenameChain covers three branches:
//   - empty input passes through;
//   - a healthy chain walks forward to the terminal id;
//   - a cycle (defensive — corrupted history) is broken by the
//     visit-once guard, returning the current position rather than
//     looping.
func TestWalkRenameChain(t *testing.T) {
	t.Parallel()
	t.Run("empty id", func(t *testing.T) {
		if got := walkRenameChain("", map[string]string{"E-0001": "E-0002"}); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
	t.Run("healthy chain", func(t *testing.T) {
		chain := map[string]string{
			"E-0001": "E-0002",
			"E-0002": "E-0003",
		}
		if got := walkRenameChain("E-0001", chain); got != "E-0003" {
			t.Errorf("got %q, want E-03", got)
		}
	})
	t.Run("not in chain", func(t *testing.T) {
		if got := walkRenameChain("E-0099", map[string]string{"E-0001": "E-0002"}); got != "E-0099" {
			t.Errorf("got %q, want E-99 (unchanged)", got)
		}
	})
	t.Run("cycle broken", func(t *testing.T) {
		// E-01 → E-02 → E-01 (corrupted; should not loop forever).
		chain := map[string]string{
			"E-0001": "E-0002",
			"E-0002": "E-0001",
		}
		got := walkRenameChain("E-0001", chain)
		// The cycle guard returns the latest unvisited position
		// before the cycle closes. Either E-01 or E-02 is acceptable
		// (the implementation visits E-01 first, walks to E-02, then
		// E-02→E-01 hits the visited set and returns E-02).
		if got != "E-0002" && got != "E-0001" {
			t.Errorf("got %q, want E-01 or E-02 (cycle broken without looping)", got)
		}
	})
}

// TestResolveViaPriorIDs covers every branch of the helper introduced
// for G-0118: empty id, nil tree, no prior_ids match, and a found
// prior_ids match (returning the current id of the renamed entity).
func TestResolveViaPriorIDs(t *testing.T) {
	t.Parallel()
	tr := buildProvenanceTreeWithRenamed(t)
	tests := []struct {
		name string
		id   string
		t    *tree.Tree
		want string
	}{
		{name: "empty id passes through", id: "", t: tr, want: ""},
		{name: "nil tree passes through", id: "M-0099", t: nil, want: "M-0099"},
		{name: "absent id with no prior match passes through", id: "M-0500", t: tr, want: "M-0500"},
		{name: "live id with no prior match passes through", id: "M-0001", t: tr, want: "M-0001"},
		// The function returns prior.ID as-loaded from frontmatter
		// (canonical width here). Downstream Reaches() canonicalizes
		// both sides anyway, so on-disk width passes through unchanged.
		{name: "old id resolves forward via prior_ids", id: "M-0099", t: tr, want: "M-0001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := resolveViaPriorIDs(tt.id, tt.t)
			if got != tt.want {
				t.Errorf("resolveViaPriorIDs(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

// hasFinding reports whether any finding has the given code.
func hasFinding(fs []Finding, code string) bool {
	for i := range fs {
		if fs[i].Code == code {
			return true
		}
	}
	return false
}

func findingCodes(fs []Finding) []string {
	out := make([]string, len(fs))
	for i := range fs {
		out[i] = string(fs[i].Severity) + " " + fs[i].Code
	}
	return out
}

// buildProvenanceTreeWithRenamed loads a small tree that holds a
// renumbered milestone: M-0001 (in tree) carries `prior_ids: [M-0099]`,
// so a historical commit naming M-0099 resolves forward to M-0001
// via the lineage list. M-0099 is NOT a separate live entity in this
// tree — the only signal for the rename is the prior_ids field.
func buildProvenanceTreeWithRenamed(t *testing.T) *tree.Tree {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"work/epics/E-0001-platform/epic.md": "---\nid: E-0001\ntitle: Platform\nstatus: active\n---\n",
		"work/epics/E-0001-platform/M-0001-cache.md": "---\nid: M-0001\ntitle: Cache warmup\n" +
			"status: in_progress\nparent: E-0001\nprior_ids:\n  - M-0099\n---\n",
		"work/epics/E-0009-unrelated/epic.md": "---\nid: E-0009\ntitle: Unrelated\nstatus: proposed\n---\n",
	}
	for relPath, content := range files {
		full := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tr, _, err := tree.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("tree.Load: %v", err)
	}
	return tr
}

// buildProvenanceTreeWithRenamedAndCollision builds the G-0118
// reproduction: M-0001 under E-0001 carries `prior_ids: [M-0099]`,
// AND a separate live entity M-0099 exists under the unrelated
// E-0009 (the parallel allocation that took the old id post-merge).
// A bare ByID("M-0099") resolves to the wrong entity; only ByPriorID
// returns the correctly-renumbered M-0001.
func buildProvenanceTreeWithRenamedAndCollision(t *testing.T) *tree.Tree {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"work/epics/E-0001-platform/epic.md": "---\nid: E-0001\ntitle: Platform\nstatus: active\n---\n",
		"work/epics/E-0001-platform/M-0001-cache.md": "---\nid: M-0001\ntitle: Cache warmup\n" +
			"status: in_progress\nparent: E-0001\nprior_ids:\n  - M-0099\n---\n",
		"work/epics/E-0009-unrelated/epic.md": "---\nid: E-0009\ntitle: Unrelated\nstatus: proposed\n---\n",
		// Parallel allocation under E-0009 took the old id.
		"work/epics/E-0009-unrelated/M-0099-other.md": "---\nid: M-0099\ntitle: Other milestone\n" +
			"status: in_progress\nparent: E-0009\n---\n",
	}
	for relPath, content := range files {
		full := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tr, _, err := tree.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("tree.Load: %v", err)
	}
	return tr
}
