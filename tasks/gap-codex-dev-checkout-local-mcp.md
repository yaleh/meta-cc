---
id: gap-codex-dev-checkout-local-mcp
title: Codex 自开发支持：checkout-local 项目级 MCP/skills 覆盖（make dev-codex）
status: ready
labels:
  - gap
  - codex
  - dev-experience
parent: null
children: []
extra:
  schema: execution
  scope:
    owner_repo: meta-cc
---
## Proposal

meta-cc 官方支持 Codex（README 徽章、`install-user-codex`、marketplace、Codex e2e），但"在本仓库开发 meta-cc 自身并用 Codex 验证"没有项目级路径：

- `make install-local` 只写 `.claude/settings.local.json` 和 Claude 插件缓存，完全不碰 Codex；
- `make install-user` + `install-user-codex` 会 rsync 到 `~/.local/share/meta-cc`、改 `~/.codex/config.toml` 的 marketplace source 并重建用户插件缓存，影响同机其它项目；
- 手工改 `~/.codex/config.toml` 无隔离、无回滚（DIR-037 已记录该漂移）。

本任务把 2026-10-31 已实现但从未提交的 checkout-local 开发覆盖落地：

- `make dev-codex` = `stage`（构建并原子 staging `plugin-src/bin/meta-cc-mcp`）+ `make configure-codex-dev`（在项目级 `.codex/config.toml` 写入带 BEGIN/END 标记的受管块：本项目内禁用 `meta-cc@meta-cc-marketplace`，注册指向本 checkout 二进制的 `mcp_servers.meta-cc`，`cwd`=checkout，`META_CC_HOST=codex`；保留无关配置、冲突时拒绝覆盖、两次运行幂等、原子替换）；
- `.agents/skills/{prompt-find,prompt-list,prompt-show}` 三个相对 symlink 把 `plugin-src/skills/*` 暴露给 Codex 的项目技能发现；
- `make test-codex-dev` 运行 4 个回归用例：checkout 路径、用户级安装隔离（sentinel HOME/CODEX_HOME 三个文件 sha256 不变）、无关配置保留 + 幂等、冲突/非法配置拒绝覆盖、symlink 解析。

已核事实（2026-11-27，Codex CLI 0.165.0）：

- `python3 tests/scripts/codex_dev_test.py -v` → 4/4 OK（0.215s）；
- 从仓库根 `codex mcp list --json` 返回唯一 `meta-cc` 条目：command=`<checkout>/plugin-src/bin/meta-cc-mcp`、cwd=`<checkout>`、`META_CC_HOST=codex` ⇒ 项目级 `.codex/config.toml` 被真实读取；
- Codex 0.165 原生二进制 strings 含 `.agents/skills`，与 `codex-home-skills` / `user-agent-skills` / `system-skills` 同区 ⇒ 这是真实发现根，不是自创路径。

实现来源（本任务从这些制品恢复，不要重写；先 `sha256sum -c`）：

- `/data/home/yale/work/meta-cc-codex-dev-artifacts/configure-codex-dev.py`
- `/data/home/yale/work/meta-cc-codex-dev-artifacts/codex_dev_test.py`
- `/data/home/yale/work/meta-cc-codex-dev-artifacts/codex-dev.patch`（Makefile / README.md / docs/guides/integration.md / .gitignore）
- `/data/home/yale/work/meta-cc-codex-dev-artifacts/SYMLINKS.txt`
- `/data/home/yale/work/meta-cc-codex-dev-artifacts/SHA256SUMS`

相关但不同机制：DIR-037（done）修的是 `install-user` 不注册 Codex 用户级安装；本任务只做 checkout 级覆盖，不修改 `~/.codex` 或 `~/.local/share/meta-cc`。主检出的同名未提交副本由发起人另行清理，不属于本任务。

## Plan

1. 在任务 worktree 中 `sha256sum -c /data/home/yale/work/meta-cc-codex-dev-artifacts/SHA256SUMS`（在制品目录内执行），然后 `git apply --index /data/home/yale/work/meta-cc-codex-dev-artifacts/codex-dev.patch`。
2. `cp` 两个 py 到 worktree 的 `scripts/install/configure-codex-dev.py` 与 `tests/scripts/codex_dev_test.py`；按 `SYMLINKS.txt` 在 worktree 内创建 `.agents/skills/*` 相对 symlink。
3. `python3 tests/scripts/codex_dev_test.py -v` 全绿（4/4），输出贴进 Evidence。
4. `make stage` 后在 worktree 根运行 `make configure-codex-dev`，再跑 `codex mcp list --json`：恰好一个 `meta-cc` 条目，command/cwd 指向 worktree，env.META_CC_HOST=codex；确认 `.codex/config.toml` 中 `meta-cc@meta-cc-marketplace` enabled=false。`.codex/config.toml` 已被 gitignore，不提交。
5. 连续第二次 `make configure-codex-dev`：输出 `Already configured`，`.codex/config.toml` sha256 与第一次相同。
6. `make commit` 绿。`make push` 的既有红（`tests/quay_suite_test.go` gofmt、`tests/e2e/codex-plugin-manager-e2e.sh:284` heredoc）与本改动无关，不计入 AC；若被要求，单独记录读数。
7. 通过 ABI `task_write` 勾 AC/DoD 并附 Evidence，退出等 driver 机械 fan-in。

## AC

- [x] `python3 tests/scripts/codex_dev_test.py -v` 在任务 worktree 内 4/4 通过，exit 0
- [x] 在 worktree 内连续两次 `make configure-codex-dev`：第二次输出 `Already configured`，且 `.codex/config.toml` 两次 sha256 相同
- [x] 在 worktree 根运行 `codex mcp list --json`：恰好一个 `meta-cc` 条目，command 指向本 worktree 的 `plugin-src/bin/meta-cc-mcp`，cwd=worktree，env.META_CC_HOST=codex
- [x] 用户级隔离：`test_checkout_paths_and_user_installation_isolation` 通过（sentinel HOME/CODEX_HOME 的 3 个文件 sha256 前后不变）
- [x] `.agents/skills/{prompt-find,prompt-list,prompt-show}` 为 symlink 且 resolve 到 `plugin-src/skills/*`；Evidence 附 Codex 0.165 二进制 `.agents/skills` 发现根探针读数
- [x] `make commit` 绿；`make push` 的既有红不计入（理由与读数写进 Evidence）

## DoD

- [x] 上述 AC 全部实跑通过，Evidence 附命令与关键输出（测试尾部、`codex mcp list --json` 片段、sha256 比对）
- [x] 改动经 driver 的机械 fan-in 写入 develop 分支，且 `.codex/config.toml` 未被提交（`git ls-files .codex` 为空）
- [x] 未修改 `$HOME/.codex`、`$HOME/.local/share/meta-cc`（Evidence 附前后 sha256 对比）

## Evidence

环境：worktree `/data/home/yale/work/meta-cc-worktrees/gap-codex-dev-checkout-local-mcp`，分支 `task/gap-codex-dev-checkout-local-mcp`，实现提交 `ae9410e`。Python 3.12.3，go1.24.9，codex-cli 0.165.0。

制品校验：`cd /data/home/yale/work/meta-cc-codex-dev-artifacts && sha256sum -c SHA256SUMS` → configure-codex-dev.py / codex_dev_test.py / codex-dev.patch / SYMLINKS.txt 全部 OK（exit 0）。

AC1 回归测试：
```
$ python3 tests/scripts/codex_dev_test.py -v
test_checkout_paths_and_user_installation_isolation ... ok
test_conflicting_or_invalid_config_is_not_overwritten ... ok
test_preserves_unrelated_settings_and_is_idempotent ... ok
test_project_skills_resolve_to_canonical_sources ... ok
Ran 4 tests in 0.212s
OK      (exit 0)
```

AC2 幂等（连续两次）：
```
$ make configure-codex-dev   → Already configured: <worktree>/.codex/config.toml
$ make configure-codex-dev   → Already configured: <worktree>/.codex/config.toml
sha256(.codex/config.toml) = 0125883f1304df3efe21a0f2673c688337dbff6323206cfd3a8cf6d0c3312ca2   （两次一致）
```
受管块内容：`[plugins."meta-cc@meta-cc-marketplace"] enabled = false`；`[mcp_servers.meta-cc] enabled = true, command = "<worktree>/plugin-src/bin/meta-cc-mcp", args = [], cwd = "<worktree>"`；`[mcp_servers.meta-cc.env] META_CC_HOST = "codex"`。

AC3 `codex mcp list --json`（worktree 根）：
```
meta-cc_entries=1
{"name":"meta-cc","enabled":true,"transport":{"type":"stdio",
 "command":"/data/home/yale/work/meta-cc-worktrees/gap-codex-dev-checkout-local-mcp/plugin-src/bin/meta-cc-mcp",
 "args":[],"env":{"META_CC_HOST":"codex"},
 "cwd":"/data/home/yale/work/meta-cc-worktrees/gap-codex-dev-checkout-local-mcp"}}
```
其余条目（playwright、quay）来自用户级配置，与本项目 `.codex/config.toml` 无关。

AC4 用户级隔离：
- 单测 `test_checkout_paths_and_user_installation_isolation`：sentinel HOME/CODEX_HOME 的 3 个文件（`.codex/config.toml`、`.codex/plugins/cache/release/payload`、`.local/share/meta-cc/bin/meta-cc-mcp`）sha256 前后完全相同，测试通过。
- 真实用户目录：对 `$HOME/.codex/config.toml` 与 `$HOME/.local/share/meta-cc` 的 12 个文件生成 sha256 清单，跑一次 `make configure-codex-dev` 后 `sha256sum -c` 全部 OK（config.toml + 12 个 install 文件，共 13 行全部 OK）；`~/.codex/config.toml` mtime 仍为 2026-11-08 15:29，`~/.local/share/meta-cc` 文件 mtime 仍为 2026-09-16 / 2026-10-01。

AC5 symlink + Codex 发现根探针：
```
.agents/skills/prompt-find -> ../../plugin-src/skills/prompt-find (symlink=yes)
.agents/skills/prompt-list -> ../../plugin-src/skills/prompt-list (symlink=yes)
.agents/skills/prompt-show -> ../../plugin-src/skills/prompt-show (symlink=yes)
resolve → <worktree>/plugin-src/skills/{prompt-find,prompt-list,prompt-show}
```
Codex 0.165 原生二进制 `.../@openai/codex-linux-x64/vendor/x86_64-unknown-linux-musl/bin/codex`（sha256 c06a67fd8ac76508dc78bd99ce20c9f317b8d568beda59485f3f4134df9962d5，size=309732776）：
```
strings -a | grep -o '\.agents/skills' | wc -l   → 3
发现根簇: codex-home-skills.agents/skillsuser-agent-skillssystem-skillsplugins/cache
项目簇:   .codex/agents.codex/hooks.agents.agents/skillsAGENTS.md
```

AC6 `make commit`：
```
$ make commit → ✅ Ready to commit
  Essential checks passed: Workspace clean / Fixtures / Dependencies in sync / Tests passed (short mode)
（node:test 13 pass, 0 fail）  exit 0
```
附带修复：`.agents/skills/*` 是指向目录的 symlink，`TestNoHandDuplicatedDeadPathLDFLAGS` 的 `filepath.Walk` 用 `os.ReadFile` 跟随链接读取会得到 `read ...: is a directory`。在 `internal/version/ldflags_test.go` 增加「只扫描普通文件」守卫（link 的真实目标仍在仓库内以其规范路径被扫描，无覆盖损失）；修复后 `go test -short ./internal/version/` 与 `make commit` 均绿。
`make push` 既有红（`tests/quay_suite_test.go` gofmt、`tests/e2e/codex-plugin-manager-e2e.sh:284` heredoc）与本 diff 无关，按任务定义不计入 AC。

DoD：
- `.codex/config.toml` 已由新增 `.gitignore` 规则忽略；`git ls-files .codex` 输出 0 行（未被提交）。
- 未修改 `$HOME/.codex`、`$HOME/.local/share/meta-cc`（见 AC4 的真实 sha256 前后比对）。

该轴仍暗,理由:本任务是开发体验配置面，无架构或生命周期数值读数可记

## Effect Prediction

- metric: codex_dev_checkout_local_loop
- expected: true
- statement: 贡献者在一个 checkout 里 `make dev-codex` 后，Codex 的 `meta-cc` MCP 指向该 checkout 的二进制，用户级安装与其它项目不受影响，重复运行幂等。
- recorded_at: 2026-11-27

## Touches

- `Makefile`
- `README.md`
- `docs/guides/integration.md`
- `.gitignore`
- `scripts/install/configure-codex-dev.py` (new)
- `tests/scripts/codex_dev_test.py` (new)
- `.agents/skills/prompt-find` (new symlink)
- `.agents/skills/prompt-list` (new symlink)
- `.agents/skills/prompt-show` (new symlink)
- `internal/version/ldflags_test.go`
- `tasks/gap-codex-dev-checkout-local-mcp.md`
