---
id: GOAL-001
title: 完整支持 Google Antigravity 会话分析
status: achieved
kind: goal
origin: 用户明确授权创建并激活“完整 agy 支持”目标；范围和 provider 行为决策由用户确认。
activatedAt: 2026-12-10T13:55:35.136Z
statusLog:
  - at: 2026-12-11T15:12:17.148Z
    from: active
    to: achieved
    actor: worker:gap-agy-support-acceptance-script
    reason: "独立裁决: AC-001 achieved (goal gate pass, 2026-12-11) and the live arm
      verified the Provider contract (META_CC_HOST=agy, omitted→agy,
      provider=agy, all includes agy, linked tool_use/tool_result read) on agy
      1.5.29; official MCP install/uninstall and fixture/release consistency
      tests pass"
---
## Outcome

完整支持 Google Antigravity（agy）：agy 可通过其官方 MCP 接入方式调用 meta-cc，并由 provider `agy` 定位、解析和分析 agy 会话记录。实现必须覆盖 MCP 原生配置、provider/locator/parser、经确认格式来源的 fixture 与自动化测试、安装验证、文档和发布检查。

## Provider contract

- provider ID 固定为 `agy`。
- agy 启动 MCP server 时必须设置 `META_CC_HOST=agy`。
- 省略 provider 参数时，agy host 默认选择 `agy`。
- `provider: "all"` 的结果必须包含 `agy`。

## Boundaries and data

MCP client 能调用 meta-cc 不等于 agy 会话 provider 已实现。必须基于 agy 官方机制提供原生 MCP 配置；只有 agy 官方确实支持插件/skill/命令机制时才发布对应资产，否则准确记录边界。实现前确认官方会话存储及 transcript 格式，不得猜测目录或 schema；真实用户数据须先取得明确授权，优先官方导出或脱敏样本。

## Acceptance

关联验收记录 `AC-001` 定义最终可重复验收命令。所有实现 tasks 均须保持 todo，直到依赖满足并由正常 Quay gate 流程推进；不得以 fixture 存在代替真实 agy MCP 只读操作与真实格式验证。