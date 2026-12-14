---
id: CODEBUDDY-002
title: "codebuddy: provider identity + locator + JSONL parser/provider 核心"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-001
goal_ac: AC-002
---
## Finding
`internal/provider/interface.go:9` 的 Provider 是 4 方法契约（ID/IsAvailable/ListSessions/GetSession/LoadTurns）。`internal/conversation/provider.go` 已有 ProviderAgy 单文件先例；`internal/locator/agy/agy.go` 的 `validateRootAndID` 与 root override 模式可复用。CodeBuddy 的 encoded-cwd 与 `path.PathToHash` 同规则，但须去前导 `-`；无 summaries DB，ListSessions 只能扫 `.jsonl`。

## Proposal
新增 ProviderCodebuddy 常量；实现 `internal/locator/codebuddy/`（root 解析 + `META_CC_CODEBUDDY_ROOT` override + session ID 词法校验 + 项目目录定位 + transcript 路径）与 `internal/provider/codebuddy/provider.go`：逐行解析、malformed 带行号 fail-closed、按 `callId` 配对 tool call/result、未知记录保留为 ItemKindUnknown、走 WarningRecorder、项目边界用 `path.PhysicalPath` 精确匹配。

## Plan
1. `internal/conversation/provider.go` 加 `ProviderCodebuddy = "codebuddy"`。
2. locator：root/override/ID 校验/项目目录/transcript 路径 + 单测（路径逃逸、权限、损坏文件）。
3. provider：record struct → `conversation.Turn`/`Item`，tool 配对、未知类型、warnings、项目边界 + 单测。
4. 用 CODEBUDDY-001 的 fixture 跑 listing/GetSession/LoadTurns 回归。

## Acceptance Criteria
- [ ] fixture 会话可被列出、精确 session_id 读取并加载 turns。
- [ ] 非法 session ID（分隔符/`..`/绝对路径）与 malformed 记录 fail-closed 且诊断带行号。
- [ ] tool call/result 按 callId 配对；未知记录不丢弃；warnings 可被上层读取。
- [ ] 项目边界为精确物理路径匹配，不带 `meta-cc` 的工作树不会被误纳入。

## Definition of Done
- [ ] `go test ./internal/provider/codebuddy/... ./internal/locator/...` 通过，无其他 provider 回归。

## Touches
- internal/conversation/provider.go
- internal/locator/codebuddy/codebuddy.go (new)
- internal/locator/codebuddy/codebuddy_test.go (new)
- internal/provider/codebuddy/provider.go (new)
- internal/provider/codebuddy/provider_test.go (new)
- tasks/CODEBUDDY-002.md
