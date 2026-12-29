package integration

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"

	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/gitops"
)

// actorCommandArgs gives, for each command that takes --actor, arguments its
// own flag checks accept, so that the actor is the first thing wrong with the
// call. "MANIFEST" stands for the path of an import manifest.
var actorCommandArgs = map[string][]string{
	"aiwf acknowledge illegal":     {"HEAD", "--reason", "x"},
	"aiwf acknowledge mistag":      {"G-0001", "--reason", "x"},
	"aiwf add":                     {"gap", "--title", "A gap"},
	"aiwf add ac":                  {"M-0001", "--title", "A criterion"},
	"aiwf archive":                 {},
	"aiwf authorize":               {"E-0001", "--to", "ai/claude"},
	"aiwf cancel":                  {"G-0001"},
	"aiwf contract bind":           {"C-0001", "--validator", "v", "--schema", "s", "--fixtures", "f"},
	"aiwf contract recipe install": {"jsonschema"},
	"aiwf contract recipe remove":  {"jsonschema"},
	"aiwf contract unbind":         {"C-0001"},
	"aiwf edit-body":               {"G-0001"},
	"aiwf import":                  {"MANIFEST"},
	"aiwf init":                    {"--skip-hook", "--no-prompt"},
	"aiwf milestone depends-on":    {"M-0001", "--clear"},
	"aiwf milestone tdd":           {"M-0001", "--policy", "none"},
	"aiwf move":                    {"M-0001", "--epic", "E-0001"},
	"aiwf promote":                 {"G-0001", "wontfix"},
	"aiwf reallocate":              {"G-0001"},
	"aiwf rename":                  {"G-0001", "new-slug"},
	"aiwf rename-area":             {"old", "new"},
	"aiwf retitle":                 {"G-0001", "New title"},
	"aiwf set-area":                {"G-0001", "platform"},
	"aiwf set-priority":            {"G-0001", "high"},
	"aiwf whoami":                  {},
}

// TestEveryCommand_RefusesNonHumanActor: every command that takes --actor
// exits 2 on an actor that is not human/<id>, names it, and leaves the
// repository, .git included, byte for byte as it was. --force, --audit-only,
// --dry-run and --format=json change none of that. The commands come from the command tree, so
// a new one fails here until it has an entry above.
//
// One actor has the wrong role and one the right role and no identifier: a
// check on the "human/" prefix alone accepts the second.
//
// Serial: captures the process's stdout and stderr.
func TestEveryCommand_RefusesNonHumanActor(t *testing.T) {
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--skip-hook", "--no-prompt")
	manifest := filepath.Join(root, "manifest.yaml")
	if err := os.WriteFile(manifest, []byte("version: 1\nentities:\n  - kind: gap\n    id: auto\n    frontmatter:\n      title: A gap\n      status: open\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var unlisted []string
	seen := map[string]bool{}
	walkCommands(cli.NewRootCmd(""), func(cmd *cobra.Command) {
		if cmd.Flag("actor") == nil {
			return
		}
		path := cmd.CommandPath()
		args, ok := actorCommandArgs[path]
		if !ok {
			unlisted = append(unlisted, path)
			return
		}
		seen[path] = true

		base := slices.Concat(strings.Fields(path)[1:], args)
		for i, a := range base {
			if a == "MANIFEST" {
				base[i] = manifest
			}
		}
		variants := map[string][]string{"plain": nil}
		if cmd.Flag("format") != nil {
			variants["json"] = []string{"--format=json"}
		}
		for _, override := range []string{"force", "audit-only"} {
			if cmd.Flag(override) == nil {
				continue
			}
			extra := []string{"--" + override}
			if cmd.Flag("reason") != nil {
				extra = append(extra, "--reason", "x")
			}
			variants[override] = extra
		}

		if cmd.Flag("apply") != nil {
			variants["apply"] = []string{"--apply"}
		}
		if cmd.Flag("dry-run") != nil {
			variants["dry-run"] = []string{"--dry-run"}
		}

		for variant, extra := range variants {
			for _, actor := range []string{"ai/claude", "human/"} {
				t.Run(strings.Join([]string{path, variant, actor}, " "), func(t *testing.T) {
					argv := slices.Concat(base, []string{"--root", root, "--actor", actor}, extra)
					before := fileDigests(t, root)
					rc, stdout, stderr := testutil.CaptureRun(t, func() int { return cli.Execute(argv) })
					if rc != cliutil.ExitUsage {
						t.Errorf("aiwf %v: rc = %d, want %d", argv, rc, cliutil.ExitUsage)
					}
					// An envelope escapes the quotes around the actor, and the "<" of <id>.
					out := strings.ReplaceAll(stdout+stderr, `\"`, `"`)
					if want := "--actor " + strconv.Quote(actor) + " must match human/"; !strings.Contains(out, want) {
						t.Errorf("aiwf %v: output does not say %q:\n%s", argv, want, out)
					}
					if diff := cmp.Diff(before, fileDigests(t, root)); diff != "" {
						t.Errorf("aiwf %v wrote to the repository (-before +after):\n%s", argv, diff)
					}
				})
			}
		}
	})

	if len(unlisted) > 0 {
		t.Errorf("commands that take --actor and have no entry in actorCommandArgs: %v", unlisted)
	}
	for path := range actorCommandArgs {
		if !seen[path] {
			t.Errorf("actorCommandArgs lists %q, which is not a command that takes --actor", path)
		}
	}
}

// TestNoCommand_AcceptsPrincipal: --principal is an unknown flag, exit 2, on
// every command in the tree, hidden ones and command groups included.
//
// Serial: captures the process's stdout and stderr, and leaves the repository's
// directory so that a command that did accept the flag would not act on it.
func TestNoCommand_AcceptsPrincipal(t *testing.T) {
	t.Chdir(t.TempDir())
	walkCommands(cli.NewRootCmd(""), func(cmd *cobra.Command) {
		path := cmd.CommandPath()
		t.Run(path, func(t *testing.T) {
			argv := slices.Concat(strings.Fields(path)[1:], []string{"--principal", "human/peter"})
			rc, stdout, stderr := testutil.CaptureRun(t, func() int { return cli.Execute(argv) })
			if rc != cliutil.ExitUsage || !strings.Contains(stderr, "unknown flag: --principal") {
				t.Errorf("aiwf %v: rc = %d, want %d and an unknown-flag error\n%s%s", argv, rc, cliutil.ExitUsage, stdout, stderr)
			}
		})
	})
}

// fileDigests maps every file under root, .git included, to a digest of its
// content.
func fileDigests(t *testing.T, root string) map[string]string {
	t.Helper()
	digests := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		digests[path] = fmt.Sprintf("%x", sha256.Sum256(content))
		return nil
	})
	if err != nil {
		t.Fatalf("reading %s: %v", root, err)
	}
	return digests
}

// TestImport_RecordsOnlyAHumanActor: the actor import would record is --actor,
// else the manifest's actor:, else the git identity. One that is not human/<id>
// is refused at exit 2 with nothing written, on a dry run as on a real one; a
// manifest actor that --actor overrides is not judged.
//
// Serial: captures the process's stdout and stderr.
func TestImport_RecordsOnlyAHumanActor(t *testing.T) {
	const entities = "entities:\n  - kind: epic\n    id: auto\n    frontmatter: {title: An epic, status: proposed}\n"
	for _, tc := range []struct {
		name, manifestActor string
		flags               []string
		refused             string // the actor the refusal names; empty when import succeeds
		recorded            string
	}{
		{name: "manifest agent", manifestActor: "ai/claude", refused: "ai/claude"},
		{name: "manifest human role with no identifier", manifestActor: "human/", refused: "human/"},
		{name: "manifest agent, dry run", manifestActor: "ai/claude", flags: []string{"--dry-run"}, refused: "ai/claude"},
		{name: "human flag over manifest agent", manifestActor: "ai/claude", flags: []string{"--actor", "human/sam"}, recorded: "human/sam"},
		{name: "manifest human", manifestActor: "human/kim", recorded: "human/kim"},
		{name: "neither", recorded: "human/git-user"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := setupCLITestRepo(t)
			mustRun(t, "init", "--root", root, "--skip-hook", "--no-prompt")
			if err := osExec(t, root, "git", "config", "user.email", "git-user@example.com"); err != nil {
				t.Fatal(err)
			}
			body := "version: 1\n"
			if tc.manifestActor != "" {
				body += "actor: " + tc.manifestActor + "\n"
			}
			argv := slices.Concat([]string{"import", writeManifest(t, root, body+entities), "--root", root}, tc.flags)
			before := fileDigests(t, root)
			rc, stdout, stderr := testutil.CaptureRun(t, func() int { return cli.Execute(argv) })

			if tc.refused == "" {
				if rc != cliutil.ExitOK {
					t.Fatalf("aiwf %v: rc = %d, want %d\n%s%s", argv, rc, cliutil.ExitOK, stdout, stderr)
				}
				trailers, err := gitops.HeadTrailers(t.Context(), root)
				if err != nil {
					t.Fatal(err)
				}
				hasTrailer(t, trailers, gitops.TrailerActor, tc.recorded)
				return
			}
			if rc != cliutil.ExitUsage {
				t.Errorf("aiwf %v: rc = %d, want %d", argv, rc, cliutil.ExitUsage)
			}
			if want := "manifest actor " + strconv.Quote(tc.refused) + " must match human/"; !strings.Contains(stderr, want) {
				t.Errorf("aiwf %v: stderr does not say %q:\n%s", argv, want, stderr)
			}
			if diff := cmp.Diff(before, fileDigests(t, root)); diff != "" {
				t.Errorf("aiwf %v wrote to the repository (-before +after):\n%s", argv, diff)
			}
		})
	}
}
