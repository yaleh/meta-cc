---
id: gap-workflow-subagent-transcripts-unenumerated-and-unrecognized
title: workflow-agent transcripts (subagents/workflows/<run>/agent-*.jsonl) are
  neither enumerated nor recognized
status: ready
labels:
  - gap
  - defect
  - mcp
  - query
  - provider
parent: null
children: []
extra:
  schema: execution
  scope:
    owner_repo: meta-cc
  acceptance: make commit
---
## Proposal

**Defect.** The whole class
`<project-hash>/<session-id>/subagents/workflows/<run>/agent-*.jsonl` is neither
**enumerated** nor **recognised** by meta-cc. Content search therefore cannot
reach workflow-agent transcripts at all:

- Enumeration: `locator.SubagentTranscripts` (`internal/locator/args.go:315-328`)
  skips on `entry.IsDir()` at **:323**, so any subdirectory of `subagents/` is
  dropped; `SubagentTranscriptsUnder` (`:295-310`) only walks one level below
  `subagents/`. The workflow layout is two levels deeper.
- Recognition: `IsSubagentTranscript` (`internal/locator/args.go:333-335`)
  requires the parent directory to be *literally* `subagents`; a workflow file's
  parent is `<run>` (e.g. `wf_80221465-6ff`), so it is rejected.

Not to be conflated: `journal.jsonl` in the same directory is a per-agent result
index, and `.meta.json` files are metadata — neither is an agent transcript and
neither should be counted as one.

This is the sibling branch of `gap-include-subagents-dropped-on-session-id-path`
(task A). That fix widened the enumerator for direct subagent transcripts and
stopped at `internal/mcp/query/query.go:498`; the workflows arm of the same
enumeration was left as it was.

## Why widening the enumerator alone is self-defeating

`internal/locator/args.go:8-18` states in its own words that
`IsSubagentTranscript`, `SubagentIDFromPath` and `SubagentTranscriptsUnder`
"must all agree on the spelling", and names
`gap-claude-listsessions-misses-subagents` as exactly a disagreement about what
the corpus is. `projectHashDirName`'s comment warns that an inconsistency between
predicate and enumeration would "silently undo the enumeration fix for every
session_id-taking tool".

So a workflow file that a widened enumerator returns would be rejected by
`IsSubagentTranscript`, and then rejected again by `projectHashDirName` — the
second rejection being precisely the failure that comment predicts. **The
enumerator, both predicates and the boundary helper have to change in one batch.**

Call sites (all verified at the time of filing):

```
internal/mcp/query/query.go:472        SubagentTranscriptsUnder(baseDir)   (project scope)
internal/mcp/query/query.go:498        SubagentTranscripts(subagentDir)    (session scope; task A stopped here)
internal/locator/args.go:60            SubagentIDFromPath(subagentFile) == sessionID
internal/locator/args.go:128           projectHashDirName(file)  (boundary check)
internal/locator/args.go:148           func projectHashDirName   (depth-1 itself)
internal/provider/claude/provider.go:294   if !locator.IsSubagentTranscript(file)
internal/provider/claude/provider.go:388   if agentID := locator.SubagentIDFromPath(file); agentID != ""
```

**Decide before implementing:** `SubagentIDFromPath` returns `""` for a workflow
file today (because the predicate is false), so workflow agents currently have
**no addressable id**. Its `agentId` is available, but the addressing semantics
(what a caller passes back as `session_id`) are a design decision, not a
mechanical widening.

## Evidence

A needle existing only in
`a7c8f036-…/subagents/workflows/wf_80221465-6ff/agent-a8e903886c829a291.jsonl`
(`grep -c` = 1; parent main transcript 0; all *direct* subagent transcripts 0):

```
query_session_content{include_subagents:true, session_id:"a7c8f036-…", role:"all", contains:<needle>}
  -> total_records: 0
```

Counter-evidence that this is not "meta-cc does not know the file exists":
`inspect_session_files` reads that file's metadata fine (645,933 B, 65 lines,
full time_range).

Instrument agreement — three independent surfaces exclude the workflow files the
same way; `get_session_directory.subagent_file_count` and the delta between
`query_sessions` default and `include_subagents:false` both equal the
*direct-only* count.

**Any count quoted for this defect MUST carry its predicate and its scope.**
Measured with `find <root> -path '*/subagents/workflows/*' -name 'agent-*.jsonl'`:

```
root = ~/.claude/projects/-data-home-yale-work-quay   (one project)   -> 4
root = ~/.claude/projects                              (all projects) -> 6
```

Those are the same measurement under two scopes, not a growth over time. A bare
number is not reproducible by the next reader, who will conclude the record is
stale rather than that they measured a different corpus.

## Plan

1. Extend the enumeration to `subagents/workflows/<run>/` and decide the depth
   rule (fixed depth vs bounded recursive walk); document which.
2. Update `IsSubagentTranscript`, `SubagentIDFromPath` and `projectHashDirName`
   **in the same change**, so the three agree on the new spelling.
3. Define and implement the addressing semantics for a workflow agent.
4. Keep `journal.jsonl` / `.meta.json` out of the agent-transcript set.

## Outcome

- **Depth rule:** fixed depth, not a recursive walk —
  `<...>/subagents/` plus exactly `<...>/subagents/workflows/<run>/`. A bounded
  walk would have swept in whatever else Claude Code files there later; the
  narrow rule is what keeps `tool-results/` and any future sibling out.
- **One rule, five consumers:** `subagentTranscriptDepth` is now the single
  spelling `IsSubagentTranscript`, `SubagentIDFromPath`, `SubagentTranscripts`,
  `projectHashDirName` and the new `SubagentParentSessionDir` derive from.
- **Addressing (Plan step 3): implemented**, not left empty. A workflow agent is
  addressed by its `agentId` — the same filename rule a direct subagent uses —
  so the id a listing prints can be handed straight back as `session_id`.
- **Predicate/enumerator disagreement closed:** the direct-depth predicate did
  not apply the `.jsonl` test its own enumerator already applied, so
  `agent-<id>.meta.json` (present at that depth on the real corpus) was claimed
  as a subagent transcript by `IsSubagentTranscript` while being excluded from
  the corpus. Both depths are now filename-checked.
- **AC 5, second clause:** `SubagentTranscripts` / `SubagentTranscriptsUnder`
  report an unreadable tree as an error rather than returning the same value as
  a tree that was read and held nothing; `GetQueryFiles`' project-scope path
  propagates it. `SessionQueryFiles` deliberately keeps its `[]string` signature
  (its parent transcript is always searchable, so the failure is not fatal
  there) — documented in place.

## Acceptance Criteria

- [x] **Generated fixture** (not a real session as needle): a session containing
      `subagents/workflows/<run>/agent-*.jsonl`; assert
      `query_session_content{include_subagents:true, ...}` finds a needle placed
      in the workflow agent transcript. The fixture must be rebuilt per run with
      a fresh nonce.
- [x] **Negative controls, both arms**: `include_subagents:false` returns 0 for
      that needle; and a direct-subagent needle in the same session still returns
      0 on the false arm and a hit on the true arm (the direct arm is not broken).
- [x] **Predicate consistency, not just enumeration**: assert the workflow agent
      file is accepted by `IsSubagentTranscript` and passes
      `projectHashDirName`'s boundary check — covering the
      "enumerated but rejected by the predicate" failure mode explicitly.
- [x] **Addressing**: if the id semantics are implemented, assert the workflow
      agent is retrievable by its id; if they are deliberately not implemented,
      assert the empty result **explicitly** and state the reason in the task —
      never leave it silently empty.
- [x] `journal.jsonl` / `.meta.json` are not counted as subagent transcripts,
      and "cannot parse" takes a different value from "count is zero".

## DoD

- make commit passes
- changes landed on main
- **the reproduction above is re-run against the rebuilt carrier**: a fix that is
  committed but not deployed is not observable. This repository has already paid
  for this once — on 2026-10-01 the A/B fixes landed at 17:02 while
  `~/.local/share/meta-cc/bin/meta-cc-mcp` still had an mtime of 08-22 and the
  original reproductions returned byte-identical results until the binary was
  rebuilt at 22:38.

## Touches

- tasks/gap-workflow-subagent-transcripts-unenumerated-and-unrecognized.md
- internal/locator/args.go
- internal/locator/args_test.go
- internal/mcp/query/query.go
- internal/provider/claude/provider.go
- internal/mcp/executor/include_subagents_session_id_test.go
