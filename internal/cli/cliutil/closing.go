package cliutil

import (
	"context"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/tree"
	"github.com/23min/aiwf/internal/verb"
)

// FinishClosing is FinishVerb for a verb that can take an entity to a
// terminal status. closing names that entity, and is empty when this
// invocation takes none there. Once the commit lands, the operator is told
// which live records still name it; a NoOp result carries no Plan and lands
// no commit, so it prints nothing.
//
// The return values are FinishVerb's.
func FinishClosing(
	ctx context.Context,
	root, label string,
	t *tree.Tree,
	result *verb.Result,
	vErr error,
	closing string,
	out OutputFormat,
) (code int, sha string) {
	code, sha = FinishVerb(ctx, root, label, result, vErr, out)
	if sha != "" && closing != "" {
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
// whose parse a loose line would break.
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
