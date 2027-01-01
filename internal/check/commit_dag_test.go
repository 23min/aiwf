package check

import (
	"maps"
	"testing"
)

// TestParseCommitDAG_ParentMap asserts the `git rev-list --parents`
// output ("<commit> <parent>..." per line) parses into the SHA→parents
// map.
func TestParseCommitDAG_ParentMap(t *testing.T) {
	t.Parallel()
	// A linear chain c <- b <- a (a is root), plus a merge m with two
	// parents, mirroring `git rev-list --parents` shape (root has no
	// parents listed).
	out := "m b d\nc b\nb a\nd a\na\n"
	dag := parseCommitDAG(out)
	cases := map[string][]string{
		"m": {"b", "d"},
		"c": {"b"},
		"b": {"a"},
		"d": {"a"},
		"a": nil,
	}
	for sha, want := range cases {
		got := dag.parents[sha]
		if len(got) != len(want) {
			t.Errorf("parents[%q] = %v, want %v", sha, got, want)
			continue
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("parents[%q][%d] = %q, want %q", sha, i, got[i], want[i])
			}
		}
	}
}

// TestCommitDAG_IsAncestor pins the in-memory ancestry against
// `git merge-base --is-ancestor` semantics: reflexive, follows parent
// edges transitively, and is false across diverged tips.
func TestCommitDAG_IsAncestor(t *testing.T) {
	t.Parallel()
	// Graph:  a <- b <- c   (main line)
	//          \
	//           <- d        (a fork off a, diverged from b/c)
	dag := parseCommitDAG("c b\nb a\nd a\na\n")
	tests := []struct {
		old, newer string
		want       bool
	}{
		{"a", "c", true},  // transitive ancestor
		{"b", "c", true},  // direct parent
		{"a", "b", true},  // direct parent
		{"c", "c", true},  // reflexive
		{"c", "a", false}, // descendant is not an ancestor
		{"b", "d", false}, // diverged fork: b not reachable from d
		{"c", "d", false}, // diverged fork
		{"a", "d", true},  // common root is an ancestor of the fork
		{"z", "c", false}, // unknown sha
	}
	for _, tc := range tests {
		if got := dag.isAncestor(tc.old, tc.newer); got != tc.want {
			t.Errorf("isAncestor(%q, %q) = %v, want %v", tc.old, tc.newer, got, tc.want)
		}
	}
}

// TestCommitDAG_IsAncestor_DiamondRevisits exercises the DFS's
// already-seen short-circuit: a convergence node reachable by two
// paths lands on the stack twice (the second push happens while it is
// still unseen), so it is popped once-marked and once-already-seen.
// The parents order (x before b) forces b — which also has x as a
// parent — to re-push the still-unseen x. A query for an absent sha
// forces the full traversal that hits the revisit.
func TestCommitDAG_IsAncestor_DiamondRevisits(t *testing.T) {
	t.Parallel()
	// a -> {x, b}; b -> {x}; x is the shared root (the diamond's tail).
	dag := parseCommitDAG("a x b\nb x\nx\n")
	if dag.isAncestor("zzz", "a") {
		t.Error("isAncestor(absent, a) = true, want false")
	}
	// And the real ancestry answers stay correct across the diamond.
	for _, tc := range []struct {
		old, newer string
		want       bool
	}{
		{"x", "a", true}, // shared root reachable both ways
		{"b", "a", true},
		{"x", "b", true},
		{"a", "x", false},
	} {
		if got := dag.isAncestor(tc.old, tc.newer); got != tc.want {
			t.Errorf("isAncestor(%q, %q) = %v, want %v", tc.old, tc.newer, got, tc.want)
		}
	}
}

// TestCommitDAG_FirstParents pins firstParents against `git rev-list
// --first-parent <tip>`: it follows parents[0] to a root, and stops on a cycle.
func TestCommitDAG_FirstParents(t *testing.T) {
	t.Parallel()
	dag := parseCommitDAG("c b e\nb a d\na\nd\ne\nx x\n")
	for tip, want := range map[string]map[string]bool{
		"":    {},
		"c":   {"c": true, "b": true, "a": true},
		"a":   {"a": true},
		"zzz": {"zzz": true},
		"x":   {"x": true},
	} {
		if got := dag.firstParents(tip); !maps.Equal(got, want) {
			t.Errorf("firstParents(%q) = %v, want %v", tip, got, want)
		}
	}
}
