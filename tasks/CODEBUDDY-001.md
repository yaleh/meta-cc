---
id: CODEBUDDY-001
title: "codebuddy: 确认会话存储/记录契约并提交脱敏 fixture 与 reference 文档"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
---
## Finding
按 `docs/guides/adding-a-coding-agent.md` 第 1 节，动手前必须产出数据契约证据。本机实测：会话根目录 `~/.codebuddy/projects/<encoded-cwd>/<sessionId>.jsonl`，`encoded-cwd` 与 `internal/locator/path/hash.go:18` 的 `PathToHash` 同规则（`/`→`-`，去前导 `-`，如 `/data/home/yale/work/meta-cc`→`data-home-yale-work-meta-cc`）；另有 `~/.codebuddy/{sessions,traces,file-history,local_storage}/` 与 `history.jsonl`，但**未发现 agy/codex 那样的 summaries DB**，元数据只能从 JSONL 自身取。

实测记录类型：`session-meta`（`meta["codebuddy.ai/hostKind"]`、`contextWindow`）、`message`（user `input_text` / assistant `output_text`，`cwd`，assistant 带 `providerData.model` 与 `rawUsage`）、`reasoning`（`rawContent[].reasoning_text`）、`function_call`（`callId`/`name`/`arguments` JSON 字符串/`providerData.rawUsage`）、`function_call_result`（`callId` 与 call 配对、`status`、`output.text`）、`summary`、`ai-title`、`context-usage`、`file-history-snapshot`。未发现版本或 schema 版本标记 → 记为 unknown，不得编造。真实用户数据须先脱敏。

## Proposal
产出 `docs/reference/codebuddy-history-model.md`（已知/未知分列，含 override 候选 `META_CC_CODEBUDDY_ROOT` 与 host 注册方式），并提交 1–2 个脱敏 fixture（覆盖多轮、tool call/result 配对、token/model、未知记录类型），让后续 locator/provider 仅依赖 fixture 开发。

## Plan
1. 枚举宿主机真实目录与多条会话，确认路径/记录/配对/usage 字段；未知项显式写 unknown。
2. 编写 `docs/reference/codebuddy-history-model.md`。
3. 生成脱敏 fixture 到 `tests/fixtures/codebuddy/`（README + schema + 至少 basic/多轮样本）。
4. 在 `scripts/checks/check-fixtures.sh` 或测试注册 cleanup，确认无真实用户数据入库。

## Acceptance Criteria
- [ ] reference 文档逐项覆盖根路径、override、记录形状、tool 配对、usage/model、版本未知。
- [ ] fixture 含 tool_call/tool_result 与 token 字段，可被后续 parser 单测直接消费。
- [ ] 真实数据已脱敏；未知项没有被填成猜测值。

## Definition of Done
- [ ] 后续 locator/provider 实现任务仅依赖 `tests/fixtures/codebuddy/` 的脱敏 fixture 与 `docs/reference/codebuddy-history-model.md`，即可完成开发与回归，无需再读取任何真实 CodeBuddy 会话数据。

## Touches
- docs/reference/codebuddy-history-model.md (new)
- tests/fixtures/codebuddy/README.md (new)
- tests/fixtures/codebuddy/conversation-schema.json (new)
- tests/fixtures/codebuddy/session-basic.jsonl (new)
- tasks/CODEBUDDY-001.md
