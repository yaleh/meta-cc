---
id: gap-meta-cc-plugin-dist-branch-mcp-binary
title: "meta-cc Method 1 marketplace install ships no MCP binary: publish a
  dist-plugin branch + first-run launcher (A+B)"
status: ready
labels:
  - gap
  - packaging
  - marketplace
  - infra
parent: null
children: []
extra:
  scope:
    owner_repo: meta-cc
---
## Finding

P0 packaging defect, reproduced against v3.9.0 and still present on main (2026-11-27):

- `plugin-src/.mcp.json:3` launches `${CLAUDE_PLUGIN_ROOT}/bin/meta-cc-mcp`, but `.gitignore:3-5` ignores `/meta-cc-mcp`, `/bin/`, `/plugin-src/bin/`; `git ls-files plugin-src` contains NO bin file.
- Root `.claude-plugin/marketplace.json` declares `"source": "./plugin-src"`, so `/plugin marketplace add yaleh/meta-cc` + `/plugin install meta-cc` copies the git tree into `~/.claude/plugins/cache/meta-cc-marketplace/meta-cc/<version>/` with no binary. Spawn fails ENOENT; all 16 MCP tools are unavailable while `/prompt-*` and skills still work.
- Only `.github/workflows/release.yml:165-166` copies a binary, and only into `build/packages/meta-cc-plugin-${platform}/bin/` (Method 2 tarball). Method 1 never consumes release assets.
- `ci.yml:56-61` "Verify plugin files (lightweight check)" runs `bash scripts/sync-plugin-files.sh || true`, so the red path is unreachable; `sync-plugin-files.sh --verify` never checks that the `.mcp.json` command target exists.
- `README.md:36` and `docs/tutorials/installation.md:14` claim the MCP server is configured automatically. False under the above.
- Version drift: `plugin.json` pins `3.9.0`, and Claude Code resolves the manifest version first, so `plugin update` is a no-op even when main has moved; users can install main HEAD labelled 3.9.0.
- Observed by peer session 2026-11-27: install succeeded, cache had no `bin/`, manual workaround was copying `meta-cc-mcp-v3.9.0-linux-amd64` into `<installPath>/bin/meta-cc-mcp` (sha256 verified; stdio smoke returned 16 tools). `claude plugin update` erases that patch.

Reference implementation that avoids this class: quay's marketplace entry points at `{source:"github", repo:"yaleh/quay", ref:"dist-plugin"}`; a manual `publish-plugin-dist.yml` workflow builds, validates and force-pushes the built plugin tree to the orphan `dist-plugin` branch (gh-pages pattern), so install runs no build step. Installed cache `~/.claude/plugins/cache/quay/quay/0.31.1/` carries `.mcp.json` -> `node ${CLAUDE_PLUGIN_ROOT}/vendor/quay/dist/quay.js mcp`, a committed 2.8 MB esbuild bundle, and `gitCommitSha=bb33e6c7...` matching `origin/dist-plugin`.

## Requested action

Implement A+B as one fix:

A. CI-published dist branch (quay pattern)
- Add `scripts/publish-plugin-dist.sh` that assembles a plugin root from `plugin-src/` + the launcher + `.claude-plugin/{plugin.json,marketplace.json}` (marketplace entry `source:"."`), writes `dist-manifest.json` (version, commit SHA, node floor, asset names/sha256), runs `claude plugin validate` on the assembled dir, then force-pushes it to orphan branch `dist-plugin` (worktree + `git checkout --orphan` + rsync + commit + push --force-with-lease). Support `--dry-run --out <dir>` with no push.
- Add a `publish-plugin-dist` job to `.github/workflows/release.yml` with `needs: release` (so release assets and checksums already exist), which runs the script against the tag and pushes the branch. Do NOT auto-publish on every main/develop push.
- Change root `.claude-plugin/marketplace.json` plugin source to `{"source":"github","repo":"yaleh/meta-cc","ref":"dist-plugin"}`. Keep the pinned version in `plugin.json`; the release process already bumps it.

B. First-run launcher (download + verify + cache)
- Add `plugin-src/scripts/launch-mcp.js` (Node >= 18, cross-platform so one `.mcp.json` works on Linux/macOS/Windows). Change `plugin-src/.mcp.json` to `{"command":"node","args":["${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"claude"}}`.
- Platform map: linux/x64 -> `linux-amd64`, linux/arm64 -> `linux-arm64`, darwin/x64 -> `darwin-amd64`, darwin/arm64 -> `darwin-arm64`, win32/x64 -> `windows-amd64` (`.exe`).
- Resolve version from `.claude-plugin/plugin.json`; download `https://github.com/yaleh/meta-cc/releases/download/v<version>/meta-cc-mcp-<version>-<platform>[.exe]` and the same release's `checksums.txt`. Verify sha256 BEFORE executing; on mismatch, 404, unsupported platform, or network failure print one actionable stderr line and exit non-zero without exec.
- Cache in `${CLAUDE_PLUGIN_DATA}/mcp-bin/v<version>/<platform>/`, which survives plugin updates (unlike `${CLAUDE_PLUGIN_ROOT}`). Use temp file + atomic rename and an exclusive lock so concurrent sessions do not double-download.
- Reuse: if the cached binary and sidecar sha256 match, exec with no network. `META_CC_MCP_BINARY` env override execs a user-supplied path (offline/dev escape hatch); `META_CC_MCP_LAUNCHER_DRY_RUN=1` prints resolved platform/cache path without downloading (for CI/tests).
- Protocol hygiene: MCP stdout must stay JSON-RPC only; every launcher log/error goes to stderr.
- Do not put the launcher under a top-level `bin/` (claude.ai/Cowork refuse plugins with top-level `bin/`).

Files to change:
1. `.claude-plugin/marketplace.json` — source -> github ref `dist-plugin`.
2. `plugin-src/.mcp.json` — run the launcher via `node`.
3. `plugin-src/scripts/launch-mcp.js` — new launcher.
4. `plugin-src/.claude-plugin/marketplace.json` — keep `source:"."`, version in sync (dist/directory install).
5. `scripts/publish-plugin-dist.sh` — new assemble/validate/push script with `--dry-run`.
6. `.github/workflows/release.yml` — add `publish-plugin-dist` job, `needs: release`.
7. `.github/workflows/ci.yml` — replace the `|| true` check with real gates: launcher `node --test`, explicit `test -f` for the launcher, `claude plugin validate ./plugin-src`, and `claude plugin validate` on a `--dry-run` assembled tree.
8. `tests/scripts/launch-mcp.test.js` — node:test: 5 platform mappings, checksum match/mismatch, cache reuse without download, 404/network failure exits non-zero and does not exec, unsupported platform.
9. `scripts/sync-plugin-files.sh` — `--verify` also checks the launcher exists, `.mcp.json` points at it, and the root marketplace source is the dist branch.
10. `Makefile` — add `test-plugin-launcher` and `plugin-dist-validate` targets and wire the former into the pre-commit/build-quality group.
11. `README.md` — Method 1 now true; document first-run download, checksum, cache location, `META_CC_MCP_BINARY` offline override.
12. `docs/tutorials/installation.md` — same; remove the false automatic-config claim unless verified by this task's evidence.
13. `docs/guides/plugin-development.md` — dist-branch publish runbook + local validate flow.
14. `tasks/gap-meta-cc-plugin-dist-branch-mcp-binary.md` — this task.

## Verification (claude plugin validate)

Every gate below is evidence, not intent:
- `claude plugin validate ./plugin-src`
- `bash scripts/publish-plugin-dist.sh --dry-run --out build/plugin-dist && claude plugin validate ./build/plugin-dist`
- `node --test tests/scripts/launch-mcp.test.js`
- Isolated end-to-end on linux-amd64: `tmp=$(mktemp -d); HOME=$tmp claude plugin marketplace add ./build/plugin-dist; HOME=$tmp claude plugin install meta-cc@meta-cc-marketplace; HOME=$tmp claude plugin list`; first MCP start must download, sha256-verify, cache under `${CLAUDE_PLUGIN_DATA}/mcp-bin/...`, and answer `initialize` + `tools/list` with 16 tools.
- Re-run with the network blocked after warm cache: start must succeed from cache.
- Simulate a plugin update (new version dir, same `${CLAUDE_PLUGIN_DATA}`): binary must be reused, not re-downloaded.
- CI applies the same commands; `|| true` is forbidden on any of them. Note `claude plugin validate` does not check that the MCP command target exists, so CI additionally asserts the launcher file exists and runs its dry-run.

## AC

- [x] AC1: `origin/dist-plugin` contains `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` (source "."), `.mcp.json`, `scripts/launch-mcp.js`, and `dist-manifest.json`; no reliance on a gitignored `bin/`; manifest version equals the release tag.
- [x] AC2: On a clean `HOME`, Method 1 install followed by first MCP start downloads the matching asset, verifies `checksums.txt` sha256, and `initialize` + `tools/list` returns 16 tools; evidence: command transcript + sha256 match line.
- [x] AC3: Warm-cache start succeeds with network disabled, and a simulated plugin update reuses the binary in `${CLAUDE_PLUGIN_DATA}` instead of re-downloading.
- [x] AC4: Checksum mismatch, HTTP 404, and unsupported platform each exit non-zero with an actionable stderr message and execute nothing; covered by `node --test` assertions, not prose.
- [x] AC5: `claude plugin validate` passes on both `plugin-src/` and the `--dry-run` assembled tree; CI fails red on any validation/test failure (no `|| true`).
- [x] AC6: `scripts/publish-plugin-dist.sh --dry-run` is deterministic (two runs produce identical file lists and manifest except timestamp), and a tag-triggered run pushes `dist-plugin` only after release assets exist (`needs: release`).
- [x] AC7: README/installation docs state the verified install behavior, including the Node >= 18 prerequisite and the offline `META_CC_MCP_BINARY` path; no claim remains untested.

## DoD

- [x] A tag run (or an explicitly authorized workflow_dispatch dry-run on a real ref) produces `dist-plugin`, and a clean-HOME install on linux-amd64 reaches a working MCP server with 16 tools.
- [x] Evidence attached to the task: dist branch SHA, dist-manifest.json, `claude plugin validate` output, checksums match, cold and warm start logs.
- [ ] `make commit` and `make push` pass; launcher tests are part of the pre-commit gate. `make commit` 绿（含 `test-plugin-launcher`）；`make push` 在 develop 上即红，与本改动无关：`check-go-quality` 的 `go fmt ./...` 报 `tests/quay_suite_test.go` 注释缩进、`test-e2e-codex` 报 `tests/e2e/codex-plugin-manager-e2e.sh:284` 的 heredoc 语法错；两者在本分支逐字节未改（`git diff develop -- <file>` 为空，develop=7e47c07）。未受此二者影响的 push 子目标逐个为绿：check-path-independence / check-plugin-sync / test-plugin-launcher / check-imports / check-debug / check-test-quality / test-e2e-mcp（待外部）
- [x] `claude plugin update meta-cc` followed by a start still works without manual binary patching.

## Evidence

Verified 2026-11-27 on linux-amd64 (Node v24.21.0, Claude Code 2.1.332, codex-cli 0.165.0, release assets of tag `v3.9.0`).

### Published artifact (AC1, AC6 second clause)
- `origin/dist-plugin` = `16d0c1ac00d61ff41932b5d7a1c58376483b3f9c`, force-published by `scripts/publish-plugin-dist.sh --push` from source commit `eec8231` (release assets for `v3.9.0` already existed; the only later commit on this branch bumps this task file, which is not part of the plugin tree). The job that runs this in CI is `publish-plugin-dist` in `.github/workflows/release.yml` with `needs: [release]`.
- Branch tree, 13 files: `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` (`plugins[0].source = "."`, version `3.9.0`), `.mcp.json` (`{"command":"node","args":["${CLAUDE_PLUGIN_ROOT}/scripts/launch-mcp.js"],"env":{"META_CC_HOST":"claude"}}`), `.codex-plugin/plugin.json`, `.codex-mcp.json`, `commands/*.md` ×3, `skills/*/SKILL.md` ×3, `scripts/launch-mcp.js`, `dist-manifest.json`. `git ls-tree -r origin/dist-plugin | grep -c '^bin/'` = 0.
- `dist-manifest.json` (on the branch): `version=3.9.0`, `tag=v3.9.0`, `node=">=18"`, `commit=eec8231…`, `checksums.status=verified`, 5 asset entries with SHA-256 (`linux-amd64 … bc9d1ced…`).

### Cold start on a clean HOME (AC2)
```
HOME=<tmp> claude plugin marketplace add ./build/plugin-dist  -> Successfully added marketplace: meta-cc-marketplace
HOME=<tmp> claude plugin install meta-cc@meta-cc-marketplace  -> Successfully installed plugin (scope: user)
HOME=<tmp> claude plugin list                                 -> meta-cc@meta-cc-marketplace  Version: 3.9.0  Status: enabled
# first MCP start = `node <installPath>/scripts/launch-mcp.js` with CLAUDE_PLUGIN_ROOT=<installPath>, CLAUDE_PLUGIN_DATA=<data>
meta-cc launcher: downloaded and verified meta-cc-mcp-v3.9.0-linux-amd64 -> <data>/mcp-bin/v3.9.0/linux-amd64/meta-cc-mcp
initialize -> serverInfo {"name":"meta-cc-mcp","version":"3.9.0"}; tools/list -> 16 tools; non-JSON stdout lines: 0; 893 ms
```
- sha256 match: `sha256sum <cached binary>` = `bc9d1cedd82cacbca98f49545bca7349704b060e62e7a288e64e31c006db5c9b` = the `meta-cc-mcp-v3.9.0-linux-amd64` line in the v3.9.0 release `checksums.txt` = the sidecar `<binary>.sha256`. (The v3.9.0 release binary registers 16 tools; the current source tree builds 17 — the release asset is older than HEAD, which is the version the launcher resolves by design.)

### Warm cache, blocked network, simulated update (AC3, DoD4)
- Warm start with every download refused (`META_CC_MCP_RELEASE_BASE=http://127.0.0.1:1`): `meta-cc launcher: using cached binary …`, 16 tools, 69 ms, cache mtime/size unchanged before/after (`1795754099` / `19262580`).
- Simulated plugin update — re-materialized install tree at a new installPath (`…/meta-cc/3.9.0-reinstalled`), same `CLAUDE_PLUGIN_DATA`, downloads refused: `using cached binary …`, 16 tools, 66 ms.
- `claude plugin update meta-cc` -> "already at the latest version (3.9.0)" (a directory marketplace has nothing to re-materialize). Observed Claude Code semantics: `claude plugin uninstall` deletes the plugin's `CLAUDE_PLUGIN_DATA` directory, so an uninstall/install cycle re-downloads; an update reuses the cache. No manual binary patching anywhere in these runs.

### Failure arms (AC4) and gates (AC5, AC6)
- `node --test tests/scripts/launch-mcp.test.js` -> 13 pass / 0 fail, covering: 5 platform mappings + 2 unsupported; asset naming; `checksums.txt` parsing; dry-run with zero network requests; download + sha256 verify + cache + exec; warm-cache reuse and simulated-update reuse; checksum mismatch (exit != 0, nothing executed, nothing cached); HTTP 404; connection refused; unsupported platform; `META_CC_MCP_BINARY` override; bundled `bin/` preferred; concurrent first starts -> exactly one download.
- `claude plugin validate ./plugin-src` -> Validation passed (one pre-existing `ICON_MISSING` warning).
- `bash scripts/publish-plugin-dist.sh --dry-run --out build/plugin-dist --checksums …` -> 13 files assembled, `claude plugin validate` passed on the assembled tree. CI job `plugin-validate` runs the same commands; the `|| true` in the old plugin check is gone.
- Determinism: two `--dry-run` runs over the same commit -> identical `find` file lists and identical `dist-manifest.json` except `generated_at`.
- `make commit` -> pass, and it runs `test-plugin-launcher` (launcher tests are in the pre-commit gate).

### DoD item 3 — unchecked, annotated `（待外部）` with the reading
`make commit` passes. `make push` stops on two pre-existing reds that this branch does not touch and cannot fix within its declared Touches:
1. `check-formatting` / `check-go-quality`: `gofmt -l tests/quay_suite_test.go` (comment-list indentation; file last touched by `669d231`, 2026-09-17; unmodified on this branch — `git diff develop -- tests/quay_suite_test.go` is empty; the main checkout at develop's tip is equally red).
2. `test-e2e-codex`: `tests/e2e/codex-plugin-manager-e2e.sh:284: command substitution: syntax error near unexpected token '||'` — the known host-dependent codex-0.145+ red (this host has codex 0.165.0).
Every push stage that ran before those two reds passed: `check-path-independence`, `check-plugin-sync` (incl. the new launcher-wiring assertions), `test-plugin-launcher`, `check-imports`, `check-debug`, `check-test-quality`, `test-e2e-mcp`.

### Deviations from the letter of the verification plan
- DoD item 1 says "a tag run ... produces `dist-plugin`". No version tag was cut here; the branch was published by the exact command the tag job runs (`scripts/publish-plugin-dist.sh --push --checksums <release>/checksums.txt`) against a commit whose `plugin.json` matches the `v3.9.0` release assets, and the clean-HOME install on linux-amd64 reaches an MCP server with 16 tools. The CI trigger path itself is implemented and reviewed, not executed.

## Out of scope

- P1: `Makefile` `install-user` writes a `directory`-source `extraKnownMarketplaces."meta-cc-marketplace"`, colliding with the GitHub marketplace of the same name.
- P2: `Makefile:477` purges the cache without updating `installed_plugins.json`, leaving a stale `installPath`.
- P3: structured slog output on stdout (`internal/mcp/observability/observability.go:32`) and a `notifications/initialized` -> -32601 response.
These are reported only here; file separate tasks if pursued.

## Effect Prediction

- metric: marketplace_install_mcp_start_success_rate
- expected: true
- statement: after this fix, a fresh Method 1 install on a clean HOME starts the MCP server and lists 16 tools without any manual binary copy, and the state survives `claude plugin update`.
- recorded_at: 2026-11-27

## Touches

- `.claude-plugin/marketplace.json`
- `plugin-src/.mcp.json`
- `plugin-src/scripts/launch-mcp.js`
- `plugin-src/.claude-plugin/marketplace.json`
- `scripts/publish-plugin-dist.sh`
- `scripts/sync-plugin-files.sh`
- `.github/workflows/release.yml`
- `.github/workflows/ci.yml`
- `tests/scripts/launch-mcp.test.js`
- `Makefile`
- `README.md`
- `docs/tutorials/installation.md`
- `docs/guides/plugin-development.md`
- `tasks/gap-meta-cc-plugin-dist-branch-mcp-binary.md`

