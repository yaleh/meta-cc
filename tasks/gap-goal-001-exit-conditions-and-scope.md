---
id: gap-goal-001-exit-conditions-and-scope
title: 补齐 GOAL-001 退出条件与范围文本（充分性 insufficient）
status: needs-human
labels: []
parent: null
children: []
extra: {}
depends_on: []
---
## Proposal

GOAL-001 充分性 insufficient：正文缺非空 ## 退出条件 节

**未覆盖部分（逐字）**：goal 标题「完整支持 Google Antigravity 会话分析」；Outcome「完整支持 Google Antigravity（agy）：agy 可通过其官方 MCP 接入方式调用 meta-cc，并由 provider `agy` 定位、解析和分析 agy 会话记录。实现必须覆盖 MCP 原生配置、provider/locator/parser、经确认格式来源的 fixture 与自动化测试、安装验证、文档和发布检查。」——goal 正文只有 `## Outcome` / `## Provider contract` / `## Boundaries and data` / `## Acceptance`，没有 `## 退出条件` 节，也没有 `## 范围` 节；上述要求没有任何退出条件文本承载。

**为什么现有 AC 集不覆盖**：

- 唯一关联 AC（AC-001，`kind: criterion`，`goal: GOAL-001`）当前 `status: draft`；充分性判官的在域口径是 `status ∈ {active, achieved, needs-human}`，所以 live 在域 AC 集是 0 条。
- 更早的机械层在读取 AC 之前先判断 `hasExitConditions(body)`：正文缺非空 `## 退出条件` 时直接返回 `insufficient`，语义判官根本不运行（`goal-round.jsonl` 只写 `sufficiency=insufficient（在域 AC 0 条）`，没有语义 reason）。
- 因此新增任何 AC 都不是结构性修复：机械层在第一道短路就返回了，这正是本提案选 (b) 而不是 (a) 的原因。

**为什么本提案覆盖它**：本提案只修订 goal 正文的退出条件/范围文本，在 `## Acceptance` 之前插入下面两节（标题逐字、无后缀）。任何正文 revision 都会改变 `sufficiencyCacheKey()`，使当前确定性的 `insufficient` 裁决失效并强制重新取样；新退出条件逐条映射到 AC-001 与现有五个 agy 任务，`## 范围` 把工作分解逐条写出，正是语义判官读取的两块文本。

**现场快照（2026-12-10，quay 0.31.1）**：

- `.quay/goal-sufficiency-followup.json`：GOAL-001 key=`52320e06b74357c56c33cd56e6563d472a9155440b49cb8f4792b0dc15da96aa`，since=`2026-12-10T13:55:59.010Z`，filedAt=null。
- 用 0.31.1 `sufficiencyCacheKey()` 对主检出 live goal + 在域 AC（0 条）复算，得到逐字相同的 key，`goalSufficiencyVerdict()`=`insufficient` ⇒ 不是 stale/phantom 信号，prompt 的 `exit=NONE` 与仓库事实一致。
- AC-001 `activationBlocked`：`criterion-capability-unevaluated`，`missingCarriers=["scripts/agy-support-acceptance.sh"]`。

**建议写入 goal 正文的 `## 退出条件`（逐字，插入 `## Acceptance` 之前）**：

> ## 退出条件
>
> 1. AC-001 达成：`bash scripts/agy-support-acceptance.sh` exit 0，且读数为真实、可重复的验收输出，不以 fixture 存在或 MCP 连通代替。
> 2. 原生 MCP 安装：agy 官方 MCP 配置可从干净用户配置安装、校验、重复安装/升级与卸载；agy 启动的 meta-cc MCP server 进程环境为 `META_CC_HOST=agy`，initialize/tools/list 与只读查询成功。
> 3. provider 契约：provider ID 为 `agy`；agy host 省略 provider 时解析为 `agy`；显式 `provider: "agy"` 可列出并读取经确认来源的 agy 会话；`provider: "all"` 的结果包含 `agy`，且各 provider 数据保持各自 schema。
> 4. 格式依据：agy 的 locator/parser 只接受官方文档或获授权样本证实的会话位置与 transcript schema；未支持版本、损坏记录、权限拒绝与路径逃逸均 fail-closed 且可诊断。
> 5. 自动化验证：fixture 与测试落地，`go test ./internal/provider/agy/... ./internal/locator/... ./cmd/mcp-server/...` 在干净 checkout 中通过。
> 6. 文档与发布：README、安装与集成文档准确说明 agy 支持边界、配置步骤和数据隐私要求；发布元数据与安装包一致；不以 MCP client 连通冒充 session provider 支持。

**建议写入 goal 正文的 `## 范围`（逐字，紧随退出条件）**：

> ## 范围
>
> - 契约确认 — `gap-agy-mcp-and-session-contract`：agy 官方 MCP 注册方式、配置作用域、`META_CC_HOST=agy` 传递、cwd/workspace 语义、会话存储与 transcript schema。
> - provider/locator/parser — `gap-agy-provider-locator-parser`：`agy` provider registry/选择器/host 默认/all 聚合、locator 边界、统一 conversation 转换与 fail-closed 诊断。
> - 原生 MCP 安装 — `gap-agy-native-mcp-installation`：安装/校验/升级/卸载脚本与官方配置模板，幂等且不覆盖无关用户设置。
> - fixture 与集成测试 — `gap-agy-provider-fixtures-and-tests`：来源/授权可审计的脱敏样本，provider 与 MCP 查询测试。
> - 端到端验收与发布 — `gap-agy-end-to-end-support`：真实 agy host 只读验收、文档准确性与发布一致性检查。
> - 最终可重复验收由 AC-001 承载；上述每条退出条件映射到 AC-001 与这五个任务。

**残余阻塞（需复核人一并裁定，不在本提案授权内）**：AC-001 仍为 draft，capability 闸拒绝激活，因为载体 `scripts/agy-support-acceptance.sh` 尚不存在。即使加入退出条件节，只要 AC-001 仍为 draft，`goalSufficiencyVerdict()` 仍因 `inScopeAcs.length === 0` 返回 `insufficient`，语义判官仍不会运行。要让 verdict 变为 `covered`，复核人需同时让 AC-001 进入在域集：落地该载体后由人激活，或把 AC-001 的 criterion 改成 capability/fidelity 闸可接受的零副作用读数。本提案不改写 goal store、不激活/降级任何 AC——按 follow-up 授权只产出可复核的任务。

<!-- dedup-ref --> 未发现同一机制的既有提案任务：`grep -rlE '退出条件|充分性|sufficiency' tasks/` 无命中；五个 `gap-agy-*` 任务都是实现任务且 `goal_ac: AC-001`，没有提出 AC/退出条件修订；仅列为追踪。

## Acceptance Criteria

- [ ] 本任务 `## Proposal` 首行逐字为 `GOAL-001 充分性 insufficient：正文缺非空 ## 退出条件 节`，并逐字引用目标标题与 Outcome，指明缺失的是 `## 退出条件` 与 `## 范围` 两节。
- [ ] `## Proposal` 为每条退出条件给出与 AC-001 或五个 `gap-agy-*` 任务之一的映射，且 `## 范围` 列出五个工作项；可用 `grep -c 'gap-agy-' tasks/gap-goal-001-exit-conditions-and-scope.md` 复核计数 ≥ 5。
- [ ] 现场快照记录 live `sufficiencyCacheKey` 与 follow-up key 相同（`52320e06…`），并记录 `goalSufficiencyVerdict()`=`insufficient` 的两道机械原因：缺 `## 退出条件`、在域 AC 0 条。
- [ ] 复核人记录接受/拒绝该正文修订及理由；把接受的文本写入 goal 正文只能由人完成（待外部）。

## Definition of Done

- [ ] 复核人把接受的 `## 退出条件` 与 `## 范围` 文本写入 `goals/GOAL-001-完整支持-google-antigravity-会话分析.md`，不改变 GOAL/AC 的 status；该行只能由人写入（待外部）。
- [ ] AC-001 的激活路径已被裁定并记录：载体 `scripts/agy-support-acceptance.sh` 落地后由人激活，或把 criterion 改为 capability/fidelity 闸可接受的零副作用读数；该行只能由人写入（待外部）。
- [ ] 应用后下一轮 `goal-round.jsonl` 的 `goal-sufficiency` 不再以「正文缺非空 `## 退出条件` 节」为原因；`.quay/goal-sufficiency-followup.json` 中 GOAL-001 条目按新 key 重取样或消失；该行只能由人写入（待外部）。
- [ ] 本任务按 inherited-core 的真实落地标准收尾：交付物是 goal 正文修订与可复核的 sufficiency 读数，而不是只留一份提案文本。

## Touches

- tasks/gap-goal-001-exit-conditions-and-scope.md
- goals/GOAL-001-完整支持-google-antigravity-会话分析.md
- goals/AC-001-完整-agy-支持可实测验收.md