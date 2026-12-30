package verb

import (
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
)

// TestCheckForceTrailerCoherence_RefusesOnlyAuditOnlyWithForce pins the one
// coherence rule over every actor a trailer set can name, crossed with every
// subset of the trailers that say who acted, for whom and on what authority.
// The set is generated, so a second rule on any of them fails here.
func TestCheckForceTrailerCoherence_RefusesOnlyAuditOnlyWithForce(t *testing.T) {
	t.Parallel()

	keys := []string{
		gitops.TrailerPrincipal, gitops.TrailerOnBehalfOf, gitops.TrailerAuthorizedBy,
		gitops.TrailerForce, gitops.TrailerAuditOnly,
	}
	for _, actor := range []string{"", "human/peter", "ai/claude"} {
		for mask := 0; mask < 1<<len(keys); mask++ {
			var trailers []gitops.Trailer
			if actor != "" {
				trailers = append(trailers, gitops.Trailer{Key: gitops.TrailerActor, Value: actor})
			}
			present := map[string]bool{}
			for i, key := range keys {
				if mask&(1<<i) != 0 {
					trailers = append(trailers, gitops.Trailer{Key: key, Value: "set"})
					present[key] = true
				}
			}

			err := CheckForceTrailerCoherence(trailers)
			want := present[gitops.TrailerAuditOnly] && present[gitops.TrailerForce]
			if (err != nil) != want {
				t.Errorf("actor %q with %v: got %v, want refused = %v", actor, present, err, want)
			}
			if err == nil {
				continue
			}
			if code, _ := entity.Code(err); code != check.CodeProvenanceTrailerIncoherent {
				t.Errorf("actor %q with %v: refused with code %q", actor, present, code)
			}
			for _, key := range []string{gitops.TrailerAuditOnly, gitops.TrailerForce} {
				if !strings.Contains(err.Error(), key) {
					t.Errorf("refusal %q does not name %s", err, key)
				}
			}
		}
	}
}
