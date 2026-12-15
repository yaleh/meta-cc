---
id: DEPLOY-003
title: "部署: Codex/agy/CodeBuddy 的 dev/release 通道与单注册开关"
status: ready
labels:
  - deployment
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-001
  - DEPLOY-002
---
## Finding
quay 按 host 用不同 dev 通道：Codex 用项目 `.codex/config.toml` 相对路径 `cwd="."` 指向 vendored dist（不写绝对路径，避免 CI 红）；agy 无项目级 MCP（实测忽略），故用 `agy-mcp-sync.sh --dev/--release/--status` 保证同一时刻只有一个 enabled 行；CodeBuddy 用 `~/.codebuddy/.mcp.json` 逐字合并（CLI `mcp add-json` 会重排整个文件）。meta-cc 现状：`configure-codex-dev.py` 写机器相关绝对 checkout 路径；`install-agy-mcp.sh --scope workspace` 写 `<workspace>/.agents/mcp_config.json`（可能是死配置）；CodeBuddy 只有正式注册、无 dev 通道。

## Proposal
Codex dev 配置改 repo 根相对 `cwd="."`；为 agy/CodeBuddy 增加 `meta-cc-mcp-sync.sh --dev|--release|--status`，dev 行用 `META_CC_MCP_BINARY` 指向从 HEAD 新构建的二进制，release 行指向稳定安装位置；任一时刻单一 enabled 行；用户配置逐字合并、保留无关条目。

## Plan
1. 改 `configure-codex-dev.py` 为相对路径并补 selfcheck。
2. 实现 `meta-cc-mcp-sync.sh`（含 `--status` 读出当前通道：dev/release/ambiguous/none/not-evaluated）。
3. agy 用 `agy mcp remove/add` 或等价原子切换；CodeBuddy 复用 `codebuddy-mcp-config.js` 的逐字合并。
4. 测试：dev↔release 切换后仅一行、配置无漂移、status 断言；验证 agy workspace scope 是否真生效并据结果修正声明。

## Acceptance Criteria
- [x] 四个 host 均可一键切 dev/release，status 能读出当前通道。
- [x] agy/CodeBuddy 任一时刻只有一个 enabled meta-cc 行；无关条目逐字保留。
- [x] Codex dev 配置不含机器绝对路径；agy project-scope 的有效性有实测结论并写入 hosts.json。

## Definition of Done
- [x] dev 工作区跑 HEAD 构建，消费机跑稳定正式版，二者互不干扰；dev 与 release 注册任一时刻不并存，切换可逆。

## Evidence
- `bash tests/scripts/meta-cc-mcp-sync.test.sh` → `pass 71 fail 0`：四 host `--status`、agy/CodeBuddy dev↔release 单行不变量、无关条目保留、dev→release→dev 回环、foreign 行拒绝、claude/codex 委派命令。
- `python3 tests/scripts/codex_dev_test.py` → `Ran 5 tests ... OK`：managed block 为 `command="./plugin-src/bin/meta-cc-mcp"` / `cwd="."`，配置文本不含 checkout 绝对路径，`--check` 与 `--remove` 回环。
- `go test ./internal/config/ ./internal/release/ ./tests/ -count=1` → 全部 ok（含 hosts 声明契约与 `tests/mcp_sync_test.go` 对上面脚本的套件化接线）。
- 隔离 HOME 下真实执行 claude 通道：`--dev` → status dev，`--release` → status release，`--dev` → status dev（每步 rc=0）。
- 本机真实四 host 读数：`{"claude":"release","codex":"none","agy":"none","codebuddy":"none"}`。
- agy project scope 在 1.5.31 复测（2026-12-15）：仅声明在 `<workspace>/.agents/mcp_config.json` 的探针 server 在 workspace cwd 启动并注入 env，`tools/call` 返回 `probe:workspace-scope-ok`；结论已写入 `plugin-src/hosts.json` 的 `projectScopedWhy`。
- 已知无关红：`bash tests/scripts/install-agy-mcp.test.sh` 的 5 条 native-plugin 臂在 develop 上同样因 `3.10.0-dev` vs `3.10.0` 失败（已用 `git show develop:` 核对 blob），本任务未触及该版本面。
该轴仍暗,理由:本任务只改部署脚本、hosts 声明与测试，未改 Go 包结构；archguard scope 不覆盖这些脚本，故无 L_D/L_G 读数。

## Touches
- scripts/install/configure-codex-dev.py
- scripts/install/meta-cc-mcp-sync.sh (new)
- scripts/install/agy-mcp-config.js
- scripts/install/codebuddy-mcp-config.js
- scripts/install/install-agy-mcp.sh
- plugin-src/hosts.json
- tests/scripts/codex_dev_test.py
- tests/scripts/meta-cc-mcp-sync.test.sh (new)
- tests/mcp_sync_test.go (new)
- tasks/DEPLOY-003.md
