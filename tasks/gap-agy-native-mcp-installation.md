---
id: gap-agy-native-mcp-installation
title: 交付 agy 原生 MCP 安装配置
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

依据任务 1 对 agy 官方支持能力的确认，提供可安装、可校验、可重复升级和可卸载的 Quay MCP 接入配置，并为 agy 启动的 meta-cc MCP server 固定注入 `META_CC_HOST=agy`。如果 agy 不提供插件/skill/命令市场能力，就交付其官方 MCP 配置路径和清晰说明，不伪造插件格式或宣称原生插件支持。

## Plan

核实 agy MCP 用户级/项目级注册语义及推荐命令，新增对应的安装/验证/卸载脚本或配置模板。脚本须安全合并用户配置、避免静默覆盖，重复运行保持幂等；升级后验证实际生效命令、环境变量和工具发现。仅当官方文档确认支持时才打包 skills/commands。

## Acceptance Criteria

- [ ] 官方 agy 配置可从干净用户配置安装，指向 meta-cc MCP 启动器且传递 `META_CC_HOST=agy`。
- [ ] 安装、校验、重复安装/升级、卸载均有自动化测试；重复操作幂等且不破坏无关配置。
- [ ] 在隔离 agy 配置中完成 MCP server initialize、tools/list 和只读调用，并验证环境变量值。
- [ ] 交付内容严格遵循 agy 官方支持的配置/扩展机制；不支持的插件、skills 或 slash commands 不被伪装成已支持。

## Definition of Done

- [ ] 从干净配置完成安装及只读工具调用，再完成卸载并验证仅移除本工具管理的配置。
- [ ] 安装与验证命令记录在用户文档中，且第二次安装/升级不改变非目标配置。
- [ ] 至少覆盖 Linux 当前支持场景；若 agy 有其他受支持平台，明确列出并测试相应路径。

## Touches

- tasks/gap-agy-native-mcp-installation.md
- scripts/install/install-agy-mcp.sh (new)
- scripts/install/uninstall-agy-mcp.sh (new)
- scripts/install/test-agy-mcp.sh (new)
- plugin-src/.agy-plugin/plugin.json (new)
- plugin-src/.agy-mcp.json (new)
- plugin-src/scripts/launch-mcp.js
- docs/guides/installation.md (new)
- tests/scripts/install-agy-mcp.test.sh (new)
