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
- [x] 注册路径与具体版本无关；升级只更新目标内容不改注册行。
- [x] `--verify-install` 对缺失/空/篡改副本非零退出，对正确副本 exit 0。
- [x] dev 行与 release 行可共存于不同 host 而不冲突。

## Definition of Done
- [x] 消费机可通过一条命令安装/复核正式版本，且不会被旧缓存静默误导（安装后回读版本号，确认与源副本字节一致）。

## Touches
- scripts/install/meta-cc-mcp-sync.sh
- plugin-src/.mcp.json
- plugin-src/mcp_config.json
- plugin-src/.codebuddy-mcp.json
- plugin-src/scripts/launch-mcp.js
- docs/guides/installation.md
- tests/scripts/meta-cc-mcp-sync.test.sh
- tests/scripts/launch-mcp.test.js
- tasks/DEPLOY-004.md

## 验证记录
- 实现提交 `28119cf`（install/verify + launcher 稳定优先）、`27eae76`（release 行钉住 `META_CC_STABLE_ROOT`，切回 dev 时移除）、`e921d8c`（只有 stable 真会被用到时才检查它，dev checkout 不被坏 release 安装阻塞）on `task/DEPLOY-004`；未改 `plugin-src/.mcp.json`、`plugin-src/mcp_config.json`、`plugin-src/.codebuddy-mcp.json`：它们本来就把 launcher 声明为插件相对路径（版本无关），且 `internal/release/consistency_test.go` 明确钉住这两行 `./scripts/launch-mcp.js`。稳定化落在 launcher 的解析顺序上：`--install-only` 把二进制的 CONTENT 写到版本无关的 `$RELEASE_ROOT/meta-cc-mcp`，release 行仍指向同一稳定 launcher，升级不改行。
- `bash tests/scripts/meta-cc-mcp-sync.test.sh` → `meta-cc-mcp-sync tests: pass 115 fail 0 skip 0`：安装后 readback、升级后注册行 byte-identical、tamper/empty/missing/version-unreadable/source-drift 均 exit 2、缺源 exit 4、dev+release 双 host 共存、release 行钉 root 且切回 dev 移除。
- `node --test tests/scripts/launch-mcp.test.js` → `pass 24 fail 0`：stable 优先于网络、stable 根内压过陈旧 bundled、checkout dev launcher 仍用自己的 bundled（且不被坏 stable 安装阻塞）、tampered/empty stable fail-closed、`META_CC_MCP_BINARY` 仍优先、dry-run 报 source=stable。
- `go test ./tests/ -run TestMetaCCMCPSyncAcceptance -count=1` → ok；`go test ./internal/release/ -count=1` → ok；`go build ./...` → ok。
- `make dev` 生成的 `tests/quay_suite_test.go` gofmt 漂移已 `git checkout --` 还原，不在本任务 delta 内。
- L_G scripts/install/meta-cc-mcp-sync.sh: file_noncomment_before=307 file_noncomment_after=462
- L_G plugin-src/scripts/launch-mcp.js: file_noncomment_before=359 file_noncomment_after=449
- L_D diff develop...HEAD: docLines=61 codeLines=723 ratio=0.084 verdict=PASS
