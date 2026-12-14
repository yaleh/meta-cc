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
- [x] fixture 会话可被列出、精确 session_id 读取并加载 turns。
- [x] 非法 session ID（分隔符/`..`/绝对路径）与 malformed 记录 fail-closed 且诊断带行号。
- [x] tool call/result 按 callId 配对；未知记录不丢弃；warnings 可被上层读取。
- [x] 项目边界为精确物理路径匹配，不带 `meta-cc` 的工作树不会被误纳入。

## Definition of Done
- [x] `go test ./internal/provider/codebuddy/... ./internal/locator/...` 通过，无其他 provider 回归。

## Evidence
- AC1：`go test -run 'TestListSessionsFromFixture|TestGetSessionExactIDAndFailClosedIDs|TestLoadTurnsFromFixture' ./internal/provider/codebuddy/` → PASS。listing 返回 fixture 会话（ID=`0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456`，CWD=`/workspace/example-project`，CreatedAt<UpdatedAt）；GetSession 精确 id 读取；LoadTurns 返回 2 turns。
- AC2：`TestMalformedRecordFailsClosedWithLine`（`line 3`）、`TestNonIntegerTimestampFailsClosed`（`line 1`，field `timestamp`）、`TestInvalidArgumentsFailsClosed`（`line 2`，`arguments`）、`TestTranscriptPathRejectsUnsafeIDs`（`../escape`、`a/b`、`/etc/passwd`、空 id、`..`）→ PASS；每条路径都返回带行号/id 的错误，无部分结果。
- AC3：`TestLoadTurnsFromFixture` 断言 4 tool_call / 3 tool_result、Read 的 `arguments` 字符串解码为 `{"file_path":"README.md","limit":20}` 且输出回填到配对的 ToolCall；warnings 含 `unmatched function_call ... chatcmpl-tool-00000000000000000000000000000003`。`TestUnknownRecordRetained` 保留 `synthetic-unknown-record` 为 ItemKindUnknown。`TestOrphanResultAndNameMismatchWarn` 对孤儿 result 与 call/result name 不一致均产生可见 warning，且孤儿 result 保留。Provider 内嵌 `provider.WarningRecorder`，`Warnings()` 可读。
- AC4：`TestProjectBoundaryExactPhysicalPath` → workingDir=`<parent>/meta-cc` 时，`<parent>/meta-cc-worktrees/CODEBUDDY-002` 与 `<parent>/meta-cc-other` 均被排除（3 取 1）；workingDir 为空时返回全部 3；worktree 会话的 LoadTurns 返回 `ErrSessionNotFound`。边界实现为 `path.WithinProject`（`PhysicalPath` 精确比较），未使用子串匹配。
- DoD：`go test ./internal/provider/codebuddy/... ./internal/locator/...` → ok（codebuddy + 全部 locator 子包）；`go test ./internal/provider/...` → ok（agy/claude/codex/rawfiles/records/selection 无回归）；`go build ./...` → ok。
- L_G importgraph: new_pkgs=2 locator_pkg_internal_edges=1 provider_pkg_internal_edges=4 cycles=0 window=develop...HEAD

## Touches
- internal/conversation/provider.go
- internal/locator/codebuddy/codebuddy.go (new)
- internal/locator/codebuddy/codebuddy_test.go (new)
- internal/provider/codebuddy/provider.go (new)
- internal/provider/codebuddy/provider_test.go (new)
- tasks/CODEBUDDY-002.md