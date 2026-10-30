---
id: gap-routine-architecture-analysis-dup-parser-binary-precedence
title: "architecture-analysis: Go AST normalized-body scan: parseOr (34-53) and
  parseAnd (55-74) are 20-line/13-statement Type-2 clones differing only in
  keyword (OR/AND), sub-parser (pars"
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
Go AST normalized-body scan: parseOr (34-53) and parseAnd (55-74) are 20-line/13-statement Type-2 clones differing only in keyword (OR/AND), sub-parser (parseAnd/parseUnary) and operator literal; ~20 lines savable; still present since the 2026-10-29 reading.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793381183335` · ts `2026-10-30T17:26:23.335Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ExpressionParser.parseOr`、`ExpressionParser.parseAnd`
- 涉及文件：
- `internal/filter/parser.go:34`
- `internal/filter/parser.go:55`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract parseBinaryLevel(next func() (Expression,error), keyword, op string) and make parseOr/parseAnd one-line specializations; AC: parser tests pass and the duplicated loop exists once.

## 处置结论
已修复。`parseOr`/`parseAnd` 原为 20 行/13 语句 Type-2 克隆（仅 keyword、sub-parser、operator literal 不同），现抽取 `parseBinaryLevel(next func() (Expression, error), keyword, op string)`，二者成为单行特化；重复的二元解析循环在全文件中只存在一处（`parser.go:44`）。不是「已有机制在管」，也不存在未处置的失败步骤。

## 复核实跑
- `go test ./internal/filter/` → `ok github.com/yaleh/meta-cc/internal/filter`
- `grep -n "for p.matchKeyword" internal/filter/parser.go` → 仅 `44: for p.matchKeyword(keyword)`
- `parseOr` / `parseAnd` 各 3 行，均为 `return p.parseBinaryLevel(...)` 单行特化
- L_D: codeAdded=14 codeDeleted=23 duplicate_loop_sites_after=1 window=develop...HEAD（源码 `internal/filter/parser.go`，不含任务记录文件）

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-30T17:26:23.335Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-parser-binary-precedence`（routine `architecture-analysis`，runId `architecture-analysis-1793381183335`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/filter/parser.go`
- `tasks/gap-routine-architecture-analysis-dup-parser-binary-precedence.md`