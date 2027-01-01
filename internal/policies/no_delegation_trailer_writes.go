package policies

import "regexp"

// delegationTrailerBans matches a trailer literal keyed by one of the
// constants that record an agent acting for a human: who it acted for, its
// scope, and the branch the scope was bound to.
var delegationTrailerBans = []lineBan{{
	pattern: regexp.MustCompile(`\bKey:\s*(?:gitops\.)?Trailer(?:Principal|OnBehalfOf|AuthorizedBy|Scope|ScopeEnds|Branch|BranchSHA)\b`),
	detail:  "builds a trailer that records an agent acting for a human; a verb records only its human actor (ADR-0059)",
}}

// PolicyNoDelegationTrailerWrites asserts that no non-test code builds a
// trailer under one of those keys: a verb records its human actor and nothing
// else about who acted (ADR-0059). Code that reads them, for the commits older
// releases wrote, names the constants outside a Key field and does not match.
//
// It matches the keyed literal on one line, the form this repository builds
// trailers in. A key assigned to the field afterwards, reached through a variable
// or an aliased import, or written on the line after its field name, is left to
// review.
func PolicyNoDelegationTrailerWrites(root string) ([]Violation, error) {
	files, err := WalkGoFiles(root, true)
	if err != nil { //coverage:ignore defensive: WalkGoFiles errors only when the scan root is unreadable, which every other policy in this package would fail on first
		return nil, err
	}
	var vs []Violation
	for _, f := range files {
		vs = append(vs, banLines(delegationTrailerBans, f.Path, f.Contents, func() Violation {
			return Violation{Policy: "no-delegation-trailer-writes"}
		})...)
	}
	return vs, nil
}
