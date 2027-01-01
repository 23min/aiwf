package verb

import (
	"github.com/23min/aiwf/internal/codes"
	"github.com/23min/aiwf/internal/gitops"
)

// CodeProvenanceTrailerIncoherent is the refusal of a commit whose trailers
// contradict each other.
var CodeProvenanceTrailerIncoherent = codes.Code{ID: "provenance-trailer-incoherent", Class: codes.ClassStructural}

// auditOnlyWithForceError is the refusal of a trailer set that carries both
// aiwf-audit-only and aiwf-force.
type auditOnlyWithForceError struct{}

func (auditOnlyWithForceError) Error() string {
	return "aiwf-audit-only and aiwf-force cannot coexist (force makes a transition; audit-only records one that already happened)"
}

// Code makes the refusal a finding rather than an internal failure at the exit
// (cliutil.FinishVerb).
func (auditOnlyWithForceError) Code() string { return CodeProvenanceTrailerIncoherent.ID }

// CheckForceTrailerCoherence refuses a trailer set that claims both to make a
// transition and to record one that already happened. It is the only rule on
// which trailers may appear together. verb.Apply runs it on every verb commit;
// promote and cancel refuse the same pair of flags before they build a plan.
//
// A rule belongs here only if every verb that commits can satisfy it, since a
// refusal here stops the verb.
func CheckForceTrailerCoherence(trailers []gitops.Trailer) error {
	var auditOnly, force bool
	for _, tr := range trailers {
		switch tr.Key {
		case gitops.TrailerAuditOnly:
			auditOnly = true
		case gitops.TrailerForce:
			force = true
		}
	}
	if auditOnly && force {
		return auditOnlyWithForceError{}
	}
	return nil
}
