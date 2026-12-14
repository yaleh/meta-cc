---
id: CODEBUDDY-008
title: "codebuddy: 隔离 e2e 验收、文档与发布一致性、最终验证"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-005
  - CODEBUDDY-006
  - CODEBUDDY-007
goal_ac: AC-002
---
## Finding
指南第 15/16 节要求 fixture + 隔离 `$HOME` 的 e2e + 文档 + 发布一致性。agy 的 `GOAL-001/AC-001` 以 `scripts/agy-support-acceptance.sh` 为唯一验收入口；版本面漏改曾让发布门禁不可通过（`bump-plugin-version.sh` 曾漏 agy manifest）。

## Proposal
提供 codebuddy 端到端验收脚本（真实 host 通过 MCP 只读 initialize/tools/list/tools/call，钉 `META_CC_HOST=codebuddy`，断言会话可列可读），README/Installation/Integration 文档，`docs/reference/codebuddy-history-model.md` 链接，并保证所有版本面由 bump 脚本同步。

## Plan
1. 隔离 `$HOME` + fixture 的 e2e：initialize/tools/list、只读 tools/call、omitted→codebuddy、`provider:"codebuddy"`、`all` 含 codebuddy。
2. 文档同步：README、installation、integration、pitfall checklist。
3. 发布一致性：`internal/release/consistency_test.go`、`scripts/release/pre-release-check.sh`、`scripts/release/bump-plugin-version.sh` 覆盖 codebuddy 所有版本面。
4. 跑指南第 16 节验证命令：`go test`/`go vet`/`make check-docs`/install/e2e 脚本。

## Acceptance Criteria
- [ ] 隔离 e2e 证明 host 以 `META_CC_HOST=codebuddy` 启动 server 并成功只读查询会话。
- [ ] 文档与工具描述列出 codebuddy；pitfall checklist 逐项完成。
- [ ] 版本 bump 脚本覆盖 codebuddy 全部版本面，发布门禁通过。

## Definition of Done
- [ ] 完整 provider 目标达成：CodeBuddy 会话可被 meta-cc 列出、读取并用于分析；验收命令在干净 checkout 可重复。

## Touches
- scripts/codebuddy-support-acceptance.sh
- tests/integration/codebuddy-e2e.sh
- README.md
- docs/guides/installation.md
- docs/guides/integration.md
- internal/release/consistency_test.go
- scripts/release/pre-release-check.sh
- scripts/release/bump-plugin-version.sh
- tasks/CODEBUDDY-008.md
