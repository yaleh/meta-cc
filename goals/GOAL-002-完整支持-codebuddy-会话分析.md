---
id: GOAL-002
title: 完整支持 CodeBuddy 会话分析
status: achieved
kind: goal
origin: 用户在 2026-12-14 明确确认：meta-cc 增加 CodeBuddy 支持的目标是完整 session
  provider（能定位、解析、读取并分析 CodeBuddy 会话），而非仅 MCP host onboarding。范围按
  docs/guides/adding-a-coding-agent.md 的 16 个集成面推进。
activatedAt: 2026-12-14T15:56:07.541Z
statusLog:
  - at: 2026-12-15T06:03:44.584Z
    from: active
    to: achieved
    actor: cli
    reason: "独立裁决: AC-002 achieved (goal gate pass 2026-12-15, criterion exit 0) and
      the live arm verified the Provider contract (META_CC_HOST=codebuddy,
      omitted→codebuddy, provider=codebuddy, all includes codebuddy, linked
      tool_use/tool_result read) on real CodeBuddy 2.191.1; CODEBUDDY-001..008
      all done; token/model + session metadata, bounded paging, FTS fingerprint,
      exact project boundary, MCP install/uninstall and release consistency all
      pass"
---
## Outcome
完整支持 CodeBuddy：CodeBuddy 可通过其官方 MCP 机制注册并调用 meta-cc，并由 provider `codebuddy` 定位、解析和分析 CodeBuddy 会话记录。实现必须覆盖 MCP 原生配置、provider/locator/parser、经确认格式来源的 fixture 与自动化测试、token/model 与会话元数据、MCP 全查询表面、安装验证、文档和发布检查。

## Provider contract

- provider ID 固定为 `codebuddy`。
- CodeBuddy 启动 MCP server 时必须设置 `META_CC_HOST=codebuddy`（宿主无已知 host env，须在注册处显式钉住）。
- 省略 provider 参数时默认选择 `codebuddy`。
- `provider: "all"` 的结果必须包含 `codebuddy`，且不混入其他项目会话。

## Boundaries and data

MCP client 能调用 meta-cc 不等于 CodeBuddy 会话 provider 已实现。实现前必须基于本机真实会话确认存储布局与记录 schema（`~/.codebuddy/projects/<encoded-cwd>/<sessionId>.jsonl`，encoded-cwd 与 `path.PathToHash` 同规则但去前导 `-`），不得猜测目录或字段；未发现的 schema/version 必须记为 unknown 而非编造。未发现 summaries DB，元数据只能从 JSONL 自身提取。真实用户数据须先授权并脱敏。指南记录的 agy parity gap（token/model、元数据、status 过滤、分页、FTS 指纹、精确项目边界、工具描述派生）属共享面，接入时须一并修正，避免把缺陷复制成第二个 provider。

## Acceptance
关联验收记录 `AC-002` 定义最终可重复验收命令。实现任务 `CODEBUDDY-001` 至 `CODEBUDDY-008` 均须保持 todo，直到依赖满足并由正常 Quay gate 流程推进；不得以 fixture 存在或单纯 MCP 连通代替真实 CodeBuddy 会话的可列、可读与分析验证。