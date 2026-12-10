---
id: gap-agy-provider-fixtures-and-tests
title: 增加 agy fixture 和集成测试
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on:
  - gap-agy-provider-locator-parser
goal_ac: AC-001
---
## Proposal

以官方 agy 会话样本或明确授权并脱敏的真实数据建立小型、可追溯 fixture 集，验证 provider/locator/parser 和 MCP 查询端到端行为。fixture 必须保留解析所需结构并剔除凭据、个人内容及无关字段；其来源、授权和脱敏方式要可审计。

## Plan

在契约和 provider 实现落地后，从获准样本提取最小覆盖集，覆盖正常多轮对话、工具调用与结果、缺失可选字段、损坏行和不支持版本。新增 Go provider 测试与 MCP 查询集成测试，断言 session 列举、单会话加载、工具调用/结果及失败诊断。

## Acceptance Criteria

- [x] fixture README 记录来源类别、授权状态、脱敏步骤、格式版本和字段保留理由；fixture 不含秘密或可识别用户内容。
- [x] 测试覆盖会话发现、解析的 user/assistant 内容、工具调用和结果，以及损坏/未知版本的可预期错误行为。
- [x] MCP 集成测试以 `provider: "agy"` 查询 fixture-backed 会话，并验证统一输出；省略 provider 默认 agy 和 `provider: "all"` 包含 agy 有断言覆盖。
- [x] `go test ./internal/provider/agy/... ./internal/locator/... ./cmd/mcp-server/...` 通过。

## Definition of Done

- [x] fixture 被真实 provider 与 MCP 查询路径消费，不只是存放在测试目录。
- [x] 所有样本均有授权/来源证据且完成敏感信息扫描；没有未经同意收集真实用户会话。
- [x] 测试可在干净 checkout 中重复运行，并证明成功查询和错误诊断两条路径。

## Evidence

- README（tests/fixtures/agy/README.md）新增 “Fixture set” 小节，显式记录 Source category（synthetic，依据 conversation-schema.json 的 documentedFields/Types，非实测 wire sample）、Authorization status（GOAL-001 授权、本任务自撰内容、未读取/复制真实用户会话）、Redaction steps、Format version（agy 1.5.28 / 2026-12-10）与 Field retention rationale；未删除原有 provenance/unknowns（429 未知项仍保留）。
- 敏感扫描：`TestFixtureFilesContainNoSecretsOrHostPaths` + 既有 `TestFixturesContainNoHostSpecificPaths` 对两个新 fixture 断言无主机路径/凭据标记，并以控制 token 防止空文件假绿。
- Provider 层：`TestFixtureSessionDiscovery`、`TestFixtureSessionBasicParsesMultiTurn`、`TestFixtureSessionToolsParsesCallsAndResults`、`TestFixtureMissingOptionalFieldsParse`、`TestFixtureMalformedLineFailsClosed`（line-numbered malformed JSON）、`TestFixtureUnsupportedConversationVersionFailsClosed`（ErrUnsupportedVersion，user_version=2）、`TestProviderIntegrationConsumesFixturesEndToEnd`（真实 provider + records.Normalize 统一记录）、`TestProviderIntegrationProjectBoundaryExcludesOtherWorkspace`。
- MCP 层：`TestAgyMCPExplicitProviderQueriesFixtures`（provider=agy 的 query_sessions/query_session_content 统一输出：user/assistant/tool_use/tool_result、provider/session_id/turn_id/seq）、`TestAgyMCPOmittedProviderDefaultsToAgy`、`TestAgyMCPProviderAllIncludesAgy`、`TestAgyMCPDiagnosesDamagedAndUnsupportedSessions`（损坏与不支持版本仍返回有效记录并在 warnings 具名诊断）。
- `go test ./internal/provider/agy/... ./internal/locator/... ./cmd/mcp-server/...` → 三个包全部 ok；新增测试以 `-count=1 -v` 全 PASS。测试只读提交的 fixture 字节并用 t.TempDir 物化 agy store，可在干净 checkout 重复运行。

## Dark Axis

该轴仍暗,理由:本任务仅新增 fixture 与测试，未改变 provider/parser 的生产结构，架构轴无新读数。

## Touches

- tasks/gap-agy-provider-fixtures-and-tests.md
- tests/fixtures/agy/README.md
- tests/fixtures/agy/session-basic.jsonl (new)
- tests/fixtures/agy/session-tools.jsonl (new)
- internal/provider/agy/fixture_test.go (new)
- internal/provider/agy/provider_integration_test.go (new)
- cmd/mcp-server/agy_integration_test.go (new)