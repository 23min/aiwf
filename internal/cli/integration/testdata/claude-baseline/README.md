# Claude artifact compatibility baseline

These inventories pin the complete regular-file output exercised by
`TestClaudeArtifacts_MatchBaseline`: project adapters and manifests, root
instructions, configuration, Git hooks, user settings, and optional statusline.
Each line records an octal permission mode, SHA-256 of the complete file bytes,
and a relative path. `user/` identifies the isolated fixture HOME; `git-hooks/`
identifies the repository's shared hook directory. Lines are sorted lexically.

Six scenarios cover undecided, explicitly enabled, and declined lifecycle hooks;
stored hook consent with agent tiers and guidance opt-out; and statusline
installation with and without settings-wiring consent. The test names, seed
files, configuration, and flags define each input. Personal skills, agents,
templates, settings, Git ignore entries, and root instructions are included so
the comparison also detects damage to user content.

The same inventory must match initial setup, update, and an aiwf-created Git
worktree. Only the user-owned project files are explicitly added to Git before
worktree creation; aiwf must regenerate its ignored artifacts there. User-scope
artifacts and Git hooks are shared by those checkouts.

`.claude/health.aiwf.json` is excluded: its timestamp and diagnostic messages
depend on runtime state and installed tools. No adapter bytes are normalized.
The CLI is stamped `v0.36.0` at build time to make generated version fields
deterministic and exercise tagged-version statusline consent.

## Provenance and maintenance

Captured from the production sources at commit
`488d09bfd44d2ee100f8abd45aa62872925868ad`, before renderer implementation,
using a separate filesystem capture with Node's SHA-256 and file-stat APIs.
The binary was built with:

```sh
go build -ldflags='-X github.com/23min/aiwf/internal/version.Stamp=v0.36.0' -o /tmp/claude-baseline/aiwf ./cmd/aiwf
```

To reproduce a baseline, build that revision in a disposable checkout, apply
the inputs in `TestClaudeArtifacts_MatchBaseline` to isolated consumer repos,
and inventory the files with the format above. The test does not regenerate
expected output and does not derive expectations from current embedded sources.
Review any intentional baseline replacement alongside the output change it
accepts; do not regenerate fixtures just to make a failed compatibility check
pass.

## Approved frontmatter exceptions

M-0340 permits two output changes to satisfy AC-3's valid-frontmatter contract:
the descriptions in `aiwf-area/SKILL.md` and `wf-codebase-health/SKILL.md` use
YAML folded block scalars (`description: >-` followed by the original text,
indented two spaces). Their original unquoted colon-space sequences are invalid
YAML. Description text, body bytes, paths, and modes are unchanged.

Each inventory includes these two corrected hashes. They were computed
independently of the renderer: read each source from the capture revision above,
replace only its single-line description with that block-scalar form, and hash
the resulting complete bytes with Node's SHA-256 API. Replace only the matching
two inventory lines and sort again; all other records remain the captured
baseline. Do not normalize the generated files during comparison.

| Skill | Original SHA-256 | Corrected SHA-256 |
| --- | --- | --- |
| `aiwf-area` | `512a8a10734fb6128c80aceec612a03b6d9f8764e96330ffbf735d3863231054` | `d6b141d62c26926e02f66ae841a0fedd581811b0de723538e32e88ab06043d0f` |
| `wf-codebase-health` | `c3a88b2ef4cac7f2716bb1a5997e0ddb6fe5849f6b358d575e1e1f18e47807c3` | `59ed01ac5e0dfef0d9736500319c749aa448a1ae0a045da8f36727ebc48c0b5d` |

## Codex guidance configuration exception

M-0341 adds `guidance.wire_agentsmd` to the shared config schema. The generated
config example changes only the `guidance` comment to describe both instruction
files and adds the commented `wire_agentsmd: true` field with its description.
Newly scaffolded `aiwf.yaml` files include the same two comment changes. Existing
consumer config, Claude adapters, instructions, settings, hooks, paths and modes
remain unchanged.

The six inventories change only `aiwf.example.yaml` and, in the four scenarios
that scaffold config, `aiwf.yaml`. Expectations were derived independently of the
new schema generator: capture those files using the pre-change `c2e1bf6ec` binary,
verify their hashes against the historical inventory, apply only the two textual
comment edits above, and compute SHA-256 of the complete result. The enabled-hook
scenario includes its existing hook-consent mapping. All other inventory records
remain frozen; sort the records after substituting these hashes.

| Config artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf.example.yaml` | `5bf701304f5b83410eee6ad1c28e4bd771bb9d762e5aab817fece1f11b78657a` | `046f0df0cf0390a3fabf39a15006172732caeba47eb7ae964dddc8d4ec8a3619` |
| Scaffolded `aiwf.yaml` | `57a8cd51e36dcd55d39be610d80c393cd77dfdc2bf32b956d71daae49b72c33b` | `73748c6a5091a363cbabb8d05b93e902cab9e2299adb889301d917b38e73e00c` |
| Scaffolded `aiwf.yaml` with hook consent | `d32092a6a30030d7c0801050657463e986e45f294c2a0d44a73b34d7a8a7f62e` | `c9f7f10ac9af60a447fe926a48ff5079c87acaf77da42f6d1ca602e2f65670a7` |

## Artifact recovery ignore exception

M-0341 adds temporary recovery receipts to the shared artifact writer. Successful
materialization removes them. The only inventory change is `.gitignore`: add
`.claude/skills/.aiwf-pending`, `.claude/agents/.aiwf-pending`, and
`.claude/templates/.aiwf-pending`, each immediately after its family's existing
`.aiwf-owned` entry. Generated Claude skills, agents, templates, manifests,
provenance, instructions, settings, hooks and their modes remain frozen.

The expected hash was derived independently of the new writer: capture
`.gitignore` with the pre-change `a195023ca` binary in a fresh consumer seeded
with `user-cache/` plus a newline, verify its historical SHA-256, insert only the
three lines above, and hash the complete bytes using Node's SHA-256 API. Replace
only the `.gitignore` record in all six inventories and sort them again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `.gitignore` | `1154158ecbaa05116b8e8b5ff9b3f3f9d0a1ade84bbd4c5bba68d51ef4198457` | `8d01c4e9083f5ad84582127a76e688b0eed4b2dd674a8f8b3a30f0f1bff0e210` |

## Host selection configuration exception

M-0342 documents automatic detection, explicit host selection and the empty-list
override in the generated `hosts` comment. Only that comment changes in
`aiwf.example.yaml` and in newly scaffolded `aiwf.yaml`; existing consumer
configuration and all Claude artifact bytes remain frozen.

Expectations were derived from a `v0.36.0`-stamped binary built from production
sources at `a6e54b8e3`. Capture the undecided and enabled-hook configurations,
verify their complete hashes against the existing inventories, replace the
single host-description comment with the new description, and hash the result.
This textual transformation is independent of the changed schema generator.
Substitute only these records in the six inventories and sort them again; do
not recapture output from the new implementation.

| Config artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf.example.yaml` | `046f0df0cf0390a3fabf39a15006172732caeba47eb7ae964dddc8d4ec8a3619` | `6977f2ad7ff8191f8e32ee351119bfb303fae2fdc49f4c9a8136100c72ece789` |
| Scaffolded `aiwf.yaml` | `73748c6a5091a363cbabb8d05b93e902cab9e2299adb889301d917b38e73e00c` | `855415b8a161438817c332e8b07535f2fe29779140268f35a429bbf576c9c5ed` |
| Scaffolded `aiwf.yaml` with hook consent | `c9f7f10ac9af60a447fe926a48ff5079c87acaf77da42f6d1ca602e2f65670a7` | `daea2561b4f7955b6d676b0ded324e6d915fe7495c8438b23c2c3b0c814ef4b9` |

## Shared worktree instruction correction

The E-0093 worktree-guidance clarification intentionally changes only
`.claude/skills/aiwf-worktree/SKILL.md` in the six Claude inventories. It
qualifies ignored-artifact availability and selected-host setup, distinguishes
shell entry from assistant session entry, and guards shell composition against
creation failure. Claude-specific entry fragments remain unchanged; Codex's
managed-worktree boundary and session-loading instructions stay in its own
fragment.

Compute the expected bytes independently of the renderer by substituting the
shared skill's sole `host_label` token with `Claude Code`, then hash the complete
file. Verify the old source hash against each inventory before replacing only
that skill's record. All other paths, modes and hashes remain frozen.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-worktree/SKILL.md` | `57c31fce28de1b12753c9f026eea3eedd503f131c1e3bab6c0be82cb666dd58f` | `194891ebbedce46737533f303c2f22f989b0d4acfa035090afce6ff9f2602aa1` |

## Patch review instruction exception

G-0694 changes `wf-patch` review dispatch and mutation-harness instructions.
Each inventory replaces only `.claude/skills/wf-patch/SKILL.md` and is sorted
again. The expected hash was derived by verifying the pre-change Claude adapter
against the stored hash, applying only the reviewed step 6 edit to those bytes,
and hashing the result. All other records remain unchanged.

## External guidance configuration exception

M-0346 AC-1 adds the commented `enabled`, `source`, `packs`, and `ignored`
settings and changes the `guidance` block description. The inventories accept
those configuration-comment changes only; adapter and host instruction records
remain pinned.

Provenance: in the Linux development container on 2026-09-21, isolated `init
--no-prompt` runs with the pre-change preflight binary reproduced the existing
configuration hashes, both with and without `--enable-hook
worktree-rituals-check.sh`. Replacing only the guidance description and inserting
the four commented fields in those captured files produced the expected hashes.
The candidate binary's files matched that independent text transformation.
Only matching `aiwf.example.yaml` and scaffolded `aiwf.yaml` inventory records
were replaced, and the inventories were sorted again.

## Milestone cut-gate exception

M-0356 gives the milestone-planning ritual a sizing arm that drops a candidate no
success criterion requires, and a gate that names the cuts before any id is
allocated. The six inventories change only
`.claude/skills/aiwfx-plan-milestones/SKILL.md`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-09-26 by the same
subtraction used above — materialize with a `v0.36.0`-stamped candidate binary into
an identically seeded consumer, restore the sizing bullet's prior form and remove
the gate paragraph from the captured bytes, and confirm the result reproduces the
frozen hash. Only that skill's record was replaced, and the inventories were sorted
again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-plan-milestones/SKILL.md` | `3502fc53efdbf327648ecef3e22f5f60a8d468fcd1bbc1856935d70c39745636` | `f66250263707e1b1c34863394b42d5e0ef962750ff74ee0b2ab5ae3399523ab2` |

## Subtraction skill exception

M-0357 adds the `wf-trim` skill. The six inventories gain its
`.claude/skills/wf-trim/SKILL.md` record and change the
`.claude/skills/.aiwf-owned` record; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-09-27 without the
renderer. The skill record hashes the embedded source bytes, which the adapter
copies unchanged (the `wf-rethink` source reproduces its frozen record). The
ownership record hashes the frozen list — confirmed to reproduce the original hash
— with the line `wf-trim` inserted in sorted position. Both match what a
`v0.36.0`-stamped candidate binary materializes into an identically seeded
consumer. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `.aiwf-owned` (skills) | `a64f3998ec5327666fc5ff356e366f27fca590c0fd4fed0b04a73a35918959f0` | `b564d2dda60a5db43898ccac1a7b40fd3d7aa77a60a5babbb8b677a1866e7e14` |
| `wf-trim/SKILL.md` | — | `50365ea0a925f6dd46e811d1ad1aa8beff5145d30fd6c9b7057d6f9b7cbbc5b7` |

## Subtraction lens wiring exception

M-0358 adds the `wf-trim` lens to the milestone wrap's review and to the patch
ritual's review. The six inventories change only the records of
`.claude/skills/aiwfx-wrap-milestone/SKILL.md`, `aiwfx-start-milestone/SKILL.md`,
`aiwfx-wrap-epic/SKILL.md` and `wf-patch/SKILL.md`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-09-27 without the
renderer. The wrap-milestone and wrap-epic records hash the embedded source bytes,
which reproduce their frozen records before the edit. The start-milestone and patch
adapters are rendered from fragments, so their records apply only the source edit's
text replacements to the pre-change materialized bytes, which reproduce their
frozen records, and hash the result. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-wrap-milestone/SKILL.md` | `6bdfc41abff485a99560f065f6a812533aae4e27ceaebc266715afb6bddc5aa7` | `20969c17e4605fb808f499e6c41c30802d5a5ee4731b88306032c16683cf28b9` |
| `aiwfx-start-milestone/SKILL.md` | `9350dfffec1a1ac39dc4f05f9566fb644358cb6892677648e80cbaeafed68c1e` | `dceafde94f955c60d7c87ccb87b184f0f399c75eee9b3a3d79a5d606c63a4f7c` |
| `aiwfx-wrap-epic/SKILL.md` | `be2ea37d2dfeafa272214ab96a01aa1e8bc6e096a3cab2a2baf23c44a8b5f2c7` | `bc579921e510ca8733b599e3eaae35bd91d3b3f3d856a328fe5f7649dbd3e85a` |
| `wf-patch/SKILL.md` | `4a9055dd141c561e39ac17848f6c58395c6d39ea57a6539480c84d9b4a7f11dc` | `0460911f5b4b9ce7c02464c1d8ded8e4393d1468d570525d328d5835aa5e3e8c` |

## Instruction-file fence exception

M-0350 adds three finding codes to the `aiwf-check` skill's findings table and
the `guidance.fence_instruction_commits` setting to the shared config schema.
The six inventories change only `.claude/skills/aiwf-check/SKILL.md` and
`aiwf.example.yaml`, and, in the four scenarios that scaffold config,
`aiwf.yaml`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-10-03 without the
renderer. The skill record hashes the embedded source bytes, which the adapter
copies unchanged: the source before the change reproduces the frozen record. For
the config files, isolated `init --no-prompt` runs with a `v0.36.0`-stamped
binary built from `143f50210`, before the setting was added, reproduced the
frozen hashes in all six scenarios. Inserting the line
`  # fence_instruction_commits: true  # <description>`, the description being
the `guidance.fence_instruction_commits` entry in `internal/config/schema.go`,
after the commented `wire_agentsmd` line of each captured file produced the
expected hashes, and the candidate binary's files matched them. The inventories
were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `642ca35f8567665e9faa9000d1d3a3bd707f74e3dc13a2bf2c444a2b401c7642` | `d8ba0de6d3562ec4cb7cdc569ce80952e7fda94afcb9df2711fb2a0c98ff600d` |
| `aiwf.example.yaml` | `96dc476390b9d7e9e4e6fbf6f75f4b38294992ffd44b269f554d0d1da14ddca2` | `20e2db732aa35b100db23a31d5d9558480217f4e7040b29b4310b38a98ff1b1a` |
| Scaffolded `aiwf.yaml` | `0c228cad68bc4159a4eb5c86e598c62f90572ad6f93d4892a62dcb9f59425e37` | `947270abfc9c753e39d98147748bcfa20e27538d43cfea83f19cea3c05f0f0e8` |
| Scaffolded `aiwf.yaml` with hook consent | `b643e6a3f5628f74e5d865b3208b83f7919a54e6fc586a5fdf4f7dbda032af21` | `f22c3b0d0249644483493c5dac208e6c76effbd8cfee137df325ee2101d37d18` |

## Automatic guidance adoption configuration exception

M-0351 changes only the generated descriptions of `guidance.packs` and
`guidance.ignored`, which now describe add-only automatic adoption, an empty
`packs` list that adoption adds to, and `ignored` as the per-pack opt-out.
Claude adapters, instructions, settings, hooks, paths and modes remain frozen.

Provenance: in the Linux development container on 2026-09-25, isolated `init
--no-prompt` runs with a `v0.36.0`-stamped binary built from the pre-change
`d80b2566e` sources, with a stand-in `claude` executable on `PATH`, reproduced
the stored `aiwf.example.yaml` and scaffolded `aiwf.yaml` hashes with and
without `--enable-hook worktree-rituals-check.sh`. Replacing only the two
description comments in those captured files produced the expected hashes, and
the candidate binary's files matched that independent text transformation. Only matching records were replaced, and the inventories were
sorted again. The `configured` and `declined` scenarios supply their own
`aiwf.yaml`, so only their `aiwf.example.yaml` record changes.

| Config artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf.example.yaml` | `0b08f65d0dad1ade861ffe266efdd7ee4fdfe476d4a8ccb07c7fe24d7714f17b` | `3faf5d225129b3eb2850222abadce5cf51ec18af6d6e718b01977d7733a101eb` |
| Scaffolded `aiwf.yaml` | `3ea4441a2e944f541a2de04b79b18900381c43396d66d34d34e7d7e73ea87e65` | `c0b1c621378d00260111b29c945688e3ef9f5ee1810c0d581c74ee58c3ef8f26` |
| Scaffolded `aiwf.yaml` with hook consent | `7f6fb308a4035d873ea177b96dec222ff0fc5ada90a0b4521e55ef7f5d8bc759` | `a80ee5bc670cbd507e859c57becdcd9cf3023937a2ba8d4606a2a965f9c982c8` |

## Automatic adoption combined with the instruction-file fence

The automatic guidance adoption and instruction-file fence exceptions above each
change `aiwf.example.yaml` and the scaffolded `aiwf.yaml`, starting from
different originals. Together those files carry both changes: the commented
`fence_instruction_commits` line and the rewritten `packs` and `ignored`
descriptions. The inventories change only those records; every other record
keeps its value on `main`.

Provenance: derived in the Linux development container on 2026-10-21 without the
renderer. The undecided and enabled scenarios' `init --no-prompt` steps, run with
a `v0.36.0`-stamped binary built from `main` at `b2fa89703`, reproduced the
instruction-file fence exception's updated hashes. Replacing only the `packs` and
`ignored` description comments in those captured files with the descriptions in
`internal/config/schema.go` produced the expected hashes, and the merged binary's
files matched them byte for byte. The two statusline scenarios scaffold the same
`aiwf.yaml` as the undecided one, so they take its hash; the configured and
declined scenarios supply their own `aiwf.yaml`, so only their
`aiwf.example.yaml` record changes. The inventories were sorted again.

| Config artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf.example.yaml` | `20e2db732aa35b100db23a31d5d9558480217f4e7040b29b4310b38a98ff1b1a` | `885e41949c43f1004b9d5477c1ec2e3686d3923783303c3fccc5e68883de8d27` |
| Scaffolded `aiwf.yaml` | `947270abfc9c753e39d98147748bcfa20e27538d43cfea83f19cea3c05f0f0e8` | `f44603add5322372af4f3fcd806b84024ddd925968e6ca01446834f7285746b1` |
| Scaffolded `aiwf.yaml` with hook consent | `f22c3b0d0249644483493c5dac208e6c76effbd8cfee137df325ee2101d37d18` | `5988b136ce0cb533c48931e231cb69f8e073370c0b81608f7d59f501465df5ea` |

## Roadmap-commit removal exception

D-0106 stops the planning and wrap rituals regenerating and committing
`ROADMAP.md`, and the `planner` and `reviewer` agents stop treating it as a
committed file. The six inventories change only the records of
`.claude/skills/aiwfx-plan-epic/SKILL.md`, `aiwfx-plan-milestones/SKILL.md`,
`aiwfx-wrap-milestone/SKILL.md`, `aiwfx-wrap-epic/SKILL.md`,
`.claude/agents/planner.md` and `.claude/agents/reviewer.md`; all other records
stay frozen.

Provenance: derived in the Linux development container on 2026-11-08 without the
renderer. Each artifact's embedded source on `main` at `bded23079`, with any
`{{aiwf:templates_dir}}` token replaced by `.claude/templates` and any
`{{aiwf:host_label}}` token by `Claude Code`, reproduces its frozen record; the
same replacement over the changed source gives the updated record, and the
candidate binary's materialized files matched them. The inventories were sorted
again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-plan-epic/SKILL.md` | `5a4cb52538cfa56e60c7ebdc78f7a542075e3dd14217454c9f1a2096d6d4378d` | `4390ec8948f29992de58e63bc501698b2561c6e5492e5779789d95735d520338` |
| `aiwfx-plan-milestones/SKILL.md` | `f66250263707e1b1c34863394b42d5e0ef962750ff74ee0b2ab5ae3399523ab2` | `7e869280f9e4d30d0c09ff9486381a9f359ab6c0d588d5b3293ae16ccb4ca2c1` |
| `aiwfx-wrap-milestone/SKILL.md` | `20969c17e4605fb808f499e6c41c30802d5a5ee4731b88306032c16683cf28b9` | `63d3b774e56052759c678480af61171a48f70f6033e01806c567cfa24baec637` |
| `aiwfx-wrap-epic/SKILL.md` | `bc579921e510ca8733b599e3eaae35bd91d3b3f3d856a328fe5f7649dbd3e85a` | `33ab41727141318e1243aaf29b283574eb878e852203cf04c32d3f7b0cdf88e7` |
| `agents/planner.md` | `f92594261b78dc7ecaee59facf41f65d810b1a9140c5c08e234be29ed04c203d` | `abac99f217f926687f0e5d08a210c839fbe0709a6d1ddaabf3e9b73c11436001` |
| `agents/reviewer.md` | `e3f65c3d27b41240fb381ffecc76b84cc72262618273f7b8eb4339c7467218c6` | `50ac9f2b15ac2144ae276d436b4a88e9c22beaec86ebfd5734375c2130721ea4` |

## Milestone wrap through edit-body exception

D-0107 commits the milestone wrap's prose with `aiwf edit-body` instead of a
hand-trailered `git commit`, and has `## Reviewer notes` name the commit the
deciding review read. The six inventories change only the record of
`.claude/skills/aiwfx-wrap-milestone/SKILL.md`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-11-08 without the
renderer. The artifact's embedded source on `main` at `a9268b684`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized file matched it. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-wrap-milestone/SKILL.md` | `63d3b774e56052759c678480af61171a48f70f6033e01806c567cfa24baec637` | `f13607c591b8440bdc37127f85252748d146308ec6bd7484edba824860aaa6d6` |

## Start-milestone branch-order correction

G-0784 corrects what the start-milestone ritual says the kernel does when the
milestone branch is cut before the sovereign acts. The six inventories change only
the record of `.claude/skills/aiwfx-start-milestone/SKILL.md`; all other records stay
frozen.

Provenance: derived in the Linux development container on 2026-11-22 without the
renderer. The start-milestone adapter is rendered from fragments, so the record
applies only the source edit's text replacements to the pre-change materialized
bytes: an `init --no-prompt` run with a `v0.36.0`-stamped binary built from `main`
at `e369a83c7` reproduced the frozen record, the replacements over those bytes gave
the updated record, and the candidate binary's materialized file matched it. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-start-milestone/SKILL.md` | `dceafde94f955c60d7c87ccb87b184f0f399c75eee9b3a3d79a5d606c63a4f7c` | `d70711d2376991ba8324f2db06b0a9af2877637a5909f40b52adb022f8ec8848` |

## Resume-selection correction

G-0785 corrects which paused scope the `aiwf-authorize` skill says `--resume` brings
back. The six inventories change only the record of
`.claude/skills/aiwf-authorize/SKILL.md`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-11-23 without the
renderer. The artifact's embedded source on `main` at `bc25461e1`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized file matched it. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-authorize/SKILL.md` | `f4208309eabc66588c4abb58a091f36198b6dc98f10bacd773e93e2ead41c32b` | `abbf06462125ae4fd39f53ba174b6cb029c098c20887c5619be7d382a11ea7aa` |

## No-active-scope rule covers every non-human actor

G-0778 widens `aiwf check`'s `provenance-no-active-scope` rule from `ai/` actors to
every actor that is not `human/`, and the `aiwf-check` skill's findings table says so.
The six inventories change only the record of `.claude/skills/aiwf-check/SKILL.md`;
all other records stay frozen.

Provenance: derived in the Linux development container on 2026-11-22 without the
renderer. The artifact's embedded source on `main` at `e369a83c7`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized file matched it. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `d8ba0de6d3562ec4cb7cdc569ce80952e7fda94afcb9df2711fb2a0c98ff600d` | `c4fcef5742c34a063600e1eede1420c2eb8ef94edde330dec7e43aca34244f3b` |

## Ended-scope refusal correction

G-0782 corrects what the wrap rituals say an agent meets after the closing promote
ends its scope: the agent's next verb is refused, with no commit, unless another of
its active scopes reaches the target, where the rituals said the commit would fail at
push.
The six inventories change only the records of
`.claude/skills/aiwfx-wrap-milestone/SKILL.md` and `aiwfx-wrap-epic/SKILL.md`; all
other records stay frozen.

Provenance: derived in the Linux development container on 2026-11-23 without the
renderer. Each artifact's embedded source on `main` at `e369a83c7`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized files matched them. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-wrap-milestone/SKILL.md` | `f13607c591b8440bdc37127f85252748d146308ec6bd7484edba824860aaa6d6` | `4d2080444f179e01d8fd76579695262c5aa7552d134e49786d1d08506caac2b3` |
| `aiwfx-wrap-epic/SKILL.md` | `33ab41727141318e1243aaf29b283574eb878e852203cf04c32d3f7b0cdf88e7` | `401ea9f2e66bee3f57f197e11dae70018eadd329748d8a7be73da66ceaac202e` |

## Paused-scope check rule

G-0777 adds the `provenance-authorization-paused` finding, and the findings tables in the
`aiwf-check` and `aiwf-authorize` skills list it. The six inventories change only the
records of `.claude/skills/aiwf-check/SKILL.md` and `aiwf-authorize/SKILL.md`; all other
records stay frozen.

Provenance: derived in the Linux development container on 2026-11-26 without the
renderer. Each artifact's embedded source on `main` at `0176635c3`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized files matched them. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `c4fcef5742c34a063600e1eede1420c2eb8ef94edde330dec7e43aca34244f3b` | `4c879807285d196f54191239359eed6300c041a9a58e5f193070606328c4427b` |
| `aiwf-authorize/SKILL.md` | `abbf06462125ae4fd39f53ba174b6cb029c098c20887c5619be7d382a11ea7aa` | `73b9fad1b35ce5e6432a77224aba81151493ff554d41fc360bad131d5fea5295` |

## Unknown-verb error correction

G-0794 makes `trailer-verb-unknown` an error in every repository and stops it judging
commits already on the trunk. The `aiwf-check` skill's findings tables say so, and the
milestone wrap no longer describes the finding as a warning. The six inventories change
only the records of `.claude/skills/aiwf-check/SKILL.md` and
`aiwfx-wrap-milestone/SKILL.md`; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-12-27 without the
renderer. Each artifact's embedded source on `main` at `3092dfa38`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized files matched them. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `4c879807285d196f54191239359eed6300c041a9a58e5f193070606328c4427b` | `68ec7ad397555a6099bba029d889e0143560071a2e2ee0d6979704089d077792` |
| `aiwfx-wrap-milestone/SKILL.md` | `4d2080444f179e01d8fd76579695262c5aa7552d134e49786d1d08506caac2b3` | `dc4de2d89872255a4543a6731968bfa0fcf21a101f78f31f1a133c4c6dc0b2a6` |

## Untrailered audit leaves out trunk commits

G-0798 stops `provenance-untrailered-entity-commit` judging commits already on the trunk,
and the `aiwf-check` skill's audit-range section and findings table say so. The six
inventories change only the record of `.claude/skills/aiwf-check/SKILL.md`; all other
records stay frozen.

Provenance: derived in the Linux development container on 2026-12-27 without the
renderer. The artifact's embedded source on `main` at `bbbe61780`, which carries no
`{{aiwf:…}}` token, reproduces its frozen record; the changed source gives the
updated record, and the candidate binary's materialized file matched it. The
inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `68ec7ad397555a6099bba029d889e0143560071a2e2ee0d6979704089d077792` | `dbe06b6695c22d28fe6a3c03d28587d9d4b6b66d5dfdeb69768fb7b648cdb9dc` |

## Human-only actors

M-0368 removes `--principal` and refuses every actor but a human. The skills listed below
drop the flag, the non-human actor and the claim that a verb checks a scope. The six
inventories change only their records; all other records stay frozen.

Provenance: derived in the Linux development container on 2026-12-29 without the renderer.
The start-epic, start-milestone and wf-patch adapters are rendered from fragments: `init
--no-prompt` with a binary built from `cf2f03b2f` reproduced their frozen records, and the
source edit applied to those bytes gave the updated ones. For each other artifact, the embedded source at
`cf2f03b2f`, with any `{{aiwf:templates_dir}}` token replaced by `.claude/templates` and any
`{{aiwf:host_label}}` token by `Claude Code`, reproduces its frozen record, and the changed
source, treated alike, gives the updated one. The candidate binary's materialized files
matched every updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-add/SKILL.md` | `0c8260c422311c32bf0a45956ca92592bd11607c309819226373af30b9d34f81` | `a745818d1d35b97c05f30ab8306a44ec5b01dbbf319efc2a6e185eb33e0840b3` |
| `aiwf-edit-body/SKILL.md` | `1bc22d4a869d966be826649b1329b3321ffe2931982e56c559142c020feb930b` | `9fcdae72a5de60ee11baf4e68961b5b5c8da9fe2cee5ffdba4759de666081ef2` |
| `aiwf-promote/SKILL.md` | `2ad3e3a3bab577564134739741d0b6d924a7fc6a9730b70c642d7c3edef350c1` | `38334a1187d8dbeb47e2aa10d7b816b501f33b168a5630f811bbe6fd42dfba23` |
| `aiwfx-start-epic/SKILL.md` | `1cb7d5c6aa3e93b23aa4069a20bb5a2989755f87eed1ddd7438d091fca8751ec` | `bc621275db18763a0bc2c9cd8e4b1cc1f3f070a12c2f446f30b32a20ea432b72` |
| `aiwfx-start-milestone/SKILL.md` | `d70711d2376991ba8324f2db06b0a9af2877637a5909f40b52adb022f8ec8848` | `a468660323e607cd303ab68005d686b89d2dc680e8ca605ae3e17d047b9c8d5d` |
| `aiwfx-wrap-epic/SKILL.md` | `401ea9f2e66bee3f57f197e11dae70018eadd329748d8a7be73da66ceaac202e` | `7f047a4eaf675b558458d4084f8e345696dcc64ce166b08449949125fb96e209` |
| `aiwfx-wrap-milestone/SKILL.md` | `dc4de2d89872255a4543a6731968bfa0fcf21a101f78f31f1a133c4c6dc0b2a6` | `5137e89a66e71b0a6a17c0875a5fb6ee9f5fe71d14d0c99ba649f253379c75f1` |
| `wf-patch/SKILL.md` | `0460911f5b4b9ce7c02464c1d8ded8e4393d1468d570525d328d5835aa5e3e8c` | `6f0bbddb8c23339a4d9eb263c64db75a200d80942d322d7a741eda78562b3276` |

## One rule for a commit's actor

M-0370 replaces the check rules on scopes, principals and agents with one rule on a
commit's actor, and `aiwf-check` names its code in their place, and the shallow-clone
warning's new one. `aiwf-acknowledge` and `aiwf-check` also correct what they say about
`forced-untrailered`. The two start rituals drop their mention of the removed isolation
rule, and say that every verb refuses a non-human actor where they credited a coherence
rule. The six inventories change only the records listed below; all other
records stay frozen.

Provenance: derived in the Linux development container on 2026-12-30 without the renderer.
The start-epic and start-milestone adapters are rendered from fragments: `init
--no-prompt` with a binary built from `4604e441f` reproduced their frozen records, and the
source edit applied to those bytes gave the updated ones. For the other two, the embedded
source at `4604e441f`, which carries no `{{aiwf:…}}` token, reproduces its frozen record,
and the changed source gives the updated one. The candidate binary's materialized files
matched every updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-acknowledge/SKILL.md` | `796c1400e2cdc5399ea24d61032f976121a6dcc9784662eccabd5f60f5330672` | `048d1fd27665e37bf8c05060caf592b92197ca92a2e347f520da2fc403b7f6af` |
| `aiwf-check/SKILL.md` | `dbe06b6695c22d28fe6a3c03d28587d9d4b6b66d5dfdeb69768fb7b648cdb9dc` | `e95f96f901e3da5b9bf8e19a2af19a3b4eacb8ab9063d609f94a6b4afe5eb0c3` |
| `aiwfx-start-epic/SKILL.md` | `bc621275db18763a0bc2c9cd8e4b1cc1f3f070a12c2f446f30b32a20ea432b72` | `a4974b118d51e8a7d1536a1dbe237d8b6ebb988bc5b3b695e74941dcf684c3e6` |
| `aiwfx-start-milestone/SKILL.md` | `a468660323e607cd303ab68005d686b89d2dc680e8ca605ae3e17d047b9c8d5d` | `eee0ffa2d56d621f163f947852acdfceb9673aa9311fef32966fcba421557370` |

## Start rituals without delegation

M-0369 removes the delegation steps from the two start rituals and renumbers the steps
after them. `aiwfx-wrap-milestone`, `aiwfx-record-decision` and `wf-tdd-cycle` change only
the start-milestone step numbers they cite. The six inventories change only the records
listed below; all other records stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
`init --no-prompt` with a binary built from `01af77c3b` reproduced each frozen record, and
the source edit applied to those bytes gave the updated ones. The candidate binary's
materialized files matched every updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwfx-record-decision/SKILL.md` | `f94f50abdb93ca954f1ddc7cd8256c6be0b0efb69875974aecb8fccb74d6167e` | `d993cd572204643befc0aab1e365823a9e96092cfc9f36e59d0b295ede403422` |
| `aiwfx-start-epic/SKILL.md` | `a4974b118d51e8a7d1536a1dbe237d8b6ebb988bc5b3b695e74941dcf684c3e6` | `475a138c583966911fcbe120a6849284ce812a1309abf6f7843b3cd68f3dee9a` |
| `aiwfx-start-milestone/SKILL.md` | `eee0ffa2d56d621f163f947852acdfceb9673aa9311fef32966fcba421557370` | `924e5dea489766b2d3c72d0f7fe6859e3497f4fb13013f8c82e123a4290c16a6` |
| `aiwfx-wrap-milestone/SKILL.md` | `5137e89a66e71b0a6a17c0875a5fb6ee9f5fe71d14d0c99ba649f253379c75f1` | `e6d40a0e0d2a0d01ff63efae28d86dbdbb46f65e0b5b6156774e3a30e0e47e34` |
| `wf-tdd-cycle/SKILL.md` | `b7357134d273b3b89f17b15abcbc4ac6b03ff83d68b6666bd97224745fc8b73b` | `ee54defa6d9d10adff75e81ac1a04d6b7a0e67c6f60edc24dd9c264ffeacec07` |

## The authorize skill

M-0369 deletes the `aiwf-authorize` skill with its command, and `aiwf-history` and
`aiwf-retitle` stop naming the command. The six inventories lose the record of
`.claude/skills/aiwf-authorize/SKILL.md`, whose hash was
`73b9fad1b35ce5e6432a77224aba81151493ff554d41fc360bad131d5fea5295`, and change only the
records listed below; all other records stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
Neither skill source carries an `{{aiwf:…}}` token: each, at `1dceae04e`, reproduces its
frozen record, and the edited source gives the updated one. The ownership manifest that
`init --no-prompt` wrote with a binary built from `01af77c3b` reproduces its frozen
record, and the same bytes without the `aiwf-authorize` line give the updated one. The
candidate binary's materialized files matched every updated record. The inventories were
sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `.aiwf-owned` | `b564d2dda60a5db43898ccac1a7b40fd3d7aa77a60a5babbb8b677a1866e7e14` | `a737bffafe6601c63bb3e9c216ae8a73f11c7c98a7a8e67a9f0668ee18e73e0e` |
| `aiwf-history/SKILL.md` | `b316a0c76cfd26f533b829cbbdcea66a7c590b55c17ecf339170cf2202828dc3` | `efde83447ceb4176501ed422ecfee31203e21f9d9e4c6a6dec9467d3e60dc3e0` |
| `aiwf-retitle/SKILL.md` | `93f21a037a54a23b11b9059c64f2afcfaf8fcb88afeba23040aa8cdc5cd45e06` | `bf2975cf1781ae0e4a0b681860c0243ca4a97b1a6ced801974f6e7ad0dcae503` |

## Closing an entity ends no scope

M-0369 stops writing `aiwf-scope-ends`, and `aiwf-promote` no longer describes it. The six
inventories change only the record listed below; all other records stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
The source carries no `{{aiwf:…}}` token: at `02f2bc943` it reproduces its frozen record,
and the edited source gives the updated one. The candidate binary's materialized file
matched the updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-promote/SKILL.md` | `38334a1187d8dbeb47e2aa10d7b816b501f33b168a5630f811bbe6fd42dfba23` | `fe466d20f2875e3b4bbd92a8c2e764f7b49b2bb4e91e00fd02feb5efb43a5327` |

## The verbs of an older release

M-0369 documents in `aiwf-check` that `trailer-verb-unknown` accepts a verb only older
releases had. The six inventories change only the record listed below; all other records
stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
The source carries no `{{aiwf:…}}` token: at `4f770ea55` it reproduces its frozen record,
and the edited source gives the updated one. The candidate binary's materialized file
matched the updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `e95f96f901e3da5b9bf8e19a2af19a3b4eacb8ab9063d609f94a6b4afe5eb0c3` | `86e2f1d6326fee03f2bbbb64d43b87284c1ef521d2a09e62b554b6c670d88224` |

## A removed verb's old commits

M-0369 narrows that line of `aiwf-check`: `trailer-verb-unknown` accepts the old commits of a
removed verb aiwf still lists, not of every verb an older release had. The six inventories
change only the record listed below; all other records stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
The source carries no `{{aiwf:…}}` token: at `17e22135f` it reproduces its frozen record,
and the edited source gives the updated one. The candidate binary's materialized file
matched the updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-check/SKILL.md` | `86e2f1d6326fee03f2bbbb64d43b87284c1ef521d2a09e62b554b6c670d88224` | `8340b266abfe80b86ca1b7d4424506666b79928f36480ddc67d7e84002443951` |

## Who sets a milestone's TDD policy

M-0369 drops from `aiwf-add` that any actor may change a milestone's TDD policy: every verb
refuses an actor that is not human. The six inventories change only the record listed below;
all other records stay frozen.

Provenance: derived in the Linux development container on 2027-01-01 without the renderer.
The source at `51abdd8c3`, with its `{{aiwf:templates_dir}}` token replaced by
`.claude/templates`, reproduces its frozen record, and the edited source gives the updated one. The candidate binary's materialized file
matched the updated record. The inventories were sorted again.

| Artifact | Original SHA-256 | Updated SHA-256 |
| --- | --- | --- |
| `aiwf-add/SKILL.md` | `a745818d1d35b97c05f30ab8306a44ec5b01dbbf319efc2a6e185eb33e0840b3` | `2df57ff54a35f6053022defbb8d2bc98c584cdbc5fd2ed93d3e5858c2e9b568a` |
