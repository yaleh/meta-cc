---
id: gap-agy-provider-locator-parser
title: 实现 agy provider locator parser
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on:
  - gap-agy-mcp-and-session-contract
goal_ac: AC-001
---
## Proposal

在契约任务确认 agy 会话格式后，增加 `agy` provider、locator 和 parser，并贯通 provider registry、选择器、host config、默认 provider 与聚合查询。严格沿用项目的 provider 接口和错误处理约定；解析不支持或损坏的 transcript 时给出可诊断结果，不能把 Claude/Codex 路径或格式套用于 agy。

## Plan

先依据已证实的 agy 数据契约定义定位边界和 parser 输入，再实现 provider 生命周期与统一 conversation 转换。更新 provider selection、META_CC_HOST 校验/default resolver、raw-files registry 和所有依赖 provider 列表的 dispatch；增加 host 默认与 all 聚合的单元测试。

## Acceptance Criteria

- [ ] 选择器接受 `agy`，错误提示列出有效 provider；`META_CC_HOST=agy` 有效且省略 provider 时解析为 `agy`。
- [ ] agy host 的显式 `provider: all` 包含 Claude、Codex 与 agy，各 provider 数据仍保持各自 schema/来源。
- [ ] locator 仅接受经契约确认的会话位置和项目边界；parser 将经确认的 user/assistant/tool 记录转换为统一 conversation 类型。
- [ ] 未支持版本、损坏记录、权限拒绝和路径逃逸均有可诊断且 fail-closed 的行为。
- [ ] 对应 Go 包测试通过，且 provider registry、dispatch 和 raw-file 路径无遗漏。

## Definition of Done

- [ ] provider/locator/parser 在真实 provider 接口中可被调用，而非只有独立 parser 文件。
- [ ] 针对至少一个 agy 官方或获授权样本完成会话列举、指定 session 加载和统一记录读取。
- [ ] `go test` 覆盖新增逻辑和 host/default/all 决策，完整测试命令及结果写入任务证据。

## Touches

- tasks/gap-agy-provider-locator-parser.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/locator/agy.go
- internal/locator/agy_test.go
- internal/config/provider.go
- internal/config/provider_test.go
- internal/provider/selection/selection.go
- internal/provider/selection/selection_test.go
- internal/provider/rawfiles/rawfiles.go
- internal/provider/registry.go
- internal/conversation/provider.go