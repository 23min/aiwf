"""Connects spec/operation/spine.yaml to the aiwf on PATH, in throwaway git repositories.

It only translates: aiwf and git decide what each step does, and the adapter reports what they
did and what aiwf's readers show of it.

What aiwf must offer it:
  - `aiwf init`, `aiwf add`, `aiwf promote`, and the commit-msg and pre-push hooks `aiwf init`
    installs, exiting 0 when a step succeeds or converges and non-zero when it refuses;
  - `aiwf history <id> --format json`, whose `result.events` each give a `commit`, a SHA or a
    prefix of one;
  - `aiwf check --format json`, whose `findings` each give a `code`;
  - `aiwf status --format json`, whose `result.recent_activity` entries each give a `commit`.

The world new() starts from, built with the aiwf on PATH by the first new() of the adapter's
process, which spine conform starts once per run (chapter.md, §5): a bare repository remote.git
and a repository w with it as origin, where `aiwf init` ran with `hosts: []` and the guidance
off, holding gap
G-0001 open, epic E-0001 and milestone M-0001 under it, committed on main and pushed with
`git push -u`, then the branch side cut from main. git's identity is t@example.com, so the
person is human/t, and git reads no global or system config. Each step's commits are dated a
minute after the last, so a re-made commit's SHA is new, and runs are alike.

Events (chapter.md, §1), each starting and ending with main checked out:
  record    on side, aiwf promote G-0001 addressed --by-commit <the first commit>
  ritual    on side, a file of its own, wraps/<step>.md, committed with git commit, the
            trailers aiwf-verb: wrap-milestone, aiwf-entity: M-0001 and aiwf-actor: human/t
  pick      a commit of a file of its own, notes/<step>.txt, on main, then
            git cherry-pick --empty=drop main..side when side holds a commit main's history lacks
  merge     on main, git merge --no-edit side
  rebase    on side, git rebase main
  recommit  the newest record in side's history checked out and re-made with
            git commit --amend --no-edit, and git rebase --onto <it> <the record> side; where
            side's history holds no record, nothing
  push      on main, git push origin main
record, ritual and push say "ok" when the command aiwf decides by, the verb or the git command
its hooks run on, exits 0, and "rejected" otherwise. Any other command that fails raises, and
conform reports the step as crashed.

The operation is what the first record or ritual to make a commit records. Today's aiwf writes
no identity, so its records are the commits that carry its aiwf-verb and aiwf-entity and its
first record's author date, which a cherry-pick, a rebase and an amend keep.

observe() counts the records in main's history, in main..side and in the remote's main
(origin/main), and names the state those counts make (chapter.md, §1), when aiwf's readers on
main show what that state shows (chapter.md, rules 16 to 20): `aiwf history` of the operation's
entity lists none of its records in none and aside and one otherwise, `aiwf check` gives an
operation-recorded-twice finding naming one of its records in repeated and in no other state, and
`aiwf status`'s recent activity lists at most one. Otherwise it names the state and what each
reader showed, such as "repeated; history lists it 2 times, check does not warn, status lists it
2 times", which no spine state matches, so conform reports it.

OPERATION_RUNS names the folder the repositories go in, a new temporary folder when it is unset.
Building the world replaces template/ there, and each new() deletes every run-* folder there.
"""
import json
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

RUNS = Path(os.environ.get("OPERATION_RUNS") or tempfile.mkdtemp(prefix="operation-conform-"))
TEMPLATE = RUNS / "template"
START = 1767225600  # 2026-01-01T00:00:00Z
GAP_BODY = "## What's missing\n\nA defect.\n\n## Why it matters\n\nIt matters.\n"
_runs = [0]


def _env():
    RUNS.mkdir(parents=True, exist_ok=True)
    empty = RUNS / "gitconfig"
    empty.touch()
    # A git hook, alias or `rebase -x` sets GIT_DIR, with which git and aiwf would act on the repository it names.
    local = subprocess.run(["git", "rev-parse", "--local-env-vars"], capture_output=True, text=True, check=True).stdout.split()
    env = {k: v for k, v in os.environ.items() if k not in local}
    env.update(GIT_CONFIG_GLOBAL=str(empty), GIT_CONFIG_NOSYSTEM="1")
    return env


ENV = _env()


def run(h, cwd, *args):
    date = f"@{START + 60 * h['t']} +0000"
    env = dict(ENV, GIT_AUTHOR_DATE=date, GIT_COMMITTER_DATE=date)
    return subprocess.run(args, cwd=cwd, capture_output=True, text=True, env=env)


def must(h, cwd, *args):
    p = run(h, cwd, *args)
    if p.returncode != 0:
        raise RuntimeError(f"{' '.join(args)} exited {p.returncode}: {(p.stderr or p.stdout).strip()}")
    return p


def tick(h):
    h["t"] += 1


def build_template():
    if TEMPLATE.exists():
        shutil.rmtree(TEMPLATE)
    TEMPLATE.mkdir(parents=True)
    h = {"t": 0}
    must(h, TEMPLATE, "git", "init", "-q", "--bare", "-b", "main", "remote.git")
    w = TEMPLATE / "w"
    must(h, TEMPLATE, "git", "init", "-q", "-b", "main", "w")
    must(h, w, "git", "config", "user.email", "t@example.com")
    must(h, w, "git", "config", "user.name", "t")
    (w / "aiwf.yaml").write_text("hosts: []\nguidance:\n  enabled: false\n")
    must(h, w, "aiwf", "init")
    must(h, w, "git", "add", "-A")
    must(h, w, "git", "commit", "-qm", "chore: adopt aiwf")
    (TEMPLATE / "gap.md").write_text(GAP_BODY)
    for args in (("gap", "--title", "First gap", "--body-file", "../gap.md"),
                 ("epic", "--title", "First epic"),
                 ("milestone", "--epic", "E-0001", "--tdd", "none", "--title", "First milestone")):
        tick(h)
        must(h, w, "aiwf", "add", *args)
    must(h, w, "git", "remote", "add", "origin", "../remote.git")
    must(h, w, "git", "push", "-q", "-u", "origin", "main")
    must(h, w, "git", "branch", "side")
    return h["t"]


def new():
    if _runs[0] == 0:
        _runs.append(build_template())
    for old in RUNS.glob("run-*"):
        shutil.rmtree(old)
    _runs[0] += 1
    r = RUNS / f"run-{_runs[0]}"
    shutil.copytree(TEMPLATE, r, symlinks=True)
    h = {"w": r / "w", "t": _runs[1], "op": None}
    h["root"] = must(h, h["w"], "git", "rev-list", "--max-parents=0", "main").stdout.split()[0]
    return h


def git(h, *args):
    return must(h, h["w"], "git", *args)


def on_side(h, *args):
    git(h, "checkout", "-q", "side")
    try:
        return run(h, h["w"], *args)
    finally:
        git(h, "checkout", "-q", "main")


FIELDS = "%H%x1f%at%x1f%(trailers:key=aiwf-verb,valueonly,separator=%x2C)%x1f" \
         "%(trailers:key=aiwf-entity,valueonly,separator=%x2C)"


def commits(h, rev):
    rows = git(h, "log", f"--format={FIELDS}", rev, "--").stdout.splitlines()
    return [r.split("\x1f") for r in rows]


def records(h, rev):
    if h["op"] is None:
        return []
    return [c[0] for c in commits(h, rev) if tuple(c[1:]) == h["op"]]


def note_operation(h, verb, entity):
    if h["op"] is None:
        sha, at, v, e = commits(h, "side")[0]
        if (v, e) == (verb, entity):
            h["op"] = (at, verb, entity)


def apply(h, event, env):
    tick(h)
    w = h["w"]
    if event == "record":
        ok = on_side(h, "aiwf", "promote", "G-0001", "addressed", "--by-commit", h["root"]).returncode == 0
        if ok:
            note_operation(h, "promote", "G-0001")
    elif event == "ritual":
        git(h, "checkout", "-q", "side")
        try:
            (w / "wraps").mkdir(exist_ok=True)
            (w / "wraps" / f"{h['t']}.md").write_text(f"Wrapped at step {h['t']}.\n")
            git(h, "add", "wraps")
            ok = run(h, w, "git", "commit", "-qm", "chore(milestone): wrap M-0001 — First milestone",
                     "--trailer", "aiwf-verb: wrap-milestone", "--trailer", "aiwf-entity: M-0001",
                     "--trailer", "aiwf-actor: human/t").returncode == 0
        finally:
            git(h, "checkout", "-q", "main")
        if ok:
            note_operation(h, "wrap-milestone", "M-0001")
    elif event == "pick":
        (w / "notes").mkdir(exist_ok=True)
        (w / "notes" / f"{h['t']}.txt").write_text(f"main moves at step {h['t']}\n")
        git(h, "add", "notes")
        git(h, "commit", "-qm", "chore: main moves")
        if git(h, "rev-list", "main..side").stdout.strip():
            git(h, "cherry-pick", "--empty=drop", "main..side")
        ok = True
    elif event == "merge":
        git(h, "merge", "-q", "--no-edit", "side")
        ok = True
    elif event == "rebase":
        git(h, "checkout", "-q", "side")
        try:
            git(h, "rebase", "-q", "main")
        finally:
            git(h, "checkout", "-q", "main")
        ok = True
    elif event == "recommit":
        found = records(h, "side")
        if found:
            git(h, "checkout", "-q", "--detach", found[0])
            try:
                git(h, "commit", "-q", "--amend", "--no-edit")
                made = git(h, "rev-parse", "HEAD").stdout.strip()
                git(h, "rebase", "-q", "--onto", made, found[0], "side")
            finally:
                git(h, "checkout", "-q", "main")
        ok = True
    elif event == "push":
        ok = run(h, w, "git", "push", "-q", "origin", "main").returncode == 0
    return "ok" if ok else "rejected"


def aiwf_json(h, *args):
    p = run(h, h["w"], "aiwf", *args, "--format", "json")
    try:
        return json.loads(p.stdout)
    except json.JSONDecodeError:
        raise RuntimeError(f"aiwf {' '.join(args)} exited {p.returncode}: {(p.stderr or p.stdout).strip()}")


def listed(shas, rows):
    return sum(1 for r in rows if any(s.startswith(r.get("commit") or "-") for s in shas))


def observe(h):
    main, side, remote = (len(records(h, rev)) for rev in ("main", "main..side", "origin/main"))
    if main == 0:
        state = "aside" if side else "none"
    elif main == 1:
        state = "copied" if side else "once"
    else:
        state = "settled" if remote >= 2 else "repeated"
    if h["op"] is None:
        return state
    shas = records(h, "--all")
    entity = h["op"][2]
    history = listed(shas, aiwf_json(h, "history", entity)["result"]["events"])
    warns = any(f.get("code") == "operation-recorded-twice" and any(s[:7] in json.dumps(f) for s in shas)
                for f in aiwf_json(h, "check")["findings"])
    status = listed(shas, aiwf_json(h, "status")["result"]["recent_activity"])
    if history == (0 if state in ("none", "aside") else 1) and warns == (state == "repeated") and status <= 1:
        return state
    return (f"{state}; history lists it {history} times, check {'warns' if warns else 'does not warn'}, "
            f"status lists it {status} times")
