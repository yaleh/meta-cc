---
id: gap-agy-provider-locator-parser
title: 实现 agy provider locator parser
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on:
  - gap-agy-mcp-and-session-contract
goal_ac: AC-001
---
## Proposal

在契约任务确认 agy 会话格式后，增加 `agy` provider、locator 和 parser，并贯通 provider registry、选择器、host config、默认 provider 与聚合查询。严格沿用项目的 provider 接口和错误处理约定；解析不支持或损坏的 transcript 时给出可诊断结果，不能把 Claude/Codex 路径或格式套用于 agy。

## Plan

先依据已证实的 agy 数据契约定义定位边界和 parser 输入，再实现 provider 生命周期与统一 conversation 转换。更新 provider selection、META_CC_HOST 校验/default resolver、raw-files registry 和所有依赖 provider 列表的 dispatch；增加 host 默认与 all 聚合的单元测试。

## Evidence

实现（分支 `task/gap-agy-provider-locator-parser`，commit `187d00e`）严格依据 `tests/fixtures/agy/README.md` 与 `conversation-schema.json` 中已证实的字段/位置，未读取或复制用户会话内容。

- 新增 `internal/conversation/provider.go` 的 `ProviderAgy`；`internal/provider/selection` 将 agy 加入唯一 provider 集合（`all` 与 canonical invalid-provider 错误文本随之派生）。
- `internal/config/provider.go` 增加 `HostAgy`/`ValidHosts`/`IsValidHost`，`internal/config/config.go` 的 `META_CC_HOST` 校验改由该集合派生（`META_CC_HOST=agy` 合法，省略 provider 时 Default=agy）。
- 新增 `internal/locator/agy.go`：默认根 `$HOME/.gemini/antigravity-cli`、`META_CC_AGY_ROOT` 覆盖；只暴露契约确认的 `conversation_summaries.db`、`conversations/<id>.db`、`brain/<id>/.system_generated/logs/{transcript,transcript_full}.jsonl`；session id 仅接受 `[A-Za-z0-9][A-Za-z0-9_-]{0,127}` 并对 `../`、绝对路径做词法越界拒绝；`workspace_uris` 首个 `file://` URI 作为项目边界。
- 新增 `internal/provider/agy/provider.go`：实现 `provider.Provider`（ListSessions/GetSession/LoadTurns）；summaries 读 `search_schema_version=3`，会话 DB 读 `PRAGMA user_version=1`，不符即 `ErrUnsupportedVersion` fail-closed；transcript 记录将 USER_INPUT/PLANNER_RESPONSE/SYSTEM_MESSAGE/GENERIC/ERROR_MESSAGE 映射为统一 `conversation.Turn`/`Item`（工具调用与 GENERIC 结果按 ToolCallID 关联）；`truncated_fields` 按契约从 `transcript_full.jsonl` 取回对应 step，缺失即报错；未知 type 以 `ItemKindUnknown` 原样保留。
- 贯通 dispatch/raw-file：`rawfiles.NewRegistry` 注册 agy 并新增 `SelectAgyFiles`；`discovery`/`metadata` 的 provider 列表、`querysessions` 的 provider switch 均加入 agy（agy provider 以项目边界构造，避免跨项目聚合）。
- 测试：`internal/provider/agy/provider_test.go` 覆盖 summaries 列举、项目边界、文件回退、版本拒绝、工具调用/结果解析、quoted args、损坏 JSON、权限拒绝、路径逃逸、truncated→full、未知 type、registry `all` 三 provider 来源保留，并用获授权样本 `tests/fixtures/agy/transcript-user-input-sample.jsonl` 走会话列举→指定 session 加载→统一记录读取。locator/selection/config/rawfiles/discovery 测试同步更新。

验证命令与结果（本 worktree 内实际执行）：

- `go test ./internal/provider/agy/... ./internal/locator/... ./internal/provider/selection/... ./internal/config/...` → ok（4 包）
- `go test ./internal/provider/... ./internal/mcp/query/discovery/...` → ok（含 rawfiles/records/discovery/metadata/providerdispatch）
- `go test ./internal/mcp/...` → ok（全部 MCP 包）
- `go test ./internal/analysis/... ./internal/query/... ./internal/ftsindex/... ./cmd/...` → ok
- `go vet ./internal/... ./cmd/...` → exit 0；`gofmt -l internal/ cmd/` → 无输出

该轴仍暗,理由:本任务新增 provider/locator 包并重接 dispatch，但未运行 archguard 的 L_D/L_G 读数，未取得本任务作用域内可复现的分层读数。

## Acceptance Criteria

- [x] 选择器接受 `agy`，错误提示列出有效 provider；`META_CC_HOST=agy` 有效且省略 provider 时解析为 `agy`。
- [x] agy host 的显式 `provider: all` 包含 Claude、Codex 与 agy，各 provider 数据仍保持各自 schema/来源。
- [x] locator 仅接受经契约确认的会话位置和项目边界；parser 将经确认的 user/assistant/tool 记录转换为统一 conversation 类型。
- [x] 未支持版本、损坏记录、权限拒绝和路径逃逸均有可诊断且 fail-closed 的行为。
- [x] 对应 Go 包测试通过，且 provider registry、dispatch 和 raw-file 路径无遗漏。

## Definition of Done

- [x] provider/locator/parser 在真实 provider 接口中可被调用，而非只有独立 parser 文件。
- [x] 针对至少一个 agy 官方或获授权样本完成会话列举、指定 session 加载和统一记录读取。
- [x] `go test` 覆盖新增逻辑和 host/default/all 决策，完整测试命令及结果写入任务证据。

## Touches

- tasks/gap-agy-provider-locator-parser.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/locator/agy.go
- internal/locator/agy_test.go
- internal/config/provider.go
- internal/config/provider_test.go
- internal/config/config.go
- internal/provider/selection/selection.go
- internal/provider/selection/selection_test.go
- internal/provider/rawfiles/rawfiles.go
- internal/provider/rawfiles/rawfiles_test.go
- internal/provider/rawfiles/rawfiles_host_default_test.go
- internal/provider/registry.go
- internal/conversation/provider.go
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/query/discovery/discovery.go
- internal/mcp/query/discovery/discovery_test.go
- internal/mcp/query/discovery/metadata/metadata.go
- internal/mcp/query/discovery/metadata/metadata_test.go
- internal/mcp/query/discovery/providerdispatch/providerdispatch_test.go