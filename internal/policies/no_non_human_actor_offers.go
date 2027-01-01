package policies

import (
	"path/filepath"
	"regexp"
	"slices"
)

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

// delegationOfferBans adds the removed command, and the skill named after it, to
// nonHumanActorBans. A line that a Go comment starts is not matched: the code
// that reads old commits describes them by the command that wrote them.
var delegationOfferBans = append(slices.Clone(nonHumanActorBans), lineBan{
	pattern: regexp.MustCompile(`^\s*(?:(?:[^/\s]|/[^/]).*)?\baiwf[ -]authorize\b`),
	detail:  "names aiwf authorize, which is not a command (ADR-0059)",
})

// PolicyNoNonHumanActorOffers asserts that no text a reader takes instructions
// from offers --principal or a non-human --actor: the surfaces aiwf ships, the
// help and hint strings in its Go source, the design docs and the README. The
// shipped surfaces and the strings do not name aiwf authorize either; the docs
// may, as history.
//
// It matches the flags and the command as they are typed. Prose that suggests a
// non-human actor without spelling a flag, or that lists `authorize` among verbs
// without `aiwf` before it, is left to review.
func PolicyNoNonHumanActorOffers(root string) ([]Violation, error) {
	newViolation := func() Violation {
		return Violation{Policy: "no-non-human-actor-offers"}
	}
	vs, err := runShippedBan(root, delegationOfferBans, newViolation)
	if err != nil {
		return nil, err
	}

	files, err := WalkGoFiles(root, true)
	if err != nil { //coverage:ignore defensive: WalkGoFiles errors only on an unreadable entry, which every other policy in this package would fail on first
		return nil, err
	}
	for _, f := range files {
		vs = append(vs, banLines(delegationOfferBans, relTo(root, f.AbsPath), f.Contents, newViolation)...)
	}
	for _, rel := range []string{"README.md", "docs/design"} {
		docs, err := walkMarkdown(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil { //coverage:ignore defensive: walkMarkdown errors only on an unreadable entry; an absent one is no error
			return nil, err
		}
		for _, f := range docs {
			vs = append(vs, banLines(nonHumanActorBans, relTo(root, f.AbsPath), f.Contents, newViolation)...)
		}
	}
	return vs, nil
}
