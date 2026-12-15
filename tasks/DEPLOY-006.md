---
id: DEPLOY-006
title: "部署: bump 并发布包含 codebuddy 变更的新正式版本"
status: ready
labels:
  - deployment
  - release
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-005
---
## Finding
实测：`internal/version/release.json=3.10.0`，tag `v3.10.0` 构建于 2026-12-11；`v3.10.0..HEAD` 有 180 个提交，包含全部 codebuddy provider 实现。本机缓存二进制 v3.10.0（commit 7200440，build_time 2026-12-11）中 `codebuddy` 字符串命中 0 次，当前 CodeBuddy 会话甚至没有加载 meta-cc。换句话说，所有已完成的代码变更从未随正式版本发布。

## Proposal
按 `docs/guides/release-process.md` bump 到下一个正式版本（如 3.11.0），让 `bump-plugin-version.sh` 更新所有版本面（含 DEPLOY-002 的 dev 载体与 codebuddy 版本面），发布 tag 与产物；更新 CHANGELOG；按正式流程在用户 scope 安装并以 DEPLOY-005 的验收入口复核。

## Plan
1. 确认版本号与 CHANGELOG 条目，运行 bump 脚本并跑版本同步/一致性检查。
2. 走发布流程产出 tag 与 release assets（checksums.txt）。
3. `verify-release-install.sh <version>` 对已发布产物 exit 0。
4. 在至少一个消费 host 上按正式安装流程注册并重启会话，确认工具可见、`provider=codebuddy` 有数据。

## Acceptance Criteria
- [ ] release tag、release.json、各 manifest 与二进制 self-report 版本一致。
- [ ] 发布产物通过 DEPLOY-005 验证；旧 v3.10.0 作为负控制仍可证明不含 codebuddy。
- [ ] 正式安装后 `META_CC_HOST=codebuddy` 生效，默认 provider=codebuddy。

## Definition of Done
- [ ] 用户按文档安装正式版即可获得 CodeBuddy 会话分析支持，无需源码 checkout。

## Touches
- internal/version/release.json
- CHANGELOG.md
- plugin-src/.claude-plugin/plugin.json
- plugin-src/.claude-plugin/marketplace.json
- plugin-src/.codex-plugin/plugin.json
- plugin-src/.antigravity-plugin/plugin.json
- scripts/release/bump-plugin-version.sh
- tasks/DEPLOY-006.md
