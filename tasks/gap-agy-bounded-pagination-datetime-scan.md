---
id: gap-agy-bounded-pagination-datetime-scan
title: "agy: limit>0 的有界分页在真实 store 上返回 0（datetime 声明列被 driverString 拒绝）"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on: []
goal_ac: AC-001
---
## Finding
当前 `main`（`19e57f0`）上实测：`query_sessions {provider:"agy", cwd:"/data/home/yale/work/meta-cc", limit:3}` 返回 `data=[]`、`returned_records=0`，warning 为 `provider agy: agy summaries database ~/.gemini/antigravity-cli/conversation_summaries.db: column "last_modified_time": unexpected driver value time.Time for a text column`；同一查询不带 `limit` 正常返回 12 条；`limit=5/10/12/13` 全部失败。`provider:"all"` 不受影响（agy arm 不走 bounded）。

根因：
- 真实 DB 的 `last_modified_time` 与 `last_user_input_time` 声明为 `datetime`（`PRAGMA table_info`），值以文本存储（`typeof=text`）；modernc sqlite 依据声明类型把值返回为 `time.Time`。
- 有界路径 `scanSummaryValues`（`internal/provider/agy/sessions.go:296-310`）扫描原始 driver 值，再经 `rowFromValues`（`internal/provider/agy/summaries.go:168-191`）→ `driverString`（`summaries.go:194-205`）只接受 `string/[]byte/nil`，遇到 `time.Time` 即报错。
- 无界路径使用 `reader.scan` 的 `sql.NullString` 目标，database/sql 会把 `time.Time` 转成字符串，因此不受影响。
- 测试建表使用 `last_modified_time TEXT`（`internal/provider/agy/provider_test.go:1160,1212`），从未覆盖 `datetime` 声明；acceptance live 臂也不带 `limit`。因此 `gap-agy-session-listing-unbounded` 虽已 done，仍遗漏了真实声明类型这一情形。

## Proposal
在 `newSummariesReader` 构建 `selectList`（`internal/provider/agy/summaries.go:119-140`）时，对非数值列使用 `CAST(<col> AS TEXT)`，让 driver 返回原始存储文本；数值列保持不变。这样 keyset cursor 与存储文本逐字节一致（把 `time.Time` 格式化为 RFC3339Nano 会把日期与时间之间的空格变成 `T`，破坏 `createdOrderExpr` 的续页比较）。同时新增一个把 `last_modified_time`（以及 `last_user_input_time`）声明为 `datetime` 的测试 store，驱动 `ListSessionsPage`/`FetchSessionsBounded` 跨页与续页。

## Plan
1. 修改 `selectList` 构建：非数值列写为 `CAST("+spec.column+" AS TEXT)`；保持列名与顺序用于按位置扫描；确认 `createdOrderExpr` 的 WHERE/ORDER BY 仍使用原始列名。
2. 新增测试：`datetime` 声明 store；首页、`NextCursor` 续页、耗尽、相同时间戳的 id tie-break；断言返回的 Created/Updated 文本与存储文本完全相等（不只断言顺序）；断言无 `unexpected driver value` warning。
3. 回归：既有 TEXT 声明 store 测试、无界列举、`provider:"all"`、status/archived 过滤保持不变。
4. 真实 store 验证：构建到临时路径，执行 `query_sessions {provider:"agy", cwd:<project>, limit:3/12/13}`，期望 3/12/12 条且无 warning；记录命令与输出。
5. 运行 scoped 测试与 `bash scripts/agy-support-acceptance.sh --offline`，要求 exit 0。
6. 若文档涉及列类型，更新 `docs/reference/agy-history-model.md`。

## Acceptance Criteria
- [ ] 真实 store 上 `query_sessions {provider:"agy", cwd:<project>, limit:3}` 返回 3 条且无 `unexpected driver value time.Time` warning；`limit=12/13` 返回 12 条。
- [ ] `selectList` 对每个非数值列使用 `CAST(<col> AS TEXT)`，数值列保持数值。
- [ ] 新增测试 store 将 `last_modified_time`（及 `last_user_input_time`）声明为 `DATETIME`，覆盖首页、cursor 续页、耗尽、同时间戳 tie-break。
- [ ] cursor 与存储时间戳文本逐字节一致（断言相等，而非仅顺序）。
- [ ] 既有 TEXT store 测试、无界列举、`provider:"all"`、status/archived 过滤保持绿色。
- [ ] scoped `go test` 全绿，`bash scripts/agy-support-acceptance.sh --offline` exit 0；证据写入任务。

## Definition of Done
- [ ] 真实 store 的 limit 查询已用命令与输出验证并记录。
- [ ] 测试可在干净 checkout 复跑，且在修复前代码上会失败。
- [ ] 无界/`all` 路径行为无变化。

## Touches
- tasks/gap-agy-bounded-pagination-datetime-scan.md
- internal/provider/agy/summaries.go
- internal/provider/agy/sessions.go
- internal/provider/agy/provider_test.go
- docs/reference/agy-history-model.md