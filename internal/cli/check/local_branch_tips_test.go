package check

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestLocalBranchTips pins that a branch is listed under its own name when a tag
// has the same one, which git's short form writes as heads/<name>.
func TestLocalBranchTips(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitRun(t, root, "init", "-q", "-b", "main")
	gitRun(t, root, "commit", "-q", "--allow-empty", "-m", "seed")
	gitRun(t, root, "tag", "main")
	gitRun(t, root, "commit", "-q", "--allow-empty", "-m", "trunk work")
	gitRun(t, root, "checkout", "-q", "-b", "epic/E-0001-engine")
	mainTip := gitOutput(t, root, "rev-parse", "refs/heads/main")
	gitRun(t, root, "commit", "-q", "--allow-empty", "-m", "epic work")

	got, err := localBranchTips(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"main": mainTip, "epic/E-0001-engine": gitOutput(t, root, "rev-parse", "HEAD")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("localBranchTips mismatch (-want +got):\n%s", diff)
	}

	if _, err := localBranchTips(context.Background(), t.TempDir()); err == nil {
		t.Error("localBranchTips outside a repository = nil error, want one")
	}
}
