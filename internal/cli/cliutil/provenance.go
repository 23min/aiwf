package cliutil

import (
	"context"
	"fmt"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
	"github.com/23min/aiwf/internal/tree"
	"github.com/23min/aiwf/internal/verb"
)

// loadEndableScopeAuthSHAsForEntity returns the auth-SHAs of every
// non-ended scope on entityID, in open-order. Used by the terminal-
// promote scope-end side effect — the verb's commit must carry one
// `aiwf-scope-ends: <auth-sha>` per matched scope, ending each scope
// atomically with the entity's transition to a terminal state.
//
// Paused scopes are included, not only active ones (ADR-0047). Once the
// entity is terminal no verb will act on it again, so a paused scope
// there can never be resumed; leaving it paused strands a delegation in
// a state its own FSM offers an exit from. `paused → ended` is legal in
// that FSM, and this is what fires it.
func loadEndableScopeAuthSHAsForEntity(ctx context.Context, root, entityID string) ([]string, error) {
	scopes, err := LoadEntityScopes(ctx, root, entityID)
	if err != nil {
		//coverage:ignore LoadEntityScopes short-circuits to (nil, nil) when HasCommits reports no commits, so a repo-less or empty root never reaches here; an error means `git log` failed after HasCommits succeeded on the same root, which no deterministic fixture produces.
		return nil, err
	}
	var shas []string
	for _, s := range scopes {
		if s.State != scope.StateEnded {
			shas = append(shas, s.AuthSHA)
		}
	}
	return shas, nil
}

// IsTerminalPromote reports whether `(kind, newStatus)` is a state
// transition into a terminal status — the trigger for the scope-end
// side effect. Mirrors entity.AllowedTransitions semantics: a status
// with no outgoing edges is terminal.
//
// Returns false for unknown kinds or unknown statuses (cautious; the
// trigger should fire on real terminal moves only).
func IsTerminalPromote(k entity.Kind, newStatus string) bool {
	allowed := entity.AllowedTransitions(k, entity.Status(newStatus))
	if allowed != nil {
		return len(allowed) == 0
	}
	// Unknown status: be conservative.
	return false
}

// DecorateAndFinish is FinishVerb for a verb that can take an entity to a
// terminal status. closing names that entity, and is empty when this
// invocation takes none there. Each scope on it that has not ended gets an
// aiwf-scope-ends trailer on the closing commit, so the scopes end with the
// entity; once the commit lands, the operator is told which live records still
// name it.
//
// The return values are FinishVerb's.
func DecorateAndFinish(
	ctx context.Context,
	root, label string,
	t *tree.Tree,
	result *verb.Result,
	vErr error,
	closing string,
	out OutputFormat,
) (code int, sha string) {
	if vErr != nil || result == nil || result.Plan == nil || closing == "" {
		return FinishVerb(ctx, root, label, result, vErr, out)
	}
	ends, err := loadEndableScopeAuthSHAsForEntity(ctx, root, closing)
	if err != nil { //coverage:ignore the loader's own error branch says why no deterministic fixture reaches it
		return FinishVerb(ctx, root, label, nil, ErrInternal(fmt.Errorf("computing scope-ends for %s: %w", closing, err)), out)
	}
	for _, authSHA := range ends {
		result.Plan.Trailers = append(result.Plan.Trailers, gitops.Trailer{Key: gitops.TrailerScopeEnds, Value: authSHA})
	}
	code, sha = FinishVerb(ctx, root, label, result, nil, out)
	if code == ExitOK {
		printClosureCiters(t, closing, out)
	}
	return code, sha
}

// printClosureCiters tells the operator which live records name the
// entity a closure just took terminal.
//
// It reports that a record names the entity and stops short of saying
// anything is now wrong: whether a mention is a premise the closure
// falsifies or a past-tense sentence the closure makes more accurate is
// a reading, and the person closing the entity is the one holding the
// context to make it.
//
// It prints only in text output: `--format=json` speaks to a program,
// whose parse a loose line would break. A converging promote never
// reaches it: a NoOp Result carries no Plan, and the caller above
// returns on that before this runs.
func printClosureCiters(t *tree.Tree, closed string, out OutputFormat) {
	if out.JSON() {
		return
	}
	citers := check.CitersOf(t, closed)
	if len(citers) == 0 {
		return
	}
	Printf("\n%s is now terminal. These live records still name it:\n", closed)
	for _, c := range citers {
		Printf("  %-9s %s:%d\n", c.ID, c.Path, c.Line)
	}
	Println("Re-read each for a claim this closure just made untrue; `aiwf edit-body <id>` fixes one.")
}
