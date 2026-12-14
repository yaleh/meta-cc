---
id: CODEBUDDY-003
title: "codebuddy: 解析 token/model 与会话元数据，tokens 信号 provider 化"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-002
goal_ac: AC-002
---
## Finding
指南第 8/9 节的 agy 教训：首版只解消息正文，`Turn.TokenUsage`/`Session.Model` 恒为零，`query_session_signals {type:"tokens"}` 永不匹配；`internal/mcp/executor/queries/signals.go` 的 jq 过滤器是 Claude 形状（`.type=="assistant" && .message.usage`）。CodeBuddy 实测在 assistant `message`/`function_call` 的 `providerData.rawUsage` 带 `prompt_tokens`/`completion_tokens`/`prompt_tokens_details.cached_tokens`/`completion_tokens_details.reasoning_tokens`/`prompt_cache_hit_tokens`，`message.usage.cache_read_input_tokens`，以及 `providerData.model`/`requestModelName`；标题来自 `ai-title`/`summary`，cwd 来自 message，created≠updated 可用首末记录时间推导。

## Proposal
把 token 落到 `Turn.TokenUsage` 并 session 级聚合、设置 `Session.Model`（首个非空 model）；从 ai-title/summary/cwd 填会话元数据、created 与 updated 分开；让 tokens 信号投影 provider 感知（复用 agy 同类修复），不为 codebuddy 另造查询语言。

## Plan
1. 解析 usage/model 字段（缺失→零值；非数值 fail-closed 带行号）到 Turn/Session。
2. 会话标题、source/cwd、created/updated 映射；未知枚举保持 unknown。
3. `query_session_signals(type="tokens")` 按 provider 投影规范化记录，codebuddy 与 agy 共用同一路径。
4. fixture 单测 + 信号返回断言；更新 reference 文档与 tokens 工具描述。

## Acceptance Criteria
- [x] fixture 的 input/output/cache/reasoning token 与 model 出现在 Turn/Session 且可核对。
- [x] `query_session_signals {type:"tokens", provider:"codebuddy"}` 返回非空记录。
- [x] 标题/cwd/created/updated 有值且 created≠updated；缺失 usage 为零值、损坏值 fail-closed。

## Definition of Done
- [x] token 与元数据不再被静默丢弃：fixture 的 input/output/cache/reasoning token 与首个非空 model 解析进 Turn/Session，可在 fixture 上逐项核对。
- [x] `query_session_signals {type:"tokens", provider:"codebuddy"}` 在 fixture 会话上返回非空记录，且 codebuddy 与 agy 走同一 provider 投影路径。
- [x] 标题/cwd/created/updated 有值且 created≠updated；缺失 usage 解析为零值，非数值 fail-closed 并带行号；相关单测与 `make test-scoped PKGS=./internal/provider/...` 全绿。

## Evidence
- AC1（fixture 的 input/output/cache/reasoning token 与 model 出现在 Turn/Session 且可核对）：`TestFixtureTurnTokenUsage` 逐 turn 断言 Turn.TokenUsage——turn0 `input_tokens=2800 output_tokens=200 cache_tokens=1536 reasoning_output_tokens=64 aggregate_tokens=3000`、turn1 `900/60/256/12/960`；`TestFixtureSessionMetadata` 断言 Session.Model=`hy4-flash-free`、Session.TokenUsage=`3700/260/1792/76/3960` 且 AggregateSource=`codebuddy:providerData.rawUsage.total_tokens`。读数与 `tests/fixtures/codebuddy/conversation-schema.json` 的 `tokenTotalsDedupedByMessageId`/`perStepTokens` 逐字一致（model-usage 重复步骤按 messageId 去重，未重复计数）。
- AC2（`query_session_signals {type:"tokens", provider:"codebuddy"}` 返回非空记录）：`TestCodebuddyTokenSignalUsesNormalizedPath` 经真实 `HandleQueryTokenUsage` → `providerrecords.Build`/`Normalize` → `providerquery.RunJQ` 返回 2 条 assistant 记录（turn_index 0/1），message.model=`hy4-flash-free`，usage 逐字段 2800/200/1536/64 与 900/60/256/12；`TestCodebuddyTokenSignalExactSession` 覆盖 session_id 快路径。handler 的 jq 过滤器保持 provider 中立（无 codebuddy 分支），codebuddy 与 agy 共用 Normalize 投影路径。
- AC3（标题/cwd/created/updated 有值且 created≠updated；缺失 usage 为零值、损坏值 fail-closed）：`TestFixtureSessionMetadata` 断言 Title=`Fixture: multi-turn tool call`、CWD=`/workspace/example-project`、CreatedAt<UpdatedAt；`TestTitlePriority` 覆盖 ai-title>summary>embedded 与空标题；`TestMissingUsageIsZero` 断言无 usage 时 HasAny()=false；`TestNonNumericTokenFailsClosedWithLine` 对 rawUsage / providerData.usage / function_call.message.usage 三个面均报 `line 2` + 字段名；`TestListSessionsWarnsOnCorruptToken` 断言 listing 面把损坏会话以 line 2/prompt_tokens 诊断记入 WarningRecorder 且只跳过该会话；`TestUsageSurfaceFallbacks`/`TestUsageDedupedByMessageID` 覆盖回退与去重。
- Scoped gate：`make test-scoped PKGS="./internal/provider/..."` 全绿；`go test -short ./internal/mcp/executor/... ./internal/provider/...` 全绿。

## Dark-axis reading (ADR-007)
- L_D codebuddy-tokens: docLines=43 codeLines=315 testLines=582 ratio=0.137 window=develop...HEAD
- L_G importgraph: new_pkgs=0 production_import_edges=0 cycles=0 window=develop...HEAD

## Touches
- internal/provider/codebuddy/provider.go
- internal/provider/codebuddy/provider_test.go
- internal/mcp/executor/queries/signals.go
- internal/mcp/executor/queries/signals_test.go
- internal/mcp/tools/tooldefs_query.go
- docs/reference/codebuddy-history-model.md
- tasks/CODEBUDDY-003.md