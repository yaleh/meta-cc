---
id: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop
title: "architecture-analysis: worker-driver.ts is 7,156 lines / 176 exports;
  runResidentLoop alone starts at :5829 and contains the round-ledger closures
  writeRound (:5984) and writeError"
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
worker-driver.ts is 7,156 lines / 176 exports; runResidentLoop alone starts at :5829 and contains the round-ledger closures writeRound (:5984) and writeErrorRound (:6044), while the mechanical fan-in half was already extracted to worker-fan-in.ts (4,382 lines).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runResidentLoop`、`writeRound`、`writeErrorRound`、`LiveStateProjection`、`runAutoTightenPass`
- 涉及文件：
- `plugin/scripts/worker-driver.ts:5829`
- `plugin/scripts/worker-driver.ts:5984`
- `plugin/scripts/worker-driver.ts:6044`
- `plugin/scripts/worker-driver.ts:645`
- `plugin/scripts/worker-fan-in.ts:1`
- kind：`god-module`
- verdict：`confirmed`

## Requested action
Execute the already-scoped first slice from gap-worker-driver-resident-loop-decomposition-discovery: move writeRound/writeErrorRound into plugin/scripts/worker-round-ledger.ts (landing concern ④), then slice the state-machine concern; do not touch dispatch decision/execution (control spine). Testable AC: worker-driver.ts line count drops by >=300 and worker-round-ledger.ts unit tests cover both writers with worker-driver re-exporting them unchanged.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## Disposition（处置结论，可核）

复核时间 2026-11-03。**本 finding 的载体不在本仓**：目标文件是 quay 仓库的 `plugin/scripts/worker-driver.ts`；meta-cc 的 develop ref 中 `plugin/scripts/` 与 `packages/quay/` 各 0 条（复核命令见 §3）。按本仓 `CLAUDE.md` §Quay Workspace Boundary，修复归属另一仓库的 finding **只报告、不在本仓执行、不修改该仓库**；因此本条不落任何代码改动，也不在 quay 侧立任务。

### 1. 读数复核：finding 属实（在归属仓只读复核）

归属仓 `/data/home/yale/work/quay` @ `8ab2c4d49`（branch `author`）：

| 量 | finding | 本次实测 | 命令 |
|---|---|---|---|
| worker-driver.ts 行数 | 7,156 | 7156 | `wc -l plugin/scripts/worker-driver.ts` |
| 导出数 | 176 | 176 | `grep -c "^export " plugin/scripts/worker-driver.ts` |
| runResidentLoop 定义 | :5829 | :5829 | `grep -n "export async function runResidentLoop" plugin/scripts/worker-driver.ts` |
| writeRound | :5984 | :5984 | `grep -n "const writeRound" plugin/scripts/worker-driver.ts` |
| writeErrorRound | :6044 | :6044 | `grep -n "const writeErrorRound" plugin/scripts/worker-driver.ts` |
| LiveStateProjection | :645 | :645 | `grep -n "export class LiveStateProjection" plugin/scripts/worker-driver.ts` |
| runAutoTightenPass | :797 | :797 | `grep -n "export function runAutoTightenPass" plugin/scripts/worker-driver.ts` |
| worker-fan-in.ts 行数 | 4,382 | 4382 | `wc -l plugin/scripts/worker-fan-in.ts` |

符号与行号逐条命中，finding 的 god-module 判定（单文件 7156 行 / 176 导出，runResidentLoop 内嵌 round-ledger 闭包）成立。

### 2. 处置：归属仓已有机制在管、失败在哪一步

| 机制（quay 任务） | 管什么 | 失败在哪一步 |
|---|---|---|
| `gap-worker-driver-resident-loop-decomposition-discovery`（status: done） | 把 runResidentLoop 切四关注点并定执行顺序：④落账 → ①状态机；②③（派发决策/执行）是 while 控制脊、明确不做第一刀 | 其 DoD 逐字写「不实现拆分、不开 goal；是否立切片 goal 另行决定」⇒ 分析→执行的交接从未发生 |
| `gap-routine-architecture-analysis-god-module-worker-driver`（status: done） | 同一 finding 家族的兄弟载体；记录 fan-in 半边已修、resident-loop 半边未执行 | 已把下一步执行增量写成 ④ `worker-round-ledger.ts`，但止于「下一步」，未落执行任务 |
| `gap-arch-worker-fan-in-extract-from-worker-driver`（status: done） | 机械 fan-in 半边 | 已成功：`worker-fan-in.ts` 4382 行，机械 fan-in 不再在 worker-driver.ts 内 |

**失败在哪一步（一句话）**：拆分方案已 scoped（④→①），但归属仓没有任何执行任务承接（`ls tasks/ | grep -c worker-round-ledger` = 0，2026-11-03 复核），而 meta-cc 按 workspace boundary 不能代为执行 ⇒ finding 以 module 级复发。

**下一步执行增量（在 quay 侧立案并执行，不在本任务）**：`writeRound`/`writeErrorRound` → `plugin/scripts/worker-round-ledger.ts`（discovery J1 的第一刀；可核 AC 为 worker-driver.ts 行数下降 ≥300、新文件单测覆盖两个写手、worker-driver 原签名 re-export 不变）。本任务 `## Requested action` 里的代码动作即此增量，但它归属 quay 仓，meta-cc 侧不可满足、也不应执行。

### 3. 复核命令（可重跑）

```bash
# meta-cc 侧：目标路径不存在（workspace boundary 的事实基础）
git -C /data/home/yale/work/meta-cc ls-tree -r --name-only develop | grep -c '^plugin/scripts/'   # 0
git -C /data/home/yale/work/meta-cc ls-tree -r --name-only develop | grep -c '^packages/quay/'     # 0
# 归属仓侧：finding 读数
cd /data/home/yale/work/quay
wc -l plugin/scripts/worker-driver.ts plugin/scripts/worker-fan-in.ts
grep -c "^export " plugin/scripts/worker-driver.ts
grep -n "export async function runResidentLoop\|const writeRound\|const writeErrorRound" plugin/scripts/worker-driver.ts
grep -m1 '^status:' tasks/gap-worker-driver-resident-loop-decomposition-discovery.md   # done
ls tasks/ | grep -c worker-round-ledger                                               # 0（「失败在哪一步」的载体）
```

### 4. 读数（ADR-007）
- L_G archguard: worker_driver_lines=7156 exports=176 runResidentLoop_line=5829 writeRound_line=5984 writeErrorRound_line=6044 worker_fan_in_lines=4382

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-module-worker-driver-resident-loop`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `tasks/gap-routine-architecture-analysis-god-module-worker-driver-resident-loop.md`