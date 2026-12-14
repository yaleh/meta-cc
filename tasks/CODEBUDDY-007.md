---
id: CODEBUDDY-007
title: "codebuddy: MCP host 注册、安装/卸载与打包一致性"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-004
  - CODEBUDDY-005
goal_ac: AC-002
---
## Finding
指南第 14 节要求为宿主提供原生 MCP 接入。CodeBuddy 实测使用 `~/.codebuddy/.mcp.json` 的 `mcpServers`（`type: "stdio"`），无已知 host env → 必须在注册行显式钉 `META_CC_HOST=codebuddy`；否则 omitted-provider 回落到 claude。其插件格式（`~/.codebuddy/plugins/known_marketplaces.json`）与 agy 不同，指南无先例，未确认前不得伪造清单。诊断必须写 stderr（严格 stdio client 会因非 JSON stdout 丢弃 server，agy 曾有此 bug）。

## Proposal
提供 CodeBuddy MCP 注册（含固定 env）、幂等安装/卸载脚本（保留无关条目）、`launch-mcp.js` 版本回退链；确认插件机制后再决定 `.codebuddy-plugin/` 资产，否则在文档中明确边界。

## Plan
1. 注册行：`mcpServers.meta-cc` + `env.META_CC_HOST=codebuddy`。
2. 安装/卸载脚本（原子、幂等、保留未知字段，支持 host 允许的作用域）+ 测试。
3. `launch-mcp.js` 纳入 codebuddy 回退顺序；诊断写 stderr。
4. 验证 CI：MCP 配置钉 env、安装边界测试通过。

## Acceptance Criteria
- [ ] 注册行含 `META_CC_HOST=codebuddy`；omitted 默认解析为 codebuddy。
- [ ] 安装保留无关 server/未知顶层键；卸载只移除 managed row。
- [ ] server 启动诊断全走 stdout 之外（stderr）；插件边界有文档说明。

## Definition of Done
- [ ] 真实 CodeBuddy host 可按官方 MCP 机制发现并调用 meta-cc。

## Touches
- plugin-src/mcp_config.json
- plugin-src/.mcp.json
- scripts/install/install-codebuddy-mcp.sh
- scripts/install/uninstall-codebuddy-mcp.sh
- plugin-src/scripts/launch-mcp.js
- tasks/CODEBUDDY-007.md
