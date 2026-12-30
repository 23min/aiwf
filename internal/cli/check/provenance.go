package check

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/23min/aiwf/internal/branchparse"
	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
	"github.com/23min/aiwf/internal/skills"
	"github.com/23min/aiwf/internal/tree"
)

// RunProvenanceCheck walks every commit reachable from HEAD that
// carries any `aiwf-*` trailer and runs the I2.5 standing rules
// against the result. It also runs the step-7b untrailered-entity-
// commit warning, scoped per the rules in ResolveUntrailedRange:
//   - --since <ref> on the verb wins.
//   - Otherwise `@{u}..HEAD` when an upstream is configured, less the
//     commits already on the remote's trunk.
//   - Otherwise the audit is SKIPPED with a single
//     `provenance-untrailered-scope-undefined` advisory. Falling back
//     to "all of HEAD" instead floods long-lived branches with
//     warnings against commits already merged in from trunk. See
//     issue #5 sub-item 2.
//
// Returns a single concatenated finding slice; transport errors
// propagate.
//
// Why grep on `^aiwf-` for the standing rules: every rule is keyed
// on at least one aiwf trailer (actor, principal, scope-ends, etc.).
// Untrailered commits are handled by the separate step-7b audit pass,
// which uses a different filter (range scoped per ResolveUntrailedRange,
// no trailer grep).
//
// M-0159/AC-3: ackedSHAs is the gather-layer-computed map of
// retroactively-acknowledged commit SHAs (via
// check.WalkAcknowledgedSHAs called once at check.go::Run), passed
// through to the consumers this function forwards it to.
// check.WalkAcknowledgedSHAs' own doc enumerates the full consumer
// set and is the copy class 4f of PolicyAcksHelperLift holds to the
// policy rosters; re-listing them here would be a second copy that
// nothing checks.
func RunProvenanceCheck(ctx context.Context, root string, t *tree.Tree, since string, registeredVerbs map[string]struct{}, ackedSHAs map[string]bool, ackedSHAEntities map[string]map[string]bool, head []check.HeadCommit) ([]check.Finding, error) {
	if !cliutil.HasCommits(ctx, root) {
		return nil, nil
	}
	findings, sErr := shallowHistoryFindings(ctx, root)
	if sErr != nil { //coverage:ignore HasCommits has already run git in this repository, and `git rev-parse --is-shallow-repository` fails only outside one
		return nil, sErr
	}
	commits := provenanceCommitsFromHead(head)
	findings = append(findings, check.RunProvenance(commits, ackedSHAs)...)
	trunkShort := cliutil.ConfiguredTrunkBranchShortName(root)

	// M-0161/AC-8 (G-0209) + G-0270: promote-on-wrong-branch
	// detection. Activating-promote commits (epic → active,
	// milestone → in_progress) must land on the parent branch per
	// ADR-0010. The rule resolves each expected branch's tip and asks
	// the commit DAG for ancestry, so it finds an activation commit
	// whatever the name of the branch it landed on. A nil DAG (the
	// rev-list failed) silences it.
	if branchTips, bErr := ritualBranchTips(ctx, root, trunkShort); bErr == nil {
		dag, _ := check.BuildCommitDAG(ctx, root)
		expectedBranches := expectedParentBranchesForPromote(t, trunkShort)
		// G-0270 Part 3: candidate commits for THIS rule alone are
		// gathered across every LOCAL branch (--branches), not just HEAD.
		// Every other provenance rule keeps the narrower head-scoped
		// `commits` above — the HEAD-only walk is exactly why the
		// G-0270 incident's misplaced activation commit was never
		// even considered a candidate when `aiwf check` ran from a
		// different branch/worktree than the one it landed on.
		if localBranchCommits, gErr := gatherActivationCommitsLocalBranches(ctx, root); gErr == nil {
			findings = append(findings, check.RunPromoteOnWrongBranch(localBranchCommits, expectedBranches, dag, branchTips, trunkShort, ackedSHAs, t)...)
		}
	}

	// M-0160/AC-4: id-rename-untrailered rule. Walk
	// merge-base(HEAD, trunk)..HEAD for commits that rename
	// id-bearing entity files without an aiwf-verb trailer in the
	// rename-class closed set (retitle/rename/reallocate/archive/
	// move). Catches the failure mode the shipped guidance's rule
	// against `git mv` names: an operator used inline
	// `git mv` instead of `aiwf reallocate`. ackedSHAs (M-0159/AC-3
	// helper-lift) exempts retroactively acknowledged commits.
	//
	// Wired BEFORE the untrailered-range resolution because this
	// rule is independent of the untrailered-audit scope — it uses
	// the trunk ref directly (same as the trunk-collision rule),
	// not @{u}..HEAD. Putting it after would mean it gets
	// short-circuited by the `provenance-untrailered-scope-undefined`
	// advisory on feature branches with no upstream.
	//
	// A nil/missing TrunkRef means the trunk-view computation was
	// skipped (no remotes configured, or trunk ref unresolved); the
	// rule degrades to "no cross-tree view, silent" just as the
	// trunk-collision rule does.
	if t != nil && t.TrunkRef != "" {
		renames := check.WalkUntrailedIDRenames(ctx, root, t.TrunkRef)
		findings = append(findings, check.RunIDRenameUntrailered(renames, ackedSHAs)...)
	}

	rangeArg, advisory, rErr := ResolveUntrailedRange(ctx, root, since)
	if rErr != nil {
		return nil, rErr
	}
	if advisory != nil {
		findings = append(findings, *advisory)
		return findings, nil
	}
	// Rebasing a pushed branch onto the trunk, or fast-forwarding it there,
	// puts the trunk's published commits in `@{u}..HEAD`. The rules that
	// judge one commit at a time leave them out. A --since range keeps them,
	// so an operator can still ask for them.
	//
	// The untrailered audit lets an audit-only commit clear an earlier one.
	// Leaving out the trunk never drops an audit-only commit that a branch
	// commit needs, because on a --first-parent walk the trunk's commits
	// are the oldest. A walk that entered merges would lose that.
	revs := []string{rangeArg}
	if full, ok := check.RemoteTrackingTrunk(ctx, root, trunkRefOf(t)); ok && since == "" {
		revs = append(revs, "--not", full)
	}
	untrailed, uErr := ReadUntrailedCommits(ctx, root, revs...)
	if uErr != nil {
		return nil, uErr
	}
	findings = append(findings, check.RunUntrailedAudit(untrailed, ackedSHAEntities)...)
	// The push-seam membership gate judges the same range from its two ends,
	// so it takes the range's base rather than the first-parent commit list
	// read above: a drop reaching HEAD through a merge, or carried by a
	// renamed file, is invisible to that list and is still published.
	findings = append(findings, check.RunEntityBodySectionDropped(
		check.WalkDroppedBodySections(ctx, root, strings.TrimSuffix(rangeArg, "..HEAD"), trunkRefOf(t)), ackedSHAs,
	)...)
	// G-0150: report any `aiwf-verb:` trailer whose value is not in
	// the running binary's Cobra command tree.
	//
	// G-0190: the ritual-verb allowlist is derived from the embedded
	// ritual snapshot via skills.RitualTrailerVerbs so it stays in
	// lock-step with what the rituals actually stamp. An extraction
	// error degrades to the empty set — the rule then flags ritual
	// stamps as unknown, which is preferable to silently allowing
	// arbitrary values.
	ritualVerbs, _ := skills.RitualTrailerVerbs()
	findings = append(findings, check.RunTrailerVerbUnknown(asScopeCommits(untrailed), registeredVerbs, ritualVerbs, ackedSHAs)...)
	return findings, nil
}

// trunkRefOf returns the configured trunk ref the loaded tree resolved, or empty
// when the trunk view was skipped.
func trunkRefOf(t *tree.Tree) string {
	if t == nil {
		return ""
	}
	return t.TrunkRef
}

// asScopeCommits adapts the untrailered-audit's commit shape to the
// scope.Commit shape the trailer-verb rule reads. Both carry SHA +
// parsed trailers; the rule needs nothing else.
func asScopeCommits(in []check.UntrailedCommit) []scope.Commit {
	if len(in) == 0 {
		return nil
	}
	out := make([]scope.Commit, len(in))
	for i, c := range in {
		out[i] = scope.Commit{SHA: c.SHA, Trailers: c.Trailers}
	}
	return out
}

// ResolveUntrailedRange picks the `git log` range for the step-7b
// untrailered-entity audit. Three branches:
//
//  1. since != "" — the operator's explicit choice wins. Validates
//     the ref shape via `git rev-parse --verify`; an unrecognized
//     ref returns a usage-error advisory finding so the audit is
//     still skipped (rather than failing the whole check verb).
//  2. else, an upstream is configured — return `@{u}..HEAD`.
//  3. else — return ("", advisory) so the caller skips the scan
//     and surfaces the undefined-scope warning.
func ResolveUntrailedRange(ctx context.Context, root, since string) (string, *check.Finding, error) {
	if since != "" {
		// Verify the ref before trusting it: a typo in `--since`
		// would otherwise cause a `git log` failure that aborts
		// the whole `aiwf check` run.
		verify := exec.CommandContext(ctx, "git", "rev-parse", "--verify", since+"^{commit}")
		verify.Dir = root
		if err := verify.Run(); err != nil {
			advisory := &check.Finding{
				Code:     check.CodeProvenanceUntrailedScopeUndefined,
				Severity: check.SeverityWarning,
				Message: fmt.Sprintf("--since %q does not resolve to a commit; provenance audit, body-section gate and instruction-file fence skipped",
					since),
			}
			return "", advisory, nil
		}
		return since + "..HEAD", nil, nil
	}
	upstream := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	upstream.Dir = root
	if err := upstream.Run(); err == nil {
		return "@{u}..HEAD", nil, nil
	}
	advisory := &check.Finding{
		Code:     check.CodeProvenanceUntrailedScopeUndefined,
		Severity: check.SeverityWarning,
		Message:  "no upstream configured and no --since <ref>; provenance audit, body-section gate and instruction-file fence skipped",
	}
	return "", advisory, nil
}

// ReadUntrailedCommits returns the commits in revs (e.g.
// `@{u}..HEAD`, or `<sha>..HEAD` from --since) along with their
// trailer set and the relative paths each commit touched.
//
// The range is supplied by the caller (ResolveUntrailedRange);
// ReadUntrailedCommits is purely the git-log invocation +
// parsing. An empty range (HEAD == @{u}) returns no commits,
// no findings.
//
// `-m --first-parent` walks the integration-branch view (G32):
// merge commits surface their introduced changes (against their
// first parent) so the audit pass sees entity-file paths brought
// in by `git merge`, while feature-branch commits not on
// first-parent ancestry are correctly excluded (those are the
// feature branch's own warning scope, not the integration
// branch's). Without `-m` the default is "show no diff for merge
// commits," which silently bypassed the audit for merges that
// absorbed entity-file changes from a feature branch.
//
// G-0231 item 3 shifts where the merge-vs-direct-edit decision
// lives: the reader still emits the data (the merge commit's
// touched paths, its parent SHAs), and RunUntrailedAudit decides
// to SKIP ordinary `--no-ff` merges based on len(ParentSHAs) > 1
// + non-squash subject. The reader stays dumb; the rule decides.
// Squash-merge commits in the range keep firing because GitHub strips
// trailers and the squash IS the only audit-trail event on the
// integration branch. See `internal/check/provenance.go` RunUntrailedAudit
// for the carveout's predicate and rationale.
func ReadUntrailedCommits(ctx context.Context, root string, revs ...string) ([]check.UntrailedCommit, error) {
	const fieldSep = "\x1f"
	const recSep = "\x1e"
	// %P (parent SHAs, space-separated) is included so RunUntrailedAudit
	// can identify and skip ordinary `--no-ff` merge commits (G-0231
	// item 3). Field order is SHA → parents → subject → trailers →
	// paths; ParseUntrailedCommits is the only consumer and is
	// updated in lockstep.
	args := []string{
		"log",
		"--reverse",
		"-m",
		"--first-parent",
		"--name-only",
		"--pretty=tformat:" + recSep + "%H" + fieldSep + "%P" + fieldSep + "%s" + fieldSep + "%(trailers:only=true,unfold=true)" + fieldSep,
	}
	args = append(args, revs...)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("git log: %w\n%s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("git log: %w", err)
	}
	return ParseUntrailedCommits(string(out)), nil
}

// ParseUntrailedCommits unpacks the multi-record stream produced by
// ReadUntrailedCommits. The format is:
//
//	<RS>{SHA}<US>{parent SHAs, space-separated}<US>{subject}<US>{trailers}<US>
//	{file1}
//	{file2}
//	...
//	<RS>{SHA}<US>...
//
// Parents, trailers, and file lists are all whitespace- or newline-
// delimited. Subject is the commit's first line, used for the
// squash-merge specialization (G31); parent SHAs feed the merge-
// commit carveout (G-0231 item 3). Empty input (no unpushed
// commits) returns nil.
func ParseUntrailedCommits(s string) []check.UntrailedCommit {
	const fieldSep = "\x1f"
	const recSep = "\x1e"
	var out []check.UntrailedCommit
	for _, rec := range strings.Split(s, recSep) {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		parts := strings.SplitN(rec, fieldSep, 5)
		if len(parts) < 5 {
			continue
		}
		var paths []string
		for _, line := range strings.Split(parts[4], "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			paths = append(paths, line)
		}
		var parents []string
		for _, p := range strings.Fields(parts[1]) {
			if p == "" {
				continue
			}
			parents = append(parents, p)
		}
		out = append(out, check.UntrailedCommit{
			SHA:        strings.TrimSpace(parts[0]),
			ParentSHAs: parents,
			Subject:    strings.TrimSpace(parts[2]),
			Trailers:   gitops.ParseTrailers(parts[3]),
			Paths:      paths,
		})
	}
	return out
}

// provenanceTrailerLineRE matches a commit whose message carries an
// aiwf-* trailer line, reproducing the prior `git log -E --grep
// '^aiwf-[a-z-]+:'` filter in-memory. `(?m)` makes `^` match the start
// of any line in the body, exactly as git's ERE `^` does against the
// log message. Verified to select the identical commit set on the
// kernel tree (M-0216/AC-5).
var provenanceTrailerLineRE = regexp.MustCompile(`(?m)^aiwf-[a-z-]+:`)

// provenanceCommitsFromHead returns every HEAD-reachable commit whose
// message carries any aiwf-* trailer, oldest-first — derived from the
// shared head walk (M-0216/AC-5) instead of its own `git log --reverse
// -E --grep` pass. The output shape matches scope.Commit (SHA + parsed
// trailers) so check.RunProvenance stays I/O-free. head is already
// oldest-first (WalkHeadCommits uses --reverse), so the order
// RunProvenance depends on is preserved.
func provenanceCommitsFromHead(head []check.HeadCommit) []scope.Commit {
	var commits []scope.Commit
	for i := range head {
		c := &head[i]
		if c.SHA == "" || !provenanceTrailerLineRE.MatchString(c.Body) {
			continue
		}
		commits = append(commits, scope.Commit{
			SHA:      c.SHA,
			Trailers: c.Trailers,
		})
	}
	return commits
}

// ritualBranchTips maps the short name of the configured trunk branch and of
// each local ritual branch (epic/E-NNNN-…, milestone/M-NNNN-…, patch/…) to its
// tip SHA. A branch of any other shape is left out: no entity names one as the
// branch its activating promote belongs on.
func ritualBranchTips(ctx context.Context, root, trunkShort string) (map[string]string, error) {
	cmd := exec.CommandContext(ctx, "git", "for-each-ref", "refs/heads/", "--format=%(refname:short)%00%(objectname)")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git for-each-ref in %s: %w", root, err)
	}
	tips := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		name, tip, ok := strings.Cut(strings.TrimSpace(line), "\x00")
		if ok && (name == trunkShort || branchparse.ParseEntityFromBranch(name) != "") {
			tips[name] = tip
		}
	}
	return tips, nil
}

// activationPromoteGrepPattern selects commits whose message carries an
// activating `aiwf-verb: promote` trailer line, matching git's own `-E`
// (POSIX ERE) grammar for `--grep`. Server-side filtering (git evaluates
// the pattern per-commit during the walk) keeps gatherActivationCommitsLocalBranches
// from having to parse every commit in history just to discard
// non-promote ones.
const activationPromoteGrepPattern = "^aiwf-verb: promote$"

// gatherActivationCommitsLocalBranches returns every commit reachable
// from any LOCAL branch (`git log --branches`) whose message carries an
// `aiwf-verb: promote` trailer line, oldest-first. G-0270: every other
// provenance rule is fed provenanceCommitsFromHead's HEAD-scoped
// commits, which is exactly why the reported incident's misplaced
// epic-activation commit was never even considered a candidate —
// `aiwf check` was run from a different branch than the one the commit
// landed on, and a HEAD-only walk cannot see a commit that isn't its own
// ancestor. This gather is scoped ONLY to
// check.RunPromoteOnWrongBranch's candidate set; it does not widen any
// other rule's scope.
//
// Scoped to local branches (`--branches`), not `--all` (which also
// pulls in remote-tracking refs and tags): the branchTips map this
// rule checks candidates against (ritualBranchTips) is itself
// local-heads-only. Widening the
// candidate scope past that would judge a remote-only commit — or a
// correct on-trunk activation sitting on a fetched-but-not-yet-merged
// `origin/main` — against tips it was never resolved against, firing
// on activations that are actually correct, just not yet
// pulled/merged locally. The original G-0270 incident is still fully
// covered: the misplaced commit sat on a local branch in the shared
// checkout, which `--branches` sees regardless of which branch `aiwf
// check` currently runs from.
//
// A dedicated `--grep`-filtered `git log` (rather than reusing
// gitops.BulkRevwalk, which already runs one `--all` pass for
// FSMHistoryConsistent) is deliberate: BulkRevwalk's `--raw --no-abbrev
// -M` requests a full per-commit diff computation this rule has no use
// for — reusing it would pay that cost across the whole history just
// to read two trailers. `--grep` lets git discard non-matching commits
// during the walk itself, so only activation-shaped commits are ever
// parsed here.
func gatherActivationCommitsLocalBranches(ctx context.Context, root string) ([]scope.Commit, error) {
	const fieldSep = "\x1f"
	const recSep = "\x1e"
	args := []string{
		"log", "--branches", "--reverse", "-E", "--grep", activationPromoteGrepPattern,
		"--pretty=tformat:" + recSep + "%H" + fieldSep + "%(trailers:only=true,unfold=true)",
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil { //coverage:ignore defensive: `git log` failing on a repo aiwf check has already loaded a tree from has no realistic trigger short of a corrupted .git; this mirrors the identical, likewise-unannotated shape at ReadUntrailedCommits's own git log call in this file
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) { //coverage:ignore same unreachable-without-a-corrupted-.git class as the outer guard above; both branches of this nested error-formatting split are equally untriggerable
			return nil, fmt.Errorf("git log --branches: %w\n%s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("git log --branches: %w", err) //coverage:ignore see above
	}
	return parseActivationCommitsLocalBranches(string(out)), nil
}

// parseActivationCommitsLocalBranches unpacks gatherActivationCommitsLocalBranches's
// multi-record stream — the same `<RS>{SHA}<US>{trailers}` shape
// ParseUntrailedCommits uses, minus the parents/subject/paths fields
// this rule doesn't need.
func parseActivationCommitsLocalBranches(s string) []scope.Commit {
	const fieldSep = "\x1f"
	const recSep = "\x1e"
	var out []scope.Commit
	for _, rec := range strings.Split(s, recSep) {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		parts := strings.SplitN(rec, fieldSep, 2)
		if len(parts) < 2 {
			continue
		}
		out = append(out, scope.Commit{
			SHA:      strings.TrimSpace(parts[0]),
			Trailers: gitops.ParseTrailers(parts[1]),
		})
	}
	return out
}

// expectedParentBranchesForPromote builds the AC-8 map of
// entity id → expected parent branch name for the activating
// promote rule (M-0161/AC-8 / G-0209).
//
//   - Epics: expected branch is trunk (trunkShort, from
//     Config.TrunkBranchShortName() per AC-1).
//   - Milestones: expected branch is the parent epic's
//     ritual branch (epic/<parent-dir>); derived from the
//     entity's on-disk path which already carries the
//     E-NNNN-<slug> shape.
//   - Other kinds: not in the map → rule treats as "no
//     expectation, silent" (fail-shut per D-0019).
//
// Missing trunk name (empty trunkShort) means the trunk
// expectation is unresolvable; epic entries stay out of the
// map → epic-side promote-on-wrong-branch detection is
// silent. Same fail-shut posture as AC-1's empty-trunk
// path.
func expectedParentBranchesForPromote(t *tree.Tree, trunkShort string) map[string]string {
	if t == nil {
		return nil
	}
	expected := map[string]string{}
	if trunkShort != "" {
		for _, e := range t.ByKind(entity.KindEpic) {
			expected[e.ID] = trunkShort
		}
	}
	for _, m := range t.ByKind(entity.KindMilestone) {
		if m.Parent == "" {
			continue
		}
		parent := t.ByID(m.Parent)
		if parent == nil || parent.Kind != entity.KindEpic {
			continue // parent lookup failed → silent (fail-shut)
		}
		// Branch name follows the parent epic's on-disk dirname
		// (work/epics/E-NNNN-<slug>/epic.md → dirname
		// "E-NNNN-<slug>" → branch "epic/E-NNNN-<slug>"). Derive
		// from the parent's Path to honor whatever slug the
		// operator chose at creation time without recomputing
		// from title.
		parentDir := filepath.Base(filepath.Dir(parent.Path))
		if parentDir == "" || parentDir == "." {
			continue
		}
		expected[m.ID] = "epic/" + parentDir
	}
	return expected
}
