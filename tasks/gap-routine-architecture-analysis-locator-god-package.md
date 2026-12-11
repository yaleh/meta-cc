---
id: gap-routine-architecture-analysis-locator-god-package
title: "architecture-analysis: archguard godPackages flags internal/locator on
  highFanIn (15 distinct internal importers; 11 non-test files, 1399 non-test
  LOC, 7 structs/27 funcs) and the "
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
archguard godPackages flags internal/locator on highFanIn (15 distinct internal importers; 11 non-test files, 1399 non-test LOC, 7 structs/27 funcs) and the package mixes agy, codex and claude-session store layouts with generic path and subagent-transcript utilities.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796948877829` · ts `2026-12-11T00:27:57.829Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AgyLocator`、`CodexLocator`、`SessionLocator`、`SubagentTranscripts`、`ResolveWorkingDir`
- 涉及文件：
- `internal/locator/agy.go:36`
- `internal/locator/codex.go:13`
- `internal/locator/env.go:24`
- `internal/locator/session_lookup.go:21`
- `internal/locator/transcript_paths.go:208`
- `internal/locator/workingdir.go:28`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Split into internal/locator/{session,transcript,agy,codex} leaf packages (or move provider locators under provider-owned leaves), keeping only shared path primitives at the root; AC: go list -deps ./... is acyclic, no locator package has more than 8 distinct internal importers, and go test ./internal/locator/... ./internal/provider/... ./internal/mcp/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-11T00:27:57.829Z

## Outcome
复核（2026-12-11）：finding 属实，且读的是已提交树（`internal/locator` 11 个非测试 .go 文件、7 structs、27 funcs，archguard `fanIn=15`；主检出仅有 `.gitignore`/`.claude/settings.json` 两个无关修改，finding 的行号与提交树逐字吻合，不是 WIP/陈旧快照）。已按职责拆分为叶子包，根只留共享 path 原语与薄 helper：

- `internal/locator/agy`：`AgyLocator`（agy store 布局）
- `internal/locator/codex`：`CodexLocator`（codex store 布局）
- `internal/locator/transcript`：`SubagentTranscripts*`、subagent predicate、`ProjectHashDirName`
- `internal/locator/session`：`SessionLocator`、session roots、lookup、项目枚举
- `internal/locator/sessionfile`：`SessionFileExclusion` / `ExclusionFor` / `ErrNoMessageEntries`
- `internal/locator/path`：`PhysicalPath` + `PathToHash`（共享 path 原语）
- `internal/locator`（根）：`ResolveWorkingDir` + 薄 `SessionDirectoryForScope` / `Locate`

`SessionDirectoryForScope` 与 `Locate` 留在根，因为它们依赖共享的 `ResolveWorkingDir`；`Locate` 由方法改为自由函数（`SessionLocator` 类型在 session 子包，方法不能跨包定义），无生产调用方。新增棘轮测试 `TestInternalLocatorStaysThin`（根包 ≤3 非测试文件、≤4 导出符号），仿 `internal/query/reexport_test.go` 的 package 拆分先例。跨包测试 fixture 收敛到 `internal/locator/internal/locatortest`（仅测试引用，不污染生产依赖）。

验证读数（全部在任务 worktree 实跑，merge develop 后）：
- `go list -deps ./...` exit 0（无环；`go build ./...` exit 0）。
- 各 locator 包 distinct internal importer（`go list` 计数，排除自身；archguard 读数一致）：root=8、session=8、path=6、codex=6、agy=3、sessionfile=3、transcript=3；最大值 8（修复前 root=15）。
- `go test ./internal/locator/... ./internal/provider/... ./internal/mcp/...`：38 个包 ok，exit 0；`go vet` 同批包 exit 0。
- archguard 在任务 worktree `analyze` 后 `detect_god_packages`：`internal/locator` 由 11 文件 / 7 structs / 27 funcs / fanIn=15 降为 3 文件 / 1 struct / 3 funcs / fanIn=8；无 locator 子包超过 8 个 importer。

- L_G archguard: locator_root_fanIn_before=15 locator_root_fanIn_after=8 max_locator_package_fanIn=8 packages_after_split=6

L_G 读数说明：修复前 `internal/locator` 以 highFanIn(15) 入列；拆分后同一 worktree 上 root fanIn=8，全部 locator 包的 fanIn 上界为 8，满足 requested action 的阈值。archguard 仍会以 minFanIn=5 列出 fanIn 6–8 的叶子（该阈值是全局设置，不属本 finding 的 ≤8 判据）。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `locator-god-package`（routine `architecture-analysis`，runId `architecture-analysis-1796948877829`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/locator/**`
- `cmd/mcp-server/handlers_query_test.go`
- `internal/analysis/loader.go`
- `internal/analysis/service_bugs_shape_test.go`
- `internal/analysis/service_test.go`
- `internal/mcp/executor/analysis_handlers_boundary_test.go`
- `internal/mcp/executor/codex_context_turns_e2e_test.go`
- `internal/mcp/executor/include_subagents_session_id_test.go`
- `internal/mcp/executor/providerquery/provider_query.go`
- `internal/mcp/executor/query_sessions_handler_test.go`
- `internal/mcp/executor/query_sessions_path_alias_test.go`
- `internal/mcp/executor/querysessions/sessions.go`
- `internal/mcp/executor/session_id_fastpath_test.go`
- `internal/mcp/executor/turncost_handler.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/mcp/query/query_files_test.go`
- `internal/provider/agy/fixture_test.go`
- `internal/provider/agy/provider.go`
- `internal/provider/agy/provider_integration_test.go`
- `internal/provider/agy/provider_test.go`
- `internal/provider/claude/discover.go`
- `internal/provider/claude/discover_test.go`
- `internal/provider/claude/list_sessions_test.go`
- `internal/provider/claude/load_turns_test.go`
- `internal/provider/claude/parse.go`
- `internal/provider/claude/parse_test.go`
- `internal/provider/claude/provider.go`
- `internal/provider/claude/provider_test.go`
- `internal/provider/codex/appserver/backend.go`
- `internal/provider/codex/context_turns_appserver_test.go`
- `internal/provider/codex/files/backend.go`
- `internal/provider/codex/files/rollout.go`
- `internal/provider/codex/provider.go`
- `internal/provider/codex/provider_dispatch_test.go`
- `internal/provider/codex/provider_test.go`
- `internal/provider/codex/provider_testsupport.go`
- `internal/provider/codex/rollout_contract_test.go`
- `internal/provider/health.go`
- `internal/provider/rawfiles/rawfiles.go`
- `internal/provider/records/records.go`
- `internal/query/corpus/corpus.go`
- `tasks/gap-routine-architecture-analysis-locator-god-package.md`