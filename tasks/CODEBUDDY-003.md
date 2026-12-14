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
- [ ] fixture 的 input/output/cache/reasoning token 与 model 出现在 Turn/Session 且可核对。
- [ ] `query_session_signals {type:"tokens", provider:"codebuddy"}` 返回非空记录。
- [ ] 标题/cwd/created/updated 有值且 created≠updated；缺失 usage 为零值、损坏值 fail-closed。

## Definition of Done
- [ ] token 与元数据不再被静默丢弃：fixture 的 input/output/cache/reasoning token 与首个非空 model 解析进 Turn/Session，可在 fixture 上逐项核对。
- [ ] `query_session_signals {type:"tokens", provider:"codebuddy"}` 在 fixture 会话上返回非空记录，且 codebuddy 与 agy 走同一 provider 投影路径。
- [ ] 标题/cwd/created/updated 有值且 created≠updated；缺失 usage 解析为零值，非数值 fail-closed 并带行号；相关单测与 `make test-scoped PKGS=./internal/provider/...` 全绿。

## Touches
- internal/provider/codebuddy/provider.go
- internal/provider/codebuddy/provider_test.go
- internal/mcp/executor/queries/signals.go
- internal/mcp/executor/queries/signals_test.go
- docs/reference/codebuddy-history-model.md
- tasks/CODEBUDDY-003.md