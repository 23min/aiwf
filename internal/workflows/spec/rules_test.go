package spec

import "testing"

// TestRules_NoSovereignActActorRule: a non-human actor is invalid input, refused
// at every verb before any transition is considered, so no rule restricts the
// sovereign transitions by who runs them (D-0113).
func TestRules_NoSovereignActActorRule(t *testing.T) {
	t.Parallel()
	for _, r := range append(Rules(), GlobalRules()...) {
		subjects := map[string]bool{}
		for _, p := range r.Preconditions {
			subjects[p.Subject] = true
		}
		if subjects["sovereign-act-shape"] && subjects["actor-role"] {
			t.Errorf("rule %+v restricts a sovereign transition by actor role", r)
		}
	}
}
