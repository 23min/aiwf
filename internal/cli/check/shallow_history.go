package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/23min/aiwf/internal/check"
)

// shallowHistoryFindings returns one warning when the repository at root is a
// shallow clone, and nothing for a full one. It does not say whether the missing
// commits hold anything to report, since git cannot read them.
func shallowHistoryFindings(ctx context.Context, root string) ([]check.Finding, error) {
	shallow, err := isShallowRepository(ctx, root)
	if err != nil || !shallow {
		return nil, err
	}
	return []check.Finding{{
		Code:     check.CodeShallowHistory,
		Severity: check.SeverityWarning,
		Message:  "this is a shallow clone, so the commits beyond its boundary were not judged",
	}}, nil
}

// isShallowRepository reports whether git holds only part of the history of the
// repository at root.
func isShallowRepository(ctx context.Context, root string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-shallow-repository")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git rev-parse --is-shallow-repository: %w", err)
	}
	return strings.TrimSpace(string(out)) == "true", nil
}
