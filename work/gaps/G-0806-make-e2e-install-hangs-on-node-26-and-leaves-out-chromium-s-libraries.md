---
id: G-0806
title: make e2e-install hangs on Node 26 and leaves out Chromium's libraries
status: open
discovered_in: M-0369
---
## What's missing

In this repository's devcontainer, `make e2e-install` (`Makefile`) doesn't make `make e2e`
runnable, for two reasons. Both were measured on 2027-01-01 in that container (Ubuntu
24.04.3, Node 26.15.0), from `e2e/playwright` after `npm ci`, which installs Playwright
1.59.1. `$DIR` is an empty folder.

**Under Node 26 the browser install never finishes.**

```
PLAYWRIGHT_BROWSERS_PATH=$DIR timeout 45 node_modules/.bin/playwright install ffmpeg; echo "exit $?"
```

Expected: exit 0 and an `INSTALLATION_COMPLETE` file under `$DIR`. Observed: progress to
100%, then nothing until the time limit, exit 124, and no such file. `playwright install
chromium` stops the same way at its first archive, which is complete on disk. Under Node
22.24.0 the `ffmpeg` command exits 0 and writes the file.

The container's Node comes from `"version": "lts"` in `.devcontainer/devcontainer.json`, with
no `.nvmrc` to pin it; Playwright's version comes from `e2e/playwright/package-lock.json`.

**Chromium doesn't start once it is installed.** Under Node 22.24.0:

```
PLAYWRIGHT_BROWSERS_PATH=$DIR node_modules/.bin/playwright install --only-shell chromium
$DIR/chromium_headless_shell-1217/chrome-headless-shell-linux64/chrome-headless-shell --version
```

Expected: a version. Observed: the install exits 0 and names no missing library, then the
browser exits 127 with `error while loading shared libraries: libglib-2.0.so.0`. `ldd` on it
lists 20 libraries as not found. `.devcontainer/Dockerfile` doesn't install them, and neither
`.devcontainer/project/README.md` (§"Playwright tests") nor `README.md` (§"Browser tests for
the HTML render (opt-in)") says they are needed.

`.devcontainer/project/post-create.sh` runs the same install when `AIWF_DEVCONTAINER_E2E` is
`true`. Whether container creation stops there too is not measured.

## Why it matters

`make e2e` is the only check of the HTML render in a browser, and neither `make ci` nor a CI
workflow runs it. Someone who changes `internal/htmlrender/` in this container and follows the
README gets an install that hangs with no error, or a browser that won't start, so the change
goes in with the suite unrun. A render that breaks in the browser, or a fixture that aiwf's
newer rules refuse, then goes unnoticed.
