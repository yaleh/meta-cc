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

- [ ] AC1: `origin/dist-plugin` contains `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` (source "."), `.mcp.json`, `scripts/launch-mcp.js`, and `dist-manifest.json`; no reliance on a gitignored `bin/`; manifest version equals the release tag.
- [ ] AC2: On a clean `HOME`, Method 1 install followed by first MCP start downloads the matching asset, verifies `checksums.txt` sha256, and `initialize` + `tools/list` returns 16 tools; evidence: command transcript + sha256 match line.
- [ ] AC3: Warm-cache start succeeds with network disabled, and a simulated plugin update reuses the binary in `${CLAUDE_PLUGIN_DATA}` instead of re-downloading.
- [ ] AC4: Checksum mismatch, HTTP 404, and unsupported platform each exit non-zero with an actionable stderr message and execute nothing; covered by `node --test` assertions, not prose.
- [ ] AC5: `claude plugin validate` passes on both `plugin-src/` and the `--dry-run` assembled tree; CI fails red on any validation/test failure (no `|| true`).
- [ ] AC6: `scripts/publish-plugin-dist.sh --dry-run` is deterministic (two runs produce identical file lists and manifest except timestamp), and a tag-triggered run pushes `dist-plugin` only after release assets exist (`needs: release`).
- [ ] AC7: README/installation docs state the verified install behavior, including the Node >= 18 prerequisite and the offline `META_CC_MCP_BINARY` path; no claim remains untested.

## DoD

- [ ] A tag run (or an explicitly authorized workflow_dispatch dry-run on a real ref) produces `dist-plugin`, and a clean-HOME install on linux-amd64 reaches a working MCP server with 16 tools.
- [ ] Evidence attached to the task: dist branch SHA, dist-manifest.json, `claude plugin validate` output, checksums match, cold and warm start logs.
- [ ] `make commit` and `make push` pass; launcher tests are part of the pre-commit gate.
- [ ] `claude plugin update meta-cc` followed by a start still works without manual binary patching.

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