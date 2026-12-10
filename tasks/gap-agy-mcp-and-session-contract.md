---
id: gap-agy-mcp-and-session-contract
title: 确认 agy MCP 与会话数据契约
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on: []
goal_ac: AC-001
---
## Proposal

在实现 provider 前，确认当前 agy 官方支持的 MCP server 注册方式、配置作用域、启动环境传递、cwd/workspace 发现行为，以及会话数据的官方存储和 transcript schema。将结论区分为已验证事实、文档事实和未知项；若契约无法确认，记录阻塞及可接受的数据获取方案，不推测路径或格式。

## Plan

检查 agy 官方文档和可用接口；构建隔离配置探针，验证 MCP initialize/tools/list 与只读调用，并确认 `META_CC_HOST=agy` 可被服务端读取。仅使用官方导出或用户明确授权的脱敏样本，建立格式证据和数据来源记录。

## Evidence

### 环境与探针（2026-12-10）

- `agy --version` = `1.5.28`；`agy usage` = `Gemini Models Weekly Limit Remaining 0%`，重置 `2026-12-13T23:25:37Z`。
- 探针：`internal/provider/agy/fixture_contract_test.go`（非 live 契约测试 + opt-in live probe）。
- live 探针会快照 `~/.gemini/config/mcp_config.json` 并在退出路径按字节恢复；多次运行前后 `sha256` 均为 `6a7907…5a6d`，探针 server 的 tool cache 目录也由测试清理。
- `META_CC_AGY_LIVE_PROBE=1 go test ./internal/provider/agy -run TestLiveAgyContract -v` → PASS（4.6 s）。
- `go test ./internal/provider/agy/...`、`go vet ./internal/provider/agy/...`、`make test-scoped PKGS=./internal/provider/agy/...` 均通过。

### AC1 — MCP 注册/作用域/cwd/env 文档化并由探针核验

- 注册：`agy mcp add [--type stdio|http] [--env K=V ...] <name> <command|url> [args...]`；flags 必须在 name 之前；写入 `$HOME/.gemini/config/mcp_config.json` 的 `mcpServers.<name> = {command,args,env,disabled}`。
- 作用域：user 级（已验证，会话会 spawn）；workspace `<workspace>/.agents/mcp_config.json`（已验证，会话 spawn，但 `agy mcp list` 不显示）；plugin 级（官方文档，本任务未实测）。
- cwd：会话 cwd = 启动目录（`init.init.cwd` = 探针 `process.cwd()`）；user 级 server 默认继承会话 cwd；显式 `cwd` 生效（实测 `/tmp`），但子进程 `PWD` 仍是会话目录。
- env：`env` map 注入，父环境（`HOME`/`PATH`）仍继承；`META_CC_HOST=agy` 在 server 进程内可读。
- 隔离配置：`$HOME` 可隔离全局 MCP 配置（`GEMINI_HOME` / `XDG_CONFIG_HOME` 单独覆盖未重定向）。

### AC2 — transcript 字段/形态/版本/来源

- 存储：`~/.gemini/antigravity-cli/conversation_summaries.db`（`search_schema_version=3`）与 `conversations/<conversation_id>.db`（`PRAGMA user_version=1`，WAL）；transcript 在 `brain/<conversation_id>/.system_generated/logs/transcript.jsonl` / `transcript_full.jsonl`。
- 逐字段证据表见 `tests/fixtures/agy/README.md`；存储 schema 与观测枚举见 `conversation-schema.json`。
- 实测 message 行：`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"<USER_REQUEST>…"}`（已脱敏，见 `transcript-user-input-sample.jsonl`）。
- SQLite `steps` 观测：`(idx 0, step_type 14, status 3)`、`(idx 1, step_type 17, status 3)`；与同一 run 的 stream-json `user_input` / `error_message` 交叉映射为 14→USER_INPUT、17→ERROR_MESSAGE。
- 版本标识：`agy --version`、summaries `search_schema_version`、conversation `PRAGMA user_version`、`app_data_dir`。
- 工具调用形态：`PLANNER_RESPONSE` 携带 `tool_calls: [{name,args}]`、结果行为 `GENERIC`，来自 agy 自带文档/消费者代码（`builtin/skills/run-workflow/SKILL.md`、`builtin/plugins/swarm/.../main.mjs`）；**未捕获真实工具行样本**（配额 429），已标为未知，不伪造 fixture。

### AC3 — 未知项与 provider 边界

- 文档明确区分「MCP 可连接」与「session provider 支持」：`agy` 仍不是 provider，`provider: "agy"` 不被接受，`all` 不包含它。
- 未知项已列：PLANNER_RESPONSE/GENERIC 行形状、SQLite protobuf 字段名、plugin 级激活、enabledTools/disabledTools/eager 注入效果、`--add-dir`/`--project` 行为、ConversationService 外部可用性、IDE app data 布局。

### AC4 — 授权与脱敏

- 仅使用本任务自行创建的 synthetic 会话（`agy -p "Reply with: ok"`，内容由本任务撰写）；未读取或复制任何既有用户会话内容。
- 配置/存储只做结构性检查（路径、表/列名、JSON key、行索引、枚举值）。
- fixture 已删除环境相关块并将绝对路径模板化为 `$HOME` / `<workspace>`；测试 `TestFixturesContainNoHostSpecificPaths` 防止回归。

### DoD — 复现、样本、只读调用

- 复现：`docs/guides/integration.md` 的 “Google Antigravity (agy) Integration Contract” + `internal/provider/agy/fixture_contract_test.go`；live probe 为 opt-in，非 live 契约测试默认随 suite 运行。
- 样本：`tests/fixtures/agy/transcript-user-input-sample.jsonl`（授权、脱敏）可驱动下一阶段 message parser；工具行形状缺失已按任务定义以明确阻塞证据结束，未伪造 fixture。
- 只读发现与调用：agy 在隔离/已登记配置中 spawn server，完成 `server/discover → initialize → tools/list` 并写出 tool schema；由于账户配额为 0（429，重置 `2026-12-13T23:25:37Z`），模型驱动的 `call_mcp_tool` 未发生。探针以同一注册行、同一实测 spawn cwd 执行 `initialize → tools/list → tools/call`，返回 `probe:contract-ok`。**明确区分**：探针侧只读调用已验证；agy 模型自行发起调用仍为文档事实、未实测。

该轴仍暗,理由:本任务只新增文档、夹具与契约测试，未新增生产模块依赖边，L_D/L_G 没有本任务可测的新读数。

## Acceptance Criteria

- [x] 文档化 agy MCP 注册命令、配置作用域、cwd/workspace 语义及环境变量传递，并由可重复探针核验可观测行为。
- [x] 记录 agy transcript 的字段、消息/工具调用形态、版本标识和数据来源；每个字段均有官方文档或获授权样本证据。
- [x] 未确认的路径/schema 明确标为未知；没有把 MCP 可连接误称为 session provider 支持。
- [x] 验证过程未访问未经授权的用户数据，且产生可复核的样本授权/脱敏说明。

## Definition of Done

- [x] 契约结论可被另一位开发者从记录的文档和探针独立复现。
- [x] 至少一个经授权或官方来源的真实格式样本可驱动下一阶段 parser 设计；若无法获得，任务以明确阻塞证据结束，而不是伪造 fixture。
- [x] agy MCP 在隔离配置中完成只读工具发现与调用，记录启动环境、cwd 和结果。

## Touches

- tasks/gap-agy-mcp-and-session-contract.md
- docs/guides/integration.md
- internal/provider/agy/fixture_contract_test.go
- tests/fixtures/agy/README.md
- tests/fixtures/agy/conversation-schema.json
- tests/fixtures/agy/transcript-user-input-sample.jsonl