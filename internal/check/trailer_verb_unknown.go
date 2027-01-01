package check

import (
	"fmt"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
)

// CodeTrailerVerbUnknown fires when a commit carries
// `aiwf-verb: <value>` whose value is none of these: a verb path
// registered in the running binary's Cobra command tree, a value an
// embedded ritual stamps, or one of olderReleaseVerbs.
//
// `aiwf history` reads the trailer as a verb event, so a made-up value
// lists a hand-rolled commit as something aiwf did.
//
// It is an error in every repository. Unless the operator names a range
// with --since, the caller leaves out commits already on the remote's
// trunk, since they can't be rewritten there. Any other commit that
// can't be rewritten is silenced with `aiwf acknowledge illegal <sha>`.
//
// Closes G-0150 and G-0794.
const CodeTrailerVerbUnknown = "trailer-verb-unknown"

// olderReleaseVerbs are verbs aiwf no longer has whose old commits the rule
// still accepts. A removed verb belongs here unless the record that removes it
// ends its trailer value too, as ADR-0039 does for `rewidth`. The commit-msg
// hook judges new commits and does not read this set.
var olderReleaseVerbs = map[string]struct{}{
	"authorize": {},
}

// RunTrailerVerbUnknown returns one finding per commit in commits
// whose `aiwf-verb:` trailer value is not in registeredVerbs (the
// kernel Cobra command tree), ritualVerbs (the non-kernel verbs
// stamped by embedded ritual skills) or olderReleaseVerbs. Commits
// without an `aiwf-verb:` trailer, with an empty value, or whose value
// is in one of those sets are silent.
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
			if _, ok := olderReleaseVerbs[tr.Value]; ok {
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
