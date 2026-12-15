---
id: DEPLOY-007
title: "部署: host-doctor / host-parity-check / delivery-manifest 一致性门禁"
status: ready
labels:
  - deployment
  - deployment-gate
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-001
  - DEPLOY-004
---
## Finding
quay 用两个检查读同一份 `hosts.json`：`host-doctor.ts` 报告机器实际状态，`host-parity-check.ts` 报告仓库出货状态，二者拆开避免了"仓库声明正确但机器没装"被当成 pass；退出码 `0=compatible / 1=incompatible / 3=not-evaluated`（缺 CLI 不等于失败）。`delivery-manifest.json` 是发布产物的唯一真源，release 必须恰好产出这些 artifact。meta-cc 目前只有 release consistency test，没有按 host 的机器/仓库双状态检查，也没有发布产物清单真源。

## Proposal
实现 `scripts/checks/host-doctor.sh`（或 .mjs）与 `host-parity-check.sh`，均读 `plugin-src/hosts.json`，分别输出机器状态与仓库状态；新增 `delivery-manifest.json` 声明四 host 的注册/产物；退出码遵循 0/1/3；接入 CI 与 pre-release-check。

## Plan
1. 定义机器状态读数：每 host 注册文件是否存在、是否单一 enabled 行、目标路径版本/可读性、META_CC_HOST 是否钉住。
2. 定义仓库状态读数：hosts.json 声明的产物/模板是否齐全、版本面是否一致。
3. 实现两个检查与 delivery-manifest，加入 `make ci` / pre-release-check。
4. 测试：故意制造缺文件/双注册/错误版本时分别得到 1 与 3，不混淆。

## Acceptance Criteria
- [x] 两个检查分别可运行，输出可读的 per-host 状态与 0/1/3 退出码。
- [x] delivery-manifest 与实际发布产物集合一致，缺失/多余均 fail-closed。
- [x] 缺 host CLI 或无法读配置时为 not-evaluated(3)，不是 pass(0) 也不是 fail(1)。

## Definition of Done
- [x] 部署漂移在发布门禁中被机械发现，不依赖人工检查：host 注册缺失、同一 host 出现双 enabled 行或版本面不一致时，门禁以非零退出阻断发布。
- [x] 机器状态与仓库状态两个读数可各自独立运行、相互不替代，且对同一份 `plugin-src/hosts.json` 输入给出可复现的 0/1/3 判定。

## Evidence

Repo state (worktree `/data/home/yale/work/meta-cc-worktrees/DEPLOY-007`, after merging `develop` at `31c94c6`):
- `bash scripts/checks/host-parity-check.sh` -> exit 0; `verdict: compatible (checks=42 failed=0 not-evaluated=0)`; per-host claude/codex/agy/codebuddy PASS.
- `bash scripts/checks/host-parity-check.sh --json` -> `{"verdict":"compatible","exit":0,"n":42}`.
- `bash scripts/checks/host-parity-check.sh --print-expected-staged | wc -l` -> 23 concrete artifacts expanded from 9 manifest families at release 3.10.0 (e.g. `meta-cc-plugin-3.10.0-linux-amd64.tar.gz`, `meta-cc-mcp-3.10.0-windows-amd64.exe`, `checksums.txt`).
- The manifest carries no version literal (`versionSource: internal/version/release.json`), so a version bump cannot leave it stale.

Machine state:
- `bash scripts/checks/host-doctor.sh` -> exit 1 on this host: claude compatible; codex/agy/codebuddy incompatible because their CLIs are installed but no enabled meta-cc registration exists for this workspace (no `$WORKSPACE/.codex/config.toml`; `$HOME/.gemini/config/mcp_config.json` and `$HOME/.codebuddy/.mcp.json` have no meta-cc row). This is a real drift reading, not a fixture.
- `--json` emits `{workspace, home, hosts[{host,verdict}], checks[], verdict, exit}`.

0/1/3 arm matrix (all pass):
- `host-parity-check.sh --self-test` (9/9): clean=0; missing skill=1; version-surface drift=1; unreadable `hosts.json`=3; manifest declares an artifact `release.yml` does not produce=1; `release.yml` produces an undeclared artifact (extra)=1; staged dir exact=0; staged dir missing=1; staged dir extra=1.
- `host-doctor.sh --self-test` (10/10): clean=0; two enabled rows in one scope=1; wrong `META_CC_HOST`=1; two enabled agy channels=1; missing registered launcher=1; missing host CLI=3; unreadable config=3; missing registration with the CLI installed=1; missing registration without the CLI=3; unreadable `plugin-src/hosts.json`=3.
- `make check-host-parity` -> exit 0; `make test-host-checks` -> exit 0.

Release gate wiring:
- Check 10 of `scripts/release/pre-release-check.sh`, exercised in isolation on this tree: `✓ host parity: repo surface + delivery manifest match`; `⚠ host doctor: machine registration matches the declaration` (not-evaluated is reported, never a pass); total=2 failed=0. Exit 1 from either check is recorded as a failed check and blocks the release.
- `check-host-parity` is a dependency of `check-build-quality` (so `make push` / `make ci` run it); `check-host-doctor` is a standalone target invoked by pre-release-check.

Shared declaration input:
- Both checks read the same `plugin-src/hosts.json`: `host-parity-check` validates its hostOrder/hosts and every declared field; `host-doctor` derives the CLI/config paths from it and exits 3 when the file is unreadable or its hostOrder is not the canonical four (self-test arm above), so neither reading can silently use a different declaration.

该轴仍暗,理由:本任务是部署门禁（per-host 0/1/3 机器/仓库读数与发布产物清单），不产出 ADR-007 暗轴的数值读数。

## Touches
- scripts/checks/host-doctor.sh (new)
- scripts/checks/host-parity-check.sh (new)
- delivery-manifest.json (new)
- scripts/release/pre-release-check.sh
- Makefile
- tasks/DEPLOY-007.md