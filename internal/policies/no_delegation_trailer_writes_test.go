package policies

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestNoDelegationTrailerWrites_SeparatesWritesFromReads: building a trailer
// under any key that only older releases wrote is reported at its line;
// indexing by the constant, matching on it and listing it are reads, and a
// trailer under another key is not the policy's business.
func TestNoDelegationTrailerWrites_SeparatesWritesFromReads(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "internal", "foo", "a.go"), `package foo

var trailers = []gitops.Trailer{
	{Key: gitops.TrailerActor, Value: "human/peter"},
	{Key: gitops.TrailerPrincipal, Value: "human/peter"},
	{Key: gitops.TrailerOnBehalfOf, Value: "human/peter"},
	gitops.Trailer{Key: gitops.TrailerAuthorizedBy, Value: "abc1234"},
	{Key: gitops.TrailerScope, Value: "opened"},
	{Key: gitops.TrailerScopeEnds, Value: "abc1234"},
	{Key: gitops.TrailerBranch, Value: "epic/E-0001-engine"},
	{Key: gitops.TrailerBranchSHA, Value: "abc1234"},
}

var reads = []string{gitops.TrailerPrincipal}

func read(idx map[string]string, key string) string {
	switch key {
	case gitops.TrailerOnBehalfOf:
		return ""
	}
	return idx[gitops.TrailerAuthorizedBy]
}
`)
	vs, err := PolicyNoDelegationTrailerWrites(root)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, v := range vs {
		if v.Policy != "no-delegation-trailer-writes" || v.File != "internal/foo/a.go" {
			t.Errorf("unexpected violation %+v", v)
		}
		lines = append(lines, v.Line)
	}
	if want := []int{5, 6, 7, 8, 9, 10, 11}; !slices.Equal(lines, want) {
		t.Errorf("violations at lines %v, want %v", lines, want)
	}
}
