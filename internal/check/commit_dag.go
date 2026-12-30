package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// CommitDAG is an in-memory parent map of the commits reachable from any local
// branch, built from a single `git rev-list --branches --parents` subprocess. A
// branch that points at a commit git does not have contributes nothing. It
// answers ancestry queries in memory, so a rule that asks about many commits
// spawns no `git merge-base --is-ancestor` for each.
type CommitDAG struct {
	parents map[string][]string
}

// BuildCommitDAG runs one `git rev-list --branches --parents` and parses it into a
// SHA→parents map. --ignore-missing keeps one broken branch from failing the walk
// of every other. It has no such effect on an annotated tag whose commit is
// missing, so the walk reads branches only. It returns an error only on a git
// failure, which callers treat as "cannot determine ancestry".
func BuildCommitDAG(ctx context.Context, root string) (*CommitDAG, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-list", "--ignore-missing", "--branches", "--parents")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git rev-list --branches --parents: %w", err) //coverage:ignore git rev-list fails only on a corrupt repo
	}
	return parseCommitDAG(string(out)), nil
}

// parseCommitDAG parses `git rev-list --parents` output — one line per
// commit, "<commit> <parent1> <parent2> ..." (a root commit has no
// parents listed) — into the parent map.
func parseCommitDAG(out string) *CommitDAG {
	parents := make(map[string][]string)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) == 1 {
			parents[fields[0]] = nil
			continue
		}
		parents[fields[0]] = fields[1:]
	}
	return &CommitDAG{parents: parents}
}

// firstParents returns tip and the commits its first-parent path reaches, the
// set `git rev-list --first-parent <tip>` lists. An empty tip yields an empty set.
func (d *CommitDAG) firstParents(tip string) map[string]bool {
	seen := map[string]bool{}
	for tip != "" && !seen[tip] {
		seen[tip] = true
		if ps := d.parents[tip]; len(ps) > 0 {
			tip = ps[0]
		}
	}
	return seen
}

// isAncestor reports whether old is an ancestor of newer — reachable from
// newer by following parent edges — matching `git merge-base --is-ancestor
// old newer` semantics, including reflexivity (old == newer is true). The
// walk is an iterative DFS over the in-memory parent map.
//
// Note: the reflexive short-circuit returns true for old == newer even when
// that SHA is unknown to the DAG, whereas `git merge-base --is-ancestor`
// errors (→ false) on an unknown commit. RunPromoteOnWrongBranch cannot reach
// that divergence: it judges nothing against a branch tip the DAG does not
// know. Any other caller must check that too.
func (d *CommitDAG) isAncestor(old, newer string) bool {
	if old == newer {
		return true
	}
	seen := make(map[string]bool)
	stack := []string{newer}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		for _, p := range d.parents[n] {
			if p == old {
				return true
			}
			if !seen[p] {
				stack = append(stack, p)
			}
		}
	}
	return false
}
