package cliutil

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/23min/aiwf/internal/gitops"
)

// Actor source labels surfaced by `aiwf whoami` and used as the second
// return value of ResolveActorWithSource. Stable strings; do not change
// without updating tests and documentation.
//
// The pre-I2.5 `aiwf.yaml` source is gone — identity is now runtime-
// derived per `provenance-model.md`, with `--actor` overriding the
// git-config default. The aiwf.yaml `actor:` key (if still present)
// is ignored for resolution; `aiwf doctor` surfaces a deprecation note.
const (
	ActorSourceFlag      = "--actor flag"
	ActorSourceGitConfig = "git config user.email"
)

// CheckHumanActor refuses an actor that is not human/<id>. source names where
// the actor came from and opens the message.
func CheckHumanActor(source, actor string) error {
	if !gitops.IsHumanActor(actor) {
		return fmt.Errorf("%s %q must match human/<id> (single '/', no whitespace)", source, actor)
	}
	return nil
}

// ResolveActor picks the actor string for a verb's commit trailer.
// Precedence: explicit `--actor` > git config user.email derivation.
// Returns an error when neither yields a valid value or when the
// explicit value is not human/<id>.
//
// Git config is read in root, including Git's usual global fallback. An empty
// root uses the current directory. Explicit actors do not require a repository.
func ResolveActor(explicit, root string) (string, error) {
	actor, _, err := ResolveActorWithSource(explicit, root)
	return actor, err
}

// ResolveActorWithSource is ResolveActor plus the human-readable label
// of which source produced the value. Used by `aiwf whoami` to explain
// the precedence outcome to the user.
func ResolveActorWithSource(explicit, root string) (actor, source string, err error) {
	if explicit != "" {
		if err := CheckHumanActor("--actor", explicit); err != nil {
			return "", "", err
		}
		return explicit, ActorSourceFlag, nil
	}
	cmd := exec.Command("git", "config", "user.email")
	cmd.Dir = root
	out, gitErr := cmd.Output()
	if gitErr == nil {
		email := strings.TrimSpace(string(out))
		if at := strings.IndexByte(email, '@'); at > 0 {
			candidate := "human/" + email[:at]
			if gitops.IsHumanActor(candidate) {
				return candidate, ActorSourceGitConfig, nil
			}
		}
	}
	return "", "", fmt.Errorf("no actor: pass --actor human/<id> or set git config user.email")
}
