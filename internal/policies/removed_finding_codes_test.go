package policies

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// removedFindingCode matches the finding codes that judged scopes, principals
// and agents. aiwf records only human actors, so no check raises them (ADR-0059).
var removedFindingCode = regexp.MustCompile(`\b(isolation-escape[a-z-]*|provenance-(authorized-by-malformed|no-active-scope|principal-non-human|on-behalf-of-non-human|force-non-human|audit-only-non-human|trailer-incoherent|authorization-[a-z-]+))\b`)

// removedCodeExempt holds the places that may still name one: the skill of
// `aiwf authorize`, whose verb still refuses with some of them, and the
// descriptor the global scope-reach rule names, which nothing raises.
var removedCodeExempt = map[string]string{
	"internal/skills/embedded/aiwf-authorize/SKILL.md": "provenance-",
	"internal/check/provenance.go":                     "provenance-authorization-out-of-scope",
}

// TestRemovedFindingCodes_AreNamedNowhere pins that the check layer holds no
// removed code, and that no hint, command help, shipped skill or README.md sends
// a reader to one. A code, a hint and a help text are all string literals of
// internal/check and internal/cli, so those are read whole; comments are not.
func TestRemovedFindingCodes_AreNamedNowhere(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	texts := map[string]string{}

	files, err := WalkGoFiles(root, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasPrefix(f.Path, "internal/check/") || strings.HasPrefix(f.Path, "internal/cli/") {
			texts[f.Path] = stringLiterals(t, f)
		}
	}
	if len(texts) == 0 {
		t.Fatal("found no Go file of the check layer; the paths above are stale")
	}
	shipped := []string{filepath.Join(root, "README.md")}
	for _, dir := range []string{"embedded", "embedded-guidance", "embedded-hooks", "embedded-rituals", "embedded-statusline"} {
		err := filepath.WalkDir(filepath.Join(root, "internal", "skills", dir), func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				shipped = append(shipped, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range shipped {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		texts[filepath.ToSlash(rel)] = string(body)
	}

	for path, text := range texts {
		for _, code := range removedFindingCode.FindAllString(text, -1) {
			if allowed, ok := removedCodeExempt[path]; ok && strings.HasPrefix(code, allowed) {
				continue
			}
			t.Errorf("%s names %s, a finding code no check raises", path, code)
		}
	}
}

// stringLiterals returns the string literals of f, one per line.
func stringLiterals(t *testing.T, f FileEntry) string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), f.AbsPath, f.Contents, 0)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	ast.Inspect(parsed, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				b.WriteString(s + "\n")
			}
		}
		return true
	})
	return b.String()
}
