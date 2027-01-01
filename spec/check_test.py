"""Breaks the operation machine's records one at a time on a throwaway copy of this repository, runs
spec/check.py on it, and checks that the one check the break aims at fails and no other does,
and that check.py ends its report rather than stopping with an error. A part of check.py that
stops on a record it cannot read, after the failure the break aims at, is set aside.

Run from the repository root, with the verifier-kit checkout spec/README.md names:

    python3 spec/check_test.py "$VK"

It clones this repository's history into a temporary folder and copies the working tree's spec/ and
conformance/ into it, so it tests check.py and the records as they are now. It prints one line per
break and exits 1 when a break is caught by no check, by another, or by more than one. An edit to a
spine.yaml also changes its hash, so for such a break conform.md's inputs check must report it too,
though a part before it has stopped. A break whose expected result is None must leave every other
check passing.
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

UNREADABLE = "decisions: stopped, on a record it cannot read: ValueError: spec/"
A = "spec/operation/readings/reading-a.yaml"
B = "spec/operation/readings/reading-b.yaml"
S = "spec/operation/spine.yaml"
D = "spec/operation/audit/decisions.md"
C = "spec/operation/conform.md"
E = "spec/operation/conform.expected"
# Replaced by the hash of an operation chapter.md that make_clone commits on a branch other than HEAD's.
OTHER_CHAPTER = "<other chapter>"


def sub(pattern, repl):
    """An edit replacing the one match of a pattern, for text the records change, such as hashes."""
    def edit(text, clone):
        assert len(re.findall(pattern, text)) == 1, f"{pattern} does not match exactly once"
        return re.sub(pattern, repl, text)
    return edit


def in_q(n, old, new):
    """An edit replacing text that occurs once in question n of a decisions file."""
    def edit(text, clone):
        start = text.index(f"\n## Q{n}. ")
        end = text.find("\n## Q", start + 1)
        end = len(text) if end < 0 else end
        section = text[start:end]
        assert section.count(old) == 1, f"Q{n}: the text to replace occurs {section.count(old)} times"
        return text[:start] + section.replace(old, new) + text[end:]
    return edit


def margins(given, shown):
    """An edit to conform.md: the margin its command gives, or no --margin for None, and
    the one its coverage line shows."""
    def edit(text, clone):
        assert text.count(" --margin 3`") == 1 and text.count("margin 3: ") == 1
        return text.replace(" --margin 3`", f" --margin {given}`" if given else "`").replace("margin 3: ", f"margin {shown}: ")
    return edit


def padded_row(text, clone):
    """docs.md with a claim row no answer settles after its last, its id padded as an aligned table pads it."""
    last = re.findall(r"(?m)^\| C\d+ \|.*$", text)[-1]
    return text.replace(last, last + "\n|  C999  | any | x | y | undated | z |", 1)


def same_model(text, clone):
    model = re.search(r"by ([^,]+), \d{4}", (clone / A).read_text())[1]
    return re.sub(r"by ([^,]+), (\d{4})", lambda m: f"by {model}, {m[2]}", text, count=1)


# (name, file, the edit: the text replaced and its replacement, a function of the text
# and the clone, or None to delete the file; and the text of the failure that must be reported)
BREAKS = [
    ("reading letter", A, ("# Reading A of", "# Reading B of"),
     "reading-a.yaml's header has the form"),
    ("reading form", A, ("Made from (git hash-object):", "Made from:"),
     "reading-a.yaml's header has the form"),
    ("reading with text between its date and Made from", A,
     sub(r"(?<=\d{4}-\d{2}-\d{2})\. Made from", ", from the chapter. Made from"), "reading-a.yaml's header has the form"),
    ("chapter hash", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "a" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash only on another branch", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", OTHER_CHAPTER),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash of no file", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "0" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("prompt hash", A, sub(r"(?<=readings/prompt\.md )[0-9a-f]{40}", "b" * 40),
     "reading-a.yaml cites a version of readings/prompt.md"),
    ("spine-format hash of an earlier verifier-kit", A,
     sub(r"(?<=spine-format\.md )[0-9a-f]{40}", "04b4b857832084ae13468238fb9936cc80832262"),
     "reading-a.yaml cites spine-format.md as it is in the verifier-kit checkout"),
    ("same model", B, same_model, "are by different models"),
    ("reading B missing beside reading C", B, None, "readings: no reading-b.yaml"),
    ("reading A missing beside reading C", A, None, "readings: no reading-a.yaml"),
    ("a fourth reading, D", "spec/operation/readings/reading-d.yaml",
     lambda text, clone: (clone / A).read_text(encoding="utf-8").replace("# Reading A of", "# Reading D of", 1),
     "reading-d.yaml's header has the form, as reading D"),
    ("spine header form", S,
     ("Ratified by the reviewed merge of this file.", "Ratified."), "spine.yaml's header has the form"),
    ("spine header with a line after its last sentence", S,
     ("Ratified by the reviewed merge of this file.\n", "Ratified by the reviewed merge of this file.\n# Amended since.\n"),
     "spine.yaml's header has the form"),
    ("spine header's answers with no path from the root", S, ("# spec/operation/answers.md: ", "# answers.md: "),
     "spine.yaml's header has the form"),
    ("comment line after the spine header", S, ("\nrules:\n", "\n# the rules\nrules:\n"), None),
    ("comment line among the rules", S, ("\nrules:\n", "\nrules:\n  # before the operation is recorded\n"), None),
    ("no decisions.md", D, None, "decisions: stopped, on a record it cannot read: FileNotFoundError"),
    ("question number twice", D, ("## Q4. `record`", "## Q3. `record`"), "each number once"),
    ("heading not Q<n>.", D, in_q(5, "## Q5. ", "## 5. "), "each number once: 5. "),
    ("heading with no title", D, in_q(5, "## Q5. `ritual` once the operation is recorded\n", "## Q5.\n"),
     "each number once: Q5."),
    ("missing field", D, in_q(5, "- **Reason:**", "- **Why:**"), "Q5 has no Reason"),
    ("no cases", D, in_q(13, "- **Cases:**", "- **Effects:**"), "Q13 has no Cases"),
    ("no sources", D, in_q(5, "- **Sources this makes wrong:**", "- **Sources:**"),
     "Q5 has no Sources this makes wrong"),
    ("empty field", D, in_q(12, "- **Answer:** a rebase gives a record a new SHA with no push at all, and the record keeps its "
                                "message (Q8, `aside, rebase`).", "- **Answer:**"), "Q12's Answer is empty"),
    ("field given twice", D, in_q(13, "- **Cases:** none\n", "- **Cases:** none\n- **Cases:** none\n"),
     "Q13 gives Cases twice"),
    ("field of its own given twice", D, in_q(1, "- **Cases:**\n", "- **Note:** a.\n- **Note:** b.\n- **Cases:**\n"),
     None),
    ("date not written YYYY-MM-DD", D, in_q(5, "- **Date:** 2026-11-28.", "- **Date:** 2026-W48-6."),
     "Q5's date is not YYYY-MM-DD"),
    ("date with a digit after the day", D, in_q(5, "- **Date:** 2026-11-28.", "- **Date:** 2026-11-283."),
     "Q5's date is not YYYY-MM-DD"),
    ("case the spine decides otherwise", D, in_q(1, "  - copied/merge: to repeated\n", "  - copied/merge: to once\n"),
     "Q1: copied/merge: to once: the spine decides"),
    ("rule that rejects where the answer stays", S,
     ("{from: none, event: push, stay: true}", "{from: none, event: push, reject: true}"),
     "Q8: none/push: stay: the spine decides none/push as ('reject', None)"),
    ("rule that ignores where the answer stays", S,
     ("{from: none, event: push, stay: true}", "{from: none, event: push, ignore: true}"),
     "Q8: none/push: stay: the spine decides none/push as ('ignore', None)"),
    ("case with an unknown event", D, in_q(4, "  - settled/record: stay\n", "  - settled/record: stay\n  - settled/shut: reject\n"),
     "Q4: settled/shut: reject: the spine decides settled/shut as None"),
    ("case with text after its outcome", D, in_q(12, "  - aside/rebase: stay\n", "  - aside/rebase: stay, mostly\n"),
     "Q12: aside/rebase: stay, mostly: the spine decides"),
    ("case with a value", D, in_q(12, "  - aside/rebase: stay\n", "  - aside/rebase onto=main: stay\n"),
     "the spine has no variables"),
    ("case that sends an output", D, in_q(12, "  - aside/rebase: stay\n", "  - aside/rebase: stay, sends [notice]\n"),
     "the spine has no outputs"),
    ("unknown state line", D, in_q(2, "  - settled: `main` and", "  - finished: `main` and"), "finished: `main` and"),
    ("cases with no list", D, in_q(13, "- **Cases:** none\n", "- **Cases:**\n"),
     "Q13's cases are neither none nor a nested list"),
    ("none with a list after it", D, in_q(13, "- **Cases:** none\n", "- **Cases:** none\n  - settled/push: stay\n"),
     "Q13's cases are neither none nor a nested list"),
    ("cases with text before the list", D, in_q(12, "- **Cases:**\n", "- **Cases:** as follows\n"),
     "Q12's cases are neither none nor a nested list"),
    ("cases with a line that is no item", D,
     in_q(12, "  - aside/rebase: stay\n", "  - aside/rebase: stay\n  and so on\n"),
     "Q12's cases are neither none nor a nested list"),
    ("sources neither none nor a list", D,
     in_q(21, "- **Sources this makes wrong:** none", "- **Sources this makes wrong:** nothing"),
     "Q21's sources are neither none nor a nested list"),
    ("source whose claim is a section", D, in_q(17, "(H69): stays, archived", "(§3): stays, archived"), None),
    ("source without its claim", D, in_q(17, " (H69): stays, archived", ": stays, archived"),
     "a source made wrong without its claim and what happens to it: G-0218"),
    ("source whose claim names no row or section", D, in_q(17, "(H69): stays, archived", "(a row): stays, archived"),
     "a source made wrong without its claim and what happens to it: G-0218"),
    ("source without what happens", D, in_q(17, "(H69): stays, archived", "(H69): archived"),
     "a source made wrong without its claim and what happens to it: G-0218"),
    ("source that stays, without a comma", D, in_q(17, "(H69): stays, archived", "(H69): stays. Archived"),
     "a source made wrong without its claim and what happens to it: G-0218"),
    ("source corrected by nothing", D, in_q(9, "(H53, H62): corrected by G-0795", "(H53, H62): corrected by"),
     "a source made wrong without its claim and what happens to it: the code, `fsm-history-consistent`"),
    ("claim settled that is no row", D, in_q(19, "- **Claims settled:** C55.", "- **Claims settled:** C55, C999."),
     "each claim id cited is a row of docs.md or history.md: C999"),
    ("claim range longer than any claim table", D,
     in_q(19, "- **Claims settled:** C55.", "- **Claims settled:** C55–C2000."),
     "each claim id cited is a row of docs.md or history.md: C2000"),
    ("claim cited by a source that is no row", D, in_q(17, "(H69): stays, archived", "(H999): stays, archived"),
     "each claim id cited is a row of docs.md or history.md: H999"),
    ("claim row written with padding", "spec/operation/audit/docs.md", padded_row, "claims is settled by an answer: C999"),
    ("claim left unsettled", D, in_q(17, "H36, H69;", "H36;"), "claims is settled by an answer: H69"),
    ("case of the spine no answer decides", D, in_q(8, "  - none/record: to aside\n", ""), "cases: none/record"),
    ("rule with a condition", S,
     ("rules:\n", "rules:\n  - {from: none, event: push, reject: true, when: role}\n"), UNREADABLE),
    ("spine with variables", S, ("initial: none", "vars:\n  role: [human, agent]\ninitial: none"), UNREADABLE),
    ("spine with no states", S, sub(r"(?ms)^states:\n.*?(?=^initial:)", ""), UNREADABLE),
    ("state of a kind it doesn't read", S, ("  settled: {kind: fact}", "  settled: {kind: final}"), UNREADABLE),
    ("state line it can't read", S,
     ("  settled: {kind: fact}", "  settled: {kind: fact, terminal: true}"), UNREADABLE),
    ("no section", C, ("## The run", "The run"), "its one section is The run"),
    ("no claim table of history", "spec/operation/audit/history.md", None,
     "each claim id cited is a row of docs.md or history.md: H"),
    ("second section", C, lambda text, clone: text + "\n## Classification\n\nA table.\n",
     "its one section is The run"),
    ("field missing", C, ("- **Environment:**", "- **Setting:**"), "'The code', 'Setting'"),
    ("label that only starts like a field's", C, ("- **Command,**", "- **Commands,**"), "'Commands'"),
    ("field given twice in the run", C, ("- **Observed:**", "- **Date:** 2026-12-13.\n- **Observed:**"),
     "and Date given twice"),
    ("conform date form", C, sub(r"(?<=- \*\*Date:\*\* )\d{4}-\d{2}-\d{2}", "13 December 2026"),
     "its date is YYYY-MM-DD"),
    ("run at margin 1", C, margins(1, 1), "its command gives a --margin of 2 or more"),
    ("run at margin 2", C, margins(2, 2), None),
    ("command with no --margin", C, margins(None, 1),
     "its command gives a --margin of 2 or more, and Observed shows that margin: the command gives no --margin"),
    ("margin the coverage line doesn't show", C, margins(2, 3),
     "its command gives a --margin of 2 or more, and Observed shows that margin: the command gives --margin 2"),
    ("spine hash", C, sub(r"(`spec/operation/spine\.yaml`\s+`)[0-9a-f]{40}", r"\g<1>" + "d" * 40),
     "inputs give spec/operation/spine.yaml"),
    ("spine hash beside another file's path", C,
     sub(r"(`spec/operation/spine\.yaml`)(\s+`[0-9a-f]{40}`)", r"\1, `spec/operation/chapter.md`\2"),
     "inputs give spec/operation/spine.yaml"),
    ("adapter hash", C, sub(r"(`conformance/adapter_operation\.py`\s+`)[0-9a-f]{40}", r"\g<1>" + "e" * 40),
     "inputs give conformance/adapter_operation.py"),
    ("adapter command", "conformance/adapter_operation.cmd",
     ("conformance/adapter_operation.py", "conformance/adapter_missing.py"), "names an adapter program"),
    ("defect that names a gap", E, lambda text, clone: text + "# defect, G-0795, #41\n", None),
    ("defect that names no gap", E, lambda text, clone: text + "# defect, G-NNNN, #41\n",
     "lines starting `# defect, ` names a gap: # defect, G-NNNN, #41"),
    ("indented defect that names no gap", E, lambda text, clone: text + "  # defect, #41\n",
     "lines starting `# defect, ` names a gap:   # defect, #41"),
]


def git(*args, cwd):
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()


def make_clone(tmp):
    """A clone of this repository's history, with the working tree's spec/ and conformance/, and an
    operation chapter.md version on a branch other than HEAD's, by its placeholder. HEAD gains a commit
    that deletes that file and one that restores it, so that a hash of no file is among the hashes git
    reports."""
    clone = Path(tmp) / "repo"
    git("clone", "-q", "--shared", "--no-checkout", str(Path.cwd()), str(clone), cwd=tmp)
    for f in git("ls-files", "-co", "--exclude-standard", "spec", "conformance", cwd=".").splitlines():
        (clone / f).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(f, clone / f)
    env = {**os.environ, "GIT_INDEX_FILE": str(Path(tmp) / "index")}
    run = lambda *a, text=None: subprocess.run(["git", *a], cwd=clone, env=env, input=text, capture_output=True,
                                               text=True, check=True).stdout.strip()
    blob = lambda text: run("hash-object", "-w", "--stdin", text=text)

    def commit(parents, chapter=None):
        """A commit of the first parent's files, with chapter as the operation chapter.md if given, or
        without that file if chapter is False."""
        run("read-tree", parents[0])
        if chapter is False:
            run("update-index", "--force-remove", "spec/operation/chapter.md")
        elif chapter:
            run("update-index", "--add", "--cacheinfo", f"100644,{chapter},spec/operation/chapter.md")
        return run("commit-tree", run("write-tree"), *[a for p in parents for a in ("-p", p)], "-m", "check_test")

    head = run("rev-parse", "HEAD")
    other = blob("another chapter\n")
    run("update-ref", "refs/heads/check-test-other", commit([head], other))
    run("update-ref", "HEAD", commit([commit([head], False)], run("rev-parse", f"{head}:spec/operation/chapter.md")))
    return clone, {OTHER_CHAPTER: other}


def main(vk):
    # A git hook, alias or `rebase -x` sets GIT_DIR, with which every git call here would act on the real repository.
    for name in git("rev-parse", "--local-env-vars", cwd=".").split():
        os.environ.pop(name, None)
    bad = 0
    with tempfile.TemporaryDirectory() as tmp:
        clone, chapters = make_clone(tmp)
        for name, f, edit, want in BREAKS:
            path = clone / f
            orig = path.read_text(encoding="utf-8") if path.exists() else None
            if edit is None:
                path.unlink()
            else:
                if callable(edit):
                    text = edit(orig or "", clone)
                else:
                    old, new = edit
                    assert orig.count(old) == 1, f"{name}: the text to replace occurs {orig.count(old)} times in {f}"
                    text = orig.replace(old, new)
                for placeholder, h in chapters.items():
                    text = text.replace(placeholder, h)
                path.write_text(text, encoding="utf-8")
            try:
                run = subprocess.run([sys.executable, "-B", "spec/check.py", "operation", vk], cwd=clone,
                                     capture_output=True, text=True)
            finally:
                if orig is None:
                    path.unlink()
                else:
                    path.write_text(orig, encoding="utf-8")
            fails = [line for line in run.stdout.splitlines() if line.startswith("FAIL")]
            hashed = [line for line in fails if f.endswith("spine.yaml") and f"inputs give {f}" in line]
            fails = [line for line in fails if line not in hashed]
            error = run.stderr.strip()
            if want is None:
                ok = run.returncode == len(hashed) and not fails and not error
                got = " | ".join(fails) or error or "all passed"
            else:
                if "stopped, on a record" not in want:
                    fails = [line for line in fails if "stopped, on a record" not in line]
                ended = run.returncode == 1 and not error and run.stdout.rstrip().endswith(" failed")
                ok = ended and len(fails) == 1 and want in fails[0] and "; Q" not in fails[0]
                got = " | ".join(fails) + (f", then stopped: {error.splitlines()[-1]}" if error else "")
                got = got or "no check failed"
            ok = ok and len(hashed) == f.endswith("spine.yaml")
            bad += not ok
            print(("ok   " if ok else "FAIL ") + f"{name}: {got[:300]}")
    print(f"{len(BREAKS)} breaks, {bad} not caught as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
