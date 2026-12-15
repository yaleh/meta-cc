# Changelog

All notable changes to the meta-cc project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.11.0] - 2026-12-15

### Added

- CodeBuddy provider: identity, locator and JSONL transcript parsing
  (`provider: "codebuddy"`), including model/title/token usage projection and
  bounded paging with an honest filter capability matrix.
- CodeBuddy MCP registration row (`.codebuddy-mcp.json`), installer /
  uninstaller and launcher fallback, plus isolated-`HOME` e2e and docs.
- Google Antigravity (agy) improvements: bounded cursor pagination, summaries
  metadata columns mapped into session fields, and model/token usage parsed
  from `PLANNER_RESPONSE`; goal-level AC-001 acceptance script.
- Deployment: a single per-host contract (`plugin-src/hosts.json`), separate
  dev and release plugin identities, one-key dev/release channel sync for all
  four hosts, a version-independent stable install location with
  `--verify-install`, and per-host doctor / repo-parity /
  delivery-manifest release gates.
- Release: `verify-release-install.sh` verifies a *published* artifact installs
  and self-reports its version (four host rows, `META_CC_HOST` pinning,
  `install-verify=success|failure` ledger marker), wired into
  `pre-release-check.sh`.
- Shared project-boundary path helper with opt-in worktree attribution.

### Fixed

- The launcher resolves the stable install root through a symlinked home.
- A dev checkout is not blocked by an unusable stable install.
- Release rows pin the stable root; switching back to dev removes it.
- agy: datetime-declared summaries columns are cast to text for bounded
  pagination, and the transcript path is recorded so the FTS fingerprint is
  file-backed.
- MCP provider parameter descriptions are derived from `selection.Names()`.
- The published-release check normalizes the tag to `vX.Y.Z`.

## [3.10.0] - 2026-12-11


### Added

- end-to-end acceptance and release consistency
- add native MCP installation for Google Antigravity
- add agy provider, locator and transcript parser
- add query_turn_cost per-turn cost reading
- add checkout-local Codex development configuration
- publish a dist-plugin branch + first-run MCP launcher

### Changed

- Maintenance: bump plugin version to 3.10.0
- Refactoring: split internal/locator god package into focused leaves
- Tests: dedupe test fixture helpers into internal/testutil
- Refactoring: extract shared WarningRecorder
- Tests: add fixture corpus and provider/MCP integration tests
- Tests: read startup log from stderr after stdio fix
- Documentation: clarify installer shell requirement
- Documentation: verify MCP and session-data contract
- Refactoring: centralize physical-path normalization in locator.PhysicalPath
- Refactoring: delete dead RunUserMessagesQuery/RunToolsQuery builder API
- Refactoring: fold RunQuery/RunQueryWithTimeRange into runQueryCore
- Refactoring: extract shared withProcess process-lookup prologue
- Refactoring: share one load+window prologue across analysis tools
- Refactoring: route all file-path attribution through ToolCall.FilePath()
- Refactoring: extract corpus resolution from MCP query engine
- Refactoring: extract shared generateStats and renderResponse
- Refactoring: extract shared provenance.Envelope for analysis results
- Refactoring: share one filter loop across element types
- Refactoring: share estimated_fields JSON path helpers via internal/testutil
- Refactoring: split app-server wire DTOs into appserver/protocol
- Refactoring: route ApplyJQFilter through shared stream.Drain
- Tests: dedupe makeTextEntry into internal/testutil.TextEntry
- Tests: drop duplicate nested-truncation test from cmd/mcp-server
- Refactoring: keep one executor registry-union helper
- Refactoring: replace hand-rolled membership predicates with slices/strings stdlib
- Refactoring: replace hand-rolled itoa with strconv.Itoa
- Refactoring: drop duplicate firstNonEmpty, use store.FirstNonEmpty
- Maintenance: merge main into develop (baseline re-align)
- Refactoring: unify working_dir fallback in locator.ResolveWorkingDir
- Maintenance: merge main into develop (baseline re-align)
- Maintenance: merge main into develop to restore landing baseline
- Maintenance: reconcile landing baseline (merge main into develop)
- Tests: ratchet the god-file split with a file budget
- gofmt provider.go
- Refactoring: drop now-unused Provider.maxLines field
- Refactoring: single scope→session-directory resolver in locator
- Refactoring: split store/appserver backends out of the codex package
- Refactoring: extract one shared provider-name resolver
- Refactoring: share one ParseTimestamp across the five session-timestamp parsers
- Refactoring: share one provider dispatcher and fan-out
- Refactoring: split god-file args.go into transcript_paths/session_lookup/path_scan
- Refactoring: export FilterToolCalls and reuse it in AnalyzeTimeSeries
- Tests: split provider_test.go by concern to hold the 250-line AC
- Refactoring: extract markWindow for the context-window clamp
- Refactoring: share entryTimeRange + error scan between AnalyzeErrors and AnalyzeErrorsStats
- Refactoring: split provider.go into discover/parse/usage files
- Refactoring: extract shared error→success fix-pair scan
- Refactoring: one DIR-073 omitted-provider resolver, both call sites delegate
- Refactoring: split schema, templates, paths, metadata into sibling packages
- Refactoring: extract mapThreads for appserver thread mapping
- Refactoring: split god-file into per-concern files
- Refactoring: use params.GetStringParam, drop byte-identical local copy
- Refactoring: unify context-window expansion for claude and codex/all
- Refactoring: share pass/fail/warn reporting helpers
- Refactoring: delete unreferenced internal/query/shell_helpers jq scripts
- Refactoring: delete orphan context/projectstate/prompts builder packages
- Refactoring: share Items->legacy-fields projection
- Refactoring: move canonical content projection out of provider/projection
- Refactoring: move MCP arg coercion to neutral internal/params
- Refactoring: promote internal/query/turnindex to top-level internal/turnindex
- Refactoring: export ContainsFold and delete querysessions duplicate
- Refactoring: move rollout parsing into rollout subpackage, split applyLegacy
- Refactoring: split BuildEditSequences into phase helpers
- Refactoring: use internal/mcp/params for argument coercion
- Tests: isolate temp-file fixtures from concurrent test binaries
- Refactoring: split god package into builder subpackages
- Refactoring: split god-object service into loader + per-family handlers
- Refactoring: split GetToolDefinitions into per-family schema files
- Refactoring: share one JSONL record stream and jq runner across engines
- Refactoring: collapse ProcessFile/StreamFiles time-range clones
- Refactoring: split the mcp/query coupling hub into engine/discovery/stage
- Refactoring: collapse duplicate aggregate pipeline in analysis service
- Refactoring: extract parseBinaryLevel from parseOr/parseAnd
- Refactoring: extract JSON-RPC transport and tool dispatch
- Refactoring: split internal/mcp/response into focused sub-packages
- Refactoring: collapse session-tool marshal boilerplate into marshalQueryResult
- Refactoring: collapse duplicated handler preamble into shared dispatcher
- Refactoring: extract Get*Param family into leaf package internal/mcp/params
- Refactoring: hoist the shared error-status predicate
- Refactoring: split mcp executor into tool-family packages
- Refactoring: make session the single tool-sequence engine
- Refactoring: delete orphaned internal/output, query/pipeline, query/assistant
- Refactoring: split god package into domain subpackages
- Refactoring: single ToolCall.FilePath() shared by analyzer and query
- Refactoring: centralize system-message prefix predicate in common
- Tests: assert the emitted-id and project-hash rules directly

### Fixed

- update tool-count surfaces for query_turn_cost
- share a single RepoRoot helper across test packages
- delegate filters JSONL loader to query engine
- state query_sessions' stats_only composition
- enumerate and recognise workflow-agent transcripts
- distinguish unreadable query_edit_sequences input from no events

### Other

- tasks: 翻 gap-routine-architecture-analysis-locator-god-package done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-locator-god-package
- tasks: record locator god-package split outcome (AC/DoD + L_G)
- tasks: gap-routine-architecture-analysis-locator-god-package task_write by cli:2864263
- tasks: 翻 gap-routine-architecture-analysis-test-fixture-helper-duplication done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-test-fixture-helper-duplication
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- Merge branch 'develop' into task/gap-routine-architecture-analysis-test-fixture-helper-duplication
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2846014
- tasks: 翻 gap-routine-architecture-analysis-provider-warnings-triplication done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-provider-warnings-triplication
- tasks: gap-routine-architecture-analysis-provider-warnings-triplication task_write by cli:3055005
- tasks: gap-routine-architecture-analysis-provider-warnings-triplication task_write by cli:3055005
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-provider-warnings-triplication todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-locator-god-package todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-test-fixture-helper-duplication task_write by cli:2439032
- tasks: gap-routine-architecture-analysis-provider-warnings-triplication task_write by cli:2438090
- tasks: gap-routine-architecture-analysis-locator-god-package task_write by cli:2437013
- tasks: 翻 gap-agy-end-to-end-support done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-agy-end-to-end-support
- tasks: gap-agy-end-to-end-support task_write by cli:2311582
- tasks: gap-agy-end-to-end-support task_write by cli:2311582
- tasks: gap-agy-end-to-end-support todo→ready（promotion-driver 机械晋升）
- tasks: 翻 gap-agy-provider-fixtures-and-tests done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-agy-provider-fixtures-and-tests
- tasks: gap-agy-provider-fixtures-and-tests task_write by cli:1905616
- Merge branch 'develop'
- tasks: gap-agy-native-mcp-installation 清除未落地原因（已落地）
- tasks: 翻 gap-agy-native-mcp-installation done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-agy-native-mcp-installation
- tasks: gap-agy-native-mcp-installation task_write by cli:2057746
- tasks: gap-agy-native-mcp-installation 记录未落地原因（worker exited-not-landed）
- tasks: gap-agy-native-mcp-installation task_write by cli:1061627
- tasks: gap-agy-provider-fixtures-and-tests todo→ready（promotion-driver 机械晋升）
- tasks: gap-agy-provider-fixtures-and-tests task_write by cli:1623576
- tasks: 翻 gap-agy-provider-locator-parser done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-agy-provider-locator-parser
- tasks: gap-agy-provider-locator-parser task_write by cli:1052038
- tasks: gap-agy-provider-locator-parser task_write by cli:1052038
- tasks: gap-agy-native-mcp-installation todo→ready（promotion-driver 机械晋升）
- tasks: gap-agy-native-mcp-installation task_write by cli:1025105
- tasks: gap-agy-provider-locator-parser todo→ready（promotion-driver 机械晋升）
- tasks: 翻 gap-agy-mcp-and-session-contract done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-agy-mcp-and-session-contract
- tasks: tick agy contract AC/DoD and declare fixture Touches
- tasks: gap-agy-mcp-and-session-contract task_write by cli:186516
- tasks: gap-goal-001-exit-conditions-and-scope task_write by cli:366890
- tasks: gap-goal-001-exit-conditions-and-scope task_write by cli:366890
- tasks: gap-agy-end-to-end-support task_write by cli:60318
- tasks: gap-agy-native-mcp-installation task_write by cli:60318
- tasks: gap-agy-provider-fixtures-and-tests task_write by cli:60318
- tasks: gap-agy-mcp-and-session-contract todo→ready（promotion-driver 机械晋升）
- tasks: gap-agy-provider-locator-parser task_write by cli:60318
- tasks: gap-agy-mcp-and-session-contract task_write by cli:60318
- goals: GOAL-001 create by cli:60318
- goals: AC-001 create by cli:60318
- tasks: 翻 gap-routine-architecture-analysis-dup-path-physicalization-symlink done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-path-physicalization-symlink
- tasks: gap-routine-architecture-analysis-dup-path-physicalization-symlink task_write by cli:2656956
- tasks: 翻 gap-routine-architecture-analysis-dead-query-builder-api done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dead-query-builder-api
- tasks: 翻 gap-routine-architecture-analysis-dup-query-engine-runquery-timerange done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dead-query-builder-api
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-query-engine-runquery-timerange
- tasks: gap-routine-architecture-analysis-dead-query-builder-api task_write by cli:2634265
- tasks: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange task_write by cli:2674713
- tasks: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange task_write by cli:2674713
- tasks: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-path-physicalization-symlink todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dead-query-builder-api todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-path-physicalization-symlink task_write by cli:2613940
- tasks: gap-routine-architecture-analysis-dup-query-engine-runquery-timerange task_write by cli:2613827
- tasks: gap-routine-architecture-analysis-dead-query-builder-api task_write by cli:2613713
- Merge branch 'develop'
- tasks: gap-turn-cost-reading 清除未落地原因（已落地）
- tasks: 翻 gap-turn-cost-reading done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-turn-cost-reading
- tasks: gap-turn-cost-reading task_write by cli:3384591
- tasks: gap-turn-cost-reading 记录未落地原因（worker exited-not-landed）
- Merge branch 'develop' into task/gap-turn-cost-reading
- tasks: gap-turn-cost-reading task_write by cli:2837026
- Merge branch 'develop' into task/gap-turn-cost-reading
- tasks: gap-turn-cost-reading task_write by cli:2837026
- tasks: gap-turn-cost-reading todo→ready（promotion-driver 机械晋升）
- tasks: gap-turn-cost-reading task_write by cli:2604929
- tasks: 翻 gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted
- tasks: 翻 gap-routine-architecture-analysis-dup-metrics-process-prologue done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-metrics-process-prologue
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted task_write by cli:1894359
- tasks: gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted task_write by cli:1894359
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-metrics-process-prologue
- tasks: 翻 gap-routine-architecture-analysis-dup-file-path-extraction-local-copies done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-dup-metrics-process-prologue task_write by cli:1818989
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-file-path-extraction-local-copies
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-file-path-extraction-local-copies
- tasks: gap-routine-architecture-analysis-dup-file-path-extraction-local-copies task_write by cli:1809017
- tasks: gap-routine-architecture-analysis-dup-metrics-process-prologue todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-file-path-extraction-local-copies todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-metrics-process-prologue task_write by cli:1775828
- tasks: gap-routine-architecture-analysis-dup-file-path-extraction-local-copies task_write by cli:1775714
- tasks: gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted task_write by cli:1775541
- tasks: 翻 gap-routine-architecture-analysis-god-package-query-engine-corpus-mix done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-query-engine-corpus-mix
- tasks: record AC/DoD evidence for gap-routine-architecture-analysis-god-package-query-engine-corpus-mix
- tasks: gap-routine-architecture-analysis-god-package-query-engine-corpus-mix task_write by cli:358462
- tasks: 翻 gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks
- tasks: gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks task_write by cli:357106
- tasks: gap-routine-architecture-analysis-god-package-query-engine-corpus-mix todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-query-engine-corpus-mix task_write by cli:327389
- tasks: gap-routine-architecture-analysis-dup-pipeline-stats-render-blocks task_write by cli:327327
- tasks: 翻 gap-routine-architecture-analysis-dup-cross-scope-regex-collect done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-dup-cross-scope-regex-collect task_write by cli:2111170
- tasks: 翻 gap-routine-architecture-analysis-god-module-serve-view done（driver 机械 fan-in）
- tasks: 翻 gap-routine-architecture-analysis-god-module-serve-io done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-god-module-serve-io task_write by cli:2123196
- tasks: gap-routine-architecture-analysis-god-module-serve-view task_write by cli:2115955
- tasks: gap-routine-architecture-analysis-god-module-serve-view todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-module-serve-io todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-cross-scope-regex-collect todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-module-serve-view task_write by cli:2088988
- tasks: gap-routine-architecture-analysis-god-module-serve-io task_write by cli:2068405
- tasks: gap-routine-architecture-analysis-dup-cross-scope-regex-collect task_write by cli:2055195
- tasks: gap-routine-architecture-analysis-god-module-serve-io task_write by cli:2039857
- tasks: gap-routine-architecture-analysis-god-module-serve-view task_write by cli:2039762
- tasks: gap-routine-architecture-analysis-dup-cross-scope-regex-collect task_write by cli:2039695
- tasks: 翻 gap-routine-architecture-analysis-dup-provenance-result-envelope done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provenance-result-envelope
- tasks: gap-routine-architecture-analysis-dup-provenance-result-envelope task_write by cli:2645071
- tasks: gap-routine-architecture-analysis-dup-provenance-result-envelope task_write by cli:2645071
- tasks: gap-routine-architecture-analysis-dup-provenance-result-envelope todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-provenance-result-envelope task_write by cli:2634357
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-dup-filter-typed-collection-loops 清除未落地原因（已落地）
- tasks: 翻 gap-routine-architecture-analysis-dup-filter-typed-collection-loops done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-filter-typed-collection-loops
- tasks: 翻 gap-routine-architecture-analysis-dup-repo-root-test-helper done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-repo-root-test-helper
- tasks: gap-routine-architecture-analysis-dup-filter-typed-collection-loops 记录未落地原因（worker exited-not-landed）
- Merge branch 'develop'
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-filter-typed-collection-loops
- tasks: gap-routine-architecture-analysis-dup-repo-root-test-helper task_write by cli:1146278
- tasks: 翻 gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-filter-typed-collection-loops
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages
- tasks: gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages task_write by cli:1138369
- tasks: gap-routine-architecture-analysis-dup-filter-typed-collection-loops task_write by cli:1135584
- tasks: gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages task_write by cli:1138369
- tasks: gap-routine-architecture-analysis-dup-repo-root-test-helper todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-filter-typed-collection-loops todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-filter-typed-collection-loops task_write by cli:1110466
- tasks: gap-routine-architecture-analysis-dup-repo-root-test-helper task_write by cli:1110378
- tasks: gap-routine-architecture-analysis-dup-jsonpath-test-helpers-two-packages task_write by cli:1110234
- tasks: 翻 gap-routine-architecture-analysis-dup-gojq-run-next-loop done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-gojq-run-next-loop
- tasks: 翻 gap-routine-architecture-analysis-god-package-codex-appserver done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-codex-appserver
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-gojq-run-next-loop
- tasks: gap-routine-architecture-analysis-god-package-codex-appserver task_write by cli:1309288
- tasks: gap-routine-architecture-analysis-dup-gojq-run-next-loop task_write by cli:1416852
- tasks: gap-routine-architecture-analysis-dup-gojq-run-next-loop task_write by cli:1416852
- tasks: gap-routine-architecture-analysis-god-package-codex-appserver todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-gojq-run-next-loop todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-codex-appserver task_write by cli:1290411
- tasks: gap-routine-architecture-analysis-dup-gojq-run-next-loop task_write by cli:1290344
- tasks: 翻 gap-routine-architecture-analysis-dup-query-make-text-entry done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-query-make-text-entry
- tasks: 翻 gap-routine-architecture-analysis-dup-truncate-nested-integration-test done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-query-make-text-entry
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-truncate-nested-integration-test
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-dup-truncate-nested-integration-test task_write by cli:2408240
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-query-make-text-entry
- tasks: gap-routine-architecture-analysis-dup-query-make-text-entry record AC evidence
- tasks: gap-routine-architecture-analysis-dup-truncate-nested-integration-test task_write by cli:2408240
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-executor-registry-name-helper
- tasks: 翻 gap-routine-architecture-analysis-dup-executor-registry-name-helper done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-dup-query-make-text-entry task_write by cli:2413630
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-executor-registry-name-helper
- tasks: gap-routine-architecture-analysis-dup-executor-registry-name-helper task_write by cli:2402265
- tasks: gap-routine-architecture-analysis-dup-truncate-nested-integration-test todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-query-make-text-entry todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-executor-registry-name-helper todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-executor-registry-name-helper task_write by cli:2386181
- tasks: gap-routine-architecture-analysis-dup-query-make-text-entry task_write by cli:2386107
- tasks: gap-routine-architecture-analysis-dup-truncate-nested-integration-test task_write by cli:2386055
- tasks: 翻 gap-routine-architecture-analysis-dup-stdlib-containment-predicates done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-stdlib-containment-predicates
- tasks: gap-routine-architecture-analysis-dup-stdlib-containment-predicates task_write by cli:1633536
- tasks: gap-routine-architecture-analysis-dup-stdlib-containment-predicates task_write by cli:1633536
- tasks: 翻 gap-routine-architecture-analysis-dup-first-non-empty-helper done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-first-non-empty-helper
- tasks: 翻 gap-routine-architecture-analysis-dup-hand-rolled-itoa done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-hand-rolled-itoa
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-first-non-empty-helper
- tasks: gap-routine-architecture-analysis-dup-first-non-empty-helper task_write by cli:1538386
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-hand-rolled-itoa
- tasks: gap-routine-architecture-analysis-dup-hand-rolled-itoa task_write by cli:1544505
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-first-non-empty-helper
- tasks: gap-routine-architecture-analysis-dup-first-non-empty-helper task_write by cli:1538386
- tasks: gap-routine-architecture-analysis-dup-hand-rolled-itoa task_write by cli:1544505
- tasks: gap-routine-architecture-analysis-dup-stdlib-containment-predicates todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-hand-rolled-itoa todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-first-non-empty-helper todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-hand-rolled-itoa task_write by cli:1526512
- tasks: gap-routine-architecture-analysis-dup-stdlib-containment-predicates task_write by cli:1526458
- tasks: gap-routine-architecture-analysis-dup-first-non-empty-helper task_write by cli:1526394
- tasks: DIR-093 task_write by cli:3054574
- tasks: 翻 gap-codex-dev-checkout-local-mcp done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-codex-dev-checkout-local-mcp
- tasks: gap-codex-dev-checkout-local-mcp task_write by cli:2627838
- tasks: gap-codex-dev-checkout-local-mcp todo→ready（promotion-driver 机械晋升）
- tasks: gap-codex-dev-checkout-local-mcp task_write by cli:1131662
- tasks: gap-codex-dev-checkout-local-mcp task_write by cli:1131662
- Merge branch 'develop' into main
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution 清除未落地原因（已落地）
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-working-dir-resolution done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-working-dir-resolution
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution 记录未落地原因（worker exited-not-landed）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-working-dir-resolution
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution tick AC/DoD + Touches via ABI
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution task_write by cli:3806602
- tasks: 翻 gap-routine-architecture-analysis-arch-god-package-codex-backends done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends 清除未落地原因（已落地）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-package-codex-backends
- tasks: 翻 gap-routine-architecture-analysis-dup-directory-scope-resolver done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-dup-directory-scope-resolver 清除未落地原因（已落地）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-directory-scope-resolver
- tasks: 翻 gap-routine-architecture-analysis-arch-god-file-query-discovery done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-package-codex-backends
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-directory-scope-resolver
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-query-discovery
- tasks: gap-routine-architecture-analysis-arch-god-file-query-discovery record disposition and tick AC/DoD
- tasks: gap-routine-architecture-analysis-arch-god-file-query-discovery task_write by cli:3613003
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends 记录未落地原因（worker exited-not-landed）
- tasks: gap-routine-architecture-analysis-dup-directory-scope-resolver 记录未落地原因（worker exited-not-landed）
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends 记录未落地原因（worker exited-not-landed）
- tasks: tick AC/DoD and align Touches for gap-routine-architecture-analysis-dup-directory-scope-resolver
- tasks: gap-routine-architecture-analysis-dup-directory-scope-resolver task_write by cli:3483092
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-package-codex-backends
- tasks: record codex god-package split evidence and AC state
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends task_write by cli:3423212
- tasks: 翻 gap-routine-architecture-analysis-dup-provider-dispatch-and-validation done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provider-dispatch-and-validation
- tasks: 翻 gap-meta-cc-plugin-dist-branch-mcp-binary done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provider-dispatch-and-validation
- Merge branch 'develop' into task/gap-meta-cc-plugin-dist-branch-mcp-binary
- tasks: gap-routine-architecture-analysis-dup-provider-dispatch-and-validation task_write by cli:3228580
- Merge branch 'develop' into task/gap-meta-cc-plugin-dist-branch-mcp-binary
- tasks: annotate gap-meta-cc-plugin-dist-branch-mcp-binary DoD3 with its reading
- tasks: gap-meta-cc-plugin-dist-branch-mcp-binary task_write by cli:3389149
- tasks: tick gap-meta-cc-plugin-dist-branch-mcp-binary ACs + attach evidence
- tasks: gap-meta-cc-plugin-dist-branch-mcp-binary task_write by cli:2542634
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-timestamp-format-policy done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-timestamp-format-policy
- tasks: record AC/DoD evidence and Touches for gap-routine-architecture-analysis-arch-dup-timestamp-format-policy
- tasks: gap-routine-architecture-analysis-arch-dup-timestamp-format-policy task_write by cli:3275725
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch
- Merge branch 'develop' into task/gap-meta-cc-plugin-dist-branch-mcp-binary
- tasks: 翻 gap-routine-architecture-analysis-arch-god-file-locator-args done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-locator-args
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch
- tasks: gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch record AC/DoD evidence and Touches via task_write
- tasks: gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch task_write by cli:3030942
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-locator-args
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args task_write by cli:3049872
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args task_write by cli:3049872
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-locator-args
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args task_write by cli:3049872
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args task_write by cli:3049872
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange 清除未落地原因（已落地）
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-errors-stats-timerange done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-errors-stats-timerange
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-query-expression-filter done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-errors-stats-timerange
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-query-expression-filter
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-turn-window-expansion
- tasks: 翻 gap-routine-architecture-analysis-dup-turn-window-expansion done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-arch-dup-query-expression-filter task_write by cli:3003192
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-query-expression-filter
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-turn-window-expansion
- tasks: gap-routine-architecture-analysis-arch-dup-query-expression-filter task_write by cli:3003192
- tasks: 翻 gap-routine-architecture-analysis-arch-god-file-claude-provider done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-claude-provider
- tasks: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange 记录未落地原因（worker exited-not-landed）
- tasks: gap-routine-architecture-analysis-arch-god-file-claude-provider task_write by cli:2829895
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-claude-provider
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-turn-window-expansion
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-errors-stats-timerange
- tasks: gap-routine-architecture-analysis-dup-turn-window-expansion task_write by cli:2862123
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-arch-god-file-claude-provider task_write by cli:2829895
- tasks: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange task_write by cli:2850803
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-bugs-stats-scan done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-bugs-stats-scan
- tasks: gap-routine-architecture-analysis-arch-dup-bugs-stats-scan task_write by cli:2878859
- tasks: 翻 gap-routine-architecture-analysis-dup-provider-param-resolver done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provider-param-resolver
- tasks: 翻 gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provider-param-resolver
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping
- tasks: 翻 gap-routine-architecture-analysis-arch-god-file-techdebt-single done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-techdebt-single
- tasks: gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping task_write by cli:2677637
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-provider-param-resolver
- tasks: 翻 gap-routine-architecture-analysis-god-package-discovery-multiresponsibility done（driver 机械 fan-in）
- tasks: record AC/DoD + Touches + ADR-007 L_G reading for dup-provider-param-resolver
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-discovery-multiresponsibility
- Merge branch 'develop' into task/gap-routine-architecture-analysis-arch-god-file-techdebt-single
- tasks: gap-routine-architecture-analysis-dup-provider-param-resolver task_write by cli:2569308
- tasks: record AC/DoD + Touches for techdebt god-file split
- tasks: gap-routine-architecture-analysis-arch-god-file-techdebt-single task_write by cli:2720016
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-discovery-multiresponsibility
- tasks: gap-routine-architecture-analysis-god-package-discovery-multiresponsibility task_write by cli:2587727
- tasks: 翻 gap-routine-architecture-analysis-dup-getstringparam-serialize done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-getstringparam-serialize
- tasks: gap-routine-architecture-analysis-dup-getstringparam-serialize task_write by cli:2573706
- tasks: gap-routine-architecture-analysis-dup-getstringparam-serialize task_write by cli:2573706
- tasks: gap-routine-architecture-analysis-god-package-discovery-multiresponsibility todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-turn-window-expansion todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-provider-param-resolver todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-provider-dispatch-and-validation todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-getstringparam-serialize todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-directory-scope-resolver todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-god-file-techdebt-single todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-god-file-query-discovery todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-god-file-claude-provider todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-timestamp-format-policy todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-query-expression-filter todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-bugs-stats-scan todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping todo→ready（promotion-driver 机械晋升）
- tasks: gap-meta-cc-plugin-dist-branch-mcp-binary todo→ready（promotion-driver 机械晋升）
- Merge branch 'develop' into main
- tasks: gap-routine-architecture-analysis-god-package-discovery-multiresponsibility task_write by cli:1155236
- tasks: gap-routine-architecture-analysis-dup-provider-dispatch-and-validation task_write by cli:1155124
- tasks: gap-meta-cc-plugin-dist-branch-mcp-binary task_write by cli:923590
- tasks: gap-meta-cc-plugin-dist-branch-mcp-binary task_write by cli:923590
- tasks: gap-routine-architecture-analysis-dup-turn-window-expansion task_write by cli:2767304
- tasks: gap-routine-architecture-analysis-arch-dup-working-dir-resolution task_write by cli:2470991
- tasks: gap-routine-architecture-analysis-arch-dup-appserver-thread-mapping task_write by cli:2470797
- tasks: gap-routine-architecture-analysis-arch-dup-query-expression-filter task_write by cli:2470706
- tasks: gap-routine-architecture-analysis-arch-god-file-claude-provider task_write by cli:968804
- tasks: gap-routine-architecture-analysis-arch-god-file-techdebt-single task_write by cli:968493
- tasks: gap-routine-architecture-analysis-arch-god-file-locator-args task_write by cli:968308
- tasks: gap-routine-architecture-analysis-arch-god-file-query-discovery task_write by cli:1643806
- tasks: gap-routine-architecture-analysis-arch-god-package-codex-backends task_write by cli:1643722
- tasks: gap-routine-architecture-analysis-arch-dup-discovery-provider-dispatch task_write by cli:1643567
- tasks: gap-routine-architecture-analysis-arch-dup-timestamp-format-policy task_write by cli:95704
- tasks: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange task_write by cli:95495
- tasks: gap-routine-architecture-analysis-arch-dup-bugs-stats-scan task_write by cli:95380
- tasks: gap-routine-architecture-analysis-dup-getstringparam-serialize task_write by cli:2037831
- tasks: gap-routine-architecture-analysis-dup-provider-param-resolver task_write by cli:2037463
- tasks: gap-routine-architecture-analysis-dup-directory-scope-resolver task_write by cli:2037025
- tasks: 翻 gap-routine-architecture-analysis-dup-context-expansion-window done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-context-expansion-window
- tasks: gap-routine-architecture-analysis-dup-context-expansion-window task_write by cli:116194
- tasks: gap-routine-architecture-analysis-dup-context-expansion-window task_write by cli:116194
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-shell-check-helpers
- tasks: 翻 gap-routine-architecture-analysis-dup-shell-check-helpers done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-shell-check-helpers
- tasks: gap-routine-architecture-analysis-dup-shell-check-helpers task_write by cli:643547
- tasks: 翻 gap-routine-architecture-analysis-dup-shell-query-helpers done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-shell-query-helpers
- tasks: gap-routine-architecture-analysis-dup-shell-query-helpers task_write by cli:4172830
- tasks: gap-routine-architecture-analysis-dup-shell-query-helpers task_write by cli:4172830
- tasks: gap-routine-architecture-analysis-dup-shell-query-helpers todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-shell-check-helpers todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-context-expansion-window todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-shell-check-helpers task_write by cli:3932207
- tasks: gap-routine-architecture-analysis-dup-shell-query-helpers task_write by cli:3931306
- tasks: gap-routine-architecture-analysis-dup-context-expansion-window task_write by cli:3930303
- tasks: 翻 gap-routine-architecture-analysis-dup-project-legacy-fields done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-project-legacy-fields
- tasks: 翻 gap-routine-architecture-analysis-orphan-query-builder-subpackages done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-orphan-query-builder-subpackages
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-project-legacy-fields
- tasks: gap-routine-architecture-analysis-orphan-query-builder-subpackages AC/DoD + Touches + L_D reading
- tasks: gap-routine-architecture-analysis-dup-project-legacy-fields task_write by cli:752988
- tasks: gap-routine-architecture-analysis-orphan-query-builder-subpackages task_write by cli:921014
- tasks: 翻 gap-routine-architecture-analysis-cycle-ftsindex-provider done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-cycle-ftsindex-provider
- tasks: gap-routine-architecture-analysis-cycle-ftsindex-provider task_write by cli:965910
- tasks: gap-routine-architecture-analysis-orphan-query-builder-subpackages todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-project-legacy-fields todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-cycle-ftsindex-provider todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-project-legacy-fields task_write by cli:57832
- tasks: gap-routine-architecture-analysis-orphan-query-builder-subpackages task_write by cli:57201
- tasks: gap-routine-architecture-analysis-cycle-ftsindex-provider task_write by cli:55867
- tasks: 翻 gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params
- Merge branch 'develop'
- tasks: record AC/DoD and disposition for gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params task_write by cli:3463733
- tasks: 翻 gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex task_write by cli:3411374
- tasks: 翻 gap-routine-architecture-analysis-dup-contains-fold done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-contains-fold
- tasks: gap-routine-architecture-analysis-dup-contains-fold task_write by cli:3293055
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-contains-fold todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-contains-fold task_write by cli:3040192
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analyzer-query-turnindex task_write by cli:3039529
- tasks: gap-routine-architecture-analysis-subsystem-cycle-analysis-mcp-params task_write by cli:3038605
- tasks: 翻 gap-routine-architecture-analysis-god-module-codex-rollout done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-module-codex-rollout
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-god-module-codex-rollout task_write by cli:2842628
- tasks: 翻 gap-routine-architecture-analysis-god-fn-build-edit-sequences done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-fn-build-edit-sequences
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-god-fn-build-edit-sequences task_write by cli:2789381
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-fn-build-edit-sequences
- tasks: gap-routine-architecture-analysis-god-fn-build-edit-sequences task_write by cli:2789381
- tasks: 翻 gap-routine-architecture-analysis-dup-arg-coercion done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-arg-coercion
- tasks: gap-routine-architecture-analysis-dup-arg-coercion task_write by cli:2936661
- tasks: gap-routine-architecture-analysis-god-module-codex-rollout todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-fn-build-edit-sequences todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-arg-coercion todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-arg-coercion task_write by cli:2684336
- tasks: gap-routine-architecture-analysis-god-module-codex-rollout task_write by cli:2683865
- tasks: gap-routine-architecture-analysis-god-fn-build-edit-sequences task_write by cli:2683228
- tasks: 翻 gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace done（driver 机械 fan-in）
- tasks: 翻 gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace task_write by cli:1544465
- tasks: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub task_write by cli:1486401
- tasks: 翻 gap-routine-architecture-analysis-god-module-worker-driver-resident-loop done（driver 机械 fan-in）
- tasks: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop task_write by cli:1388044
- tasks: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub task_write by cli:1093975
- tasks: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace task_write by cli:713849
- tasks: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop task_write by cli:4006941
- tasks: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub task_write by cli:3696984
- tasks: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop task_write by cli:3696336
- tasks: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace task_write by cli:3694904
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions 清除未落地原因（已落地）
- tasks: 翻 gap-routine-architecture-analysis-god-function-get-tool-definitions done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-function-get-tool-definitions
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions task_write by cli:2438285
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-function-get-tool-definitions
- tasks: 翻 gap-routine-architecture-analysis-god-package-internal-query done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-internal-query
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-god-package-internal-query task_write by cli:2096845
- tasks: gap-routine-architecture-analysis-god-package-internal-query task_write by cli:2096845
- tasks: gap-routine-architecture-analysis-god-package-internal-query task_write by cli:2096845
- tasks: gap-routine-architecture-analysis-god-package-internal-query task_write by cli:2096845
- tasks: 翻 gap-routine-architecture-analysis-god-object-analysis-service done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-object-analysis-service
- tasks: gap-routine-architecture-analysis-god-object-analysis-service task_write by cli:1717211
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-internal-query
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions 记录未落地原因（worker exited-not-landed）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-function-get-tool-definitions
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions task_write by cli:1669577
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions task_write by cli:1669577
- tasks: gap-routine-architecture-analysis-god-package-internal-query todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-object-analysis-service todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-function-get-tool-definitions task_write by cli:1573785
- tasks: gap-routine-architecture-analysis-god-object-analysis-service task_write by cli:1573586
- tasks: gap-routine-architecture-analysis-god-package-internal-query task_write by cli:1573271
- tasks: 翻 gap-routine-architecture-analysis-dup-jsonl-gojq-engines done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-jsonl-gojq-engines
- tasks: gap-routine-architecture-analysis-dup-jsonl-gojq-engines task_write by cli:360353
- tasks: 翻 gap-routine-architecture-analysis-dup-filters-file-loaders done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-filters-file-loaders
- tasks: gap-routine-architecture-analysis-dup-filters-file-loaders task_write by cli:4011522
- tasks: 翻 gap-routine-architecture-analysis-dup-processfile-timerange-clone done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-processfile-timerange-clone
- tasks: gap-routine-architecture-analysis-dup-processfile-timerange-clone task_write by cli:3841445
- tasks: gap-routine-architecture-analysis-dup-processfile-timerange-clone todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-jsonl-gojq-engines todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-filters-file-loaders todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-filters-file-loaders task_write by cli:3750853
- tasks: gap-routine-architecture-analysis-dup-processfile-timerange-clone task_write by cli:3750392
- tasks: gap-routine-architecture-analysis-dup-jsonl-gojq-engines task_write by cli:3749919
- tasks: 翻 gap-routine-architecture-analysis-coupling-hub-internal-mcp-query done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-coupling-hub-internal-mcp-query
- tasks: gap-routine-architecture-analysis-coupling-hub-internal-mcp-query task_write by cli:590126
- tasks: 翻 gap-routine-architecture-analysis-dup-session-analysis-pipeline done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-session-analysis-pipeline
- Merge branch 'develop'
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-session-analysis-pipeline
- tasks: gap-routine-architecture-analysis-dup-session-analysis-pipeline task_write by cli:3775096
- tasks: gap-routine-architecture-analysis-dup-session-analysis-pipeline task_write by cli:3775096
- tasks: 翻 gap-routine-architecture-analysis-dup-parser-binary-precedence done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-parser-binary-precedence
- tasks: gap-routine-architecture-analysis-dup-parser-binary-precedence task_write by cli:3639078
- tasks: gap-routine-architecture-analysis-dup-session-analysis-pipeline todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-parser-binary-precedence todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-coupling-hub-internal-mcp-query todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-session-analysis-pipeline task_write by cli:3590897
- tasks: gap-routine-architecture-analysis-dup-parser-binary-precedence task_write by cli:3590554
- tasks: gap-routine-architecture-analysis-coupling-hub-internal-mcp-query task_write by cli:3590074
- tasks: 翻 gap-routine-architecture-analysis-god-package-internal-mcp-response done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-internal-mcp-response
- tasks: 翻 gap-routine-architecture-analysis-god-package-cmd-mcp-server done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-internal-mcp-response
- tasks: gap-routine-architecture-analysis-god-package-internal-mcp-response task_write by cli:3275602
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-cmd-mcp-server
- tasks: gap-routine-architecture-analysis-god-package-cmd-mcp-server task_write by cli:3280519
- tasks: gap-routine-architecture-analysis-god-package-internal-mcp-response task_write by cli:3275602
- tasks: gap-routine-architecture-analysis-god-package-cmd-mcp-server task_write by cli:3280519
- tasks: 翻 gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers
- tasks: gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers task_write by cli:2896533
- tasks: gap-routine-architecture-analysis-god-package-internal-mcp-response todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-cmd-mcp-server todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-json-marshal-handler-wrappers task_write by cli:2705929
- tasks: gap-routine-architecture-analysis-god-package-cmd-mcp-server task_write by cli:2705310
- tasks: gap-routine-architecture-analysis-god-package-internal-mcp-response task_write by cli:2704940
- tasks: 翻 gap-routine-architecture-analysis-dup-signal-handler-preamble done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-signal-handler-preamble
- tasks: 翻 gap-routine-architecture-analysis-dup-codex-status-classifier done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-signal-handler-preamble
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-codex-status-classifier
- tasks: 翻 gap-routine-architecture-analysis-dup-int-param-coercion done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-int-param-coercion
- tasks: gap-routine-architecture-analysis-dup-signal-handler-preamble task_write by cli:1243646
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-codex-status-classifier
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-int-param-coercion
- tasks: gap-routine-architecture-analysis-dup-int-param-coercion task_write by cli:1377146
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-codex-status-classifier
- tasks: gap-routine-architecture-analysis-dup-codex-status-classifier task_write by cli:1359471
- tasks: gap-routine-architecture-analysis-dup-codex-status-classifier task_write by cli:1359471
- tasks: gap-routine-architecture-analysis-dup-signal-handler-preamble todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-int-param-coercion todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-codex-status-classifier todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-int-param-coercion task_write by cli:1114807
- tasks: gap-routine-architecture-analysis-dup-codex-status-classifier task_write by cli:1114615
- tasks: gap-routine-architecture-analysis-dup-signal-handler-preamble task_write by cli:1114466
- tasks: 翻 gap-routine-architecture-analysis-god-package-mcp-executor done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-mcp-executor
- Merge branch 'develop'
- tasks: gap-routine-architecture-analysis-god-package-mcp-executor task_write by cli:443371
- tasks: gap-routine-architecture-analysis-god-package-mcp-executor task_write by cli:443371
- tasks: 翻 gap-routine-architecture-analysis-dup-tool-sequence-engine done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-mcp-executor
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-tool-sequence-engine
- tasks: gap-routine-architecture-analysis-dup-tool-sequence-engine task_write by cli:435811
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-tool-sequence-engine
- tasks: 翻 gap-routine-architecture-analysis-orphan-query-and-output-packages done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-orphan-query-and-output-packages
- tasks: gap-routine-architecture-analysis-orphan-query-and-output-packages task_write by cli:535495
- tasks: gap-routine-architecture-analysis-orphan-query-and-output-packages task_write by cli:535495
- tasks: gap-routine-architecture-analysis-orphan-query-and-output-packages todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-mcp-executor todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-tool-sequence-engine todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-mcp-executor task_write by cli:317172
- tasks: gap-routine-architecture-analysis-dup-tool-sequence-engine task_write by cli:316942
- tasks: gap-routine-architecture-analysis-orphan-query-and-output-packages task_write by cli:316705
- tasks: 翻 gap-routine-architecture-analysis-god-package-analyzer done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-god-package-analyzer
- tasks: gap-routine-architecture-analysis-god-package-analyzer task_write by cli:339106
- tasks: gap-routine-architecture-analysis-god-package-analyzer task_write by cli:339106
- tasks: 翻 gap-routine-architecture-analysis-dup-extract-file-from-toolcall done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-extract-file-from-toolcall
- tasks: 翻 gap-routine-architecture-analysis-dup-system-prefix-predicate done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-extract-file-from-toolcall
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-system-prefix-predicate
- tasks: gap-routine-architecture-analysis-dup-extract-file-from-toolcall task_write by cli:328929
- tasks: gap-routine-architecture-analysis-dup-extract-file-from-toolcall task_write by cli:328929
- Merge branch 'develop' into task/gap-routine-architecture-analysis-dup-system-prefix-predicate
- tasks: gap-routine-architecture-analysis-dup-system-prefix-predicate task_write by cli:409725
- tasks: gap-routine-architecture-analysis-god-package-analyzer todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-system-prefix-predicate todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-dup-extract-file-from-toolcall todo→ready（promotion-driver 机械晋升）
- tasks: gap-routine-architecture-analysis-god-package-analyzer task_write by cli:228488
- tasks: gap-routine-architecture-analysis-dup-extract-file-from-toolcall task_write by cli:228010
- tasks: gap-routine-architecture-analysis-dup-system-prefix-predicate task_write by cli:227568
- tasks: 翻 gap-query-sessions-count-composition-unreported done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-query-sessions-count-composition-unreported
- tasks: 翻 gap-workflow-subagent-transcripts-unenumerated-and-unrecognized done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-workflow-subagent-transcripts-unenumerated-and-unrecognized
- Merge branch 'develop' into task/gap-query-sessions-count-composition-unreported
- tasks: gap-query-sessions-count-composition-unreported task_write by cli:3485267
- tasks: gap-workflow-subagent-transcripts-unenumerated-and-unrecognized task_write by cli:3447220
- tasks: 翻 gap-edit-sequences-unreadable-input-indistinguishable-from-empty done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-edit-sequences-unreadable-input-indistinguishable-from-empty
- tasks: gap-edit-sequences-unreadable-input-indistinguishable-from-empty ac-tick
- tasks: gap-edit-sequences-unreadable-input-indistinguishable-from-empty task_write by cli:3437980
- tasks: gap-workflow-subagent-transcripts-unenumerated-and-unrecognized todo→ready（promotion-driver 机械晋升）
- tasks: gap-query-sessions-count-composition-unreported todo→ready（promotion-driver 机械晋升）
- tasks: gap-edit-sequences-unreadable-input-indistinguishable-from-empty todo→ready（promotion-driver 机械晋升）
- tasks: gap-workflow-subagent-transcripts-unenumerated-and-unrecognized fix touches (self-touch + narrow)
- tasks: gap-query-sessions-count-composition-unreported fix touches (self-touch + narrow)
- tasks: gap-edit-sequences-unreadable-input-indistinguishable-from-empty fix touches (self-touch + narrow)
- tasks: gap-include-subagents-dropped-on-session-id-path task_write by cli:2424441
- tasks: gap-query-sessions-count-composition-unreported task_write by cli:2413545
- tasks: gap-edit-sequences-unreadable-input-indistinguishable-from-empty task_write by cli:2413269

## [Unreleased]

### Changed

- **Behaviour change:** `query_sessions(stats_only:true)` now reports a `composition` object (`total`, `direct_count`, `subagent_count`, `include_subagents`) alongside its count. `include_subagents` defaults to `true` and stopped being a no-op on the `session_id` path, so the default `count` now includes subagent transcripts — a consumer reading `count` as "sessions" receives a larger number than before, and now the response says so. Consumers that assumed `count` was subagent-free should pass `include_subagents:false` or read `composition.subagent_count`.
- `query_sessions` documents `include_subagents`/`is_subagent`/`parent_thread_id`/`lineage` and the new `composition` field in the MCP query-tools guide.

## [3.9.0] - 2026-10-01


### Added

- emit a totalled suite line so the web test card has counts
- pin worker launcher/model to claude-fjdac + v4.1flash
- add since/until time windows to the five analysis tools
- cap analyze_bugs patterns and structure its examples
- surface malformed-file health in the Stage 1 discovery tools
- project query_session_signals(type=errors) onto a stable shape (DIR-097)
- add make test-scoped target for fail-fast iteration gates

### Changed

- Maintenance: bump plugin version to 3.9.0
- Maintenance: untrack .quay/ entirely — runtime state and config alike
- Tests: pin the summary-line + declared-regex contract
- Documentation: match the provenance table to the shipped subagent rule
- Maintenance: drop trailing-newline-only churn on unrelated task files
- Documentation: split the archived/status provenance row
- Refactoring: sessionIDFor takes the first entry, not the whole slice
- Tests: stop blanket-deleting shared temp files in cleanup tests (DIR-083)
- Tests: skip FTS/Unicode parity tests in -short mode (DIR-083)
- Tests: add t.Parallel() to the tests with no process-global state
- Maintenance: drop the .claude/hooks/pre-commit.sh plugin version-consistency hook
- Maintenance: drop the meta-cc-cli-refactor BAIME experiment record
- Documentation: correct stale plugin paths and build commands in CLAUDE.md and AGENTS.md
- Maintenance: remove retired-mechanism residue and stale .gitignore rules
- Maintenance: initialize quay project files (plugin v0.7.0-dev)
- Tests: gate malformed-session-file tolerance across every corpus tool (DIR-099)
- Tests: share Codex rollout fixture construction; pin files backend once (DIR-084)
- Documentation: document the projected type=errors shape and its jq recipes (DIR-097)
- Maintenance: drop unrelated AC118 whitespace churn swept into 1704cb6
- Tests: make the DIR-094 corpus assertions prove results, not just warnings
- Tests: skip DIR-049 ldflags build assertion in -short mode

### Fixed

- point pre-release dir checks at plugin-src/
- uphold the rollout-path contract on the app-server backend
- resolve symlinks on query_sessions/Codex project paths
- honor include_subagents on the exact session_id path
- keep the ./... default when only flags are passed
- set Session.IsSubagent and parent link for subagent transcripts
- enumerate subagent transcripts in the session listing
- restore gate/loop schema lost to a config-less quay-init run
- gate every top-level page, correct CONTRIBUTING.md Go prerequisite
- unify malformed-session-file tolerance across corpus paths (DIR-094)
- resolve validator at its real path, fail closed, bound the run
- stop raw bufio.Scanner from killing the server on one big frame

### Improved

- Performance: dedupe the internal/release double run via test-cache alignment

### Other

- tasks: 翻 gap-codex-appserver-sessions-missing-rollout-path done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-codex-appserver-sessions-missing-rollout-path
- tasks: gap-codex-appserver-sessions-missing-rollout-path task_write by cli:3154772
- tasks: gap-codex-appserver-sessions-missing-rollout-path task_write by cli:3154772
- tasks: gap-codex-appserver-sessions-missing-rollout-path todo→ready（promotion-driver 机械晋升）
- tasks: gap-codex-appserver-sessions-missing-rollout-path task_write by fix-worker
- tasks: gap-codex-appserver-sessions-missing-rollout-path task_write by cli:1597141
- tasks: gap-codex-appserver-sessions-missing-rollout-path task_write by cli:1549907
- tasks: 翻 gap-path-normalization-bypassed-in-query-sessions-filter done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-path-normalization-bypassed-in-query-sessions-filter
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter task_write by cli:1920981
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter task_write by cli:1920981
- tasks: 翻 gap-include-subagents-dropped-on-session-id-path done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-include-subagents-dropped-on-session-id-path
- tasks: gap-include-subagents-dropped-on-session-id-path task_write by cli:1910483
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter todo→ready（promotion-driver 机械晋升）
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter task_write by fix-worker
- tasks: gap-include-subagents-dropped-on-session-id-path todo→ready（promotion-driver 机械晋升）
- tasks: gap-include-subagents-dropped-on-session-id-path task_write by cli:1496346
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter task_write by cli:1304130
- tasks: gap-include-subagents-dropped-on-session-id-path task_write by cli:1303988
- tasks: gap-path-normalization-bypassed-in-query-sessions-filter task_write by cli:1282281
- tasks: gap-include-subagents-dropped-on-session-id-path task_write by cli:1278034
- tasks: 翻 gap-quay-test-output-undeclared-counts-absent done（driver 机械 fan-in）
- tasks: reset gap-quay-test-output-undeclared-counts-absent done→ready（fan-in 收敛「done 未落地」中间态）
- tasks: 翻 gap-quay-test-output-undeclared-counts-absent done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-quay-test-output-undeclared-counts-absent
- tasks: gap-quay-test-output-undeclared-counts-absent task_write by cli:919385
- tasks: gap-quay-test-output-undeclared-counts-absent task_write by cli:919385
- tasks: gap-quay-test-output-undeclared-counts-absent todo→ready（promotion-driver 机械晋升）
- tasks: gap-quay-test-output-undeclared-counts-absent task_write by cli:917043
- tasks: 翻 gap-claude-session-is-subagent-unset done（driver 机械 fan-in）
- tasks: reset gap-claude-session-is-subagent-unset done→ready（fan-in 收敛「done 未落地」中间态）
- tasks: 翻 gap-claude-session-is-subagent-unset done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-claude-session-is-subagent-unset
- tasks: gap-claude-session-is-subagent-unset task_write by cli:457891
- tasks: gap-claude-session-is-subagent-unset task_write by cli:457891
- Merge branch 'develop' into task/gap-claude-session-is-subagent-unset
- tasks: gap-claude-session-is-subagent-unset task_write by cli:430263
- tasks: gap-claude-session-is-subagent-unset task_write by cli:430263
- tasks: 翻 gap-claude-listsessions-misses-subagents done（driver 机械 fan-in）
- tasks: reset gap-claude-listsessions-misses-subagents done→ready（fan-in 收敛「done 未落地」中间态）
- Merge branch 'develop' into task/gap-claude-listsessions-misses-subagents
- Merge branch 'develop' into task/gap-claude-session-is-subagent-unset
- tasks: gap-claude-session-is-subagent-unset task_write by cli:3813433
- tasks: gap-claude-session-is-subagent-unset task_write by cli:3813433
- tasks: 翻 gap-claude-listsessions-misses-subagents done（driver 机械 fan-in）
- Merge branch 'develop' into task/gap-claude-listsessions-misses-subagents
- tasks: gap-claude-listsessions-misses-subagents task_write by cli:3384117
- tasks: 翻 DIR-083 done（driver 机械 fan-in）
- tasks: reset DIR-083 done→ready（fan-in 收敛「done 未落地」中间态）
- tasks: 翻 DIR-083 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-083
- tasks: DIR-083 task_write by cli:3363260
- tasks: DIR-083 task_write by cli:3363260
- tasks: gap-claude-session-is-subagent-unset todo→ready（promotion-driver 机械晋升）
- tasks: gap-claude-listsessions-misses-subagents todo→ready（promotion-driver 机械晋升）
- Merge branch 'develop' into task/DIR-083
- tasks: gap-claude-session-is-subagent-unset task_write by cli:3324873
- tasks: gap-claude-listsessions-misses-subagents task_write by cli:3324176
- tasks: 翻 DIR-082 done（driver 机械 fan-in）
- tasks: reset DIR-082 done→ready（fan-in 收敛「done 未落地」中间态）
- Merge branch 'develop' into task/DIR-082
- Merge branch 'develop' into task/DIR-083
- tasks: DIR-083 task_write by cli:2979458
- tasks: DIR-083 task_write by cli:2979458
- tasks: 翻 DIR-082 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-082
- tasks: DIR-082 bring provider task state (DoD annotation + evidence) onto task branch
- tasks: DIR-082 task_write by cli:2935593
- tasks: DIR-093 task_write by cli:2933600
- tasks: DIR-093 task_write by cli:2933549
- tasks: DIR-082 task_write by cli:2885626
- Merge branch 'develop' into task/DIR-082
- tasks: DIR-082 task_write by cli:2638391
- tasks: DIR-082 task_write by cli:2638391
- tasks: DIR-082 task_write by cli:2638391
- tasks: DIR-082 task_write by cli:2638391
- tasks: DIR-093 task_write by cli:2695811
- tasks: DIR-093 task_write by cli:2672572
- tasks: DIR-093 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-083 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-082 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-093 task_write by cli:2630283
- tasks: DIR-083 task_write by cli:2630233
- tasks: DIR-082 task_write by cli:2630181
- tasks: DIR-093 task_write by cli:2628837
- tasks: DIR-083 task_write by cli:2628794
- tasks: DIR-082 task_write by cli:2628749
- tasks: 翻 FIX-AC259-SMALLDEFECT done（driver 机械 fan-in）
- Merge branch 'develop' into task/FIX-AC259-SMALLDEFECT
- tasks: FIX-AC259-SMALLDEFECT task_write by cli:3444792
- tasks: FIX-AC259-SMALLDEFECT todo→ready（promotion-driver 机械晋升）
- Merge branch 'develop'
- tasks: FIX-AC259-SMALLDEFECT task_write by cli:3433467
- tasks: 翻 DIR-096 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-096
- tasks: 翻 DIR-098 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-098
- tasks: 翻 DIR-097 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-097
- tasks: 翻 DIR-099 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-099
- Merge branch 'main' into develop
- tasks: DIR-097 task_write by cli:823227
- tasks: DIR-097 task_write by cli:823227
- Merge branch 'develop' into task/DIR-097
- tasks: 翻 DIR-095 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-095
- Merge branch 'main' into develop
- Merge branch 'develop' into task/DIR-098
- tasks: DIR-099 task_write by cli:803941
- tasks: DIR-099 task_write by cli:803941
- tasks: DIR-099 task_write by cli:803941
- tasks: DIR-099 task_write by cli:803941
- tasks: DIR-099 task_write by cli:803941
- tasks: DIR-095 record AC ticks and Evidence on the task branch
- tasks: DIR-095 task_write by cli:794521
- tasks: DIR-096 AC/DoD tick from task_write (cli:784691)
- tasks: DIR-096 task_write by cli:784691
- tasks: 翻 DIR-084 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-084
- Merge branch 'develop'
- Merge branch 'develop' into task/DIR-084
- tasks: DIR-083 ready→needs-human（重试上限机械翻转）
- tasks: DIR-084 task_write by cli:744603
- tasks: DIR-084 task_write by cli:744603
- tasks: DIR-084 task_write by cli:744603
- tasks: DIR-083 task_write by cli:772546
- tasks: DIR-084 task_write by cli:744603
- tasks: DIR-083 task_write by cli:753920
- tasks: 翻 DIR-090 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-090
- tasks: DIR-090 task_write by cli:748321
- Merge branch 'develop' into task/DIR-090
- tasks: DIR-090 task_write by cli:739064
- Merge branch 'develop'
- tasks: DIR-082 ready→needs-human（重试上限机械翻转）
- tasks: DIR-082 task_write by cli:730802
- Merge commit '6299c084be7c537a8877b55fa9ce3cc32be63e08' into task/DIR-098
- tasks: 翻 DIR-089 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-098
- Merge branch 'develop' into task/DIR-089
- Merge branch 'develop'
- tasks: DIR-093 ready→needs-human（重试上限机械翻转）
- tasks: DIR-098 carry the ABI-recorded AC/DoD state onto the task branch
- tasks: DIR-098 task_write by cli:646176
- tasks: DIR-082 task_write by cli:681584
- tasks: DIR-083 task_write by cli:536734
- tasks: DIR-089 carry the task_write-authored AC ticks onto the task branch
- tasks: DIR-089 task_write by cli:531147
- tasks: DIR-093 task_write by cli:548073
- Merge branch 'develop' into task/DIR-089
- tasks: 翻 DIR-094 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-094
- Merge commit '74b9f786a1d02ea21be52ecce861253f9bf7cc4d' into task/DIR-097
- tasks: DIR-094 task_write by cli:380302
- Merge branch 'develop'
- Merge branch 'develop' into task/DIR-097
- Merge branch 'develop' into task/DIR-094
- tasks: DIR-082 task_write by cli:382926
- Merge branch 'develop' into task/DIR-085
- tasks: 翻 DIR-085 done（driver 机械 fan-in）
- tasks: DIR-097 task_write by cli:388950
- Merge branch 'develop' into task/DIR-090
- Merge branch 'develop' into task/DIR-097
- Merge branch 'develop' into task/DIR-085
- Merge branch 'develop' into task/DIR-090
- tasks: DIR-090 task_write by cli:451806
- tasks: DIR-085 task_write by cli:461285
- Merge branch 'develop' into task/DIR-085
- tasks: DIR-085 task_write by cli:390417
- Merge branch 'develop'
- tasks: DIR-085 task_write by cli:390417
- tasks: 翻 DIR-100 done（driver 机械 fan-in）
- Merge branch 'develop' into task/DIR-100
- Merge branch 'develop' into task/DIR-085
- tasks: DIR-100 task_write by cli:381618
- tasks: DIR-100 task_write by cli:381618
- Merge branch 'develop' into task/DIR-100
- tasks: DIR-090 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-090 task_write by cli:382215
- tasks: DIR-089 todo→ready（promotion-driver 机械晋升）
- Merge branch 'develop'
- tasks: DIR-100 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-099 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-098 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-097 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-096 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-095 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-094 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-093 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-085 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-084 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-083 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-082 todo→ready（promotion-driver 机械晋升）
- tasks: DIR-100 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-099 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-098 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-097 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-096 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-095 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-094 fix ## Touches to narrow paths + self-touch entry (promotion gate)
- tasks: DIR-093 fix DoD artifact length + self-touch entry (promotion gate)
- tasks: DIR-089 task_write by cli:305053
- tasks: 翻 FIX-MCP-SCANNER done（driver 机械 fan-in）
- Merge branch 'develop' into task/FIX-MCP-SCANNER
- tasks: FIX-MCP-SCANNER task_write by cli:276771
- tasks: DIR-085 task_write by cli:299743
- Merge branch 'develop' into task/FIX-MCP-SCANNER
- tasks: DIR-084 task_write by cli:292488
- tasks: FIX-MCP-SCANNER task_write by cli:276771
- tasks: DIR-084 task_write by cli:292488
- Merge branch 'develop' into task/FIX-MCP-SCANNER
- tasks: DIR-083 task_write by cli:287438
- tasks: DIR-082 task_write by cli:275675
- tasks: FIX-MCP-SCANNER todo→ready（promotion-driver 机械晋升）
- tasks: FIX-MCP-SCANNER task_write by cli:204779
- tasks: DIR-100 task_write by cli:204712
- tasks: DIR-099 task_write by cli:204664
- tasks: DIR-098 task_write by cli:204607
- tasks: DIR-097 task_write by cli:204544
- tasks: DIR-096 task_write by cli:204496
- tasks: DIR-095 task_write by cli:204439
- tasks: DIR-094 task_write by cli:204376
- tasks: DIR-093 task_write by cli:204328
- tasks: DIR-090 task_write by cli:204198
- tasks: DIR-089 task_write by cli:204132
- tasks: DIR-085 task_write by cli:204072
- tasks: DIR-084 task_write by cli:204016
- tasks: DIR-083 task_write by cli:203952
- tasks: DIR-082 task_write by cli:203904
- tasks: DIR-100 todo→needs-human（重试上限机械翻转）
- tasks: DIR-099 todo→needs-human（重试上限机械翻转）
- tasks: DIR-098 todo→needs-human（重试上限机械翻转）
- tasks: DIR-097 todo→needs-human（重试上限机械翻转）
- tasks: DIR-096 todo→needs-human（重试上限机械翻转）
- tasks: DIR-095 todo→needs-human（重试上限机械翻转）
- tasks: DIR-094 todo→needs-human（重试上限机械翻转）
- tasks: DIR-093 todo→needs-human（重试上限机械翻转）
- tasks: DIR-090 todo→needs-human（重试上限机械翻转）
- tasks: DIR-089 todo→needs-human（重试上限机械翻转）
- tasks: DIR-085 todo→needs-human（重试上限机械翻转）
- tasks: DIR-084 todo→needs-human（重试上限机械翻转）
- tasks: DIR-083 todo→needs-human（重试上限机械翻转）
- tasks: DIR-082 todo→needs-human（重试上限机械翻转）
- tasks: FIX-MCP-SCANNER ready→needs-human（重试上限机械翻转）
- tasks: FIX-MCP-SCANNER todo→ready（promotion-driver 机械晋升）
- tasks: FIX-MCP-SCANNER task_write by cli:182418

## [3.8.4] - 2026-08-21


### Changed

- fix test-bats skip guard so bats-less machines skip cleanly
- Tests: pin files backend in codex fixture helpers; skip .gocache in LDFLAGS guard
- Tests: pin files backend in codex-e2e.sh for hermetic corpus
- Maintenance: ignore quay loop runtime artifacts (.quay/runtime/, tasks/.quay-parse-cache.json)

### Other

- tasks: AC118-001/002/003 execute-to-done gate passed, flip to done
- ftsindex: EnsureDir propagates .gitignore write error
- errors: add ErrDuplicate sentinel for duplicate-resource conditions
- output: EstimateToolCallsSize empty-input guard for md/csv/default
- tasks: AC118-001/002/003 author→ready gate passed, flip to ready
- tasks: add AC118-001/002/003 as todo (AC118 third-party lifecycle verification)

## [3.8.3] - 2026-08-02


## [3.8.1] - 2026-07-31


## [3.8.0] - 2026-07-31


### Added

- make file_ref results self-describing and add server-side result shaping (DIR-080)
- harden Stage 2 preflight, session-file inspection, and query diagnostics (DIR-079)

### Changed

- Documentation: board-unblocking wave 1 — promote DIR-086/088/091/092/101 to ready
- Documentation: DIR-087 gate-format normalization (DoD floor + checked AC checkboxes)
- Documentation: author+promote DIR-087 to ready (board-unblocking pilot)
- Maintenance: iters 19-20 idle + self-validation routine report (loop state)
- Documentation: mark DIR-080 done (iter 18 lifecycle record)
- Maintenance: iter 18 landed — gate events + loop state (DIR-080 done)
- Documentation: file DIR-100/101 from history-mining routine (iter 18); DIR-079/081 done, DIR-080 Touches
- Maintenance: iter 17 landed — gate events + loop state (DIR-079, DIR-081 done)
- Maintenance: record DIR-081 acceptance gate pass
- Documentation: supersede ADR-001/003 with provider-neutral MCP-only architecture (DIR-081)
- Maintenance: declare Touches + scope.owner_repo for DIR-079, DIR-081 (loop iter 17 prep)
- Documentation: file DIR-082..DIR-099 iteration-speed and meta-cc dogfooding tasks

### Fixed

- increase concurrency from 1 to 4 for improved task dispatching

## [3.7.4] - 2026-07-30


### Changed

- Tests: cover hybrid response adapter
- Tests: exercise query and response boundaries
- Documentation: define query consumption contract
- Documentation: document stats_only injection-bypass contract on Analyzers
- Tests: skip .meta-cc runtime data dir in dead-path LDFLAGS guard

## [3.7.3] - 2026-07-30


### Changed

- Maintenance: finalize DIR-023 gate event

### Fixed

- validate tool args before special-tool dispatch (DIR-023 reopen)

## [3.7.2] - 2026-07-30


### Fixed

- replace raw bufio.NewScanner with parser.ReadLineBounded

## [3.7.1] - 2026-07-30


## [3.7.0] - 2026-07-30


### Added

- build-feasibility early screen for workspace dod gate chain (DIR-015)
- default provider to active host via META_CC_HOST
- type remaining rollout event families
- ADR-007 DataSource provenance convention and enforcement
- wire canonical indexed content queries

### Changed

- Maintenance: fix formatting in consistency test
- Maintenance: finalize task states and gate events for release
- Maintenance: update task states, gate events, and dev version placeholders
- Refactoring: share null-result detection (DIR-020)
- Documentation: register ADR-001..007 with quay-native ADR store (DIR-009)
- Documentation: reconcile Codex storage, upgrade, and host-default documentation (DIR-076)
- Tests: add documentation contract drift gate
- Documentation: refresh documentation map and implementation-status navigation
- Documentation: migrate current guides off removed MCP query tools
- Documentation: sync README and feature overview with v3.6 tool surface
- Tests: enforce schema parameter wiring
- Documentation: add remaining Codex integration follow-ups
- Maintenance: record DIR-027 through DIR-065 outcomes

### Fixed

- exclude output_mode from analysis tool schemas (DIR-023)
- track unfixed error occurrences with one-to-one fix matching (DIR-019)
- log ScanSourceDir failure at WARN, surface in Warnings (DIR-022)
- apply time ranges to all query paths (DIR-021)
- surface skipped-session-file warnings in MCP responses (DIR-018)
- re-sync stale workflow copies from quay canonical; add ADR-008 (DIR-017)
- codex plugin cache refresh with post-install verification
- preserve token provenance and reasoning-token semantics
- scope analysis tool parameters
- surface lifecycle-only provider records
- harden storage discovery fallback

## [3.6.0] - 2026-07-29


### Added

- honor contains filter across all query_session_content roles
- implement real TSV output_format, scope it to pipeline-routed tools
- wire stats_only into analyze_bugs/errors/quality_scan/work_patterns/tech_debt
- wire query_sessions to bounded ListSessionsPage fetch
- add history completeness, compaction, lineage, pagination
- add incremental local FTS5 index over conversation history
- add query_sessions and precise session_id/filter selectors
- add app-server history backend with offline fallback
- add canonical Thread->Turn->Item model

### Changed

- wire test-coverage-check into make push, reconcile threshold to 80%
- harden make stage for live-process safety, add Codex user-scope registration
- harden Makefile PATH against missing /usr/local/go/bin infra failure
- Documentation: add Codex history query roadmap

### Fixed

- accumulate per-turn token usage across token_count events
- derive appendUnknown turn timestamp from event, not query time
- make extractTime return zero for non-numeric/zero timestamps
- guard item.tool_result against nil turn to prevent parser panic
- overflow-safe pagination + dispatch-level panic recovery
- replace degenerate quality_scan dimensions with distinct measures
- make ExtractToolCalls emit in deterministic entry order
- copy Codex plugin files in validate-artifacts Phase-4
- count tech-debt markers in comment context only; add provenance
- match Claude Code's "Exit code N" format; add command_timeout label
- derive release-pipeline LDFLAGS from the Makefile source of truth
- set lineage_truncated flag when ancestor traversal hits depth limit
- retain rollout turns whose only content is a lifecycle signal
- point LDFLAGS commit/build-time injection at a real package, log at startup
- scope jq_filter/stats_first/offset/page_size off the 6 analysis-service tools
- apply regexp.QuoteMeta to contains before EscapeJQ; reconcile stale DIR-005/006/007 records
- correlate tool_use with its own tool_result, not the trigger turn's
- wire status filter into query_session_signals tool_stats
- wire jq_filter into BuildResponse as a real post-filter
- FetchSessionsBounded preserves partial progress on mid-pagination failure
- replace raw bufio.Scanner in appserver client.go readLoop
- make context_turns provider-neutral, close silent Codex false negative
- crystallize FromSessionIDScoped to close recurring cross-project session leak
- dedupe assistant/user text across event_msg and response_item
- bump golangci-lint-action to v9 (v6 hard-refuses golangci-lint v2)

### Other

- task: fix Codex context-turn query parity

## [3.5.1] - 2026-07-27


## [3.5.0] - 2026-07-27


### Added

- establish one release version and MCP capability source of truth
- make session discovery and metadata provider-aware for Codex
- test and document the current Codex plugin installation path
- Implement enhancements and bug fixes across multiple tasks
- DIR-004 implementation (via quay loop)
- DIR-001 implementation (via quay loop)
- DIR-003 implementation (via quay loop)

### Changed

- gofmt internal/filter/pagination_test.go and internal/types/toolcall_test.go
- Maintenance: mark DIR-024/025/026 done, record gate events
- Maintenance: Remove compiled Python cache files from experiments
- Documentation: add Codex observation development tasks

### Fixed

- replace raw bufio.Scanner with bufio.Reader in ScanSourceDir
- unblock make commit gate — tool description length and pagination offset metadata
- normalize ToolCall.Status from IsError when absent in JSONL
- forward include_subagents for role=assistant and fix file_count for session scope

### Other

- merge: DIR-002 — quay loop build (done ✓, +200/-1)
- merge: DIR-004 — quay loop build + audit (needs-human: small fixes pending)
- merge: DIR-003 — quay loop build + audit (needs-human: small fixes pending)
- quay: install workflows, agents, gate-scripts; loop.md; DIR-001..004
- Merge branch 'task/TASK-23'

## [3.4.0] - 2026-07-15


### Added

- add exclude_compact_summaries parameter to query_session_content (TASK-22)
- skip isCompactSummary entries in ExpandContextTurns (TASK-21)
- add exclude_compact_summaries parameter to filter out compact summary messages by default
- add task actions for dispatching to worker and author in config.yml feat: update task-17 status and add pipeline_id and phase feat: update task-20 status, add pipeline_id, phase, and enhance description feat: update task-21 status and add pipeline_id and phase feat: update task-22 status and add pipeline_id and phase fix: change task-5 status to 'Done' chore: add .manda/hub.addr to .gitignore feat: create initial .manda/config.yml with profiles and adapters
- add tool_use preview support to content_summary mode (TASK-20)
- add tool_name filter to query_session_content for tool_use blocks (TASK-19)
- Consolidate MCP query tools and update skills packaging
- add tool_name filter to query_session_content for tool_use blocks

### Changed

- Maintenance: mark TASK-21 and TASK-22 as done in epicd
- Refactoring: migrate parser.SessionEntry/ToolCall to types.* in all test files (Phase 86)

### Other

- merge: add exclude_compact_summaries parameter (TASK-22)
- merge: skip isCompactSummary entries in ExpandContextTurns (TASK-21)
- merge: add tool_use preview support to content_summary mode (TASK-20)
- merge: 修复 query_summaries null 及 get_timeline 截断 (TASK-18)

## [3.3.14] - 2026-06-25


### Changed

- Maintenance: gitignore .monitor-task-id runtime file
- Maintenance: update README MCP tool count and mark TASK-13 done

### Other

- merge: D: 在 MCP 工具 description 字段嵌入使用指引 (TASK-13)

## [3.3.13] - 2026-06-24


### Added

- add data_source field to all six MCP analysis result structs

### Changed

- Maintenance: bump plugin version to 3.3.13
- Maintenance: gitignore loop-backlog runtime files
- Maintenance: add backlog tasks for TASK-14, TASK-15, TASK-16, TASK-17
- Documentation: add Layer 2.5 oracle fixture suite for MCP tool behavioral testing

### Other

- merge: MCP 分析类工具输出加入 data_source 字段区分实测 vs 估算 (TASK-16)
- merge: 建立 MCP 工具 Layer 2.5 oracle fixture 集合 (TASK-15)
- merge: 引入 GCL 前提台账标注格式到 meta-cc 工作流 (TASK-14)

## [3.3.12] - 2026-06-23


### Added

- embed usage guidelines in MCP tool descriptions for time filtering and field paths

### Fixed

- query_session_content(role=tool) includes timestamp/sessionId/turn from outer JSONL record

### Other

- merge: B-1 query_session_content(role=tool) includes outer context fields (TASK-11)
- merge: B-2 jq transform all-null warning (TASK-12)

## [3.3.11] - 2026-06-23


## [3.3.10] - 2026-06-23


## [3.3.9] - 2026-06-23


## [3.3.8] - 2026-06-23


## [3.3.7] - 2026-06-23


## [3.3.6] - 2026-06-23


## [3.3.5] - 2026-06-23


## [3.3.4] - 2026-06-23


### Changed

- Documentation: add CHANGELOG entry for v3.3.4

## [3.3.4] - 2026-06-23


## [3.3.3] - 2026-06-23


### Changed

- Documentation: add CHANGELOG entry for v3.3.3
- Documentation: add TASK-10 backlog task file

### Fixed

- handle null directory in mcp-e2e-simple.sh when no sessions found
- sync plugin-src marketplace.json version to 3.3.2 (pre-existing mismatch)

### Other

- merge: Unify version source-of-truth: release.sh delegates to bump-plugin-version.sh, install-user reads version from plugin.json at runtime (TASK-10)

## [3.3.3] - 2026-06-23


### Fixed

- handle null directory in mcp-e2e-simple.sh when no sessions found
- sync plugin-src marketplace.json version to 3.3.2 (pre-existing mismatch)

### Other

- merge: Unify version source-of-truth: release.sh delegates to bump-plugin-version.sh, install-user reads version from plugin.json at runtime (TASK-10)

## [3.3.2] - 2026-06-23


### Changed

- Maintenance: remove project-local basic-daemon scripts (now bundled in BAIME plugin)
- Maintenance: remove leaked agent summary, add .agent-summary-* to gitignore

### Other

- merge: Fix install-user marketplace.json source path (TASK-9)

## [3.3.1] - 2026-06-23


## [3.3.0] - 2026-06-23


### Added

- TASK-7 consolidate 10 query_* tools into 3 semantic tools

### Fixed

- remove orphaned handleQuerySummaries after TASK-7 tool consolidation
- update codex E2E tests to use consolidated query_* tool names (TASK-7)

### Other

- merge: consolidate query_* MCP tools 10→3 (TASK-7)
- merge: register prompt-library skills in plugin.json (TASK-8)

## [3.2.0] - 2026-06-23


### Changed

- Maintenance: prepare v3.2.0 release — plugin bump, backlog setup, loop-backlog daemon

### Fixed

- remove unused functions and dead imports from locator/args.go
- query_edit_sequences returns immediately with empty result when no session files (TASK-4)
- auto-resolve relative paths and populate CoAccessedDoc.DocRole for non-queried docs

### Other

- merge: Fix query_edit_sequences hang when no session files found (TASK-4)
- merge: Fix query_edit_sequences: auto-resolve relative paths and populate CoAccessedDoc.DocRole (TASK-2)
- merge: Documentation Session Signals: File Type Classification and Co-Access Pairs (TASK-1)

## [3.1.5] - 2026-06-20


### Fixed

- query_summaries(stats_only=true) returns diagnostic when no summaries exist

## [3.1.4] - 2026-06-20


### Fixed

- migrate golangci-lint config to v2 format

## [3.1.3] - 2026-06-20

### Fixed

- `get_timeline`: implement `stats_only` parameter to return aggregate statistics
  (total entries, time range, event type counts) instead of the full event list —
  fixes 740K context overflow on large projects
- `get_timeline`: add `truncated`/`total_events` fields to result when limit cuts
  the output; auto-cap project scope at 500 events when entries exceed 2000
- `query_summaries`: return structured diagnostic object instead of silent
  `data: null` when no summary records exist, with `reason` and `hint` fields
  redirecting to appropriate tools

## [3.1.2] - 2026-06-18


### Fixed

- preserve owner and metadata when generating marketplace.json in install-user

## [Unreleased]

### Changed

- CI: fix golangci-lint v1.64 configuration validation, remove stale unused code,
  and use the streaming JSONL reader for Codex rollout and project matching reads.

## [3.0.7] - 2026-06-10


### Added

- split artifacts — add skills-only package and bare MCP binary
- add plan for final cmd/mcp-server package split
- Phase 67+68 - migrate query_executor, stage2, filters to streaming reader
- Phase 69 - migrate handlers and file inspector to streaming reader
- Phase 66 - add StreamingReader with image filtering

### Changed

- Maintenance: bump plugin version to 3.0.6
- Refactoring: Phase 86 - complete parser→types migration for production files
- Refactoring: Phase 85 - replace ExecuteSpecialTool switch with handler registry
- Refactoring: Phase 84 - remove injected function types from pipeline
- Refactoring: Phase 83 - fix interfaces to use types instead of parser
- Refactoring: Phase 82 - split workflow.go god file into sequences, churn, idle
- Refactoring: Phase 81 - deduplicate ParseTimestamp and getActionType
- Documentation: architectural improvement plan phases 81-86
- Refactoring: Phase 80 - extract turnindex, sequences, assistant sub-packages
- Tests: Phase 79 - fix permanently skipped tests
- Refactoring: Phase 78 - delete dead code in internal/query/jq/
- Documentation: add proposal and plan for phases 78-80
- Maintenance: bump plugin version to 3.0.5
- Refactoring: Phase 76-77 - remove duplicate QueryExecutor/JQRunner wrappers
- Documentation: add proposal and plan
- Refactoring: Phase 74-75 - extract executor and query helpers to internal packages
- Refactoring: Phase 70 - rename MaxScannerLineBytes, add lint guard

## [3.0.7] - 2026-06-10


### Added

- split artifacts — add skills-only package and bare MCP binary
- add plan for final cmd/mcp-server package split
- Phase 67+68 - migrate query_executor, stage2, filters to streaming reader
- Phase 69 - migrate handlers and file inspector to streaming reader
- Phase 66 - add StreamingReader with image filtering

### Changed

- Maintenance: bump plugin version to 3.0.6
- Refactoring: Phase 86 - complete parser→types migration for production files
- Refactoring: Phase 85 - replace ExecuteSpecialTool switch with handler registry
- Refactoring: Phase 84 - remove injected function types from pipeline
- Refactoring: Phase 83 - fix interfaces to use types instead of parser
- Refactoring: Phase 82 - split workflow.go god file into sequences, churn, idle
- Refactoring: Phase 81 - deduplicate ParseTimestamp and getActionType
- Documentation: architectural improvement plan phases 81-86
- Refactoring: Phase 80 - extract turnindex, sequences, assistant sub-packages
- Tests: Phase 79 - fix permanently skipped tests
- Refactoring: Phase 78 - delete dead code in internal/query/jq/
- Documentation: add proposal and plan for phases 78-80
- Maintenance: bump plugin version to 3.0.5
- Refactoring: Phase 76-77 - remove duplicate QueryExecutor/JQRunner wrappers
- Documentation: add proposal and plan
- Refactoring: Phase 74-75 - extract executor and query helpers to internal packages
- Refactoring: Phase 70 - rename MaxScannerLineBytes, add lint guard

## [3.0.4] - 2026-03-11


### Changed

- Maintenance: bump version to 3.0.4

## [3.0.3] - 2026-03-11


### Changed

- Maintenance: bump version to 3.0.3
- Maintenance: ignore CHANGELOG.md.bak

## [3.0.2] - 2026-03-11


### Changed

- Refactoring: add internal/query/jq subpackage (Phase 64 reference impl)
- Refactoring: implement architecture hygiene phase 2 (Phases 60-64)
- Refactoring: migrate pkg/output and pkg/pipeline to internal/ (Stage 62.1)
- Documentation: add proposal and plan for architecture hygiene phase 2 (Phases 60-64)
- Documentation: mark Phase 58-59 as completed
- Refactoring: remove unused cfg from analysis.Service; add AnalysisService interface (Stages 59.1-59.2)
- Refactoring: extract file_inspector to internal/query/files subpackage (Stage 58.3)
- Refactoring: rename experiments/ to _experiments/ to exclude from module graph (Stage 58.2)

## [3.0.0] - 2026-03-09

### Breaking Changes

- Removed `/meta` command and dynamic capability loading system
- Removed 18 skills → migrated to [yaleh/baime](https://github.com/yaleh/baime)
- Removed 7 agents → migrated to [yaleh/baime](https://github.com/yaleh/baime)
- `list_capabilities` and `get_capability` MCP tools removed
- Plugin now ships 3 commands (prompt-find, prompt-list, prompt-show) instead of 4

### Added

- `analyze_errors` MCP tool: aggregate tool errors by name and type
- `quality_scan` MCP tool: compute error/retry/diversity/completion dimensions
- `get_work_patterns` MCP tool: tool frequency, hourly activity, context switches
- `get_timeline` MCP tool: chronological session events as JSON
- `analyze_bugs` MCP tool: detect error-fix pairs and recurring patterns
- `get_tech_debt` MCP tool: detect TODO/FIXME markers and unresolved errors

## [2.3.5] - 2025-10-31


### Changed

- Maintenance: bump version to 2.3.5

## [2.3.0] - 2025-10-29

### Added

- **Phase 28: Prompt Learning System** - Progressive prompt optimization with reusable library
  - Add `/prompt-find` slash command - Fast keyword-based prompt search
  - Add `/prompt-list` slash command - Browse prompts with filtering and sorting
  - Add `/prompt-show` slash command - View full prompt details
  - Add prompt library integration in `/meta` command for automated recommendations
  - Add project-local prompt storage in `.meta-cc/prompts/library/`
  - Add comprehensive prompt learning guide (docs/guides/prompt-learning-system.md)

- **Subagent Prompt Construction Skill** - BAIME-validated methodology for compact subagent prompts
  - Add complete skill package with templates, patterns, and integration guides
  - Add phase-planner-executor example (92 lines, V_instance=0.895)
  - Add symbolic language reference and integration patterns
  - Add validation scripts and metrics automation
  - Validated with V_meta=0.709, 95% transferability

- **Knowledge Extractor v3.0** - Meta-objective aware skill extraction
  - Upgrade knowledge-extractor agent with meta-objective compliance
  - Add compactness enforcement (λ-contract skills, compact examples)
  - Add quality validation with dual-layer value functions
  - Add comprehensive upgrade analysis documentation

### Changed

- Update meta-prompt capability with prompt library search integration
- Update CLAUDE.md with prompt learning FAQ and slash command reference
- Mark Phase 28 as complete in implementation plan

### Documentation

- Add prompt learning system guide with usage patterns
- Add subagent-prompt-construction skill documentation
- Add knowledge-extractor v3.0 upgrade analysis
- Add subagent usage patterns analysis

## [2.2.0] - 2025-10-27

### Added

- **Capability Type Parameter System** - Support for multiple capability types
  - Add `type` parameter to `list_capabilities` MCP tool (commands/prompts)
  - Add `type` parameter to `get_capability` MCP tool (commands/prompts)
  - Add smart path parsing for backward compatibility ("prompts/name" → type="prompts", name="name")
  - Add comprehensive E2E tests (6 test cases)
  - Default type is "commands" for backward compatibility

### Changed

- Update `META_CC_CAPABILITY_SOURCES` to point to parent directory (capabilities/) instead of subdirectory (capabilities/commands/)
- Update all capability loader functions to accept `CapabilityType` parameter
- Update `.claude/commands/meta-prompt.md` to use explicit type parameter syntax
- Update MCP documentation with capability type parameter examples

### Documentation

- Add capability type parameter documentation to MCP guide
- Add directory structure explanation (commands/ vs prompts/ subdirectories)
- Add smart path parsing examples for backward compatibility

## [2.1.1] - 2025-10-27


### Changed

- Tests: add E2E tests for JSONL output format fix

### Fixed

- correct JSONL output format for MCP query tools

## [2.1.0] - 2025-10-27

### Added

- **Two-Stage Query Architecture (Phase 27)** - 100-600x performance improvement
  - Add `get_session_directory` tool - List session files with metadata
  - Add `inspect_session_files` tool - Examine file contents and samples
  - Add `execute_stage2_query` tool - Execute queries on selected files
  - Add comprehensive documentation:
    - docs/guides/two-stage-query-guide.md (16KB architecture guide)
    - docs/examples/two-stage-query-examples.md (19KB with 7 examples)
  - Update MCP guide with Phase 27 tools section (+187 lines)

### Changed

- Update tool count from 20 to 16 MCP tools (query consolidation)
- Update README.md to reflect v2.1 two-stage query architecture
- Mark Phase 27 as complete in implementation plan (📋 → ✅)

### Removed

- **Breaking Changes (v2.1.0)**:
  - Remove `query` tool - Use two-stage workflow instead
  - Remove `query_raw` tool - Use `execute_stage2_query` with jq expressions
  - Migration: Use two-stage workflow or convenience tools for simple queries

### Performance

- Stage 1 tools: 8-12ms (directory listing and inspection)
- Stage 2 queries: 19ms average (vs 2-5 seconds for legacy query)
- Overall speedup: 100-600x faster than legacy single-stage queries

### Documentation

- Complete two-stage query architecture documentation
- 7 practical examples with step-by-step workflows
- Performance comparisons and migration guide
- Updated all tool counts and references across documentation

See docs/guides/two-stage-query-guide.md for complete documentation.

## [2.0.3] - 2025-10-26


### Changed

- Maintenance: bump version to 2.0.3

## [2.0.1] - 2025-10-25


### Changed

- Documentation: update CHANGELOG for v2.0.1 with CI-derived local checks

## [2.0.1] - 2025-10-25


### Added

- Add CI-derived local quality checks to Makefile for faster feedback:
  - check-test-quality: Detect hardcoded project hashes and os.UserHomeDir() usage
  - check-formatting: Verify Go code formatting
  - fix-formatting: Auto-fix formatting issues
  - check-plugin-sync: Verify plugin file synchronization
  - check-mod-tidy: Verify go.mod/go.sum are tidy
  - test-bats: Run Bats pipeline tests locally
  - check-release-ready: Verify CHANGELOG and release readiness
  - test-all-local: Run all tests including Bats
  - pre-commit-full: Full pre-commit validation
- Add error-handling quality check to pre-commit hooks
- integrate .githooks/pre-commit into pre-commit framework

### Changed

- Refactoring: remove obsolete .githooks/ directory
- Refactoring: migrate hook scripts from .githooks/ to scripts/hooks/
- Maintenance: apply pre-commit auto-fixes

### Fixed

- complete integration test migration to writeSessionFixture
- migrate integration tests to use writeSessionFixture helper
- resolve symlinks in TestMain for cross-platform test consistency
- use META_CC_PROJECTS_ROOT env var instead of UserHomeDir in tests
- resolve Windows UserHomeDir short paths in all pipeline tests
- resolve Windows short path issue in setupTestProject helper
- add symlink resolution to cmd/pipeline_test.go setupTestProject
- add symlink resolution to pkg/pipeline test helper
- add symlink resolution directly to pathToHash function
- add symlink resolution to cmd/fixtures_helpers_test.go

## [0.33.0] - 2025-10-20


### Changed

- Refactoring: remove environment variable detection for session location (#4)
- Documentation: add Chinese BAIME intro page with English translations
- Documentation: add BAIME introductory tutorial page with overview and stats

### Fixed

- update script for consolidated plugin structure
- restore version field in golangci config
- remove obsolete plugin.json verification step

## [0.30.2] - 2025-10-19


## [0.30.1] - 2025-10-19


## [0.30.0] - 2025-10-19


### Changed

- Maintenance: release v0.30.0
- Maintenance: remove marketplace.json backup file

### Fixed

- update smoke tests for separate meta-cc-skills plugin

## [0.30.0] - 2025-10-19


### Changed

- Maintenance: remove marketplace.json backup file

## [Unreleased]

## [2.0.0] - 2025-10-25

### Added

- **jq-based Query Interface** (Phase 25): Complete refactoring with native jq integration
  - **QueryExecutor**: Streaming jq execution with file processing pipeline
  - **15 MCP Tools**: Unified 3-layer architecture
    - **Core Tools** (2): `query`, `query_raw` - Unified interface with jq filtering
    - **Convenience Tools** (10): `query_tool_errors`, `query_token_usage`, `query_conversation_flow`, `query_user_messages`, `query_tools`, `query_file_snapshots`, `query_timestamps`, `query_summaries`, `query_tool_blocks`, `query_system_errors`
    - **Utility Tools** (3): `cleanup_temp_files`, `list_capabilities`, `get_capability`
  - **Hybrid Output Mode**: Auto-switches between inline (<8KB) and file_ref (≥8KB)
  - **No Limits by Default**: Returns all results, relies on hybrid mode
  - **Standard Parameters**: Consistent interface across all tools (scope, jq_filter, stats_only, etc.)
  - See [MCP Query Tools Reference](docs/guides/mcp-query-tools.md)

- **Comprehensive Documentation**:
  - [MCP Query Tools Reference](docs/guides/mcp-query-tools.md) - Complete tool documentation (20 tools)
  - [MCP Query Cookbook](docs/examples/mcp-query-cookbook.md) - 25+ practical examples
  - [MCP v2.0 Migration Guide](docs/guides/mcp-v2-migration.md) - Upgrade from v1.x
  - [Unified Query API Guide](docs/guides/unified-query-api.md) - Query architecture
  - [Frequent JSONL Queries](docs/examples/frequent-jsonl-queries.md) - Updated with MCP tool mappings

- **Performance Benchmarks**:
  - QueryExecutor benchmarks for streaming execution
  - Expression compilation benchmarks
  - Memory usage profiling for different result sizes
  - Hybrid output mode benchmarks (inline vs file_ref)

- **Schema Standardization**: All output fields now use consistent snake_case
  - Matches JSONL source format 100%
  - ToolCall struct updated: `ToolName` → `tool_name`, `SessionID` → `session_id`, etc.
  - Complete field mapping documented in migration guide

### Changed

- **MCP Architecture**: Consolidated 16+ specialized tools into 20 tools with unified interface
  - Core `query` tool replaces 6 removed tools (query_context, query_tools_advanced, etc.)
  - 8 new convenience tools for common queries
  - 7 legacy tools remain for backward compatibility
- **Query Interface**: jq-based filtering replaces custom filter parameters
  - Maximum flexibility with native jq expressions
  - Composable queries with jq_filter and jq_transform
  - Standard parameters across all tools
- **Output Mode**: Hybrid output mode replaces fixed-size pagination
  - Automatic inline vs file_ref decision based on result size
  - Default threshold: 8KB (configurable via inline_threshold_bytes or META_CC_INLINE_THRESHOLD)
  - No need for explicit limit parameters
- **Documentation**: Updated all guides to reference v2.0 query interface

### Removed

- **5 Legacy MCP Tools**: Removed to simplify architecture and eliminate backward compatibility code
  - `query_tool_sequences` - Use `query` with jq filtering for tool sequences
  - `query_file_access` - Use `query_file_snapshots` or `query` with jq filtering
  - `get_session_stats` - Use `query_token_usage` with stats_only=true
  - `query_project_state` - Use `query` with custom jq expressions
  - `query_successful_prompts` - Use `query` with jq filtering for quality analysis
- **Backward Compatibility Code**: All adapter and compatibility layer code removed
  - OutputModeLegacy mode removed
  - Legacy parameter mapping removed
  - FilterMessages and FilterMessagesSummary functions removed

### Breaking Changes

- **Tool Removal**: 5 legacy tools removed (see Removed section)
  - Use `query` with jq filtering as replacement for removed tools
  - Use convenience tools for common patterns
  - Use `query_raw` for maximum flexibility
- **Field Names**: All output fields changed from PascalCase/camelCase to snake_case
  - Old: `{"ToolName": "Read", "SessionID": "abc"}`
  - New: `{"tool_name": "Read", "session_id": "abc"}`
- **Double JQ Application Bug Fixed**: All Phase 25 tools (12 tools) now correctly apply jq filters only once
  - Previously: Convenience tools applied jq twice, causing "expected an object but got: array" errors
  - Now: Executor recognizes Phase 25 tools and skips redundant jq application
- **Migration Required**: See [MCP v2.0 Migration Guide](docs/guides/mcp-v2-migration.md) for detailed instructions

### Migration

- **Upgrade Path**:
  1. Review [MCP v2.0 Migration Guide](docs/guides/mcp-v2-migration.md) for tool migration table
  2. Replace removed tools with `query` + jq filtering
  3. Use convenience tools for common patterns
  4. Test with hybrid output mode (no explicit limits needed)
  5. Optionally migrate legacy tools to new unified interface
- **Backward Compatibility**: 7 legacy tools remain functional during transition
- **Tool Migration Examples**: 25+ examples in [MCP Query Cookbook](docs/examples/mcp-query-cookbook.md)
- **Tool mapping table**: Direct equivalents for all 16 tools
- See [docs/guides/migration-to-unified-query.md](docs/guides/migration-to-unified-query.md)

### Performance

- **No degradation**: Unified query uses same optimized extraction logic
- **Potential improvements**: Avoids duplicate parsing for combined queries
- **Hybrid output mode**: Automatic handling of large results (inline ≤8KB, file_ref >8KB)

### Documentation

- 3 new comprehensive guides (~500 lines total)
- 10+ practical query examples in cookbook
- Updated all existing documentation to reference unified query
- Complete API reference with all parameters documented

---

## [0.33.0] - 2025-10-20

### Added
- **Skills Distribution** - 15 validated methodologies now packaged with plugin
  - Testing Strategy (3.1x speedup, 89% transferable)
  - CI/CD Optimization (2.5-3.5x speedup)
  - Error Recovery (95.4% error coverage)
  - Dependency Health (6x speedup)
  - Knowledge Transfer (3-8x ramp-up reduction)
  - Technical Debt Management (4.5x speedup)
  - Code Refactoring (28% complexity reduction)
  - Cross-Cutting Concerns (60-75% faster diagnosis)
  - Observability Instrumentation (23-46x speedup)
  - API Design (82.5% transferable)
  - Methodology Bootstrapping (10-50x speedup)
  - Agent Prompt Evolution (5x performance gap detection)
  - Baseline Quality Assessment (40-50% iteration reduction)
  - Rapid Convergence (40-60% time reduction)
  - Retrospective Validation (40-60% time reduction)
- **Agent Manifest Updates** - All 5 agents now declared in plugin.json
  - iteration-executor
  - iteration-prompt-designer
  - knowledge-extractor
  - project-planner (existing)
  - stage-executor (existing)

### Changed
- **Build Pipeline** - Updated to include skills directory in releases
  - scripts/sync-plugin-files.sh: Copy skills to dist/
  - Makefile: Support skills in sync-plugin-files target
  - .github/workflows/release.yml: Package skills in releases
- **Installation** - Enhanced to deploy skills to ~/.claude/skills/
- **Package Size** - Increased by ~1.5MB (10-11MB → 12MB, ~15% increase)

### Improved
- **User Experience** - Zero-friction access to validated methodologies
- **Documentation** - Added comprehensive skills overview to README.md
- **Testing** - Added 4 new smoke tests for skills and agents verification

## [0.26.8] - 2025-10-12

### Changed
- **Documentation Simplification**
  - README.md drastically simplified from 1909 lines → 275 lines (85% reduction)
  - New users can now understand the project in < 2 minutes (vs ~15 min before)
  - Better navigation with clear 3-tier documentation hierarchy

### Added
- **New Reference Documentation**
  - `docs/cli-reference.md` (506 lines) - Complete CLI command reference
  - `docs/jsonl-reference.md` (524 lines) - JSONL output format and jq patterns
  - `docs/features.md` (699 lines) - Advanced features overview

### Improved
- **Documentation Structure**
  - README: Quick start and overview (public-facing)
  - Reference docs: Complete technical documentation
  - CLAUDE.md: Development entry point (internal)
- **User Experience**
  - Advanced users find detailed docs easily via clear navigation
  - Developers have clear separation from public documentation
  - Comprehensive documentation index for all user types

## [0.26.7] - 2025-10-12

### Fixed
- **Version Synchronization**
  - Aligned plugin.json and marketplace.json versions with git tags
  - Improved release process to prevent version drift

## [0.26.6] - 2025-10-12

### Fixed
- **MCP Server Capability Loading**
  - Fixed "unknown source type: package" error when using package-based capability sources
  - Implemented `readPackageCapability` function with proper cache validation and fallback
  - Package sources now correctly download, extract, and cache `.tar.gz` capability packages
- **Session-Only Mode**
  - Fixed inverted condition in session locator that prevented environment variable detection
  - `--session-only` flag now correctly checks `CC_SESSION_ID` and `CC_PROJECT_HASH` environment variables
  - MCP tools with `scope: "session"` parameter now work correctly
- **Test Suite**
  - Updated `TestParseStatsCommand_JSON` and `TestParseStatsCommand_Markdown` to use `--session-only` flag
  - Tests now correctly reflect environment variable detection requirements

### Technical Details
- **Root Cause**: Session locator had inverted logic (`!opts.SessionOnly` instead of `opts.SessionOnly`)
- **Impact**: MCP commands with `scope: "session"` failed to locate session files
- **Files Changed**:
  - `cmd/mcp-server/capabilities.go` - Added package source handling
  - `internal/locator/locator.go:25` - Fixed session-only condition
  - `cmd/parse_test.go` - Updated tests for correct behavior

### Documentation
- Enhanced troubleshooting guide with MCP server issues section
- Added environment variables troubleshooting with design rationale
- Documented upgrade path from older versions

## [0.24.0] - 2025-10-11

### Fixed
- **Technical Debt Resolution**
  - Clean up test validation debt by removing false-positive bug references
  - Update Go dependencies to resolve infrastructure debt (5 packages updated)
  - Verify JSONL output format for query errors with improved test coverage

### Changed
- **Internal Improvements**
  - Enhanced MCP server builder reliability
  - Improved JSON output format validation
  - Refactored test assertions for better clarity

### Security
- Updated dependencies to latest stable versions for improved security

## [0.20.0] - 2025-10-10

### Added
- **Phase 21: Self-Hosted Marketplace**
  - Stage 21.1: Plugin marketplace configuration (.claude-plugin/marketplace.json)
  - Stage 21.2: Marketing documentation (docs/marketplace-listing.md)
  - Stage 21.3: Visual demonstration structure (docs/screenshots/)
  - Stage 21.4: Marketplace validation and testing
- Plugin marketplace configuration:
  - `.claude-plugin/marketplace.json` with rich metadata and component inventory
  - Comprehensive plugin description with feature highlights
  - GitHub Release asset references for all platforms
  - Installation command documentation (/plugin install yaleh/meta-cc)

## [Unreleased]

### Added

#### Phase 22: Unified Meta Command & Multi-Source Capability Discovery

**Phase 22.1-22.7: Core Multi-Source System**
- **Unified `/meta` command** with natural language intent matching
  - Semantic keyword scoring for capability selection
  - Natural language interface: `/meta "show errors"`, `/meta "quality check"`, etc.
  - Automatic capability discovery from configured sources
- **Multi-source capability loading system**
  - Local directory support (immediate reflection, no cache)
  - GitHub repository support (smart caching via jsDelivr CDN)
  - Priority-based merging (left = highest priority)
  - Environment variable configuration: `META_CC_CAPABILITY_SOURCES`
- **New MCP tools**:
  - `list_capabilities()` - Get capability index from all sources
  - `get_capability(name)` - Retrieve complete capability content
- **Frontmatter metadata** for all 13 existing slash commands
  - Structured metadata: name, description, keywords, category
  - Enables semantic capability discovery and matching
- **Capability development guide** (docs/capabilities-guide.md)
  - Local development workflow with real-time reflection
  - Publishing to GitHub repositories
  - Integration with MCP tools
  - Community contribution guidelines

**Phase 22.8-22.11: jsDelivr CDN Integration & Default Source Changes**
- **jsDelivr CDN Integration**: GitHub capabilities now load via jsDelivr CDN (cdn.jsdelivr.net)
  - Avoids GitHub raw API rate limiting
  - Improved performance and reliability with global CDN
  - Smart caching (1h branches, 7d tags)
- **Branch/Tag Specification**: Use `@` symbol to specify versions
  - Format: `owner/repo@branch/subdir`
  - Examples: `yaleh/meta-cc@v1.0.0/commands`, `yaleh/meta-cc@develop/commands`
  - Supports branches, tags, and commit hashes
- **Enhanced Error Handling**:
  - Exponential backoff retry for 5xx server errors (3 attempts: 1s, 2s, 4s)
  - Fallback to stale cache on network failure (up to 7 days)
  - Clear, actionable error messages for 404 and network errors

**Phase 22.8-22.10: Capability Package Distribution** (NEW)
- **Build tooling** for capability packages
  - `make bundle-capabilities` creates `.tar.gz` packages
  - GitHub Actions automatically uploads packages to releases
  - Package format: `commands/` and `agents/` directories
- **Package source support**:
  - MCP recognizes `.tar.gz` URLs and local paths
  - Automatic download and extraction
  - Format: `export META_CC_CAPABILITY_SOURCES="/path/to/caps.tar.gz"`
  - Mix package files with other source types
- **Package cache strategy**:
  - Release packages (`/releases/`): 7-day cache (immutable)
  - Custom packages: 1-hour cache (mutable)
  - Cache directory: `~/.capabilities-cache/packages/<hash>/`
  - Cache metadata: `.meta-cc-cache.json` tracks TTL and versions
  - Automatic cleanup of expired cache (>7 days)
- **Intelligent fallback**:
  - Primary: Package file (if configured)
  - Fallback 1: GitHub raw access
  - Fallback 2: Stale cache (up to 7 days old)
  - Clear error messages guide users to solutions
- **Benefits**:
  - **Offline-friendly**: Download once, cache locally
  - **Reliable**: No CDN dependencies, no rate limits
  - **Fast**: No network calls after initial download
  - **Simple**: Standard tar.gz format, easy to verify and debug

### Changed

**Phase 22.1-22.7**:
- Total MCP tools increased from 14 to 16 (added 2 capability discovery tools)
- Documentation updated with unified `/meta` command usage
- CLAUDE.md expanded with multi-source configuration guide
- README.md includes capability development quick start

**Phase 22.8-22.11**:
- **Default Source Changed**: Capabilities now load from `yaleh/meta-cc@main/commands` by default
  - Zero-configuration deployment for production users
  - Local development requires: `export META_CC_CAPABILITY_SOURCES="commands"`
- **Cache Strategy Enhanced**:
  - Branches: 1-hour cache (mutable, changes frequently)
  - Tags: 7-day cache (immutable, stable versions)
  - Local sources: No cache (always fresh)
- **GitHub URL Format**: raw.githubusercontent.com → cdn.jsdelivr.net/gh
- **Documentation Comprehensively Updated**:
  - CLAUDE.md: Added CDN and caching section, updated multi-source configuration
  - README.md: Added zero-configuration setup, version pinning, and branch specification
  - docs/capabilities-guide.md: Updated local development workflow, added branch testing section
  - CHANGELOG.md: Added breaking changes and migration guide

### Breaking Changes

⚠️ **Default Capability Source Changed**: If you were relying on the default local source behavior, you must now explicitly configure it.

**Impact**:
- **Production users**: No changes needed - automatic GitHub loading via CDN (zero-configuration)
- **Local developers**: Must set `export META_CC_CAPABILITY_SOURCES="commands"` for local development

**Old behavior (Phase 22.1-22.7)**:
```bash
# Capabilities loaded from local directory by default
# No explicit configuration needed for local development
```

**New behavior (Phase 22.8+)**:
```bash
# Default: Load from GitHub via jsDelivr CDN
# Explicit configuration required for local development
export META_CC_CAPABILITY_SOURCES="commands"
```

### Migration Guide

#### For Local Development

**Before Phase 22.8** (implicit local loading):
```bash
# No configuration needed
# Capabilities automatically loaded from commands/ directory
```

**After Phase 22.8** (explicit configuration required):
```bash
# REQUIRED for local development
export META_CC_CAPABILITY_SOURCES="commands"

# Or add to your shell profile
echo 'export META_CC_CAPABILITY_SOURCES="commands"' >> ~/.bashrc
source ~/.bashrc
```

#### For Production Deployment

**Before Phase 22.8** (manual configuration):
```bash
# Required environment variable
export META_CC_CAPABILITY_SOURCES=".claude/commands"
```

**After Phase 22.8** (zero-configuration):
```bash
# No configuration needed (uses GitHub default)
# Capabilities automatically loaded from yaleh/meta-cc@main/commands via jsDelivr CDN

# OR explicitly set for custom source
export META_CC_CAPABILITY_SOURCES="yaleh/meta-cc@v1.0.0/commands"
```

#### Version Pinning (Recommended)

Pin to specific release for production stability:

```bash
# Pin to specific release tag (7-day cache, immutable)
export META_CC_CAPABILITY_SOURCES="yaleh/meta-cc@v1.0.0/commands"

# Benefits:
# - 7-day cache (faster loading, reduced CDN requests)
# - Immutable (no unexpected changes)
# - Explicit version control
# - Predictable behavior
```

#### Testing Against Branches

Test capabilities from feature branches:

```bash
# Test from develop branch
export META_CC_CAPABILITY_SOURCES="yaleh/meta-cc@develop/commands"

# Test from feature branch
export META_CC_CAPABILITY_SOURCES="yaleh/meta-cc@feature/new-capability/commands"

# Cache: 1 hour (changes propagate within 1 hour)
```

#### Multi-Source Configuration

Combine local and GitHub sources:

```bash
# Local has highest priority (left = highest)
export META_CC_CAPABILITY_SOURCES="~/dev/my-caps:commands:yaleh/meta-cc@main/commands"

# Benefits:
# - Local capabilities override GitHub versions
# - Test changes before submitting PR
# - Mix local development with production capabilities
```

### Technical Details

**jsDelivr CDN URLs**:
```
# Old format (Phase 22.1-22.7)
https://raw.githubusercontent.com/yaleh/meta-cc/main/commands/meta-errors.md

# New format (Phase 22.8+)
https://cdn.jsdelivr.net/gh/yaleh/meta-cc@main/commands/meta-errors.md
```

**Cache Behavior**:
- Branches (e.g., `@main`, `@develop`): 1-hour TTL
- Tags (e.g., `@v1.0.0`): 7-day TTL
- Local sources: No cache (immediate reflection)

**Network Resilience**:
- 5xx errors: Exponential backoff retry (1s, 2s, 4s)
- Network unreachable: Fallback to stale cache (up to 7 days)
- 404 errors: Clear error messages with troubleshooting steps

### Upgrade Checklist

For smooth migration to Phase 22.8+:

- [ ] **Local developers**: Set `export META_CC_CAPABILITY_SOURCES="commands"` in shell profile
- [ ] **Production users**: Review zero-configuration behavior (default GitHub loading)
- [ ] **CI/CD pipelines**: Update environment variable configuration if needed
- [ ] **Documentation**: Update team documentation with new default behavior
- [ ] **Version pinning**: Consider pinning to release tags for stability (`@v1.0.0`)
- [ ] **Testing**: Verify capability loading works in all environments

#### Phase 21: Self-Hosted Marketplace
  - Stage 21.1: Plugin marketplace configuration (.claude-plugin/marketplace.json)
  - Stage 21.2: Marketing documentation (docs/marketplace-listing.md)
  - Stage 21.3: Visual demonstration structure (docs/screenshots/)
  - Stage 21.4: Marketplace validation and testing
- Plugin marketplace configuration:
  - `.claude-plugin/marketplace.json` with rich metadata and component inventory
  - Comprehensive plugin description with feature highlights
  - GitHub Release asset references for all platforms
  - Installation command documentation (/plugin install yaleh/meta-cc)
- Marketing documentation:
  - `docs/marketplace-listing.md` with compelling feature showcase
  - Visual asset structure in `docs/screenshots/` directory
  - Installation badges for marketplace and GitHub releases
- Marketplace validation:
  - `tests/marketplace_validation_test.sh` for format and consistency checks
  - Version synchronization verification across plugin.json and marketplace.json
  - Documentation cross-reference validation

### Changed
- README.md now prioritizes marketplace installation as recommended method
- Installation guide expanded with /plugin install workflow
- Documentation references updated to include marketplace installation
- Component inventory documented (10 slash commands, 3 subagents, 14 MCP tools)

### Improved
- Plugin discoverability via Claude Code marketplace
- One-command installation experience
- Professional visual documentation structure
- Installation workflow streamlined

- **Phase 20: Plugin Packaging & Release**
  - Stage 20.1: Plugin structure definition with plugin.json manifest
  - Stage 20.2: Automated installation script with platform detection and MCP configuration merging
  - Stage 20.3: Multi-platform GitHub Release workflow enhancements
  - Stage 20.4: Comprehensive installation documentation and testing checklists
- Plugin packaging structure:
  - `plugin.json` with metadata, dependencies, and platform definitions
  - `.claude/lib/mcp-config.json` template for MCP server configuration
  - Enhanced `install.sh` with platform detection (Linux, macOS, Windows)
  - New `uninstall.sh` for clean component removal
- Multi-platform plugin packages (5 platforms):
  - linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, windows-amd64
  - Each package includes binaries, Claude Code integration files, and install/uninstall scripts
- Installation documentation:
  - `docs/installation.md` with platform-specific instructions and troubleshooting
  - `tests/PLUGIN_VERIFICATION.md` for comprehensive pre-release testing
- GitHub Release workflow enhancements:
  - Automated plugin package creation for all platforms
  - Checksum generation and verification
  - Auto-generated release notes

### Changed
- **Slash Command Enhancements**: Integrated new message query capabilities
  - `/meta-timeline` now includes assistant response analysis and conversation latency metrics
  - `/meta-coach` now includes interaction quality analysis with response time, tool efficiency, and satisfaction metrics
- **Installation Process**: Enhanced with platform detection and safe MCP configuration merging
  - `install.sh` now detects OS and architecture automatically
  - MCP configuration merged safely without overwriting existing servers
  - Post-install verification ensures correct setup
- **Release Workflow**: Now creates plugin packages instead of bare binaries
  - Each release includes 5 platform-specific plugin packages
  - One-command installation: `curl -L <url> | tar xz && ./install.sh`
  - Checksums provided for integrity verification

## [v0.14.0] - 2025-10-09

### Added
- **Phase 19: Assistant Message and Conversation Query**
  - Stage 19.1: AssistantMessage serialization support
  - Stage 19.2: `query-assistant-messages` CLI command with regex search
  - Stage 19.3: `query-conversation` CLI command with role filter support
  - Stage 19.4: MCP integration with `query_assistant_messages` and `query_conversation` tools
  - Stage 19.5: Comprehensive documentation updates
- New MCP tools (14 total, up from 12):
  - `mcp__meta_cc__query_assistant_messages` - Search assistant responses with regex
  - `mcp__meta_cc__query_conversation` - Search conversation messages with optional role filter
- CLI commands:
  - `meta-cc query assistant-messages --pattern <regex>` - Search assistant messages
  - `meta-cc query conversation --pattern <regex> [--role user|assistant]` - Search conversation

### Changed
- Documentation updated to reflect 14 MCP tools (previously 12)
- All message query tools now use hybrid output mode for large results
- Enhanced conversation analysis capabilities with role-based filtering

### Technical Details
- Supports regex pattern matching across assistant responses
- Conversation query can filter by role (user, assistant, or both)
- Full hybrid output mode support with configurable thresholds
- Consistent parameter naming with existing message query tools

## [v0.13.0] - 2025-10-09

### Added
- **Bundled Release Artifacts**: Platform-specific bundles (.tar.gz) containing binaries, slash commands, subagents, and installation script
  - 5 platform bundles: linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, windows-amd64
  - Each bundle includes: meta-cc CLI, meta-cc-mcp server, 8 slash commands, 3 subagents
  - One-command installation: `curl -L <bundle-url> | tar xz && ./install.sh`
  - Total release artifacts: 16 files (10 binaries + 5 bundles + checksums)
- **Installation Script**: `scripts/install.sh` for automated setup of binaries and Claude Code integration files
- **Makefile Target**: `bundle-release` for creating platform bundles (requires VERSION=vX.Y.Z)
- **Slash Command**: `/meta-next` for workflow continuation suggestions

### Changed
- **GitHub Actions**: Updated to build Linux ARM64 MCP server binary and generate platform bundles
- **Documentation**: Updated installation guides with bundle installation instructions
- **Phase 16 Migration Guide**: Clarified `inline_threshold_bytes` vs `max_output_bytes` differences and migration strategy

### Fixed
- Improved Phase 16 migration documentation with clear comparison table and usage examples

## [v0.12.1] - 2025-10-08

### Changed
- **Meta-insight to Meta-cc Renaming**: Comprehensive refactor to update all references from the old `mcp_meta_insight` / `meta‑insight` namespace to the new `mcp_meta_cc` / `meta‑cc` across documentation, agents, commands, and tests. This ensures consistency with the renamed meta-cc component and prevents confusion from stale meta-insight references.

## [v0.12.0] - 2025-10-08

### Added
- Configured remote repository and release process.

## Release Process

To create a new release:

1. Update CHANGELOG.md with version and release notes
2. Run `./scripts/release.sh v1.0.0`
3. Monitor GitHub Actions for build completion
4. Verify binaries on GitHub Releases page

## Versioning Strategy

- **v0.x.x**: Beta releases (pre-1.0)
- **v1.0.0**: First stable release
- **v1.x.0**: Minor version (new features, backward compatible)
- **v1.0.x**: Patch version (bug fixes only)
- **v1.0.0-beta.1**: Pre-release tags

---

## [v0.11.1-formalization] - 2025-10-03

### Changed
- **Agent Formalization**: Replaced verbose natural language content with compact lambda calculus formal specifications
  - 5 agents formalized: `doc-updater`, `prompt-suggester`, `pattern-analyzer`, `prompt-refiner`, `meta-coach`
  - **92% overall size reduction** (3074 → 244 lines) while preserving **100% behavioral semantics**
  - Individual reductions:
    - `meta-coach.md`: 1092 → 47 lines (96% reduction)
    - `prompt-refiner.md`: 604 → 51 lines (92% reduction)
    - `pattern-analyzer.md`: 543 → 50 lines (91% reduction)
    - `prompt-suggester.md`: 441 → 50 lines (89% reduction)
    - `doc-updater.md`: 394 → 46 lines (88% reduction)
  - All frontmatter YAML headers preserved exactly
  - Zero regressions (all tests pass)

### Added
- Formal specification documentation in `plans/11/`:
  - `agent-formalization-inventory.md`: Stage 1 inventory analysis
  - `agent-formalization-design.md`: Stage 2 design with semantic mapping
  - `agent-formalization-replacement-prompt.md`: Refined replacement strategy
- `.claude/agents/FORMALIZATION_SUMMARY.md`: Complete formalization results and methodology

## [v0.11.0] - 2025-10-03

### Added
- **Phase 11: Unix Composability** - Comprehensive MCP server piping and CLI integration
  - Stage 11.1: Tool output format standardization (JSON Lines, CSV, JSON)
  - Stage 11.2: Unix pipeline integration (`meta-cc ... | jq`, `| grep`)
  - Stage 11.3: stderr/stdout separation for clean piping
  - Stage 11.4: Cookbook documentation with 15+ practical recipes
- `docs/cookbook.md`: Real-world usage patterns and workflows
- `--format` flag support across all commands (json, jsonl, csv, markdown, table)

### Changed
- All CLI commands now support structured output for pipeline composition
- MCP server responses now use standardized schemas
- Error messages redirected to stderr (data to stdout)

## [v0.10.0] - 2025-10-02

### Added
- **Phase 10: Advanced Query & Aggregation** - SQL-like filtering and time-series analysis
  - Stage 10.1: `query-tools-advanced` with WHERE clause support
  - Stage 10.2: Aggregation engine (`aggregate-stats` by tool/status/uuid)
  - Stage 10.3: Time-series analysis (`query-time-series` with hourly/daily/weekly buckets)
  - Stage 10.4: File-level statistics (`query-files` with operation counts and error rates)
- Advanced MCP tools:
  - `mcp__meta_cc__query_tools_advanced`
  - `mcp__meta_cc__aggregate_stats`
  - `mcp__meta_cc__query_time_series`
  - `mcp__meta_cc__query_files`

### Changed
- Enhanced query engine with SQL-like expression parsing
- Aggregation pipeline with GROUP BY and metric calculation

## [v0.9.0] - 2025-10-01

### Added
- **Phase 9: Context Query & Workflow Patterns**
  - Stage 9.1: Error context extraction (`query-context` with temporal windows)
  - Stage 9.2: Tool sequence detection (`query-tool-sequences` for workflow patterns)
  - Stage 9.3: File access history (`query-file-access` for read/edit/write tracking)
- MCP server tools:
  - `mcp__meta_cc__query_context`
  - `mcp__meta_cc__query_tool_sequences`
  - `mcp__meta_cc__query_file_access`

### Changed
- Enhanced pattern detection with sequence analysis
- File operation tracking across session history

## [v0.8.0] - 2025-09-30

### Added
- **Phase 8: Enhanced Query & Pagination**
  - Stage 8.1-8.3: Tool extraction with pagination (`extract-tools --limit`)
  - Stage 8.4-8.6: Advanced tool querying (`query-tools --tool=X --status=Y`)
  - Stage 8.7-8.9: Message search with regex (`query-user-messages --pattern`)
  - Stage 8.10-8.12: Project state and successful prompt analysis
- MCP server tools:
  - `mcp__meta_cc__extract_tools`
  - `mcp__meta_cc__query_tools`
  - `mcp__meta_cc__query_user_messages`
  - `mcp__meta_cc__query_project_state`
  - `mcp__meta_cc__query_successful_prompts`

### Changed
- All query commands now support pagination and filtering
- Enhanced Markdown output with section anchors

## [v0.7.0] - 2025-09-28

### Added
- **Phase 7: MCP Server Implementation**
  - Stage 7.1-7.3: MCP server foundation with stdio transport
  - Stage 7.4-7.6: Tool exposure (`get_session_stats`, `analyze_errors`, `extract_tools`)
  - Stage 7.7-7.9: Integration testing and error handling
- MCP server binary: `meta-cc-mcp`
- MCP configuration documentation in `docs/mcp-setup.md`

### Changed
- Refactored internal packages for MCP tool integration
- Enhanced JSON schema output for MCP compatibility

## [v0.6.0] - 2025-09-25

### Added
- **Phase 6: Slash Commands & Subagent Integration**
  - Stage 6.1-6.3: Slash command implementation (`/meta-stats`, `/meta-errors`, `/meta-timeline`)
  - Stage 6.4-6.6: `@meta-coach` subagent with conversational analysis
  - Stage 6.7-6.9: Integration testing and documentation
- Slash commands: `/meta-stats`, `/meta-errors`, `/meta-timeline`, `/meta-query-tools`
- Subagent: `@meta-coach` for guided workflow optimization

### Changed
- Enhanced CLI output formatting for slash command integration
- Subagent prompts with context-aware recommendations

## [v0.5.0] - 2025-09-20

### Added
- **Phase 5: Error Pattern Analysis**
  - Stage 5.1-5.3: Error signature extraction and clustering
  - Stage 5.4-5.6: Frequency analysis and recurrence detection
  - Stage 5.7-5.9: Root cause identification and recommendations
- `meta-cc analyze errors` command with pattern detection
- Error clustering by signature and temporal analysis

### Changed
- Enhanced error analysis with contextual tool usage correlation

## [v0.4.0] - 2025-09-15

### Added
- **Phase 4: Timeline Visualization**
  - Stage 4.1-4.3: Chronological tool execution timeline
  - Stage 4.4-4.6: Error event correlation and visualization
  - Stage 4.7-4.9: Markdown timeline rendering
- `meta-cc analyze timeline` command with temporal analysis
- ASCII timeline visualization with error markers

### Changed
- Timeline output includes tool durations and error context

## [v0.3.0] - 2025-09-10

### Added
- **Phase 3: Semantic Integration** (Optional)
  - Enhanced query capabilities with semantic filters
  - Cross-session pattern detection

### Changed
- Improved query performance with indexed lookups

## [v0.2.0] - 2025-09-05

### Added
- **Phase 2: Index Optimization** (Optional)
  - SQLite indexing for cross-session queries
  - Advanced query commands: `meta-cc query sessions`, `meta-cc query tools`
  - Session database with efficient lookups

### Changed
- Optimized large session file parsing with streaming

## [v0.1.0] - 2025-09-01

### Added
- **Phase 1: Core Parser (MVP)**
  - JSONL session history parser
  - Basic commands:
    - `meta-cc parse extract --session <uuid>`: Extract structured data
    - `meta-cc parse stats --session <uuid>`: Tool usage statistics
    - `meta-cc analyze errors --session <uuid>`: Error pattern detection
  - JSON, Markdown, and table output formats
  - Session auto-detection from current directory
  - Initial documentation and README

### Infrastructure
- Go project setup with Cobra CLI framework
- Unit test foundation with 70%+ coverage
- GitHub repository initialization

---

**Legend**:
- `[vX.Y.Z]` - Release version
- `Added` - New features
- `Changed` - Changes to existing functionality
- `Deprecated` - Soon-to-be removed features
- `Removed` - Removed features
- `Fixed` - Bug fixes
- `Security` - Security improvements
