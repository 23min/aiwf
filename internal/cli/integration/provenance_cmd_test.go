package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
)

// TestClosingAnEntityWithAnOpenScope_WritesNoScopeTrailer: a commit that closes
// an entity says nothing about a scope an older release opened on it and never
// ended.
func TestClosingAnEntityWithAnOpenScope_WritesNoScopeTrailer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"promote", []string{"promote", "E-0001", "done"}},
		{"cancel", []string{"cancel", "E-0001"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := setupCLITestRepo(t)
			mustRun(t, "init", "--root", root, "--skip-hook")
			mustRun(t, "add", "epic", "--title", "Engine", "--root", root)
			mustRun(t, "promote", "E-0001", "active", "--root", root)
			openOldScope(t, root, "E-0001", "ai/claude")

			mustRun(t, append(tc.args, "--root", root)...)

			trailers, err := gitops.HeadTrailers(context.Background(), root)
			if err != nil {
				t.Fatal(err)
			}
			hasTrailer(t, trailers, gitops.TrailerVerb, tc.args[0])
			for _, tr := range trailers {
				if strings.HasPrefix(tr.Key, gitops.TrailerScope) {
					t.Errorf("the closing commit carries %s: %s", tr.Key, tr.Value)
				}
			}
		})
	}
}
