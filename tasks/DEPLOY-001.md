---
id: DEPLOY-001
title: "部署: 建立 plugin-src/hosts.json 单一 host 契约（claude/codex/agy/codebuddy）"
status: ready
labels:
  - deployment
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
---
## Finding
对照实测：quay 用 `plugin/hosts.json` 作唯一 host 能力契约（`claude`/`codex`/`agy`/`codebuddy` 的 invocation、skills 集合与投递、MCP 注册位置、userInstall、dev 通道、verify 命令与 0/1/3 退出码），`host-doctor.ts`（机器状态）与 `host-parity-check.ts`（仓库状态）都读它，消除了三处声明漂移（15/12/1 skills）。meta-cc 目前四 host 的部署逻辑散在 `plugin-src/{.mcp.json,mcp_config.json,.codebuddy-mcp.json}`、`scripts/install/install-{mcp,agy-mcp,codebuddy-mcp}.sh`、`scripts/install/configure-codex-dev.py` 与 `internal/config/provider.go:18-31` 中，没有单一声明源。

## Proposal
新增 `plugin-src/hosts.json`，按 quay 的形状声明四个 host：config path/scope、是否支持 project-scoped MCP、skills 投递、正式注册位置、dev 通道类型、verify 命令与退出码；让 host 常量、安装脚本的默认路径与工具描述从它派生或至少被测试钉住。

## Plan
1. 实测四 host 的注册文件与能力（含 agy 是否真的支持 project scope——quay 实测忽略）。
2. 编写 `plugin-src/hosts.json`（含 `_why` 与逐 host `config/userInstall/devChannel/verify/docs`）。
3. 加一致性测试：声明中的 host 与 `config.ValidHosts()`、`selection.Names()` 对齐；缺失字段 fail-closed。
4. 在 `docs/guides/adding-a-coding-agent.md` §14 与 installation/integration 文档链接该文件。

## Acceptance Criteria
- [x] 四个 host 全部声明，每 host 的 config/scope/dev/verify 可机器读取。
- [x] 声明的 host 集与运行时 `ValidHosts()`/`selection.Names()` 一致；未知/缺字段 fail-closed。
- [x] 安装脚本不再硬编码与声明冲突的路径（或有测试钉住）。

## Definition of Done
- [x] 新增 host 或改部署形态时只需改一处声明（`plugin-src/hosts.json`），且有测试防止与 `ValidHosts()`/`selection.Names()` 漂移。

## Touches
- plugin-src/hosts.json (new)
- internal/config/provider_test.go
- internal/provider/selection/selection_test.go
- docs/guides/installation.md
- docs/guides/adding-a-coding-agent.md
- tasks/DEPLOY-001.md

## 验证记录

- AC1 — `plugin-src/hosts.json` declares `hostOrder` claude/codex/agy/codebuddy; every host carries `config{path,scopes,hostEnvKey,hostEnvValue,launcher}`, `projectScoped`, `skills`, `userInstall`, `devChannel`, `verify{cmd,exit}` and `docs`. `jq` reading of the machine fields:
  - claude → config=plugin-src/.mcp.json, scopes=plugin, devChannel=local-directory-marketplace, verify=`make plugin-dist-validate`
  - codex → config=plugin-src/.codex-mcp.json, scopes=plugin, devChannel=project-mcp-override, verify=`make test-codex-dev`
  - agy → config=plugin-src/mcp_config.json, scopes=user|workspace|plugin, devChannel=workspace-registration, verify=`bash scripts/install/test-agy-mcp.sh`
  - codebuddy → config=plugin-src/.codebuddy-mcp.json, scopes=user, devChannel=user-row-checkout-launcher, verify=`bash scripts/install/test-codebuddy-mcp.sh`
  - agy project-scope provenance is recorded per host: this repo verified `<workspace>/.agents/mcp_config.json` spawn (agy 1.5.28, docs/guides/integration.md) and notes `agy mcp list` is user-registry only. quay's 1.5.22 negative reading is disclosed in `_why`, not inherited as fact.
- AC2 — `go test ./internal/config/ ./internal/provider/selection/ -run TestHostsDeclaration -count=1` → PASS. `TestHostsDeclarationMatchesValidHosts` asserts `hostOrder` equals `config.ValidHosts()` (set and order). `TestHostsDeclarationMatchesSelectionNames` asserts the same set/order equals `selection.Names()` and `Resolve(name)` returns exactly that provider. `TestHostsDeclarationFailsClosed` passes 12 mutation subtests — unknown host, missing host, reordered/short `hostOrder`, missing `config`/`projectScoped`/`devChannel`/`docs`, empty `config.scopes`/`verify.exit`/`userInstall.pathSuffix`, mismatched `provider` — each returns an error (fail-closed).
- AC3 — `TestHostsDeclarationPinsTrackedSurfaces` PASS for all four hosts: each declared config file exists and its `meta-cc` row carries `META_CC_HOST=<host>` with the declared launcher; the declared `userInstall.pathSuffix` occurs in the declared installer (`$HOME/.gemini/config/mcp_config.json` in install-agy-mcp.sh, `.codebuddy/.mcp.json` in install-codebuddy-mcp.sh, `.codex/config.toml` and `.claude/plugins/installed_plugins.json` in Makefile); every verify script, dev-channel script and doc exists.
- DoD — Deployment facts (config source/scopes/host marker/project-scope support/skills/install/dev/verify) live once in `plugin-src/hosts.json`; the two tests above reject missing/unknown fields and drift from `ValidHosts()`/`selection.Names()`.
- `make test-scoped PKGS="./internal/config/... ./internal/provider/selection/..."` → `✅ Scoped checks passed` (scoped build `go build ./...` passes).
- `worker-driver --verify-run` → `{"classification":"not-evaluated","reason":"no-scoped-command-declared"}`; no scoped gate is declared, so the mechanical fan-in proceeds to the full suite.
- `anti-drift-touches-check --task DEPLOY-001 --merge-target develop` → `ANTI-DRIFT OK: task DEPLOY-001 — 5 actual file(s), all within declared Touches (6 glob(s))`.
该轴仍暗,理由:本任务新增一份部署声明与测试/文档，未新增或删除生产代码模块依赖边，L_D/L_G 无可测新读数（生产 Go 代码未改动）。