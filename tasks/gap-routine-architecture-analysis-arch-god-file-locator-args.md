---
id: gap-routine-architecture-analysis-arch-god-file-locator-args
title: "architecture-analysis: args.go is 622 lines (354 non-comment), 20 funcs,
  0 types — 63% of the package's 994 source lines — mixing subagent/workflow
  transcript-layout classification"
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
args.go is 622 lines (354 non-comment), 20 funcs, 0 types — 63% of the package's 994 source lines — mixing subagent/workflow transcript-layout classification, session-id lookup, project enumeration, recursive filesystem walking and path-hash formatting.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SessionLocator.FromSessionID`、`SessionLocator.FromSessionIDScoped`、`SessionLocator.AllSessionsFromProject`、`SessionLocator.AllTranscriptsFromProject`、`subagentTranscriptDepth`、`workflowAgentTranscripts`、`findSessionFilesRecursive`、`formatRoot`、`PathToHash`
- 涉及文件：
- `internal/locator/args.go:126`
- `internal/locator/args.go:222`
- `internal/locator/args.go:314`
- `internal/locator/args.go:376`
- `internal/locator/args.go:449`
- `internal/locator/args.go:512`
- `internal/locator/args.go:565`
- `internal/locator/args.go:588`
- `internal/locator/args.go:601`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into transcript_paths.go (subagent/workflow predicates + enumerators kept together since they must agree on both layouts), session_lookup.go (FromSessionID*, FromProjectPath, AllSessions*) and path_scan.go (findSessionFilesRecursive, formatRoot, PathToHash); AC: no file exceeds 300 non-comment lines and go test ./internal/locator/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-locator-args`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence

处置结论：**已修掉**（行为等价拆分）。finding `arch-god-file-locator-args` 指向的 `internal/locator/args.go` 原为 622 行 / 354 非注释行 / 20 funcs / 0 types，现按 Requested action 拆为同包三个文件并删除原文件：

```
transcript_paths.go   total=292  non-comment=156  (SubagentDirName/workflowDirName/depths, subagentTranscriptDepth, isWorkflowAgentTranscriptName, upN, projectHashDirName, SubagentParentSessionDir, SubagentTranscriptsUnder, SubagentTranscripts, workflowAgentTranscripts, IsSubagentTranscript, SubagentIDFromPath)
session_lookup.go     total=278  non-comment=163  (FromSessionID, FromSessionIDScoped, FromProjectPath, AllSessionsFromProject, sessionsFromProject, AllTranscriptsFromProject, subagentTranscriptsForProject)
path_scan.go          total=68   non-comment=49   (findSessionFilesRecursive, formatRoot, PathToHash)
```

测试按同一关注点边界拆分（同 `package locator`，共享 helper），以免 1153 行的 `args_test.go` 违反同一条「任何文件 ≤ 300 非注释行」判据：

```
session_id_lookup_test.go       non-comment=272
session_project_test.go         non-comment=277
transcript_paths_test.go        non-comment=214
transcript_enumeration_test.go  non-comment=118
```

非注释行计数口径：`grep -vE '^\s*(//|$)' <file> | wc -l`（去空行 + 去纯注释行），与同批 god-file 任务一致。拆分后包内最大文件为 277 非注释行，**全部 17 个 .go 文件 ≤ 300**（生产 8 个 + 测试 9 个）。

复跑命令与结果（本任务 worktree、go1.24.9）：

```
$ gofmt -l internal/locator/            # 无输出
$ go build ./...                        # 通过
$ go vet ./internal/locator/...         # 通过
$ go test ./internal/locator/...
ok  	github.com/yaleh/meta-cc/internal/locator
```

行为不变：拆分前 `args.go` / `args_test.go` 的非空行多重集与拆分后同包文件（去掉 package/import 头）的并集逐行相等（`git show develop:internal/locator/args.go | sed -n '11,622p' | sort | diff -` 对三个新文件 union → IDENTICAL；测试同理 → IDENTICAL），导出符号、函数体、注释与 JSON 形状均未改动。同步修正 `scripts/checks/check-session-locator-scope.sh` 中指向旧文件路径的注释（FromSessionIDScoped 现位于 `session_lookup.go`）。

- L_G internal/locator: args_noncomment_before=354 max_file_noncomment_after=277 max_prod_noncomment_after=163 prod_files_after=8 test_files_after=9 go_test_exit=0 window=develop...HEAD

## Touches
- `internal/locator/args.go`
- `internal/locator/args_test.go`
- `internal/locator/transcript_paths.go`
- `internal/locator/session_lookup.go`
- `internal/locator/path_scan.go`
- `internal/locator/session_id_lookup_test.go`
- `internal/locator/session_project_test.go`
- `internal/locator/transcript_paths_test.go`
- `internal/locator/transcript_enumeration_test.go`
- `scripts/checks/check-session-locator-scope.sh`
- `tasks/gap-routine-architecture-analysis-arch-god-file-locator-args.md`