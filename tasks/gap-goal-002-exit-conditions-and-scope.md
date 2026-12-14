---
id: gap-goal-002-exit-conditions-and-scope
title: 补齐 GOAL-002 退出条件与范围文本（充分性 insufficient）
status: needs-human
labels:
  - gap
parent: null
children: []
extra:
  schema: execution
  scope:
    owner_repo: meta-cc
---
## Proposal

GOAL-002 充分性 insufficient：正文缺非空 ## 退出条件 节

**未覆盖部分（逐字）**：goal 标题「完整支持 CodeBuddy 会话分析」；`## Outcome` 原文：「完整支持 CodeBuddy：CodeBuddy 可通过其官方 MCP 机制注册并调用 meta-cc，并由 provider `codebuddy` 定位、解析和分析 CodeBuddy 会话记录。实现必须覆盖 MCP 原生配置、provider/locator/parser、经确认格式来源的 fixture 与自动化测试、token/model 与会话元数据、MCP 全查询表面、安装验证、文档和发布检查。」goal 正文实际只有 `## Outcome` / `## Provider contract` / `## Boundaries and data` / `## Acceptance` 四节；`## 退出条件` 与 `## 范围` 两节都不存在（`grep -c '^## 退出条件$' goals/GOAL-002-*.md` = 0，`grep -c '^## 范围$' goals/GOAL-002-*.md` = 0）。因此 Outcome 与 `## Provider contract` 里逐条要求的「可注册、可定位、可解析、可分析、默认 codebuddy、all 包含 codebuddy」没有任何退出条件文本承载。

**为什么现有 AC 集不覆盖**：

- GOAL-002 只关联一条 AC：AC-002（`kind: criterion`，`goal: GOAL-002`），当前 `status: draft`。充分性判官的在域口径是 `status ∈ {active, achieved, needs-human}`（quay 0.35.0 `inScopeAcsOf()`），draft 不被看到，所以 live 在域 AC 集是 0 条。
- 更早的机械层在读取 AC 之前先执行 `hasExitConditions(body)`；正文缺非空 `## 退出条件` 时直接返回 `insufficient`，语义判官根本不运行。这就是本提案选 (b) 修订正文、而不是 (a) 新增 AC 的原因：新增任何 AC 都在第一道短路之后才被读取。
- AC-002 目前也无法进入在域集：round 7449 的 `activationBlocked` 为 `criterion-capability-unevaluated`，`missingCarriers=["scripts/codebuddy-support-acceptance.sh"]`——criterion 直接执行的载体脚本尚不存在（由 CODEBUDDY-008 交付），capability 闸拒绝 `draft→active`。

**为什么本提案覆盖它**：本提案只修订 goal 正文，在 `## Acceptance` 之前插入字面标题 `## 退出条件` 与 `## 范围` 两节（无标题后缀）。任何正文 revision 都会改变 `sufficiencyCacheKey()`，使当前确定性的 `insufficient` 裁决失效并强制重新取样；新退出条件逐条映射到 AC-002 与现有八个 CODEBUDDY 任务，`## 范围` 按 `docs/guides/adding-a-coding-agent.md` 的集成面把工作分解逐条写出——这正是 `buildSufficiencyPrompt()` 读取的两块文本。本提案不改写 goal store、不激活/降级任何 GOAL 或 AC。

**现场快照（2026-12-15，quay 0.35.0）**：

- `.quay/goal-sufficiency-followup.json`：GOAL-002 key=`03697f2a4647d111c418395406e4deefbe6703708feee9fb66ecbb416b723b5b`，since=`2026-12-14T15:56:38.972Z`，filedAt=`2026-12-14T16:00:15.840Z`。
- 用主检出 live goal 记录 + `inScopeAcsOf()`（0 条）复算，逐字得到同一 key；`goalSufficiencyVerdict()`=`insufficient`，`hasExitConditions()`=false，`scopeSections()`=[] ⇒ 不是 stale/phantom 信号，prompt 的 `exit=NONE` 与仓库事实一致。
- round 7449（`goal-round.jsonl`）：AC-002 `status:draft`、`verdict:not-evaluated`；`flips` 中 `{to:"active", ok:false}`；`activationBlocked.cause=criterion-capability-unevaluated`。

**建议写入 goal 正文的 `## 退出条件`（逐字，插入 `## Acceptance` 之前）**：

> ## 退出条件
>
> 1. AC-002 达成：`bash scripts/codebuddy-support-acceptance.sh` exit 0，读数为真实、可重复的验收输出；不以 fixture 存在或单纯 MCP client 连通代替真实 CodeBuddy 会话的可列、可读与分析。
> 2. 原生 MCP 注册与安装：CodeBuddy 官方 MCP 配置可从干净用户配置安装、校验、重复安装/升级与卸载；安装保留无关用户条目，卸载只移除 managed row；CodeBuddy 启动的 meta-cc MCP server 进程环境为 `META_CC_HOST=codebuddy`，initialize/tools/list 与只读查询成功。
> 3. provider 契约：provider ID 为 `codebuddy`；CodeBuddy host 省略 provider 时解析为 `codebuddy`；显式 `provider: "codebuddy"` 可列出并读取经确认来源的 CodeBuddy 会话；`provider: "all"` 的结果包含 `codebuddy`，且不混入其他项目会话。
> 4. 格式依据：locator/parser 只接受基于本机真实会话（`~/.codebuddy/projects/<encoded-cwd>/<sessionId>.jsonl`，encoded-cwd 与 `path.PathToHash` 同规则但去前导 `-`）确认的存储布局与记录 schema；未支持版本、损坏记录、权限拒绝与路径逃逸均 fail-closed 且可诊断；未发现的 schema/version 记为 unknown 而非编造。
> 5. 元数据与 MCP 查询表面：token/model 与会话元数据可见；query_sessions 的列举/精确 session_id/scope 缩减/warnings、discovery 的 advertised provider 与 per-provider breakdown、analysis 与 tokens 信号全部纳入 codebuddy；status/archived 过滤、有界分页与 FTS 失效指纹按 provider 能力矩阵给出准确行为或准确错误文案。
> 6. 自动化验证与共享面：fixture 与测试落地，`go test ./...` 在干净 checkout 中通过；指南记录的 agy parity gap（token/model、元数据、status 过滤、分页、FTS 指纹、精确项目边界、工具描述派生）在接入时一并修正，未把缺陷复制成第二个 provider。
> 7. 文档与发布：README、安装与集成文档准确说明 CodeBuddy 支持边界、配置步骤与数据隐私要求（真实用户数据先授权并脱敏）；发布元数据与安装包一致。

**建议写入 goal 正文的 `## 范围`（逐字，紧随退出条件）**：

> ## 范围
>
> - 契约与 fixture — `CODEBUDDY-001`：基于本机真实 CodeBuddy 会话确认存储布局与记录 schema，提交脱敏 fixture 与 `docs/reference/codebuddy-history-model.md`（已知/unknown 分列）。
> - provider/locator/parser — `CODEBUDDY-002`：`ProviderCodebuddy` 常量、`internal/locator/codebuddy/`（root 解析、`META_CC_CODEBUDDY_ROOT` override、session ID 词法校验、项目目录定位）、`internal/provider/codebuddy/`（逐行解析、malformed 带行号 fail-closed、callId 配对、unknown 记录保留、WarningRecorder、`path.PhysicalPath` 项目边界）。
> - token/model 与会话元数据 — `CODEBUDDY-003`：Turn.TokenUsage 与 session 级聚合、Session.Model、created/updated 与 cwd/摘要元数据、tokens 信号 provider 化。
> - selection/config 与工具描述 — `CODEBUDDY-004`：codebuddy 的默认值与 `provider: "all"` 聚合、provider 参数描述从 `selection.Names()` 派生，并修正 agy 的同一共享面缺陷。
> - registry 与全部 MCP 查询表面 — `CODEBUDDY-005`：registry 构造、`SelectCodebuddyFiles`、query_sessions 列举/精确/scope/warnings、discovery、analysis 接线。
> - status/分页/边界/FTS — `CODEBUDDY-006`：status/archived 能力矩阵、`ListSessionsPage`/`FetchSessionsBounded`、`path.PhysicalPath` 精确项目边界、Extensions 与 FTS 指纹。
> - MCP host 注册与安装 — `CODEBUDDY-007`：CodeBuddy 官方 MCP 注册（固定 `META_CC_HOST=codebuddy`）、幂等安装/卸载（保留无关条目）、launch-mcp.js 版本回退链、插件资产边界。
> - 端到端验收与发布 — `CODEBUDDY-008`：真实 host 只读 initialize/tools/list/tools/call 的验收脚本、README/Installation/Integration 文档、版本面同步与最终验证。
> - 最终可重复验收由 AC-002 承载；上述每条退出条件映射到 AC-002 与这八个任务。

**残余事项（需复核人一并裁定，不在本提案授权内）**：AC-002 仍为 draft，capability 闸因载体 `scripts/codebuddy-support-acceptance.sh` 尚未落地而拒绝激活。即使加入退出条件与范围两节，只要 AC-002 仍在域集之外，`goalSufficiencyVerdict()` 仍因 `inScopeAcs.length === 0` 返回 `insufficient`，语义判官仍不会运行。要让 verdict 变为 `covered`，复核人需同时让 AC-002 进入在域集：载体由 CODEBUDDY-008 交付后由人激活，或把 AC-002 的 criterion 改成 capability/fidelity 闸可接受的零副作用读数。

<!-- dedup-ref --> 未发现同一机制的既有提案任务：`grep -rlE '退出条件|充分性|sufficiency' tasks/` 只命中 `tasks/gap-goal-001-exit-conditions-and-scope.md`，它针对 GOAL-001 且已 needs-human；它只作形态参考，不覆盖 GOAL-002，两者不是重复立案。

## Acceptance Criteria

- [ ] `## Proposal` 的第一个内容行逐字为 `GOAL-002 充分性 insufficient：正文缺非空 ## 退出条件 节`；`awk '/^## Proposal$/{f=1;next} f&&NF{print;exit}' tasks/gap-goal-002-exit-conditions-and-scope.md` 输出与该句逐字相同。
- [ ] 提案逐字引用 goal 标题「完整支持 CodeBuddy 会话分析」与 `## Outcome` 原文，并指出正文只有 `## Outcome` / `## Provider contract` / `## Boundaries and data` / `## Acceptance` 四节；`grep -c '^## 退出条件$' goals/GOAL-002-*.md` 与 `grep -c '^## 范围$' goals/GOAL-002-*.md` 当前均为 0。
- [ ] 提案记录的现场读数可复核：follow-up key `03697f2a…` 等于用 quay 0.35.0 `sufficiencyCacheKey()` 对 live goal + 在域 AC（0 条）复算的 key，且 `goalSufficiencyVerdict()`=`insufficient`；AC-002 的 `activationBlocked.missingCarriers` 逐字为 `scripts/codebuddy-support-acceptance.sh`。
- [ ] 提案把每条退出条件映射到 AC-002 或 CODEBUDDY-001…008 之一，`grep -o 'CODEBUDDY-00[1-8]' tasks/gap-goal-002-exit-conditions-and-scope.md | sort -u | wc -l` 输出 `8`。
- [ ] 复核人记录接受或拒绝该正文修订及理由；把接受的文本写入 goal 正文只能由人完成（待外部）。

## Definition of Done

- [ ] 复核人把接受的 `## 退出条件` 与 `## 范围` 文本写入 `goals/GOAL-002-完整支持-codebuddy-会话分析.md`，不改变 GOAL/AC 的 status；该行只能由人写入（待外部）。
- [ ] AC-002 的激活路径已被裁定并记录：`scripts/codebuddy-support-acceptance.sh` 落地后由人激活 AC-002，或把 criterion 改为 capability/fidelity 闸可接受的零副作用读数；该行只能由人写入（待外部）。
- [ ] 应用后下一轮 `goal-round.jsonl` 的 `goal-sufficiency` 不再以「正文缺非空 `## 退出条件` 节」为原因，且 `.quay/goal-sufficiency-followup.json` 中 GOAL-002 条目按新 key 重取样或消失；该行只能由人写入（待外部）。
- [ ] 本任务以可复核的 sufficiency 读数为交付物收尾，而不是只留一份提案文本。

## Touches

- tasks/gap-goal-002-exit-conditions-and-scope.md
- goals/GOAL-002-完整支持-codebuddy-会话分析.md
- goals/AC-002-完整-codebuddy-支持可实测验收.md