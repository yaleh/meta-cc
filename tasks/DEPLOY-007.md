---
id: DEPLOY-007
title: "部署: host-doctor / host-parity-check / delivery-manifest 一致性门禁"
status: ready
labels:
  - deployment
  - deployment-gate
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-001
  - DEPLOY-004
---
## Finding
quay 用两个检查读同一份 `hosts.json`：`host-doctor.ts` 报告机器实际状态，`host-parity-check.ts` 报告仓库出货状态，二者拆开避免了"仓库声明正确但机器没装"被当成 pass；退出码 `0=compatible / 1=incompatible / 3=not-evaluated`（缺 CLI 不等于失败）。`delivery-manifest.json` 是发布产物的唯一真源，release 必须恰好产出这些 artifact。meta-cc 目前只有 release consistency test，没有按 host 的机器/仓库双状态检查，也没有发布产物清单真源。

## Proposal
实现 `scripts/checks/host-doctor.sh`（或 .mjs）与 `host-parity-check.sh`，均读 `plugin-src/hosts.json`，分别输出机器状态与仓库状态；新增 `delivery-manifest.json` 声明四 host 的注册/产物；退出码遵循 0/1/3；接入 CI 与 pre-release-check。

## Plan
1. 定义机器状态读数：每 host 注册文件是否存在、是否单一 enabled 行、目标路径版本/可读性、META_CC_HOST 是否钉住。
2. 定义仓库状态读数：hosts.json 声明的产物/模板是否齐全、版本面是否一致。
3. 实现两个检查与 delivery-manifest，加入 `make ci` / pre-release-check。
4. 测试：故意制造缺文件/双注册/错误版本时分别得到 1 与 3，不混淆。

## Acceptance Criteria
- [ ] 两个检查分别可运行，输出可读的 per-host 状态与 0/1/3 退出码。
- [ ] delivery-manifest 与实际发布产物集合一致，缺失/多余均 fail-closed。
- [ ] 缺 host CLI 或无法读配置时为 not-evaluated(3)，不是 pass(0) 也不是 fail(1)。

## Definition of Done
- [ ] 部署漂移在发布门禁中被机械发现，不依赖人工检查：host 注册缺失、同一 host 出现双 enabled 行或版本面不一致时，门禁以非零退出阻断发布。
- [ ] 机器状态与仓库状态两个读数可各自独立运行、相互不替代，且对同一份 `plugin-src/hosts.json` 输入给出可复现的 0/1/3 判定。

## Touches
- scripts/checks/host-doctor.sh (new)
- scripts/checks/host-parity-check.sh (new)
- delivery-manifest.json (new)
- scripts/release/pre-release-check.sh
- Makefile
- tasks/DEPLOY-007.md