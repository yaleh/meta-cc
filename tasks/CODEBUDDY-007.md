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
- [x] 注册行含 `META_CC_HOST=codebuddy`；omitted 默认解析为 codebuddy。
- [x] 安装保留无关 server/未知顶层键；卸载只移除 managed row。
- [x] server 启动诊断全走 stdout 之外（stderr）；插件边界有文档说明。

## Definition of Done
- [x] 真实 CodeBuddy host 可按官方 MCP 机制发现并调用 meta-cc。

## Evidence
- AC1（注册行钉 host marker + omitted 默认）：`scripts/install/test-codebuddy-mcp.sh` 断言安装行 `type=stdio, command=node, args=[绝对 launcher], env.META_CC_HOST=codebuddy`；`plugin-src/.codebuddy-mcp.json` 模板同样钉 `codebuddy` 且 launcher 为 `./scripts/launch-mcp.js`。omitted provider 实测：本任务树 `go build -o …/meta-cc-mcp ./cmd/mcp-server`，以 `META_CC_HOST=codebuddy` 从 `/tmp` 发起 stdio `query_sessions {"limit":2}`（不带 provider）→ 返回 2 行且 `provider` 全为 `codebuddy`，warnings 均为 `provider codebuddy: …`（不是 claude 回退）。
- AC2（安装保留/卸载最小）：默认 arms 以含无关 `other` server、`disabledMcpServers`、`customTopKey`、`anotherKey` 的种子配置实测：install 后 `other` 与未知顶层键 deep-equal，`meta-cc` 从 `disabledMcpServers` 移除而 `other` 保留；重复 install 报 `changed=false` 且配置 SHA256 不变；uninstall 只删 `meta-cc` 行及其 disabled 项，`other`/未知键 deep-equal；同名异主条目 exit 3，`--force` 替换写备份且保留用户额外字段；坏 JSON exit 2、缺 launcher exit 4；重复 uninstall `changed=false`。
- AC3（诊断只在 stdout 外 + 文档边界）：launcher `--dry-run` stdout 恰好一行 JSON、stderr 为空；`META_CC_MCP_BINARY` 缺失与不支持 platform 两种启动失败 stdout 均为空、诊断写 stderr；假 server 的 stdout 原样通过而 stderr 诊断被保留；live 会话 stdout 只有合法 JSON-RPC 行（服务端启动日志与 OTEL span 都在 stderr）。插件边界写在 `README.md` Method 5 与 `docs/guides/adding-a-coding-agent.md` §14：不发布 `.codebuddy-plugin/` 资产，仅支持 user-scope 注册（无 `--scope plugin`）。
- DoD（真实 host 发现并调用）：本机 CodeBuddy CLI 2.191.1，用官方 `--strict-mcp-config --mcp-config <throwaway.json>` 机制（不写用户配置）：首个会话按安装行拉起探针 server，spawn env=`META_CC_HOST=codebuddy`，完成 initialize → tools/list → tools/call（返回 `probe:contract-ok`）；真实 arm 用同一安装脚本注册真实 `launch-mcp.js`，CodeBuddy 发现并调用真实 `query_sessions`（tools/list 含该工具、tools/call 到达服务端，stdout 全为 JSON-RPC）。回归：`make test-plugin-launcher` 15/15 PASS、`go test ./internal/release/...` ok、`go build ./cmd/mcp-server` ok。
该轴仍暗,理由:本任务只改 CodeBuddy MCP 注册模板、安装/卸载/测试脚本与文档，未新增或迁移 Go 包与 import 边，L_D/L_G 无本任务可归因的新读数。

## Touches
- plugin-src/mcp_config.json
- plugin-src/.mcp.json
- plugin-src/.codebuddy-mcp.json (new)
- plugin-src/scripts/launch-mcp.js
- scripts/install/codebuddy-mcp-config.js (new)
- scripts/install/install-codebuddy-mcp.sh
- scripts/install/uninstall-codebuddy-mcp.sh
- scripts/install/test-codebuddy-mcp.sh (new)
- README.md
- docs/guides/adding-a-coding-agent.md
- tasks/CODEBUDDY-007.md
