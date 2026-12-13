package verb_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/verb"
)

// TestApply_RefusesATrailerValueThatSpansLines pins G-0793 at the seam
// every verb commit passes through: a plan in which any trailer value
// contains a line break is refused and makes no commit.
//
// The value that spans lines sits on aiwf-to, neither a reason trailer
// nor the last one, because the rule covers every trailer value wherever
// it sits. Written as is, git reads this opener as carrying no trailers.
// The integration test covers a multi-line --reason, the input the gap
// measured, through aiwf add --force.
func TestApply_RefusesATrailerValueThatSpansLines(t *testing.T) {
	t.Parallel()
	r := newApplyTestRepo(t)

	p := unrelatedPlan()
	p.Trailers = []gitops.Trailer{
		{Key: gitops.TrailerVerb, Value: "authorize"},
		{Key: gitops.TrailerEntity, Value: "E-0099"},
		{Key: gitops.TrailerActor, Value: "human/peter"},
		{Key: gitops.TrailerTo, Value: "ai/claude\nai/codex"},
		{Key: gitops.TrailerScope, Value: "opened"},
		{Key: gitops.TrailerReason, Value: "claude takes it"},
	}

	before := headSHA(t, r.root)
	sha, err := verb.Apply(r.ctx, r.root, p)

	if err == nil {
		t.Fatalf("Apply accepted a trailer value with a line break (sha %s); want refusal", sha)
	}
	if sha != "" {
		t.Errorf("Apply returned sha %q alongside an error; the contract is sha-empty-on-error", sha)
	}
	var lineErr *verb.TrailerLineBreakError
	if !errors.As(err, &lineErr) {
		t.Errorf("Apply refused with %v, which is not a line-break refusal; the CLI maps Apply's line-break refusal to a usage error only through that type", err)
	}
	if !strings.HasPrefix(err.Error(), gitops.TrailerTo+":") {
		t.Errorf("refusal %q does not name the trailer, so the operator cannot tell which value to fix", err)
	}
	if after := headSHA(t, r.root); after != before {
		t.Errorf("HEAD moved %s -> %s; the refusal must make no commit", before[:8], after[:8])
	}
}
