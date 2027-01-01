package policies

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestM0162_AC4_AllowlistClaimsResolve pins the prose claims of
// bijectionAllowlist(): each entry reads "primary test TestX in
// internal/<dir>/", and a function of that name must exist in a
// *_test.go file under that directory.
//
// Sabotage-verifiable: rename or move a test the allowlist names and
// this test fires naming it.
//
// The allowlist entry for branch-cell-override-f-nnnn-waiver is
// exempted (the F-NNNN milestone family is outside E-0030 scope,
// per the inherited M-0158/AC-5 exception).
//
// **Scope of mechanical guarantee.** This test enforces
// EXISTENCE — the named test function declaration is present
// in the named package. This catches the rename/delete failure
// mode that the reviewer R1-T4 finding called out as the
// concrete concern: *"if a future contributor renames or
// deletes one of the listed primary tests, the allowlist entry
// rots silently."*
//
// What this test does NOT enforce: the SEMANTIC LINK between
// the test and the cell. A future contributor could entirely
// rewrite the test body while keeping the function declaration
// intact; this test still passes. The semantic linkage is
// inherently non-structural — verifying it would require
// behavioral analysis of whether the test's runtime path
// actually triggers the cell's predicate. That is outside the
// scope of any reasonable static check.
//
// The honest trade-off: this test catches the high-frequency
// failure mode (rename/delete/move) mechanically; the
// low-frequency failure mode (wholesale rewrite without name
// change) remains prose-trust. The cells' behavioral assertions
// continue to be pinned by the unit tests of their own kernel-level
// finding rules; the
// allowlist's job is only to document where that pinning lives,
// not to re-pin it.
func TestM0162_AC4_AllowlistClaimsResolve(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	allow := bijectionAllowlist()

	testNameRe := regexp.MustCompile(`primary test (Test\w+)`)
	// Regex for "in internal/<path>/" — capture the path.
	dirRe := regexp.MustCompile(`in (internal/[a-z][a-z0-9_/-]*[a-z0-9])/?`)

	for cellID, prose := range allow {
		// Documented exception inherited from M-0158/AC-5 — outside
		// E-0030 scope, no verifiable claim.
		if cellID == "branch-cell-override-f-nnnn-waiver" {
			continue
		}

		dirMatch := dirRe.FindStringSubmatch(prose)
		if dirMatch == nil {
			t.Errorf("M-0162/AC-4 allowlist[%q]: prose %q does not name a directory (`in internal/...`); the bijection scope-narrowing claim is unverifiable", cellID, prose)
			continue
		}
		dir := dirMatch[1]
		absDir := filepath.Join(root, filepath.FromSlash(dir))

		tnMatch := testNameRe.FindStringSubmatch(prose)
		if tnMatch == nil {
			t.Errorf("M-0162/AC-4 allowlist[%q]: prose %q names no test (`primary test TestX`)", cellID, prose)
			continue
		}
		if !testExistsInDir(t, absDir, tnMatch[1]) {
			t.Errorf("M-0162/AC-4 allowlist[%q]: test %s not found in %s\n  prose: %q", cellID, tnMatch[1], dir, prose)
		}
	}
}

// testExistsInDir reports whether dir contains a *_test.go file
// with a top-level test function named exactly testName.
func testExistsInDir(t *testing.T, dir, testName string) bool {
	t.Helper()
	found := false
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || found || entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return nil
		}
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Name.Name == testName {
				found = true
				return filepath.SkipAll
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return found
}
