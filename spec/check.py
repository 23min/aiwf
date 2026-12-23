"""Checks a machine's records under spec/<machine>/ against the forms verifier-kit v0.5.0's
docs/reference/records.md gives them, where that page says a program can check them.

Run from the repository root, with the verifier-kit checkout spec/README.md names:

    python3 spec/check.py <machine> "$VK"

It prints one line per check, with the reason a failing check gives, and exits 1 when any fails.
./verify checks the rest records.md leaves to a program: that the spine is sound, the drawing,
and conform.expected against a conform run.

  readings   Each reading's header, its first comment lines read as one line, has the form
             records.md gives, with the letter its file's name has and a date that exists.
             Reading C, a third reading beside the two records.md names, is held to the same
             form. Readings A and B are there, and the readings are by different models. Each
             header's chapter.md and readings/prompt.md hashes are of a version of that file
             in the history of this repository's HEAD, and its spine-format.md hash is of a
             version of docs/reference/spine-format.md in the history of the verifier-kit
             checkout's HEAD.
  spine      spine.yaml's header has the form records.md gives, and the place it cites for the
             owner's answers is a file under spec/<machine>/ that exists, where records.md also
             allows an issue or a commit.
  decisions  audit/decisions.md's level-2 headings are each `Q<n>. <title>`, each number once.
             Each section, below its heading, is bullets that each start with a bold label,
             with lines indented under them, and has the six fields, each once, the date as
             YYYY-MM-DD. Each case names a state and an event of the spine, with the outcome
             the spine's rule gives it and no variable or output, which these spines don't
             have, and each state line names a state. Cases and sources are `none` or a nested
             list, and each source made wrong ends in its claim's reference in parentheses, a
             colon, and what happens to it. Each claim id cited is a row of docs.md or
             history.md, and each row of theirs is settled by some answer. Each (state, event)
             pair the Not covered section of docs.md or history.md lists on a line starting
             "- ", as "`state`, `event`", with or without the backticks, or before the line's
             first colon as "`state` / `event`, `event`" or "`state` / any event", is named as
             "`state, event`" in some answer's claims settled, and at least one pair is listed.
             The names are those docs.md declares, as "states are `a`, … and `z`" and "events
             are …", or else the spine's. records.md has no Not covered section: this is E-0100's
             rule that every case an audit leaves uncovered has an answer.
  conform    conform.md's one level-2 section is `The run`, which is bullets that each start
             with a bold label, with lines indented under them, and are the eight fields, each
             once, in records.md's order, which records.md does not require, the date as
             YYYY-MM-DD, with the git hash-object of spine.yaml and of the adapter's program, as
             they are in the working tree, among the inputs. Its command gives `--margin <n>`, n 2
             or more, and Observed has `margin <n>`, as conform's coverage line gives it; and each
             line of conform.expected that starts `# defect, ` names a gap, `G-` and its number,
             where records.md allows any tracker item. records.md asks neither: these are E-0100's
             rules that each machine has a recorded run at margin 2 or more and that each defect
             is filed as a gap.

A reading that is not a file of UTF-8 text, or a decisions.md, conform.md or conform.expected that
is missing or is not one, fails the check that reads it, with the reason; a docs.md, history.md or
adapter command that is missing or is not one fails the check that uses what it holds; and a
spine.yaml that is missing or is not one stops check.py, as below. A path a record names that
cannot be a file's name is no file.

The spine is read as these spines are written: each state on a line of its own as
`name: {kind: policy}` or `name: {kind: fact}`, and each rule a flow mapping of from, event and
one of to, stay, ignore or reject. Anything else, variables and outputs among it, stops the check
with an error.
"""
import datetime
import os
import re
import subprocess
import sys
from pathlib import Path

READING = re.compile(
    r"^Reading ([ABC]) of the .+ chapter, by ([^,]+), (\d{4}-\d{2}-\d{2})\. Made from \(git hash-object\): "
    r"chapter\.md ([0-9a-f]{40}), readings/prompt\.md ([0-9a-f]{40}), "
    r"docs/reference/spine-format\.md ([0-9a-f]{40})\.")
SPINE = re.compile(
    r"^The lifecycle of .+ [Ff]rom readings/ and the owner's answers in "
    r"(#\d+|https?://\S+|[0-9a-f]{7,40}\b|spec/\S+).* Ratified by the reviewed merge of this file\.$")
FIELDS = ("Date", "Answer", "Cases", "Reason", "Sources this makes wrong", "Claims settled")
RUN = ("Date", "verifier-kit", "The code", "Environment", "Inputs", "Command", "Expected", "Observed")
OUTCOME = re.compile(r"(?:to ([a-z_]+)|stay|ignore|reject)(, sends \[[^\]]*\])?")
SOURCE = re.compile(r"\(([^()]*)\): (corrected by |stays, |conform shows it)")
failures = []


def report(ok, what, detail=""):
    print(("ok: " if ok else "FAIL: ") + what + ("" if ok or not detail else f": {detail}"))
    if not ok:
        failures.append(what)


def read(path):
    """A file's text, or None and why when it is not a file of UTF-8 text."""
    try:
        return path.read_text(encoding="utf-8"), ""
    except (OSError, UnicodeDecodeError) as e:
        return None, str(e)


def header(text):
    """A file's first comment lines, read as one line of text."""
    words = []
    for line in text.split("\n"):
        if not line.startswith("#"):
            break
        words += line[1:].split()
    return " ".join(words)


def blobs(path, *git):
    """The hash of every version of a file in the history of a repository's HEAD, a version a merge
    made and one on a branch a merge left out among them, each merge compared with each parent
    whatever git's log.diffMerges sets."""
    out = subprocess.run(["git", *git, "log", "HEAD", "--diff-merges=separate", "--raw", "--no-abbrev", "--format=",
                          "--", path], capture_output=True, text=True, check=True).stdout
    return {h for line in out.splitlines() for h in line.split()[3:4] if not set(h) <= {"0"}}


def spine(path):
    """A spine's states and rules, a rule as (kind, target) by (state, event)."""
    text = read(path)[0] or ""
    block = re.search(r"(?ms)^states:\n(.*?)^\S", text)
    lines = (block[1] if block else "").splitlines()
    found = [(line, re.fullmatch(r"  ([a-z_]+): +\{kind: (?:policy|fact)\}", line)) for line in lines]
    states = [m[1] for _, m in found if m]
    odd = [line.strip() for line, m in found if not m]
    rules = {}
    for line in text.split("\nrules:\n", 1)[-1].splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        m = re.fullmatch(r"- \{from: ([a-z_]+), event: ([a-z_]+), (to: ([a-z_]+)|(stay|ignore|reject): true)\}", line)
        if not m:
            odd.append(line)
            continue
        rules[m[1], m[2]] = ("to", m[4]) if m[4] else (m[5], None)
    if not states or odd or re.search(r"(?m)^vars:", text):
        sys.exit(f"{path}: check.py reads only the spine form its header names; it cannot read {odd or 'it'}")
    return states, rules


def bullets(text, indent=""):
    """The bullets of a list at an indent: each bullet's text, its continuation lines joined to it."""
    out = []
    for line in text.splitlines():
        if line.startswith(indent + "- "):
            out.append(line[len(indent) + 2:])
        elif out and line.startswith(indent + "  "):
            if out[-1] is not None:  # an indented line under a line that is no bullet stays part of it
                out[-1] += "\n" + line
        elif line.strip():
            out.append(None)  # a line in the list that is no bullet of it
    return out


def fields(text):
    """A section's bullets that start with a bold label, by label without the colon or comma that
    ends it inside the bold; its other lines; and the labels given more than once."""
    found, odd, twice = {}, [], []
    for b in bullets(text):
        m = re.match(r"\*\*([^*]+?)[:,]?\*\*(.*)", b or "", re.S)
        if m and m[1] in found:
            twice.append(m[1])
        elif m:
            found[m[1]] = m[2]
        else:
            odd.append(b)
    return found, odd, twice


def nested(value):
    """A field that is `none` or a nested list: its items, each one line, or None when it is neither."""
    first, _, rest = value.partition("\n")
    if first.strip() == "none" and not rest.strip():
        return []
    items = bullets(rest, "  ")
    if first.strip() or not items or None in items:
        return None
    return [" ".join(i.split()) for i in items]


def ids(text):
    """The claim ids a text names, a range such as C1–C3 as each id in it, and one of more than a
    thousand ids, longer than any claim table, as its two ends."""
    out = set()
    for m in re.finditer(r"\b([CH])(\d+)(?:\s*–\s*\1(\d+))?\b", text):
        a, b = int(m[2]), int(m[3] or m[2])
        out.update(f"{m[1]}{n}" for n in (range(a, b + 1) if b - a < 1000 else (a, b)))
    return out


def is_date(value):
    try:
        datetime.date.fromisoformat(value.strip()[:10])
        return re.match(r"\d{4}-\d{2}-\d{2}\b", value.strip()) is not None
    except ValueError:
        return False


def check_readings(root, vk):
    paths = sorted((root / "readings").glob("reading-*.yaml"))
    chapters, prompts = blobs(str(root / "chapter.md")), blobs(str(root / "readings" / "prompt.md"))
    formats = blobs("docs/reference/spine-format.md", "-C", str(vk))
    models = {}
    for p in paths:
        text, why = read(p)
        m = READING.match(header(text or ""))
        letter = p.stem.removeprefix("reading-").upper()
        report(m is not None and m[1] == letter and is_date(m[3]),
               f"readings: {p.name}'s header has the form, as reading {letter}", why)
        if not m:
            continue
        models[p.name] = m[2]
        report(m[4] in chapters, f"readings: {p.name} cites a version of chapter.md in this repository's history")
        report(m[5] in prompts, f"readings: {p.name} cites a version of readings/prompt.md in this repository's history")
        report(m[6] in formats, f"readings: {p.name} cites a version of spine-format.md in verifier-kit's history")
    missing = [f"no {n}" for n in ("reading-a.yaml", "reading-b.yaml") if n not in {p.name for p in paths}]
    report(not missing and len(set(models.values())) == len(models),
           f"readings: reading-a.yaml and reading-b.yaml are there, and the {len(models)} readings whose "
           f"header has the form are by different models, of {len(paths)} readings",
           ", ".join(missing + list(models.values())))


def check_spine(root):
    m = SPINE.match(header(read(root / "spine.yaml")[0] or ""))
    report(m is not None, "spine: spine.yaml's header has the form")
    if m:
        where = m[1].rstrip(":")
        report(where.startswith(f"{root}/") and os.path.isfile(where),
               f"spine: the answers it cites, {where}, are a file under {root}/")


def check_decisions(root, states, rules):
    text, why = read(root / "audit" / "decisions.md")
    report(text is not None, "decisions: audit/decisions.md is there, as UTF-8 text", why)
    if text is None:
        return
    sections = re.split(r"(?m)^## ", text)[1:]
    numbers = [m[1] if (m := re.match(r"Q(\d+)\. \S", s)) else None for s in sections]
    report(sections and None not in numbers and len(set(numbers)) == len(numbers),
           f"decisions: each of {len(sections)} level-2 headings is Q<n>. <title>, each number once",
           ", ".join(s.split("\n", 1)[0] for s, n in zip(sections, numbers) if n is None))
    problems, settled, cited, claimed = [], set(), set(), ""
    for s, n in zip(sections, numbers):
        q = f"Q{n}"
        found, odd, twice = fields(s.partition("\n")[2])
        problems += [f"{q} has no {f}" for f in FIELDS if f not in found]
        problems += [f"{q} has a line with no bold label" for _ in odd]
        problems += [f"{q} gives {f} twice" for f in twice if f in FIELDS]
        if "Date" in found and not is_date(found["Date"]):
            problems.append(f"{q}'s date is not YYYY-MM-DD")
        cases = nested(found.get("Cases", "none"))
        if cases is None:
            problems.append(f"{q}'s cases are neither none nor a nested list")
        for c in cases or []:
            if m := re.fullmatch(r"([a-z_]+)/([a-z_]+)( [a-z_]+=\S+)*: (.+)", c):
                outcome = OUTCOME.fullmatch(m[4])
                want = ("to", outcome[1]) if outcome and outcome[1] else (m[4], None)
                if m[3]:
                    problems.append(f"{q}: {c}: the spine has no variables")
                elif outcome and outcome[2]:
                    problems.append(f"{q}: {c}: the spine has no outputs")
                elif rules.get((m[1], m[2])) != want:
                    problems.append(f"{q}: {c}: the spine decides {m[1]}/{m[2]} as {rules.get((m[1], m[2]))}")
            elif not (m := re.fullmatch(r"([a-z_]+): .*", c)) or m[1] not in states:
                problems.append(f"{q}: {c}: names no case or state of the spine")
        sources = nested(found.get("Sources this makes wrong", "none"))
        if sources is None:
            problems.append(f"{q}'s sources are neither none nor a nested list")
        for src in sources or []:
            m = SOURCE.search(src)
            if not m or not (ids(m[1]) or "§" in m[1]):
                problems.append(f"{q}: a source made wrong without its claim and what happens to it: {src}")
            else:
                cited |= ids(m[1])
        settled |= ids(found.get("Claims settled", ""))
        claimed += found.get("Claims settled", "")
    report(not problems, "decisions: each answer has the six fields, in their forms, and its cases are the spine's",
           "; ".join(problems))
    rows = set()
    for name, kind in (("docs.md", "C"), ("history.md", "H")):
        rows |= set(re.findall(rf"(?m)^\| ({kind}\d+) \|", read(root / "audit" / name)[0] or ""))
    order = lambda i: (i[0], int(i[1:]))
    report(not (settled | cited) - rows, "decisions: each claim id cited is a row of docs.md or history.md",
           ", ".join(sorted((settled | cited) - rows, key=order)))
    report(rows and not rows - settled, f"decisions: each of {len(rows)} claims is settled by an answer",
           ", ".join(sorted(rows - settled, key=order)))
    docs = read(root / "audit" / "docs.md")[0] or ""
    named = {k: re.findall(r"`(\w+)`", m[1]) if (m := re.search(rf"{k} are ((?:`\w+`(?:, | and )?)+)", docs)) else v
             for k, v in (("states", states), ("events", sorted({e for _, e in rules})))}
    pair = re.compile(rf"`?({'|'.join(named['states'])})`?, `?({'|'.join(named['events'])})`?")
    slash = re.compile(rf"- `({'|'.join(named['states'])})` / ([^:]*)")
    listed = set()
    for name in ("docs.md", "history.md"):
        section = re.search(r"(?ms)^## \d+\. Not covered\n(.*?)(?=^## |\Z)", read(root / "audit" / name)[0] or "")
        for line in (section[1] if section else "").splitlines():
            if line.startswith("- "):
                listed |= {m.groups() for m in pair.finditer(line)}
                if m := slash.match(line):
                    events = named["events"] if m[2].strip() == "any event" else re.findall(r"`(\w+)`", m[2])
                    listed |= {(m[1], e) for e in events if e in named["events"]}
    unnamed = sorted(f"{s}, {e}" for s, e in listed if f"`{s}, {e}`" not in claimed)
    report(listed and not unnamed, f"decisions: each of {len(listed)} pairs the audit lists as not covered is "
           "named in an answer's claims settled", "; ".join(unnamed))


def check_conform(root, machine):
    text, why = read(root / "conform.md")
    report(text is not None, "conform: conform.md is there, as UTF-8 text", why)
    if text is None:
        return
    sections = re.split(r"(?m)^## ", text)[1:]
    report([s.split("\n", 1)[0].strip() for s in sections] == ["The run"], "conform: its one section is The run")
    if not sections:
        return
    found, odd, twice = fields(sections[0].partition("\n")[2])
    labels = [next((r for r in RUN if f == r or f.startswith(r + " ")), f) for f in found]
    value = lambda label: next((v for f, v in found.items() if f.startswith(label)), "")
    report(labels == list(RUN) and not odd and not twice, "conform: The run's bullets are the eight fields",
           f"{list(found)}" + (", and a line with no bold label" if odd else "")
           + "".join(f", and {f} given twice" for f in twice))
    report(is_date(found.get("Date", "")), "conform: its date is YYYY-MM-DD")
    given = re.search(r"--margin (\d+)", value("Command"))
    report(given is not None and int(given[1]) >= 2 and f"margin {given[1]}" in value("Observed"),
           "conform: its command gives a --margin of 2 or more, and Observed shows that margin",
           f"the command gives {given[0] if given else 'no --margin'}")
    inputs = value("Inputs")
    cmd = Path(f"conformance/adapter_{machine}.cmd")
    program = [t for t in (read(cmd)[0] or "").split() if os.path.isfile(t)]
    for path in [root / "spine.yaml", *map(Path, program)]:
        h = subprocess.run(["git", "hash-object", str(path)], capture_output=True, text=True, check=True).stdout.strip()
        report(f"`{path}` `{h}`" in " ".join(inputs.split()), f"conform: its inputs give {path} as it is in the working tree")
    report(bool(program), f"conform: {cmd} names an adapter program in this repository")


def check_expected(root):
    text, why = read(root / "conform.expected")
    defects = [line for line in (text or "").splitlines() if line.startswith("# defect, ")]
    bare = [d for d in defects if not re.search(r"G-\d", d)]
    report(text is not None and not bare, f"conform: conform.expected is there, as UTF-8 text, and each of its "
           f"{len(defects)} lines starting `# defect, ` names a gap", why or "; ".join(bare))


def main(machine, vk):
    root, vk = Path("spec") / machine, Path(vk)
    states, rules = spine(root / "spine.yaml")
    check_readings(root, vk)
    check_spine(root)
    check_decisions(root, states, rules)
    check_conform(root, machine)
    check_expected(root)
    print(f"{len(failures)} failed" if failures else "all passed")
    return 1 if failures else 0


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    sys.exit(main(*sys.argv[1:]))
