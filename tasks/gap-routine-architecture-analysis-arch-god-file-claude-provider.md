---
id: gap-routine-architecture-analysis-arch-god-file-claude-provider
title: "architecture-analysis: provider.go is 462 lines (290 non-comment) with
  20 funcs mixing the provider interface implementation, filesystem discovery
  (findSessionFile), path/UUID heur"
status: ready
labels:
  - gap
  - routine-filed
  - architecture-analysis
parent: null
children: []
extra: {}
---
## Finding
provider.go is 462 lines (290 non-comment) with 20 funcs mixing the provider interface implementation, filesystem discovery (findSessionFile), path/UUID heuristics, JSONL parsing and session/usage/model projection, while the only sibling source file turns.go is 157 lines.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Provider.ListSessions`、`Provider.LoadTurns`、`Provider.findSessionFile`、`SessionFromFile`、`subagentPathInfo`、`looksLikeSessionUUID`、`sessionFromEntries`、`sessionIDFor`、`parseClaudeEntries`、`extractClaudeUsage`、`messageModel`
- 涉及文件：
- `internal/provider/claude/provider.go:95`
- `internal/provider/claude/provider.go:137`
- `internal/provider/claude/provider.go:200`
- `internal/provider/claude/provider.go:256`
- `internal/provider/claude/provider.go:301`
- `internal/provider/claude/provider.go:348`
- `internal/provider/claude/provider.go:395`
- `internal/provider/claude/provider.go:408`
- `internal/provider/claude/provider.go:435`
- `internal/provider/claude/provider.go:457`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split provider.go into discover.go (findSessionFile, subagentPathInfo, looksLikeSessionUUID), parse.go (parseClaudeEntries, sessionFromEntries, sessionIDFor) and usage.go (extractClaudeUsage, intFromMap, messageModel); AC: no file exceeds 250 non-comment lines and go test ./internal/provider/claude/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-claude-provider`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
处置结论：**已修掉**（行为等价拆分）。`internal/provider/claude/provider.go` 原为 462 行 / 290 非注释行，现按 Requested action 拆分为同包多文件，provider.go 只保留 Provider 接口实现与单文件读取助手：

```
provider.go            total=224  non-comment=148
discover.go            total=115  non-comment=61    (findSessionFile, subagentPathInfo, looksLikeSessionUUID)
parse.go               total=113  non-comment=70    (parseClaudeEntries, sessionFromEntries, sessionIDFor)
usage.go               total=35   non-comment=31    (extractClaudeUsage, intFromMap, messageModel)
turns.go               total=157  non-comment=128   (unchanged)
provider_test.go       total=118  non-comment=94
discover_test.go       total=77   non-comment=47
parse_test.go          total=151  non-comment=91
list_sessions_test.go  total=198  non-comment=138
load_turns_test.go     total=94   non-comment=68
turns_test.go          total=62   non-comment=48
```

非注释行计数口径：`grep -vE '^\s*(//|$)' <file> | wc -l`（去空行 + 去纯注释行），与同批 god-file 任务一致。拆分后包内最大文件为 `list_sessions_test.go` 138 非注释行 / `provider.go` 148 非注释行；**生产文件与测试文件全部 ≤ 250**，满足 Requested action 的 AC。测试文件按被验证的源文件关注点拆分（discover_test / parse_test / list_sessions_test / load_turns_test），以免 402 行的 provider_test.go 违反同一条「任何文件 ≤ 250 非注释行」判据。

复跑命令与结果（在本任务 worktree 内、go1.24.9）：

```
$ gofmt -l internal/provider/claude/          # 无输出
$ go vet ./internal/provider/claude/...        # 通过
$ go build ./...                               # 通过
$ go test ./internal/provider/claude/...
ok  	github.com/yaleh/meta-cc/internal/provider/claude	0.131s
```

行为不变：仅做文件级拆分，导出符号、函数体、注释与 JSON 形状均未改动（`git diff` 只移动代码块 + 调整 import）。

- L_G internal/provider/claude: provider_noncomment_before=290 max_file_noncomment_after=148 prod_files_after=5 test_files_after=6 go_test_exit=0 window=develop...HEAD

## Touches
- `internal/provider/claude/provider.go`
- `internal/provider/claude/discover.go`
- `internal/provider/claude/parse.go`
- `internal/provider/claude/usage.go`
- `internal/provider/claude/provider_test.go`
- `internal/provider/claude/discover_test.go`
- `internal/provider/claude/parse_test.go`
- `internal/provider/claude/list_sessions_test.go`
- `internal/provider/claude/load_turns_test.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-claude-provider.md`