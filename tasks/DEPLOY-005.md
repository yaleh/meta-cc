---
id: DEPLOY-005
title: "部署: 从已发布产物做真实安装验证（verify-release-install）"
status: ready
labels:
  - deployment
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-004
---
## Finding
archguard 的 `scripts/verify-release-install.sh <version>` 把**已发布包**装进临时 prefix / 隔离 HOME、断言落地版本 == 目标版本，agy 用 `npm pack` 的 tarball（不是 checkout）安装并从 agy 自己的 `plugin list` 读计数，输出 `install-verify=success/failure`。meta-cc 的 `CODEBUDDY-008` 只在源码 worktree 上跑隔离 e2e，未从**已发布产物**验证过安装；因此"repo tree 绿、发布产物缺文件/旧版本"不可见。

## Proposal
新增 `scripts/release/verify-release-install.sh <version>`：在临时 prefix / 隔离 HOME 中安装该版本的已发布二进制/插件产物，断言版本、四 host 注册行形态、`META_CC_HOST` 钉住，并在 fixture 上实际调用 `query_sessions {provider:"codebuddy"}` 证明会话可列可读；输出机器可读结论 marker；`--dry-run` 做 payload 自检。接入 `scripts/release/pre-release-check.sh`。

## Plan
1. 定义发布产物清单与下载地址（复用 launcher 的 release base/checksums 机制）。
2. 实现安装 + 版本断言 + 隔离 MCP 只读调用 + `install-verify` marker；失败路径非零。
3. `--dry-run` 校验产物清单与 checksum 文件完整。
4. 接入 pre-release-check，并用当前 v3.10.0（预期无 codebuddy）做负控制。

## Acceptance Criteria
- [x] 对含 codebuddy 的已发布版本通过；对 v3.10.0 或错误版本 fail-closed。
- [x] 验证输入是已发布产物，不读源码 checkout 的 bin/。
- [x] 输出 install-verify=success/failure，可被 release ledger 直接消费。

## Definition of Done
- [x] 发布门禁能回答"用户按文档安装后真的拿到可用版本"，而非只回答"构建成功"。

## Evidence

Implementation commit: `b08b59b` on `task/DEPLOY-005` (5 files, verifier + e2e + pre-release check + release workflow + docs).

### AC1 pass arm (release-shaped payload containing codebuddy)
`internal/version/release.json` is still `3.10.0` and no published version contains CodeBuddy yet (DEPLOY-006, which depends on this task, bumps and publishes the first one). The pass arm was therefore run against a **staged release-shaped payload** assembled with `.github/workflows/release.yml`'s packaging steps from HEAD (binary built from HEAD, so it contains the CodeBuddy provider; package + bare binary + tag-form checksums.txt in `/tmp/dep005-stage/release/v3.10.0`):

```
$ bash scripts/release/verify-release-install.sh 3.10.0 --release-dir /tmp/dep005-stage/release
host=claude row=ok META_CC_HOST=claude
host=codex row=ok META_CC_HOST=codex
host=agy row=ok META_CC_HOST=agy
host=codebuddy row=ok META_CC_HOST=codebuddy
OK: provider=codebuddy returned 1 record(s)
OK: read 2 user turn(s) from session 0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456
OK: linked tool_use=Read -> tool_result status=success
OK: token/model metadata visible (2 usage record(s))
install-verify=success mode=install version=3.10.0 platform=linux-amd64 binary-sha256=06753528e6e96041b0267411e90e94c43a09b249562f18f29df79fd02567fc51 hosts=claude,codex,agy,codebuddy codebuddy-probe=pass source=release-artifact
exit 0
```

The probe spawns the released row exactly as CodeBuddy would (`node ./scripts/launch-mcp.js`, `META_CC_HOST=codebuddy`) and lists/reads the committed fixture session through `query_sessions` / `query_session_content` / `query_session_signals`.

### AC1 fail-closed arms (real published artifact + wrong version)
```
$ bash scripts/release/verify-release-install.sh v3.10.0     # real GitHub Release assets
install-verify=failure
CAUSE=install-verify-failed: released package does not carry the four-host registration contract
  (package-contract: missing .antigravity-plugin/plugin.json, scripts/launch-mcp.js,
   mcp_config.json, .codebuddy-mcp.json)
exit 1

$ bash scripts/release/verify-release-install.sh v3.11.999  # wrong version
install-verify=failure
CAUSE=install-verify-failed: cannot download .../v3.11.999/checksums.txt: curl: (22) ... 404
exit 1
```

`--dry-run` (payload self-check + plan, no install) on the staged payload exits 0 with
`install-verify=success mode=dry-run version=3.10.0 platform=linux-amd64 artifacts=11`;
on a staged mirror it also re-hashes the payload against `checksums.txt`.

### AC2 published-artifact input (no source-checkout bin/)
- The verifier resolves assets only through the release base / `--release-dir`; the only `bin/meta-cc-mcp` paths are `$pkg_root/bin/meta-cc-mcp` (extracted package), `$prefix/bin/meta-cc-mcp` (installed) and `$prefix/mcp-bin/meta-cc-mcp` (bare-binary channel). `grep -nE 'plugin-src/bin|REPO_ROOT/bin' scripts/release/verify-release-install.sh` → no code reference (only the doc line saying it is not read).
- The installed bytes are pinned to the release: installed sha256 == bare asset sha256 == package bin sha256 == `checksums.txt` entry = `06753528e6e96041b0267411e90e94c43a09b249562f18f29df79fd02567fc51`; the staged payload lives outside the repo.
- The CodeBuddy e2e's `--release-package` arm uses the package's shipped `bin/meta-cc-mcp` and `.codebuddy-mcp.json`; it does not build from the checkout (no Go toolchain required in that arm).

### AC3 ledger-consumable marker
Every path prints exactly one final stdout line: `install-verify=success ...` (exit 0) or `install-verify=failure` (exit 1, with `CAUSE=install-verify-failed: ...` on stderr; exit 3 + `CAUSE=install-verify-not-evaluable: ...` when it cannot judge). The marker names mode/version/platform/binary sha/hosts.

### Gate wiring + shipping the asserted surfaces
- `pre-release-check.sh` Check 11: verifier present/executable/parsable → pass; if the target version is already published it runs the real verification and blocks on failure; on a fresh (not yet tagged) release it reports **not-evaluated** (warning, never a pass). Observed on `v3.10.0`: check 11.1 pass; 11.2 fail with the same four-host cause as the standalone run above (expected: v3.10.0 predates CodeBuddy).
- `.github/workflows/release.yml` now ships what the verifier asserts: `scripts/launch-mcp.js` (the rows pointed at a launcher the package did not contain), `mcp_config.json`, `.codebuddy-mcp.json`, `.antigravity-plugin/`, and stamps the Claude manifests back to the bare release version (the source tree carries the `-dev` dev carrier, which the launcher would have turned into a nonexistent `v<version>-dev` download). YAML parses (`jobs: build-mcp, build-skills, release, publish-plugin-dist`); `scripts/checks/host-parity-check.sh` → exit 0 (`compatible, checks=42`).
- Regression: `bash tests/integration/codebuddy-e2e.sh --offline` → `PASS: codebuddy isolated-$HOME e2e`; `go test ./internal/release/... ./internal/version/...` → ok.

### Scope note
The real positive arm (a *published* version containing CodeBuddy) is DEPLOY-006's deliverable; this task delivers the gate, proves it passes on a release-shaped payload containing CodeBuddy, and proves it fail-closes on the real published v3.10.0 and on a wrong version. DEPLOY-006's step 3 runs this same script against the real release.

该轴仍暗,理由:本任务是发布安装验证门禁（artifact→install→self-report/四 host 注册行读数），不产出 ADR-007 暗轴的 L_D/L_G 数值读数。

## Touches
- tasks/DEPLOY-005.md
- scripts/release/verify-release-install.sh (new)
- scripts/release/pre-release-check.sh
- tests/integration/codebuddy-e2e.sh
- docs/guides/release-process.md
- .github/workflows/release.yml
