---
id: gap-agy-mcp-and-session-contract
title: 确认 agy MCP 与会话数据契约
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on: []
goal_ac: AC-001
---
## Proposal

在实现 provider 前，确认当前 agy 官方支持的 MCP server 注册方式、配置作用域、启动环境传递、cwd/workspace 发现行为，以及会话数据的官方存储和 transcript schema。将结论区分为已验证事实、文档事实和未知项；若契约无法确认，记录阻塞及可接受的数据获取方案，不推测路径或格式。

## Plan

检查 agy 官方文档和可用接口；构建隔离配置探针，验证 MCP initialize/tools/list 与只读调用，并确认 `META_CC_HOST=agy` 可被服务端读取。仅使用官方导出或用户明确授权的脱敏样本，建立格式证据和数据来源记录。

## Acceptance Criteria

- [ ] 文档化 agy MCP 注册命令、配置作用域、cwd/workspace 语义及环境变量传递，并由可重复探针核验可观测行为。
- [ ] 记录 agy transcript 的字段、消息/工具调用形态、版本标识和数据来源；每个字段均有官方文档或获授权样本证据。
- [ ] 未确认的路径/schema 明确标为未知；没有把 MCP 可连接误称为 session provider 支持。
- [ ] 验证过程未访问未经授权的用户数据，且产生可复核的样本授权/脱敏说明。

## Definition of Done

- [ ] 契约结论可被另一位开发者从记录的文档和探针独立复现。
- [ ] 至少一个经授权或官方来源的真实格式样本可驱动下一阶段 parser 设计；若无法获得，任务以明确阻塞证据结束，而不是伪造 fixture。
- [ ] agy MCP 在隔离配置中完成只读工具发现与调用，记录启动环境、cwd 和结果。

## Touches

- tasks/gap-agy-mcp-and-session-contract.md
- docs/guides/integration.md
- internal/provider/agy/fixture_contract_test.go
- tests/fixtures/agy/README.md