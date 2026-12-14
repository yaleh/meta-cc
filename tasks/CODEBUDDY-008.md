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
- [x] 隔离 e2e 证明 host 以 `META_CC_HOST=codebuddy` 启动 server 并成功只读查询会话。
- [x] 文档与工具描述列出 codebuddy；pitfall checklist 逐项完成。
- [x] 版本 bump 脚本覆盖 codebuddy 全部版本面，发布门禁通过。

## Definition of Done
- [x] 完整 provider 目标达成：CodeBuddy 会话可被 meta-cc 列出、读取并用于分析；验收命令在干净 checkout 可重复。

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

## 验证记录

交付物（commit `2ce3860`）：`scripts/codebuddy-support-acceptance.sh`（AC-002 唯一入口）、`tests/integration/codebuddy-e2e.sh`（隔离 `$HOME` + fixture；`--live` 真实 host）、`internal/release` 三项 CodeBuddy 绑定测试、bump/pre-release 版本面与 Check 9、README/installation/integration 文档及 §1–16 checklist。

逐项证据（均在 task worktree 实跑）：

- AC1 隔离 e2e：`bash tests/integration/codebuddy-e2e.sh` → PASS；managed row 写 `$HOME/.codebuddy/.mcp.json`（stdio + `META_CC_HOST=codebuddy` + launcher），按 host 契约 spawn 后 `initialize`/`tools/list` 干净 JSON-RPC，omitted→codebuddy、`provider="codebuddy"`、`all` 含 codebuddy 且不含另一项目会话、linked tool_use/tool_result、token/model 可见、卸载只删 managed row。live：`META_CC_CODEBUDDY_LIVE_TEST=1 bash scripts/codebuddy-support-acceptance.sh --cwd /data/home/yale/work/meta-cc` → exit 0，10 assertions；真实 CodeBuddy 2.191.1 以 `META_CC_HOST=codebuddy` spawn 并完成 initialize+tools/list+tools/call，列出 1 个真实会话、读取 3 个 user turn（仅打印 id/计数，不打印正文）。
- AC2 文档与工具描述：`internal/mcp/tools` 的 provider 描述由 `selection.Names()` 派生（含 codebuddy，`go test ./internal/mcp/tools/` 绿）；README、`docs/guides/installation.md`（CodeBuddy 安装/验证/隐私/验收）、`docs/guides/integration.md`（Data Sources、host default、项目边界、CodeBuddy Integration Contract、§1–16 checklist）。`TestCodebuddySupportClaimsMatchProviderRegistry` 绑定这些声明。
- AC3 版本面：`bump-plugin-version.sh` 覆盖可选 `plugin-src/.codebuddy-plugin/plugin.json`，并在 bump 后逐个版本面 fail-closed 校验（`--version 3.10.0 --non-interactive` 实跑 → "all shipped version surfaces agree on 3.10.0"）；`pre-release-check.sh` 新增 Check 9（row/版本面/文档/release 测试/installer/AC-002 入口）；`TestCodebuddyVersionSurfaceIsCovered` 绑定。
- 指南 §16：`go test -count=1 ./internal/provider/codebuddy/... ./internal/locator/... ./internal/config/... ./internal/provider/selection/... ./internal/mcp/... ./cmd/mcp-server/... ./internal/release/...` → ok；`go vet ./...` → ok；`make check-docs` → ok；`bash scripts/install/test-codebuddy-mcp.sh` → default arms passed。
- anti-drift：`anti-drift-touches-check.js --task CODEBUDDY-008 --merge-target develop` → OK（8 actual files，全部在 Touches 内）。

ADR-007 dark axis（本任务为文档 + 验收脚本，无 provider 生产代码改动）：

- L_D diff develop...HEAD: docLines=304 codeLines=1006 ratio=0.302 (doc=.md|.txt over `git diff --numstat develop...HEAD`; 新增 .sh 计入 code)
