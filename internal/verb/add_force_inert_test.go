package verb_test

import (
	"testing"

	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/verb"
)

// TestAddForceIsInertWithoutAGateToBypass pins that `aiwf add` stamps the
// `aiwf-force:` trailer only when `--force` bypassed the body gate. An epic or
// a milestone created from its scaffold passes that gate, so on the trunk the
// flag overrides nothing and the commit records no sovereign act.
// docs/design/design-decisions.md states the rule in those terms.
func TestAddForceIsInertWithoutAGateToBypass(t *testing.T) {
	t.Parallel()

	t.Run("epic", func(t *testing.T) {
		t.Parallel()
		r := newRunner(t)
		res := r.must(verb.Add(r.ctx, r.tree(), entity.KindEpic, "Inert force", testActor, verb.AddOptions{
			Force:  true,
			Reason: "a reason the flag has no gate to spend",
		}))
		assertNoForceTrailer(t, res, entity.KindEpic)
	})

	t.Run("milestone", func(t *testing.T) {
		t.Parallel()
		r := newRunner(t)
		r.must(verb.Add(r.ctx, r.tree(), entity.KindEpic, "Parent", testActor, verb.AddOptions{}))

		res := r.must(verb.Add(r.ctx, r.tree(), entity.KindMilestone, "Inert force", testActor, verb.AddOptions{
			EpicID: "E-0001",
			TDD:    "none",
			Force:  true,
			Reason: "a reason the flag has no gate to spend",
		}))
		assertNoForceTrailer(t, res, entity.KindMilestone)
	})
}

func assertNoForceTrailer(t *testing.T, res *verb.Result, kind entity.Kind) {
	t.Helper()
	for _, tl := range res.Plan.Trailers {
		if tl.Key == gitops.TrailerForce {
			t.Fatalf("aiwf add %s stamped %s=%q with --force on a body that passes the body "+
				"gate. The flag now records a sovereign act where it overrides nothing, so "+
				"the trailer-not-flag distinction in docs/design/design-decisions.md no longer "+
				"holds", kind, tl.Key, tl.Value)
		}
	}
}
