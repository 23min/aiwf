package check

import "testing"

// TestShallowHistoryFindings_GitFailureIsAnError pins that a repository git
// cannot answer for is an error, not a full clone.
func TestShallowHistoryFindings_GitFailureIsAnError(t *testing.T) {
	t.Parallel()
	if got, err := shallowHistoryFindings(t.Context(), t.TempDir()); err == nil {
		t.Errorf("outside a repository: findings %v and no error, want an error", got)
	}
}
