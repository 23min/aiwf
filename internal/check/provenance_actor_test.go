package check

import (
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
)

// TestRunProvenance_ActorRule pins who a commit aiwf made may name as its
// actor: a human, or, in a commit an older release made for an agent, an agent
// beside its human principal. A commit draws at most one finding, and nothing
// else the older trailers say is judged.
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

	tests := []struct {
		name     string
		trailers []gitops.Trailer
		want     []string
	}{
		{"human", []gitops.Trailer{verb, actor("human/peter")}, nil},
		{"human with every older trailer", append([]gitops.Trailer{verb, actor("human/peter"), principal("ai/claude")}, oldScope...), nil},
		{"agent, no principal", []gitops.Trailer{verb, actor("ai/claude")}, []string{"error " + CodeProvenanceNoHumanActor}},
		{"agent, no principal, force and no verb", []gitops.Trailer{force, actor("ai/claude")}, []string{"error " + CodeProvenanceNoHumanActor}},
		{"agent, principal not human", []gitops.Trailer{verb, actor("ai/claude"), principal("ai/other")}, []string{"error " + CodeProvenanceNoHumanActor}},
		{"agent, human principal, no scope", []gitops.Trailer{verb, actor("ai/claude"), principal("human/peter")}, nil},
		{"agent, human principal, every older trailer", append([]gitops.Trailer{verb, actor("ai/claude"), principal("human/peter")}, oldScope...), nil},
		{"agent, neither verb nor force", []gitops.Trailer{actor("ai/claude")}, nil},
		{"malformed actor", []gitops.Trailer{verb, actor("claude")}, []string{"error " + CodeProvenanceActorMalformed}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sha := strings.Repeat("a", 40)
			got := RunProvenance([]scope.Commit{{SHA: sha, Trailers: tt.trailers}}, nil)
			if codes := findingCodes(got); !slices.Equal(codes, tt.want) {
				t.Fatalf("findings = %v, want %v", codes, tt.want)
			}
			for i := range got {
				if !strings.Contains(got[i].Message, sha[:7]) {
					t.Errorf("message %q does not name commit %s", got[i].Message, sha[:7])
				}
			}
		})
	}
}
