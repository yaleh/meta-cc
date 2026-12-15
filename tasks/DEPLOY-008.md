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
- [ ] 文档命令在干净 checkout 可复现；dry-run 不写任何用户配置。
- [ ] 经授权执行后，新会话可见 meta-cc 工具，META_CC_HOST=codebuddy 生效，`provider=codebuddy` 对真实会话返回数据。
- [ ] `--release` 能回到正式通道，且用户原有无关配置逐字保留。

## Definition of Done
- [ ] 开发者可在数条命令内让当前 host 跑上 HEAD 构建，并随时回到正式版。
- [ ] `docs/guides/dev-channel.md` 记录四 host 的 dev/release 命令、dry-run 默认行为与回滚步骤，并写明仅在用户授权时写用户级配置。

## Touches
- docs/guides/dev-channel.md (new)
- docs/guides/installation.md
- scripts/install/meta-cc-mcp-sync.sh
- plugin-src/hosts.json
- tasks/DEPLOY-008.md