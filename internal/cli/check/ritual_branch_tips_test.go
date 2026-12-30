package check

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestRitualBranchTips pins the branches the promote-on-wrong-branch rule can
// expect an activation on: the configured trunk, whatever its name, and the
// ritual branches. A branch of another shape has no tip in the map.
func TestRitualBranchTips(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitRun(t, root, "init", "-q", "-b", "trunk")
	gitRun(t, root, "commit", "-q", "--allow-empty", "-m", "seed")
	trunkTip := gitOutput(t, root, "rev-parse", "HEAD")
	gitRun(t, root, "branch", "main")
	gitRun(t, root, "checkout", "-q", "-b", "epic/E-0001-engine")
	gitRun(t, root, "commit", "-q", "--allow-empty", "-m", "epic work")
	epicTip := gitOutput(t, root, "rev-parse", "HEAD")

	got, err := ritualBranchTips(context.Background(), root, "trunk")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"trunk": trunkTip, "epic/E-0001-engine": epicTip}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ritualBranchTips mismatch (-want +got):\n%s", diff)
	}

	if _, err := ritualBranchTips(context.Background(), t.TempDir(), "trunk"); err == nil {
		t.Error("ritualBranchTips outside a repository = nil error, want one")
	}
}
