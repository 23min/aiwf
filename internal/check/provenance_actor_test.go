package check

import (
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
)

// TestRunProvenance_ActorRule pins who a commit aiwf made must name as its
// actor: a human, or, in a commit an older release made for an agent, an agent
// beside its human principal. A principal does not stand in for an actor that is
// missing. A commit draws at most one finding, and nothing else the older
// trailers say is judged. A trailer key counts in any case, as it does for git,
// and the last value of a repeated key is the one judged.
func TestRunProvenance_ActorRule(t *testing.T) {
	t.Parallel()
	verb := gitops.Trailer{Key: gitops.TrailerVerb, Value: "promote"}
	force := gitops.Trailer{Key: gitops.TrailerForce, Value: "override"}
	actor := func(v string) gitops.Trailer { return gitops.Trailer{Key: gitops.TrailerActor, Value: v} }
	principal := func(v string) gitops.Trailer { return gitops.Trailer{Key: gitops.TrailerPrincipal, Value: v} }
	// A scope no authorize commit opened, on an act no agent could have made.
	oldScope := []gitops.Trailer{
		{Key: gitops.TrailerOnBehalfOf, Value: "ai/other"},
		{Key: gitops.TrailerAuthorizedBy, Value: "nothex"},
		{Key: gitops.TrailerAuditOnly, Value: "recovery"},
		force,
	}

	noHuman := []string{"error " + CodeProvenanceNoHumanActor}
	const missing, notHuman = "no aiwf-actor:", "is not human/<id>"

	tests := []struct {
		name     string
		trailers []gitops.Trailer
		want     []string
		message  string
	}{
		{"human", []gitops.Trailer{verb, actor("human/peter")}, nil, ""},
		{"human with every older trailer", append([]gitops.Trailer{verb, actor("human/peter"), principal("ai/claude")}, oldScope...), nil, ""},
		{"agent, no principal", []gitops.Trailer{verb, actor("ai/claude")}, noHuman, notHuman},
		{"agent, no principal, force and no verb", []gitops.Trailer{force, actor("ai/claude")}, noHuman, notHuman},
		{"agent, no principal, clears a commit's findings", []gitops.Trailer{{Key: gitops.TrailerForceFor, Value: "abc1234"}, actor("ai/claude")}, noHuman, notHuman},
		{"agent, no principal, clears an entity's findings", []gitops.Trailer{{Key: gitops.TrailerAuditOnly, Value: "recovery"}, actor("ai/claude")}, noHuman, notHuman},
		{"agent, no principal, verb with no value", []gitops.Trailer{{Key: gitops.TrailerVerb}, actor("ai/claude")}, noHuman, notHuman},
		{"agent, principal not human", []gitops.Trailer{verb, actor("ai/claude"), principal("ai/other")}, noHuman, notHuman},
		{"agent, principal with no id", []gitops.Trailer{verb, actor("ai/claude"), principal("human/")}, noHuman, notHuman},
		{"agent, human principal, no scope", []gitops.Trailer{verb, actor("ai/claude"), principal("human/peter")}, nil, ""},
		{"agent, human principal, every older trailer", append([]gitops.Trailer{{Key: gitops.TrailerVerb, Value: "authorize"}, actor("ai/claude"), principal("human/peter")}, oldScope...), nil, ""},
		{"agent, on a commit that is not judged", []gitops.Trailer{actor("ai/claude")}, nil, ""},
		{"agent, then human", []gitops.Trailer{verb, actor("ai/claude"), actor("human/peter")}, nil, ""},
		{"no actor, verb", []gitops.Trailer{verb}, noHuman, missing},
		{"no actor, force and no verb", []gitops.Trailer{force}, noHuman, missing},
		{"no actor, force in another case", []gitops.Trailer{{Key: "Aiwf-Force", Value: "override"}}, noHuman, missing},
		{"human, actor in another case", []gitops.Trailer{verb, {Key: "Aiwf-Actor", Value: "human/peter"}}, nil, ""},
		{"no actor, human principal", []gitops.Trailer{verb, principal("human/peter")}, noHuman, missing},
		{"empty actor", []gitops.Trailer{verb, actor("")}, noHuman, missing},
		{"no actor, on a commit that is not judged", nil, nil, ""},
		{"malformed actor", []gitops.Trailer{verb, actor("claude")}, []string{"error " + CodeProvenanceActorMalformed}, "does not match <role>/<id>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sha := strings.Repeat("a", 40)
			trailers := append([]gitops.Trailer{{Key: gitops.TrailerEntity, Value: "E-0001"}}, tt.trailers...)
			got := RunProvenance([]HeadCommit{{SHA: sha, Trailers: trailers}}, nil)
			if codes := findingCodes(got); !slices.Equal(codes, tt.want) {
				t.Fatalf("findings = %v, want %v", codes, tt.want)
			}
			for i := range got {
				if !strings.Contains(got[i].Message, sha[:7]) || !strings.Contains(got[i].Message, tt.message) {
					t.Errorf("message %q does not name commit %s and say %q", got[i].Message, sha[:7], tt.message)
				}
				if got[i].EntityID != "E-0001" {
					t.Errorf("entity id = %q, want E-0001", got[i].EntityID)
				}
			}
		})
	}
}
