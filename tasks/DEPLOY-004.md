---
id: DEPLOY-004
title: "部署: 稳定版本无关的正式安装位置与按需 sync/verify"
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
quay 的注册行 args[0] 固定为版本无关路径 `~/.local/share/quay/quay.js`，dist 由 `codex-mcp-sync.sh --install-only` 单独安装、`--verify-install` 复核（`cmp` 断言 + 可读断言），且明确警告"插件升级后需重跑，否则停在旧版"。meta-cc 当前 launcher 把二进制缓存到 `mcp-bin/v<version>/<platform>/`，注册靠 launcher 从 manifest 读版本间接解析；没有稳定安装路径、没有 `--verify-install`，也没有升级同步提示。实测本机缓存仍是 v3.10.0（commit 7200440，strings 中 codebuddy 命中 0）。

## Proposal
引入版本无关的正式安装位置 `~/.local/share/meta-cc/meta-cc-mcp`（或稳定 symlink），注册行固定指向它；提供 `--install-only`/`--verify-install`，断言副本与源字节一致、版本可读；文档写明升级后必须重跑 sync，避免静默旧版。dev 通道仍用 `META_CC_MCP_BINARY` 指向 HEAD 构建。

## Plan
1. 在 `meta-cc-mcp-sync.sh`（DEPLOY-003）基础上实现安装/复核两半：copy + cmp + 版本读取。
2. 更新四 host 的正式注册模板指向稳定路径，保留 `META_CC_HOST` 钉住。
3. 测试：安装后 verify 通过；篡改/缺失副本 fail-closed；升级后路径不变但版本更新。
4. 文档记录按需 sync 与升级步骤。

## Acceptance Criteria
- [ ] 注册路径与具体版本无关；升级只更新目标内容不改注册行。
- [ ] `--verify-install` 对缺失/空/篡改副本非零退出，对正确副本 exit 0。
- [ ] dev 行与 release 行可共存于不同 host 而不冲突。

## Definition of Done
- [ ] 消费机可通过一条命令安装/复核正式版本，且不会被旧缓存静默误导（安装后回读版本号，确认与源副本字节一致）。

## Touches
- scripts/install/meta-cc-mcp-sync.sh
- plugin-src/.mcp.json
- plugin-src/mcp_config.json
- plugin-src/.codebuddy-mcp.json
- plugin-src/scripts/launch-mcp.js
- docs/guides/installation.md
- tasks/DEPLOY-004.md
