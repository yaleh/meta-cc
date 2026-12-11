---
id: AC-001
title: 完整 agy 支持可实测验收
status: active
kind: criterion
goal: GOAL-001
criterion: bash scripts/agy-support-acceptance.sh
expect: exit 0；使用官方 agy MCP 配置完成只读工具发现与查询；验证 agy 会话样本经 provider=agy 可列出、读取，默认
  provider 为 agy，all 包含 agy；安装校验和发布文档检查通过。
origin: 用户明确授权创建完整 Google Antigravity（agy）原生支持目标；验收以可重复测试与实际 agy MCP 只读操作为准，不把单纯
  MCP client 连通视为会话 provider 支持。
activatedAt: 2026-12-11T15:11:59.983Z
statusLog:
  - at: 2026-12-11T15:11:59.983Z
    from: draft
    to: active
    actor: worker:gap-agy-support-acceptance-script
    reason: acceptance entry point committed; activation runs the offline arm
  - at: 2026-12-11T15:12:09.699Z
    from: active
    to: achieved
    actor: worker:gap-agy-support-acceptance-script
    reason: offline arm exit 0 + live arm exit 0 (14 assertions); goal gate pass
  - at: 2026-12-11T15:14:30.122Z
    from: achieved
    to: active
    actor: goal-driver
    reason: "triage: activate"
fidelity:
  verdict: faithful
  reason: "fidelity judge: faithful"
  at: 2026-12-11T15:14:30.122Z
---
