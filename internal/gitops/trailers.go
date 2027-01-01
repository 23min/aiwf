package gitops

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Trailer key constants. Verbs and tests should reference these
// rather than literal strings so a future rename or audit lands in
// one place. Pre-I2.5 keys (Verb…Tests) preserve their existing
// semantics; I2.5 keys (Principal…Reason) are added by the
// provenance model — see docs/design/provenance-model.md.
const (
	TrailerVerb        = "aiwf-verb"
	TrailerEntity      = "aiwf-entity"
	TrailerActor       = "aiwf-actor"
	TrailerTo          = "aiwf-to"
	TrailerForce       = "aiwf-force"
	TrailerPriorEntity = "aiwf-prior-entity"
	TrailerPriorParent = "aiwf-prior-parent"
	TrailerTests       = "aiwf-tests"

	// Trailers on the commits older releases wrote for an agent acting for a
	// human (docs/design/provenance-model.md). No verb writes them (ADR-0059).
	TrailerPrincipal    = "aiwf-principal"
	TrailerOnBehalfOf   = "aiwf-on-behalf-of"
	TrailerAuthorizedBy = "aiwf-authorized-by"
	TrailerScope        = "aiwf-scope"
	TrailerBranch       = "aiwf-branch"     // the branch a scope was bound to
	TrailerBranchSHA    = "aiwf-branch-sha" // that branch's tip when the scope opened
	TrailerScopeEnds    = "aiwf-scope-ends"

	TrailerReason = "aiwf-reason"

	// I2.5 audit-only recovery (G24, plan step 5b).
	TrailerAuditOnly = "aiwf-audit-only"

	// M-0136 acknowledge-illegal — retroactive sovereign override for
	// historical FSM-illegal commits surfaced by
	// fsm-history-consistent's illegal-transition predicate. The value
	// is the target commit's SHA (7-40 hex); the acknowledgment
	// commit's other trailers (aiwf-verb: acknowledge-illegal,
	// aiwf-actor: human/..., aiwf-reason: ...) carry the audit trail.
	TrailerForceFor = "aiwf-force-for"
)

// trailerOrder is the canonical order for known trailers: the
// kernel's canonical key set (CanonicalTrailerKeys) and the order
// SortedTrailers produces. Commit writing does not sort, so a commit
// carries its trailers in the order its verb appended them. The
// existing pre-I2.5 trailers come first (matching what verbs already
// emit by hand), followed by the I2.5 keys in the order documented in
// provenance-model.md §"Trailer set". Unknown keys sort to the end
// alphabetically so future-trailer round-trips are stable.
var trailerOrder = []string{
	TrailerVerb,
	TrailerEntity,
	TrailerActor,
	TrailerTo,
	TrailerForce,
	TrailerPriorEntity,
	TrailerPriorParent,
	TrailerTests,
	TrailerPrincipal,
	TrailerOnBehalfOf,
	TrailerAuthorizedBy,
	TrailerScope,
	TrailerBranch,
	TrailerBranchSHA,
	TrailerScopeEnds,
	TrailerReason,
	TrailerAuditOnly,
	TrailerForceFor,
}

// trailerOrderIndex maps each known key to its position in the
// canonical order. Built once at package init for O(1) lookup.
var trailerOrderIndex = func() map[string]int {
	m := make(map[string]int, len(trailerOrder))
	for i, k := range trailerOrder {
		m[k] = i
	}
	return m
}()

// canonicalTrailerKeysSet is the shared membership view of
// trailerOrder, built once at package init. Returned by
// CanonicalTrailerKeys as a read-only map.
var canonicalTrailerKeysSet = func() map[string]bool {
	m := make(map[string]bool, len(trailerOrder))
	for _, k := range trailerOrder {
		m[k] = true
	}
	return m
}()

// CanonicalTrailerKeys returns the kernel's canonical trailer-key
// set as a membership map derived from trailerOrder. Callers — most
// notably TestTrailerShapePerMutatingVerb in internal/cli/integration
// — assert that every trailer key on a verb's commit is a member.
//
// Why an accessor rather than exporting trailerOrder: the ordered
// slice is an implementation detail of SortedTrailers; the membership
// view is the public contract. G-0195 named the drift class — a
// hand-maintained mirror of trailerOrder in the test package — and
// this accessor eliminates the parallel source of truth. A new
// trailer added to trailerOrder is automatically considered canonical
// by every caller; the drift class becomes structurally impossible.
//
// const-block ↔ trailerOrder drift is policed by
// internal/policies/PolicyTrailerOrderMatchesConstants — adding a
// Trailer* constant without appending to trailerOrder (or vice
// versa) fails CI with the offending identifier named.
//
// The returned map is shared. Callers that need to mutate it (e.g.,
// to scratch-augment with a synthetic key) must copy first.
func CanonicalTrailerKeys() map[string]bool {
	return canonicalTrailerKeysSet
}

// SortedTrailers returns a copy of trailers in canonical order.
// Known keys come first in trailerOrder sequence; unknown keys come
// last in lexicographic order. Repeated keys (e.g. multiple
// aiwf-scope-ends entries on one commit) preserve their input order
// among themselves so callers can rely on stable per-key emission.
func SortedTrailers(trailers []Trailer) []Trailer {
	out := make([]Trailer, len(trailers))
	copy(out, trailers)
	sort.SliceStable(out, func(i, j int) bool {
		ki, oi := out[i].Key, len(trailerOrder)
		kj, oj := out[j].Key, len(trailerOrder)
		if idx, ok := trailerOrderIndex[ki]; ok {
			oi = idx
		}
		if idx, ok := trailerOrderIndex[kj]; ok {
			oj = idx
		}
		if oi != oj {
			return oi < oj
		}
		// Same canonical position: known-vs-known of the same key
		// (preserves input order via stable sort) or both unknown
		// (lex by key).
		if oi == len(trailerOrder) {
			return ki < kj
		}
		return false
	})
	return out
}

// roleIDPattern matches the `<role>/<id>` shape used by aiwf-actor,
// aiwf-principal, and aiwf-on-behalf-of: exactly one '/', neither side
// empty, and no whitespace or control character, Unicode's included. The
// joiners some names and emoji are written with are neither, and are allowed.
var roleIDPattern = regexp.MustCompile(`^[^\s\p{Z}\p{Cc}/]+/[^\s\p{Z}\p{Cc}/]+$`)

// IsHumanActor reports whether actor is human/<id>, the only actor a verb
// records (ADR-0059).
func IsHumanActor(actor string) bool {
	return roleIDPattern.MatchString(actor) && strings.HasPrefix(actor, "human/")
}

// shaPattern matches a 7–40 hex string, full or abbreviated as `git
// rev-parse` writes it.
var shaPattern = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// ValidateTrailer enforces I2.5 write-time shape rules per known key.
// Returns nil for unknown keys (forward compatibility — future
// trailers don't break old binaries) and for keys whose semantic
// shape is "any non-empty string" (verb, entity, to, prior-entity,
// tests are all loose strings).
//
// The actor must match `<role>/<id>`, and aiwf-force-for must be 7–40 hex.
// Reason, force and audit-only require a non-empty value after trim. A
// trailer only older releases wrote has no case: no verb writes one.
//
// Only the shape of a SHA is checked, not whether it names a commit.
func ValidateTrailer(key, value string) error {
	switch key {
	case TrailerActor:
		if !roleIDPattern.MatchString(value) {
			return fmt.Errorf("%s: %q must match <role>/<id>", key, value)
		}
	case TrailerForceFor:
		if !shaPattern.MatchString(value) {
			return fmt.Errorf("%s: %q must be 7–40 hex", key, value)
		}
	case TrailerReason, TrailerForce, TrailerAuditOnly:
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s: value must be non-empty after trim", key)
		}
	}
	return nil
}
