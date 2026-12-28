package policies

import (
	"path/filepath"
	"regexp"
	"strings"
)

// authorizeSkillDir is exempt from PolicyNoNonHumanActorOffers until M-0369
// deletes the skill.
const authorizeSkillDir = "internal/skills/embedded/aiwf-authorize/"

// nonHumanActorBans are the two shapes that offer a reader a call every verb
// refuses.
var nonHumanActorBans = []lineBan{
	{
		pattern: regexp.MustCompile(`--principal\b`),
		detail:  "offers --principal, which no command accepts (ADR-0059)",
	},
	{
		pattern: regexp.MustCompile("--actor[= ]+[\"'`]?(?:ai|bot|<role>)/"),
		detail:  "offers --actor with a role other than human/, which every verb refuses (ADR-0059)",
	},
}

// PolicyNoNonHumanActorOffers asserts that no text a reader takes instructions
// from offers --principal or a non-human --actor: the surfaces aiwf ships, the
// help and hint strings in its Go source, the design docs and the README.
//
// It matches the flags as they are typed. Prose that suggests a non-human actor
// without spelling a flag is left to review.
func PolicyNoNonHumanActorOffers(root string) ([]Violation, error) {
	newViolation := func() Violation {
		return Violation{Policy: "no-non-human-actor-offers"}
	}
	shipped, err := runShippedBan(root, nonHumanActorBans, newViolation)
	if err != nil {
		return nil, err
	}
	var vs []Violation
	for _, v := range shipped {
		if !strings.HasPrefix(v.File, authorizeSkillDir) {
			vs = append(vs, v)
		}
	}

	files, err := WalkGoFiles(root, true)
	if err != nil { //coverage:ignore defensive: WalkGoFiles errors only on an unreadable entry, which every other policy in this package would fail on first
		return nil, err
	}
	for _, rel := range []string{"README.md", "docs/design"} {
		docs, err := walkMarkdown(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil { //coverage:ignore defensive: walkMarkdown errors only on an unreadable entry; an absent one is no error
			return nil, err
		}
		files = append(files, docs...)
	}
	for _, f := range files {
		vs = append(vs, banLines(nonHumanActorBans, relTo(root, f.AbsPath), f.Contents, newViolation)...)
	}
	return vs, nil
}
