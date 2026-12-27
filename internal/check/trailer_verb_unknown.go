package check

import (
	"context"
	"fmt"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
)

// CodeTrailerVerbUnknown fires when a commit carries
// `aiwf-verb: <value>` whose value is neither in the closed set of
// verb paths registered in the running binary's Cobra command tree
// nor one an embedded ritual stamps.
//
// `aiwf history` reads the trailer as a verb event, so a made-up value
// lists a hand-rolled commit as something aiwf did.
//
// It is an error in every repository. Unless the operator names a range
// with --since, the caller leaves out commits already on the remote's
// trunk (CommitsOffTrunk), since they can't be rewritten there. Any other
// commit that can't be rewritten is silenced with
// `aiwf acknowledge illegal <sha>`.
//
// Closes G-0150 and G-0794.
const CodeTrailerVerbUnknown = "trailer-verb-unknown"

// RunTrailerVerbUnknown returns one finding per commit in commits
// whose `aiwf-verb:` trailer value is neither in registeredVerbs (the
// kernel Cobra command tree) nor in ritualVerbs (the non-kernel verbs
// stamped by embedded ritual skills). Commits without an `aiwf-verb:`
// trailer, with an empty value, or whose value resolves to either
// closed set are silent.
//
// An empty registeredVerbs set short-circuits to no findings —
// the verb enumeration runs at RunE time and could in principle
// return empty (cobra tree wiring failure); we'd rather skip than
// flood every commit as "unknown."
//
// Per G-0190 the caller is expected to derive ritualVerbs from the
// embedded ritual snapshot (typically via skills.RitualTrailerVerbs)
// so the allowlist stays in lock-step with what the rituals actually
// stamp. A nil ritualVerbs is treated as the empty set; the kernel
// `add`/`promote`/etc. verbs still resolve via registeredVerbs.
//
// M-0159/AC-3: ackedSHAs carries the set of commit SHAs that have
// been retroactively acknowledged via `aiwf acknowledge illegal`.
// The CLI gather layer computes the map once per check invocation
// (via WalkAcknowledgedSHAs in acks.go) and passes it here so
// historical stray commits with `aiwf-verb: <fabricated>` trailers
// can be quieted without rewriting history. Per-SHA closed-set
// scoping; nil or empty map is "no acknowledgments."
func RunTrailerVerbUnknown(commits []scope.Commit, registeredVerbs, ritualVerbs map[string]struct{}, ackedSHAs map[string]bool) []Finding {
	if len(commits) == 0 || len(registeredVerbs) == 0 {
		return nil
	}
	var out []Finding
	for _, c := range commits {
		if ackedSHAs[c.SHA] {
			// M-0159/AC-3 — retroactive acknowledgment exempts this
			// commit. Same per-SHA closed-set semantics as the other
			// two ack-consuming rules.
			continue
		}
		for _, tr := range c.Trailers {
			if tr.Key != gitops.TrailerVerb {
				continue
			}
			if tr.Value == "" {
				continue
			}
			if _, ok := registeredVerbs[tr.Value]; ok {
				continue
			}
			if _, ok := ritualVerbs[tr.Value]; ok {
				continue
			}
			out = append(out, Finding{
				Code:     CodeTrailerVerbUnknown,
				Severity: SeverityError,
				Message: fmt.Sprintf(
					"commit %s carries aiwf-verb: %q which is not a registered top-level verb or subverb (closed set sourced from the running binary's Cobra command tree)",
					shortHash(c.SHA), tr.Value),
			})
		}
	}
	return out
}

// CommitsOffTrunk returns the commits, all reachable from HEAD, that are
// not on trunkRef. As in WalkInstructionCommits, only a trunkRef naming a
// remote-tracking ref excludes anything.
func CommitsOffTrunk(ctx context.Context, root, trunkRef string, commits []UntrailedCommit) []UntrailedCommit {
	full, ok := remoteTrackingTrunk(ctx, root, trunkRef)
	if !ok {
		return commits
	}
	shas, ok := gitLines(ctx, root, "rev-list", "HEAD", "--not", full)
	if !ok { //coverage:ignore git just resolved the trunk ref, and the caller read these commits from HEAD, so rev-list fails only on a repository broken mid-run
		return commits
	}
	offTrunk := make(map[string]bool, len(shas))
	for _, sha := range shas {
		offTrunk[sha] = true
	}
	var out []UntrailedCommit
	for _, c := range commits {
		if offTrunk[c.SHA] {
			out = append(out, c)
		}
	}
	return out
}
