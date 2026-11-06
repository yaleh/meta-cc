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

## Disposition
处置结论：**已修掉**（不是「已有机制在管」分支）。

- 新增 `scripts/lib/check-helpers.sh`：统一实现 `pass` / `fail` / `warn` / `info` / `success` / `error_exit`。原先分散的语义差异用显式旋钮表达：`CHECK_FORMAT`（plain / e2e / validation / installer / loud / plain-error）决定输出形状，`CHECK_FAIL_MODE`（exit / count / array）决定 fail 的副作用；计数器与失败数组变量名可配置。每个调用方保持逐字相同的行为。
- 14/14 个 listed 脚本删除本地副本并 source 该库；对这些文件复核已无 `pass()/fail()/warn()/info()/error_exit()/success()/error()` 本地定义（0 条）。
- 发布面同步：`Makefile` bundle-release、`.github/workflows/release.yml`、`scripts/release/build-skills-package.sh`、`scripts/release/pre-release-check.sh` 均把该库放进产物的 `lib/`；`install*.sh` 同时解析仓库布局（`scripts/lib/`）与 bundle 布局（同级 `lib/`）。
- `tests/e2e/codex-e2e.sh` 的自建 full-package 夹具补上该库副本，否则 `install.sh` 在夹具里找不到依赖。

验证读数（2026-11-07，任务 worktree）：
- `bash -n`：新增库 + 14 个脚本全部通过（15/15）。
- 行为等价：同一脚本分别在 develop 基线树与任务 worktree 运行，输出与退出码逐字 diff 一致 —— install_test（5 passed / 3 failed）、plugin_structure、release_workflow、marketplace_metadata、marketplace_validation、validate-meta-cc、install-mcp、uninstall、bundle 布局下的 install.sh 与 install-skills.sh、refresh-codex-plugin no-op。
- `make test-e2e-codex`：`tests/e2e/codex-e2e.sh` Tests 1–8 全 PASS；`codex-plugin-manager-e2e.sh` 仍在其**既有**缺陷处失败（command substitution 内 `||` 解析错误），用 develop 未修改副本对同一 bundle 复跑报同一错误（基线 line 287 / 本分支 line 284，偏移来自删除的本地 helper 定义），即先于本任务存在。
- 注：本仓 Makefile **没有** `test-scripts` 目标；`test-scripts/` 下仅 `validate-meta-cc.sh` 改 source，已按上项验证。
- 4 个 `tests/*.sh` 断言在 develop 上本就是红的（仓库根无 `plugin.json`、marketplace 无 `version` 字段），基线/任务树输出完全一致，非本任务引入。

- 该轴仍暗,理由:本任务只做 shell 报告助手的抽取，未产生可归因到结构轴的读数。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-shell-check-helpers`（routine `architecture-analysis`，runId `architecture-analysis-1793986120879`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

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
- `scripts/lib/check-helpers.sh` (new)
- `Makefile`
- `.github/workflows/release.yml`
- `scripts/release/build-skills-package.sh`
- `scripts/release/pre-release-check.sh`
- `tasks/gap-routine-architecture-analysis-dup-shell-check-helpers.md`