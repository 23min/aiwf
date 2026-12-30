package check

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
)

// offendingTrailerSets names each code RunProvenance raises, with a trailer set
// that raises it.
var offendingTrailerSets = []struct {
	code     string
	trailers []gitops.Trailer
}{
	{
		code: CodeProvenanceActorMalformed,
		trailers: []gitops.Trailer{
			{Key: gitops.TrailerActor, Value: "notaroleid"},
		},
	},
	{
		code: CodeProvenanceNoHumanActor,
		trailers: []gitops.Trailer{
			{Key: gitops.TrailerVerb, Value: "promote"},
			{Key: gitops.TrailerActor, Value: "ai/claude"},
		},
	},
}

// codesFrom collapses findings to their sorted, de-duplicated code set.
func codesFrom(findings []Finding) []string {
	seen := map[string]bool{}
	var out []string
	for i := range findings {
		if !seen[findings[i].Code] {
			seen[findings[i].Code] = true
			out = append(out, findings[i].Code)
		}
	}
	sort.Strings(out)
	return out
}

// TestRunProvenance_AcknowledgmentClearsOneCommit pins the scope of a
// ratification (M-0292): of two commits with the same trailers, the
// acknowledged one reports nothing and the other still reports. The second is
// also the control: it shows that the trailers raise the code at all.
func TestRunProvenance_AcknowledgmentClearsOneCommit(t *testing.T) {
	t.Parallel()
	for _, tc := range offendingTrailerSets {
		t.Run(tc.code, func(t *testing.T) {
			t.Parallel()
			acked, sibling := strings.Repeat("1", 40), strings.Repeat("2", 40)
			got := RunProvenance([]scope.Commit{
				{SHA: acked, Trailers: tc.trailers},
				{SHA: sibling, Trailers: tc.trailers},
			}, map[string]bool{acked: true})
			if codes := findingCodes(got); !slices.Equal(codes, []string{"error " + tc.code}) {
				t.Fatalf("findings = %v, want one %s, for the unacknowledged commit", codes, tc.code)
			}
			if !strings.Contains(got[0].Message, sibling[:7]) {
				t.Errorf("the finding %q does not name the unacknowledged commit %s", got[0].Message, sibling[:7])
			}
		})
	}
}
