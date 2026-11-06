---
id: gap-routine-architecture-analysis-dup-shell-check-helpers
title: "architecture-analysis: 34 copies of the same reporting helpers across 14
  scripts, with divergent semantics: fail() exits 1 at
  tests/marketplace_metadata_test.sh:14, increments a co"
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
34 copies of the same reporting helpers across 14 scripts, with divergent semantics: fail() exits 1 at tests/marketplace_metadata_test.sh:14, increments a counter at tests/install_test.sh:23, and appends to a FAILED array at tests/validation/validate-artifacts.sh:39, so pass/fail reporting and exit behaviour drift per script and any change must be made 9-13 times.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793986120879` · ts `2026-11-06T17:28:40.879Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`fail`、`pass`、`warn`、`info`、`error_exit`
- 涉及文件：
- `tests/install_test.sh:23`
- `tests/plugin_structure_test.sh:23`
- `tests/release_workflow_test.sh:21`
- `tests/marketplace_metadata_test.sh:14`
- `tests/marketplace_validation_test.sh:15`
- `tests/e2e/codex-e2e.sh:18`
- `tests/e2e/codex-plugin-manager-e2e.sh:39`
- `tests/validation/validate-artifacts.sh:38`
- `scripts/install/install.sh:21`
- `scripts/install/install-mcp.sh:20`
- `scripts/install/install-skills.sh:30`
- `scripts/install/uninstall.sh:13`
- `test-scripts/validate-meta-cc.sh:37`
- `scripts/install/refresh-codex-plugin.sh:26`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Extract scripts/lib/check-helpers.sh exporting fail/pass/warn/info/error_exit (with a mode for exit-vs-count) and source it from every listed script; AC: each script sources the library, bash -n passes on all of them, and make test-scripts plus the e2e targets stay green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-06T17:28:40.879Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-shell-check-helpers`（routine `architecture-analysis`，runId `architecture-analysis-1793986120879`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tests/install_test.sh`
- `tests/plugin_structure_test.sh`
- `tests/release_workflow_test.sh`
- `tests/marketplace_metadata_test.sh`
- `tests/marketplace_validation_test.sh`
- `tests/e2e/codex-e2e.sh`
- `tests/e2e/codex-plugin-manager-e2e.sh`
- `tests/validation/validate-artifacts.sh`
- `scripts/install/install.sh`
- `scripts/install/install-mcp.sh`
- `scripts/install/install-skills.sh`
- `scripts/install/uninstall.sh`
- `test-scripts/validate-meta-cc.sh`
- `scripts/install/refresh-codex-plugin.sh`
- `tasks/gap-routine-architecture-analysis-dup-shell-check-helpers.md`