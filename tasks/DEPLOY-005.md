---
id: DEPLOY-005
title: "部署: 从已发布产物做真实安装验证（verify-release-install）"
status: ready
labels:
  - deployment
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-004
---
## Finding
archguard 的 `scripts/verify-release-install.sh <version>` 把**已发布包**装进临时 prefix / 隔离 HOME、断言落地版本 == 目标版本，agy 用 `npm pack` 的 tarball（不是 checkout）安装并从 agy 自己的 `plugin list` 读计数，输出 `install-verify=success/failure`。meta-cc 的 `CODEBUDDY-008` 只在源码 worktree 上跑隔离 e2e，未从**已发布产物**验证过安装；因此"repo tree 绿、发布产物缺文件/旧版本"不可见。

## Proposal
新增 `scripts/release/verify-release-install.sh <version>`：在临时 prefix / 隔离 HOME 中安装该版本的已发布二进制/插件产物，断言版本、四 host 注册行形态、`META_CC_HOST` 钉住，并在 fixture 上实际调用 `query_sessions {provider:"codebuddy"}` 证明会话可列可读；输出机器可读结论 marker；`--dry-run` 做 payload 自检。接入 `scripts/release/pre-release-check.sh`。

## Plan
1. 定义发布产物清单与下载地址（复用 launcher 的 release base/checksums 机制）。
2. 实现安装 + 版本断言 + 隔离 MCP 只读调用 + `install-verify` marker；失败路径非零。
3. `--dry-run` 校验产物清单与 checksum 文件完整。
4. 接入 pre-release-check，并用当前 v3.10.0（预期无 codebuddy）做负控制。

## Acceptance Criteria
- [ ] 对含 codebuddy 的已发布版本通过；对 v3.10.0 或错误版本 fail-closed。
- [ ] 验证输入是已发布产物，不读源码 checkout 的 bin/。
- [ ] 输出 install-verify=success/failure，可被 release ledger 直接消费。

## Definition of Done
- [ ] 发布门禁能回答"用户按文档安装后真的拿到可用版本"，而非只回答"构建成功"。

## Touches
- tasks/DEPLOY-005.md
- scripts/release/verify-release-install.sh (new)
- scripts/release/pre-release-check.sh
- tests/integration/codebuddy-e2e.sh
- docs/guides/release-process.md
