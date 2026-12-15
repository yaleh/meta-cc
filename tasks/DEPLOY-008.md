---
id: DEPLOY-008
title: "部署: dev 通道自举文档与当前 CodeBuddy 会话验证"
status: ready
labels:
  - deployment
  - dev-channel
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-003
  - DEPLOY-004
---
## Finding
实测当前会话：`~/.codebuddy/.mcp.json` 只有 chrome-devtools/playwright/quay 三行，没有 meta-cc；工具列表无 `mcp__meta-cc__*`。最短路径是从 HEAD 构建二进制、在注册行用 `META_CC_MCP_BINARY` 指向它、重启会话。但这属于 dev 通道的手工版，缺可复现文档/脚本，且写的是用户配置——执行前必须取得用户明确授权。

## Proposal
把 dev 自举做成文档 + 可选脚本：构建命令、`meta-cc-mcp-sync.sh --dev <host>`、重启说明、回滚到 `--release` 的命令；文档中明确"只在用户授权时写用户级配置"。在用户授权的前提下，用当前 CodeBuddy 会话做一次端到端自举验证：新会话中 meta-cc 工具可见、omitted→codebuddy、`query_sessions {provider:"codebuddy"}` 对真实会话有数据。

## Plan
1. 写 `docs/guides/dev-channel.md`（或在 installation.md 增节），列四 host 的 dev/release 命令与回滚。
2. 提供 `--dev` 自举脚本（dry-run 默认，实际写入需显式确认 flag）。
3. 在隔离 HOME 上先验证脚本，再（经授权）在本机当前 host 执行一次并记录证据。
4. 更新 hosts.json 的 devChannel 字段与 README 链接。

## Acceptance Criteria
- [x] 文档命令在干净 checkout 可复现；dry-run 不写任何用户配置。
- [x] 经授权执行后，新会话可见 meta-cc 工具，META_CC_HOST=codebuddy 生效，`provider=codebuddy` 对真实会话返回数据。
- [x] `--release` 能回到正式通道，且用户原有无关配置逐字保留。

## Definition of Done
- [x] 开发者可在数条命令内让当前 host 跑上 HEAD 构建，并随时回到正式版。
- [x] `docs/guides/dev-channel.md` 记录四 host 的 dev/release 命令、dry-run 默认行为与回滚步骤，并写明仅在用户授权时写用户级配置。

## Evidence
- 文档：`docs/guides/dev-channel.md` 新增四 host 命令表、授权警告、`--dry-run` 预览、重启说明、`--install-only`/`--release` 回滚、退出码与隔离验证覆盖项；`docs/guides/installation.md` 增 "Dev channel" 节并链接，README 文档索引链接；四个 host 的 `docs` 数组均声明该文件（`internal/config/provider_test.go` 的存在性检查覆盖）。
- `bash tests/scripts/meta-cc-mcp-sync.test.sh` → `meta-cc-mcp-sync tests: pass 125 fail 0 skip 0`。新增第 8 节：`--host all --dev|--release --dry-run` 前后对 7 个用户/项目配置文件逐字节取 sha，全部相同（AC1）；新增第 9 节：符号链接 HOME 下 release launcher 必须选中 stable install。
- `go test ./tests/ ./internal/config/ ./internal/release/ -count=1` → 三个包全部 ok（含 `tests/dev_channel_doc_test.go` 对四 host 命令、dry-run、回滚、授权声明的钉子）。
- 干净 checkout 复现（worktree HEAD + `make stage`）：`./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev --root <checkout> --no-build --dry-run` rc=0，只打印计划行；真实 `~/.codebuddy/.mcp.json` sha256 保持 `b23582ee…bb815e` 不变（AC1 真实宿主读数）。
- 经授权执行 dev：`--host codebuddy --dev` rc=0 → `--status` = `codebuddy dev`；行内容 `launcher=<checkout>/plugin-src/scripts/launch-mcp.js`、`META_CC_MCP_BINARY=<checkout>/plugin-src/bin/meta-cc-mcp`（HEAD 构建 sha256 `b15ccd14…dbc0ee`，initialize 自报 3.10.0）、`META_CC_HOST=codebuddy`。
- 新 CodeBuddy 会话（2.191.1，`--strict-mcp-config --mcp-config` 加载逐字复制的真实行，`--model hy4flash-free --no-session-persistence`）：发现并调用 `mcp__meta-cc__query_sessions`；显式 `provider=codebuddy` 返回 1 个真实会话，省略 provider 返回同一会话且 `firstProvider=codebuddy` → `META_CC_HOST=codebuddy` 生效（AC2）。同配置行直接 stdio 正控：initialize `meta-cc-mcp 3.10.0`、`tools/list` 18 个工具含 query_sessions、显式/省略 provider 各 1 个 codebuddy 会话。
- `--release`：`--install-only` 安装 stable 二进制（version 3.10.0，sha256 `b15ccd14…dbc0ee`，readback byte-identical）→ `--verify-install` rc=0；`--host codebuddy --release` rc=0 → `--status` = `codebuddy release`，行指向 `~/.local/share/meta-cc/scripts/launch-mcp.js` 且 `META_CC_STABLE_ROOT` 已钉。新 CodeBuddy 会话对 release 行返回 `sessions=1, firstProvider=codebuddy`（AC3）。无关配置（chrome-devtools/playwright/quay、未知顶层键、`disabledMcpServers`）规范化后与原始文件逐字相同。
- 验证中发现并修复 release 通道真实缺陷：Node 把模块 `__dirname` 解析为 realpath，而 `META_CC_STABLE_ROOT`/`$HOME` 保持字面拼写；本机 `/home/yale -> /data/home/yale` 下 `sameRoot` 比较失败，release launcher 跳过 stable install 并静默运行 `bin/meta-cc-mcp` 里旧的 3.8.4（拒绝 `META_CC_HOST=codebuddy`，initialize 超时）。commit `4e89c28` 改为比较 realpath（不存在的根回退字面路径），并在同步测试第 9 节造符号链接 HOME 做回归。
- 环境还原：验证后把 `~/.codebuddy/.mcp.json` 按执行前字节备份还原（sha256 回到 `b23582ee…bb815e`），删除本次 `--install-only` 新增的 `~/.local/share/meta-cc/meta-cc-mcp{,.version,.sha256}` 与 `scripts/`；stable root 的文件清单与验证前逐行相同。live 会话使用 `--no-session-persistence`，未写入用户会话历史。
- Plan 第 2 条的默认行为按 DEPLOY-003 已落地的 one-key API 保留（写为默认、`--dry-run` 为显式预览）；改成 dry-run 默认会破坏四 host 一键切换及其 36 处测试调用，指南把 `--dry-run` 写成授权的第一步。
该轴仍暗,理由:本任务只新增部署文档、launcher 路径比较修复与测试，未改 Go 包结构；ArchGuard scope 不覆盖这些脚本，无 L_D/L_G 读数。

## Touches
- docs/guides/dev-channel.md (new)
- docs/guides/installation.md
- README.md
- scripts/install/meta-cc-mcp-sync.sh
- plugin-src/hosts.json
- plugin-src/scripts/launch-mcp.js
- tests/scripts/meta-cc-mcp-sync.test.sh
- tests/dev_channel_doc_test.go (new)
- tasks/DEPLOY-008.md