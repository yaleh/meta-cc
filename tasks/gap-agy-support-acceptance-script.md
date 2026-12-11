---
id: gap-agy-support-acceptance-script
title: "agy: GOAL-001 的验收脚本 scripts/agy-support-acceptance.sh 从未提交，目标/AC 仍
  active/draft"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on: []
goal_ac: AC-001
---
## Finding
`goals/AC-001-完整-agy-支持可实测验收.md:7` 的 `criterion` 是 `bash scripts/agy-support-acceptance.sh`，但该脚本**从未提交**：`git log --all -- scripts/agy-support-acceptance.sh` 无输出，`find . -name agy-support-acceptance.sh` 无结果。`goals/GOAL-001-完整支持-google-antigravity-会话分析.md` 仍是 `status: active`，`goals/AC-001-…` 仍是 `status: draft`。现有 `tests/integration/agy-e2e.sh` 覆盖 live 端到端，但不是 AC-001 指定的入口，因此目标级验收不可复现。

## Proposal
实现 `scripts/agy-support-acceptance.sh` 作为 AC-001 的唯一可重复入口：默认离线臂（provider/locator 单测、release 一致性、installer 测试），`META_CC_AGY_LIVE_TEST=1` 时追加 live 臂（隔离 `$HOME`、真实 agy spawn、initialize/tools/list、omitted/agy/all 只读查询、卸载）。任一断言失败必须非零退出。

## Plan
1. 复用 `tests/integration/agy-e2e.sh` 的隔离 `$HOME` 与 managed-row 机制，避免写真实用户配置。
2. 离线臂：`go test ./internal/provider/agy/... ./internal/locator/... ./internal/release/... ./cmd/mcp-server/...` + `bash tests/scripts/install-agy-mcp.test.sh`。
3. live 臂：断言 `META_CC_HOST=agy`、agent 默认 provider=agy、显式 `provider:"agy"`、`provider:"all"` 含 agy，并读取一个含 tool_use/tool_result 的会话。
4. 接入 `scripts/release/pre-release-check.sh` 的 agy 检查（可选但推荐），并在 `docs/guides/integration.md` 记录命令。
5. 实际运行两臂并记录 exit 0 输出；通过 goal ABI 推进 AC-001，再按独立证据裁决 GOAL-001。

## Acceptance Criteria
- [x] 脚本存在、可执行，`bash scripts/agy-support-acceptance.sh` 在干净 checkout 退出 0。
- [x] 覆盖 omitted→agy、显式 `provider:"agy"`、`provider:"all"` 含 agy、会话列举+读取、安装/卸载、release 一致性；失败路径非零。
- [x] `META_CC_AGY_LIVE_TEST=1 bash scripts/agy-support-acceptance.sh` 退出 0，并输出结构化断言（session id/tool name/status，不打印正文）。
- [x] 验收证据写入任务；AC-001 状态按 ABI 更新，GOAL-001 独立裁决。

## Definition of Done
- [x] 另一位开发者可用一条命令在干净 checkout 复现。
- [x] AC-001 不再 draft，GOAL-001 的裁决有可复核证据。
- [x] 文档记录脚本入口与 live 开关。

## 验证记录
实现提交：`610f454`（worktree `task/gap-agy-support-acceptance-script`，基于 `develop` `cc6e1c1`）。2026-12-11 实测。

- offline：`bash scripts/agy-support-acceptance.sh` → exit 0，4.2s，3/3 断言：
  - `ok 1 - offline: provider/locator/release/mcp-server Go tests`
  - `ok 2 - offline: release consistency (agy plugin 3.10.0 == release 3.10.0; MCP config pins META_CC_HOST=agy)`
  - `ok 3 - offline: installer/verifier tests (agy install tests: pass 46 fail 0 skip 1)`
- live：`cd /data/home/yale/work/meta-cc && META_CC_AGY_LIVE_TEST=1 bash <worktree>/scripts/agy-support-acceptance.sh` → exit 0，14 断言（agy 1.5.29）：
  - `OK: agy spawned the configured row with META_CC_HOST=agy at the session cwd`
  - `OK: agy completed initialize + tools/list`
  - `OK: omitted provider -> agy (5 record(s), e.g. 8ecd061d-196b-4f50-a6f7-7c1ee22c424e)`
  - `OK: provider=agy returned 12 agy record(s)`
  - `OK: provider=all included agy (providers: agy, claude, codex)`
  - `OK: read session 8ecd061d-196b-4f50-a6f7-7c1ee22c424e: tool_use=run_command tool_result status=success (contents not printed)`
  - `OK: install preserved unrelated servers and unknown top-level keys`；`OK: uninstall removed only the managed row`
  - agy 模型回合被限流（exit 3）不影响上述传输/读取断言，e2e 明确记录并容忍。
- 失败路径非零：`PATH=/usr/bin:/bin bash scripts/agy-support-acceptance.sh` → exit 2（`MISSING: the Go toolchain is required`）；`bash scripts/agy-support-acceptance.sh --live --cwd /nonexistent-boundary` → exit 5（`not ok 4 - live: --cwd is not a directory`）。
- AC-001（ABI，store 方言）：draft→active（activation 实跑 criterion，pass）→achieved；`node quay.js goal gate AC-001 --timeout 600000 --root <worktree>` → `verdict: "pass"`，GateEvent `244542bf-bd93-4e75-9c95-e980635b0d7f`，treeSha `71e9c0a6f66286a8658fc7fba5088a368e1e6f93`。
- GOAL-001：按自身 Acceptance 独立裁决为 achieved（只由 AC-001 判定；live 臂同时覆盖 Provider contract 四条）。statusLog reason 记录于 `F692617` 提交。
- `docs/guides/integration.md` 记录入口、`--cwd/--session`、live 开关与退出码；`pre-release-check.sh` Check 8.6 保证入口文件存在/可执行/可解析。

ADR-007 暗轴：
- 该轴仍暗,理由:本任务只补齐验收脚本与文档，不产生可数值化的 L_D/L_G 读数

## Touches
- tasks/gap-agy-support-acceptance-script.md
- scripts/agy-support-acceptance.sh (new)
- tests/integration/agy-e2e.sh
- scripts/release/pre-release-check.sh
- docs/guides/integration.md
- goals/AC-001-完整-agy-支持可实测验收.md
- goals/GOAL-001-完整支持-google-antigravity-会话分析.md