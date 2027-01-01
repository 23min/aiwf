package policies

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// TestPolicy_NoNonHumanActorOffers runs the ban against the live tree.
func TestPolicy_NoNonHumanActorOffers(t *testing.T) {
	t.Parallel()
	runPolicy(t, PolicyNoNonHumanActorOffers)
}

// TestNoNonHumanActorOffers_Routes: each surface the ban covers reports an
// offer placed in it, by the rule that names it, and the calls and records that
// stay legitimate do not report.
func TestNoNonHumanActorOffers_Routes(t *testing.T) {
	t.Parallel()
	const skill = "internal/skills/embedded/aiwf-add/SKILL.md"
	for _, tc := range []struct {
		name string
		rel  string
		line string
		want string // the rule that reports, or "" for none
	}{
		{"principal in a verb skill", skill, "| `--principal human/<id>` | required |", "r0"},
		{"principal in a ritual", "internal/skills/embedded-rituals/plugins/x/skills/y/SKILL.md", "Pass --principal human/peter.", "r0"},
		{"principal in help text", "internal/cli/root.go", "  --principal human/<id>   who is accountable", "r0"},
		{"principal in a design doc", "docs/design/model.md", "A human with no `--principal` flag", "r0"},
		{"principal in the README", "README.md", "| `--principal human/<id>` |", "r0"},
		{"agent actor", skill, "aiwf add gap --actor ai/<id>", "r1"},
		{"bot actor, equals form", skill, "aiwf add gap --actor=bot/ci", "r1"},
		{"quoted agent actor", skill, "aiwf add gap --actor \"ai/claude\"", "r1"},
		{"open role placeholder", skill, "| `--actor <role>/<id>` | override |", "r1"},

		{"authorize in a verb skill", skill, "Run `aiwf authorize E-NNNN --to ai/<id>`.", "r2"},
		{"authorize skill named in a ritual", "internal/skills/embedded-rituals/plugins/x/skills/y/SKILL.md", "See the `aiwf-authorize` skill.", "r2"},
		{"authorize in a doctor message", "internal/cli/doctor/doctor.go", "\tval := \"checkout a branch before running `aiwf authorize`\"", "r2"},

		{"authorize in a comment on old commits", "internal/cli/history/history.go", "\t// row. For `aiwf authorize` rows, a chip names", ""},
		{"authorize in a design doc", "docs/design/model.md", "Older releases opened a scope with `aiwf authorize`.", ""},
		{"human actor", skill, "aiwf add gap --actor human/<id>", ""},
		{"trailers of an old commit", skill, "`aiwf-actor: ai/claude` with `aiwf-principal: human/peter`", ""},
		{"a test's own source", "internal/cli/x_test.go", "// --principal human/peter", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			mustWrite(t, filepath.Join(root, "internal", "skills", "embedded", "README"), "clean\n")
			mustWrite(t, filepath.Join(root, filepath.FromSlash(tc.rel)), "clean\n"+tc.line+"\n")
			vs, err := PolicyNoNonHumanActorOffers(root)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, v := range vs {
				if v.Policy != "no-non-human-actor-offers" {
					t.Errorf("violation stamped with policy id %q", v.Policy)
				}
				got = append(got, v.File+":"+strconv.Itoa(v.Line)+":"+ruleTag(t, delegationOfferBans, v))
			}
			var want []string
			if tc.want != "" {
				want = []string{tc.rel + ":2:" + tc.want}
			}
			if !slices.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

// TestNoNonHumanActorOffers_UnreadableTreeIsAnError: a root with no shipped
// tree is an error, not a clean verdict.
func TestNoNonHumanActorOffers_UnreadableTreeIsAnError(t *testing.T) {
	t.Parallel()
	if vs, err := PolicyNoNonHumanActorOffers(t.TempDir()); err == nil {
		t.Errorf("a root with no internal/skills passed as clean: %v", vs)
	}
}
