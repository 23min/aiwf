package policies

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// aiwfxStartMilestoneFixturePath is the canonical authoring location
// for the `aiwfx-start-milestone` skill body — the embedded ritual
// snapshot the aiwf binary ships. Per G-0182 (same pattern as
// aiwfx-start-epic), AC content assertions read the embedded bytes
// directly rather than a duplicated fixture under
// internal/policies/testdata/. ADR-0014 retired the marketplace
// channel; ADR-0016 retired the upstream authoring channel — the
// embedded snapshot is the source of truth.
const aiwfxStartMilestoneFixturePath = "internal/skills/embedded-rituals/plugins/aiwf-extensions/skills/aiwfx-start-milestone/SKILL.md"

// loadAiwfxStartMilestoneFixture reads the fixture relative to repo
// root. Tests under this file assert M-0105's AC content claims,
// scoped to the relevant markdown section per .guidance/project/testing.md
// §"Substring assertions are not structural assertions".
func loadAiwfxStartMilestoneFixture(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, aiwfxStartMilestoneFixturePath))
	if err != nil {
		t.Fatalf("loading %s: %v", aiwfxStartMilestoneFixturePath, err)
	}
	return string(data)
}

// TestAiwfxStartMilestone_M0105_AC1_FixtureAndWorkflow: the skill declares its
// name and a description, and the headings under `## Workflow` number its steps
// without a gap or an extra.
func TestAiwfxStartMilestone_M0105_AC1_FixtureAndWorkflow(t *testing.T) {
	t.Parallel()
	body := loadAiwfxStartMilestoneFixture(t)

	if name := frontmatterField(body, "name"); name != "aiwfx-start-milestone" {
		t.Errorf("AC-1: frontmatter `name:` must be `aiwfx-start-milestone` (got %q)", name)
	}
	if desc := frontmatterField(body, "description"); desc == "" {
		t.Error("AC-1: frontmatter `description:` must be non-empty")
	}

	workflow := extractMarkdownSection(body, 2, "Workflow")
	if workflow == "" {
		t.Fatal("AC-1: body must contain a `## Workflow` section")
	}

	stepHeading := regexp.MustCompile(`(?m)^### (\d+)\.\s`)
	matches := stepHeading.FindAllStringSubmatch(workflow, -1)
	seen := map[string]bool{}
	for _, m := range matches {
		seen[m[1]] = true
	}
	want := []string{"1", "2", "3", "4", "5", "6"}
	for _, n := range want {
		if !seen[n] {
			t.Errorf("AC-1: `## Workflow` must contain a `### %s.` step heading", n)
		}
	}
	if len(matches) != len(want) {
		t.Errorf("AC-1: `## Workflow` must contain exactly %d numbered step headings; got %d", len(want), len(matches))
	}

	if strings.TrimSpace(workflow) == "" {
		t.Error("AC-1: `## Workflow` section must have content beyond headings")
	}
}
