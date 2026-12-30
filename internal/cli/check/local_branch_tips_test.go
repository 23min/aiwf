package check

import (
	"context"
	"testing"
)

func TestLocalBranchTips_OutsideARepository(t *testing.T) {
	t.Parallel()
	if _, err := localBranchTips(context.Background(), t.TempDir()); err == nil {
		t.Error("localBranchTips outside a repository = nil error, want one")
	}
}
