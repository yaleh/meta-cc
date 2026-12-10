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

## Evidence

### 机制核实（agy 1.5.28，2026-12-10）

- 官方文档 `~/.gemini/antigravity-cli/builtin/skills/agy-customizations/docs/{mcp_servers,plugins,skills,json_configs}.md`：user 级 MCP 为 `$HOME/.gemini/config/mcp_config.json`，workspace 级为 `<workspace>/.agents/mcp_config.json`；原生插件接受根 `plugin.json`、`.antigravity-plugin/plugin.json` 或 `.gemini-plugin/plugin.json`，MCP 从插件根 `mcp_config.json` 加载，插件可带 `skills/`，但**没有 commands**。
- `agy plugin validate <dir> --json` 实测：`.agy-plugin/plugin.json` 报错 “no plugin.json found at the plugin root or in .antigravity-plugin or .gemini-plugin”；因此交付改用官方 `.antigravity-plugin/plugin.json` + `mcp_config.json`，没有伪造 `.agy-plugin` 或 `.agy-mcp.json`。
- `agy mcp add` 实测：保留无关 server 与未知顶层键，重复 add 字节一致；`agy mcp remove` 只删目标项。
- 插件相对参数实测：插件 `mcp_config.json` 的 `args:[\"./scripts/launch-mcp.js\"]` 被解析为 `<plugin-dir>/scripts/launch-mcp.js`，且子进程 cwd = 插件目录；`META_CC_HOST=agy` 在该子进程中可读。`agy plugin install` 会复制整个插件目录（含 `scripts/`、`skills/`、`bin/`）。

### 实现

- `scripts/install/install-agy-mcp.sh`：`--scope user|workspace|plugin`。user/workspace 通过 `agy-mcp-config.js` 原子合并 JSON：保留无关项、拒绝覆盖非本工具签名条目（签名 = `command=node` 且 `env.META_CC_HOST=agy`），`--force` 才替换并写时间戳备份，非法 JSON 拒绝修改，重复安装字节不变。plugin scope 只暂存 agy 支持的组件并以 `agy plugin validate --strict` 校验后 `agy plugin install`。
- `scripts/install/uninstall-agy-mcp.sh`：只删本工具管理的条目/插件，重复执行为 no-op。
- `scripts/install/test-agy-mcp.sh`：校验条目、launcher dry-run、`agy mcp list`/`agy plugin list --json`；`--live` 快照真实用户配置，注册临时 probe 行（并可选注册真实 meta-cc 行），运行真实 agy session，断言 spawn env/cwd、initialize、tools/list、只读 tools/call，结束时删除临时行并按字节恢复配置。
- `scripts/install/agy-mcp-config.js`：安装器的 JSON 引擎（install/uninstall/check；原子写 + fsync + rename）。
- `plugin-src/.antigravity-plugin/plugin.json` + `plugin-src/mcp_config.json`：官方原生插件清单，MCP 启动器用相对路径，注入 `META_CC_HOST=agy`；插件只发布官方支持的 3 个 skills，不发布 commands。
- `plugin-src/scripts/launch-mcp.js`：版本清单按 `.claude-plugin` → `.antigravity-plugin` → `.codex-plugin` → 根 `plugin.json` 回退，agy 插件即使没有 Claude 清单也能解析版本。
- `docs/guides/installation.md`：安装/校验/升级/卸载命令、三种 scope、配置保留规则、平台与当前限制。

### 验证记录（均在本 worktree 执行）

- `bash tests/scripts/install-agy-mcp.test.sh` → `pass 46 fail 0 skip 1`（skip = 未开启 live）。
- `META_CC_AGY_LIVE_TEST=1 META_CC_MCP_BINARY=<worktree build> bash tests/scripts/install-agy-mcp.test.sh` → `pass 47 fail 0 skip 0`。
- live 断言输出：`agy spawned the server with META_CC_HOST=agy at the session cwd`；`agy completed initialize + tools/list`；`read-only tools/call over the configured row returned probe:contract-ok`；`agy listed the real meta-cc tools over a clean JSON-RPC stdout`；`read-only agy-provider query over the configured launcher succeeded`。
- live 结束后真实 `~/.gemini/config/mcp_config.json` 恢复为原 server 集合 `chrome-devtools/playwright/quay`，无残留 schema 目录。
- `node --test tests/scripts/launch-mcp.test.js` → 15 pass / 0 fail（含新增 agy 清单版本回退用例）。
- `agy plugin validate <staged plugin> --strict --json` → exit 0，`mcpServers=1`、`skills=3`、仅 logo note。
- `go test ./internal/mcp/observability/... ./internal/config/...` → ok；`go build ./...` → ok。
- 修复了一项阻断 AC3 的路径问题：MCP server 原先用 `slog.NewJSONHandler(os.Stdout)` 写诊断日志，agy 的严格 stdio 客户端会因此在首个非 JSON 行丢弃 server。改为 `os.Stderr` 并新增回归测试 `TestInitLoggerWritesToStderr`；修复后真实 meta-cc server 在 agy 下完成 initialize + tools/list，stdout 无非 JSON 行。
- 日志改到 stderr 后，`internal/version` 的 `TestLDFLAGSCommitAndBuildTimeAreWired` 仍从 stdout 解析启动日志而变红（fan-in suite 唯一失败项）；同步把该回归测试改为从 stderr 解析，`go test ./internal/version/ -run 'TestLDFLAGSCommitAndBuildTimeAreWired|TestNoHandDuplicatedDeadPathLDFLAGS' -count=1` → PASS。

该轴仍暗,理由:本任务新增安装脚本、官方插件清单、测试与文档，唯一生产代码改动是日志输出目的地（stdout→stderr），未新增生产模块依赖边，L_D/L_G 没有本任务可测的新读数。

## Acceptance Criteria

- [x] 官方 agy 配置可从干净用户配置安装，指向 meta-cc MCP 启动器且传递 `META_CC_HOST=agy`。
- [x] 安装、校验、重复安装/升级、卸载均有自动化测试；重复操作幂等且不破坏无关配置。
- [x] 在隔离 agy 配置中完成 MCP server initialize、tools/list 和只读调用，并验证环境变量值。
- [x] 交付内容严格遵循 agy 官方支持的配置/扩展机制；不支持的插件、skills 或 slash commands 不被伪装成已支持。

## Definition of Done

- [x] 从干净配置完成安装及只读工具调用，再完成卸载并验证仅移除本工具管理的配置。
- [x] 安装与验证命令记录在用户文档中，且第二次安装/升级不改变非目标配置。
- [x] 至少覆盖 Linux 当前支持场景；若 agy 有其他受支持平台，明确列出并测试相应路径。

## Touches

- tasks/gap-agy-native-mcp-installation.md
- scripts/install/install-agy-mcp.sh (new)
- scripts/install/uninstall-agy-mcp.sh (new)
- scripts/install/test-agy-mcp.sh (new)
- scripts/install/agy-mcp-config.js (new)
- plugin-src/.antigravity-plugin/plugin.json (new)
- plugin-src/mcp_config.json (new)
- plugin-src/scripts/launch-mcp.js
- docs/guides/installation.md (new)
- tests/scripts/install-agy-mcp.test.sh (new)
- tests/scripts/launch-mcp.test.js
- internal/mcp/observability/observability.go
- internal/mcp/observability/observability_test.go
- internal/version/ldflags_test.go

## Blocker

**2026-12-10T14:33:09.534Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=suite: 2026/12/10 22:33:01 ERROR tool execution failed tool_name=query_session_signals error="failed to get query files: failed to locate current session: no sessions found for project \"/data/home/yale/work/meta-cc-worktrees/gap-agy-native-mcp-installation/cmd/mcp-server\" (hash: -data-home-yale-work-meta-cc-worktrees-gap-agy-native-mcp-installation-cmd-mcp-server): checked transcript roots: claude=/tmp/TestQueryToolsDoNotUseCLI2286355960/001/.claude/projects (project-hash), codex=/tmp/TestQueryToolsDoNotUseCLI2286355960/002/codex-home/sessions" error_type=general_error
- run_id：wk-prod-anchor
- session_id：aecae8f7-5695-4573-beb9-df8d73d81019
