---
id: gap-agy-end-to-end-support
title: 端到端验收并发布 agy 支持
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on:
  - gap-agy-provider-fixtures-and-tests
  - gap-agy-native-mcp-installation
goal_ac: AC-001
---
## Proposal

在契约、provider/parser、fixture 测试和 MCP 安装配置全部完成后，做真实 agy host 的端到端验收，补齐用户文档及发布一致性校验。验证同一安装从初始化到真实 provider 查询的完整体验，并明确 MCP client 连通与 transcript provider 支持的区别。

## Plan

在隔离 agy 配置中安装 MCP 接入，启动并验证工具发现；从 agy 发起只读 meta-cc 查询，覆盖省略 provider、显式 `agy` 和 `all`。执行 provider、安装、MCP 集成、发布元数据和文档检查；修正文档中的 host badge、支持清单及安装说明，使其不夸大未经支持的官方插件/skill 能力。

## Evidence

### 环境与实现（worktree `task/gap-agy-end-to-end-support`，commit `1bdb9af`）

- agy `1.5.28`（`agy --version`）；`agy usage` 报告 Gemini Models Weekly Limit Remaining 0%，reset `2026-12-13T23:25:37Z`。配额耗尽只影响**新的 model turn**：agy 1.5.28 仍会创建 conversation、spawn MCP servers 并完成 `initialize`/`tools/list`（本任务实测）。因此只读查询在同一配置行上由验收 harness 直接发起（与既有 `scripts/install/test-agy-mcp.sh --live` 的 real-server arm 同一机制），不依赖计费 model turn；model-driven `call_mcp_tool` 路径另由既有 synthetic 会话证据支持。
- 新增 `tests/integration/agy-e2e.sh`：隔离 `$HOME`（只复制 OAuth token）→ installer 写入 managed row → 真实 agy 启动 → 校验 spawn env/cwd、`initialize`/`tools/list`、clean JSON-RPC stdout → omitted/`agy`/`all` 只读查询 → 读取含 tool_use/tool_result 的真实 agy 会话 → uninstall 只删 managed row 并保留无关设置。
- 新增 `docs/reference/agy-history-model.md`；更新 README（host badge、支持清单、数据源、文档链接、agy 安装方法）、`docs/guides/integration.md`（agy 已是 session provider、数据源表、隐私要求、observed `PLANNER_RESPONSE`/`GENERIC` 行形、验收命令）与 `docs/guides/installation.md`（e2e 命令、数据隐私）。
- `internal/release/consistency_test.go`：agy plugin manifest 版本纳入 release 版本一致性；新增 agy plugin MCP config（`META_CC_HOST=agy` + 相对 launcher）与 docs↔provider registry（`provider: "agy"`、`META_CC_AGY_ROOT`、禁止重回 "not yet a session provider"）检查。
- `scripts/release/pre-release-check.sh`：新增 Check 8（agy manifest/version、MCP config、docs、release tests、installer tests）。

### AC1 — agy 实际启动 meta-cc MCP + initialize/tools/list + 只读查询

命令：

```bash
bash tests/integration/agy-e2e.sh --cwd /data/home/yale/work/meta-cc \
  --session 802b30f6-831b-4f2e-be52-637a5453ed65
```

关键输出：

```text
agy-e2e: agy version: 1.5.28
agy-e2e: agy session exit=3 (a quota/model error is expected and tolerated)
OK: agy spawned the configured row with META_CC_HOST=agy at the session cwd
OK: agy completed initialize + tools/list
OK: meta-cc advertised query_sessions over a clean JSON-RPC stdout
```

spawn 记录由 tee launcher 写出：`META_CC_HOST=agy`、`cwd` = agy session workspace、`META_CC_MCP_BINARY` 从父环境继承；`initialize`/`tools/list` 由 agy 自己发出，stdout 无非 JSON 行。只读查询在同一 managed row 上成功（见 AC2）。

### AC2 — 同一真实 agy MCP 的 omitted / agy / all

```text
OK: omitted provider -> agy (5 record(s), e.g. 8ecd061d-196b-4f50-a6f7-7c1ee22c424e)
OK: provider=agy returned 12 agy record(s)
OK: provider=all included agy (providers: agy, claude, codex)
```

查询经由 installer 写入的同一行（`node <launcher>` + `META_CC_HOST=agy`），只读 `tools/call` 为 harness 发起（quota 只影响新 model turn）。

### AC3 — 端到端读取含工具调用/结果的 agy 会话

```text
OK: read session 802b30f6-831b-4f2e-be52-637a5453ed65: tool_use=call_mcp_tool tool_result status=success (contents not printed)
```

该会话是本项目既有 synthetic probe 会话（prompt 要求调用 quay MCP `task_list`），非用户个人会话；脚本只输出 session id、tool name、status，不输出消息正文。另从该 transcript 记录到已观测的 `PLANNER_RESPONSE.tool_calls` 与 `GENERIC` 行形（已写入 integration.md），证明 model-driven `call_mcp_tool` 路径存在且可被 provider 还原为 tool_use/tool_result。

### AC4 — Go / 安装 / MCP / 发布一致性检查

```text
$ go test ./internal/release/... ./internal/provider/agy/... ./internal/locator/... \
    ./internal/config/... ./internal/provider/selection/... ./cmd/mcp-server/... -count=1
ok  github.com/yaleh/meta-cc/internal/release              0.031s
ok  github.com/yaleh/meta-cc/internal/provider/agy         0.202s
ok  github.com/yaleh/meta-cc/internal/locator              0.053s
ok  github.com/yaleh/meta-cc/internal/config               0.003s
ok  github.com/yaleh/meta-cc/internal/provider/selection   0.002s
ok  github.com/yaleh/meta-cc/cmd/mcp-server                3.904s

$ go test ./internal/mcp/... ./internal/provider/... ./cmd/... -count=1
EXIT=0（全部包 ok）

$ bash tests/scripts/install-agy-mcp.test.sh
agy install tests: pass 46 fail 0 skip 1

$ make check-docs
=== Documentation Contract Check (DIR-078) ===
ok  github.com/yaleh/meta-cc/internal/release  0.031s
check-docs exit=0

$ go vet ./internal/release/... ./internal/provider/agy/... ./internal/locator/... ./cmd/mcp-server/...
exit 0
```

### AC5 — 文档边界、配置步骤、隐私；技能/插件符合 agy 官方能力

- README：host badge 增加 agy；数据源与 provider 列表加入 agy；新增 agy 安装方法；Key Features 更新为三 host；链接 agy History Model / agy Integration Contract。
- integration.md：明确 agy 已是 session provider（`provider: "agy"`、host 默认 agy、`all` 含 agy）；新增 Data privacy requirements；记录 quota 限制与 observed transcript 形状；不再保留 "not yet a session provider"。
- installation.md：三种 scope、幂等/升级/卸载、e2e 命令、Data privacy。
- 官方能力：`./scripts/install/install-agy-mcp.sh --scope plugin --dry-run` → `✔ Validation passed`，`skills 3 · agents 0 · rules 0 · hooks 0 · mcpServers 1`；agy plugin 无 slash commands，未伪造。

### DoD — 隔离重复、发布一致、证据与限制

- 隔离配置重复 install → tool discovery → agy 查询 → uninstall 全部通过；重复 install 字节一致（sha256 相同）；无关 server 与未知顶层键保留。
- 文档与 release metadata 一致：`go test ./internal/release/...`（含 agy 版本/配置/文档检查）与 `make check-docs` 通过。
- 已知限制：新 model turn 受 Gemini 周配额 429（reset `2026-12-13T23:25:37Z`）；transport/只读查询验收不依赖 model turn；model-driven `call_mcp_tool` 由既有 synthetic 会话证据支持；SQLite protobuf 字段名仍未文档化。

## Acceptance Criteria

- [x] agy 实际启动 meta-cc MCP，进程环境为 `META_CC_HOST=agy`，initialize/tools/list 和只读查询成功。
- [x] 同一真实 agy MCP 实测省略 provider 选择 agy、显式 provider=agy 查询 agy 会话、provider=all 集合含 agy。
- [x] 端到端读取至少一个经授权或官方来源的 agy 会话样本，包含工具调用/结果；不只测试连接成功或 fixture 单元测试。
- [x] 完整相关 Go 测试、MCP/安装脚本测试和发布一致性检查通过，记录可复现命令和输出。
- [x] README、安装和集成文档准确说明 agy 支持边界、配置步骤和数据隐私要求；技能/插件声明符合 agy 官方能力。

## Definition of Done

- [x] 从干净或隔离配置重复完成安装、工具发现、agy 会话查询和卸载，且不覆盖无关用户设置。
- [x] 文档与实际安装包/发布元数据一致；支持声明有端到端证据。
- [x] 任务证据记录测试、实际 agy 查询、provider/default/all 结果以及已知限制；不得代替正常 Quay gate 自动完成 task。

## Dark Axis

该轴仍暗,理由:本任务仅新增验收脚本、文档与发布一致性测试，未改变生产模块依赖边，无本任务可测的 L_D/L_G 新读数。

## Touches

- tasks/gap-agy-end-to-end-support.md
- README.md
- docs/guides/installation.md
- docs/guides/integration.md
- docs/reference/agy-history-model.md
- internal/release/consistency_test.go
- scripts/release/pre-release-check.sh
- tests/integration/agy-e2e.sh