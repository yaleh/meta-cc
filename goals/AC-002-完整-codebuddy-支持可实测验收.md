---
id: AC-002
title: 完整 CodeBuddy 支持可实测验收
status: achieved
kind: criterion
goal: GOAL-002
criterion: bash scripts/codebuddy-support-acceptance.sh
expect: exit 0；使用 CodeBuddy 官方 MCP 注册（含 META_CC_HOST=codebuddy）完成只读工具发现与查询；验证
  CodeBuddy 会话样本经 provider=codebuddy 可列出、读取并用于分析，默认 provider 为 codebuddy，all 包含
  codebuddy；token/model 与会话元数据可见；安装保留无关条目、卸载只移除 managed row；发布一致性检查通过。
origin: 用户明确授权创建完整 CodeBuddy session provider 目标；验收以可重复脚本与真实 CodeBuddy MCP
  只读操作为准，不把单纯 MCP client 连通或 fixture 存在视为会话 provider 支持。验收入口由 CODEBUDDY-008 交付。
activatedAt: 2026-12-14T17:06:15.054Z
statusLog:
  - at: 2026-12-14T17:06:15.054Z
    from: draft
    to: active
    actor: goal-driver
    reason: "triage: activate"
  - at: 2026-12-14T17:07:02.756Z
    from: active
    to: achieved
    actor: goal-driver
    reason: "I2: criterion pass"
fidelity:
  verdict: faithful
  reason: "fidelity judge: faithful"
  at: 2026-12-14T17:06:15.054Z
---
