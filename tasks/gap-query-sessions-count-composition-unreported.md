---
id: gap-query-sessions-count-composition-unreported
title: query_sessions reports a bare count with no composition field, while the
  default now includes subagent transcripts
status: ready
labels:
  - gap
  - defect
  - mcp
  - query
  - compatibility
parent: null
children: []
extra:
  schema: execution
  scope:
    owner_repo: meta-cc
  acceptance: make commit
---
## Proposal

**Defect.** `query_sessions` reports a bare `count` with no field describing what
that count is composed of, while the composition is now backend-dependent. A
consumer reading `count` as "number of sessions" silently receives a different
number than before, with nothing in the response to explain the change.

Observed response shape (`stats_only:true`), verified on this workspace:

```
{"count":35,"key":"unknown","warnings":[]}
```

There is no denominator, no breakdown, and no field naming what was included. The
only other key is `key`, which carries the provider resolution and is `"unknown"`
for both a healthy Claude read and a healthy Codex read.

After `gap-include-subagents-dropped-on-session-id-path` (task A) landed,
`include_subagents` stopped being a no-op on the `session_id` path — and its
**default is `true`**. So the default `count` now includes subagent transcripts.
A peer session measuring on the rebuilt carrier reports, for one project:

```
include_subagents:false -> 1105
default (true)          -> 1216..1218
```

The delta is the subagent transcripts, which now carry `is_subagent: true` /
`lineage: "child"` / `parent_thread_id`. The design itself is clean — ids are
unique, `unique|length` equals the total, no duplication. The defect is not the
number: it is that **the response does not say what the number counts**.

**Measurement limitation, stated so the next reader is not misled:** the 1105 vs
1216 figures were measured by another session on the rebuilt carrier. A session
still running the pre-rebuild binary cannot reproduce them, because there the
flag is a no-op and both arms return the same count. Reproduce on a rebuilt,
restarted carrier.

## Plan

1. Make the composition explicit in the response — at minimum a breakdown of
   direct vs subagent transcripts, or an explicit `denominator`/`includes`
   field — so a bare `count` is interpretable without knowing the caller's
   argument defaults.
2. Do it for the default path too, not only when the caller passes
   `include_subagents` explicitly: the silent case is precisely the caller who
   passed nothing.
3. Record the behaviour change (default `count` now includes subagents) wherever
   this project records interface changes, so consumers reading `count` as
   "sessions" can find it.

## Acceptance Criteria

- [x] The `stats_only` response states its composition: given only the response,
      a reader can tell whether subagent transcripts are included, and how many
      of the total they are.
- [x] `include_subagents:true` and `false` produce responses that are
      distinguishable **without** the caller remembering which argument they
      passed.
- [x] A regression test asserts the composition field is present for the default
      call (no `include_subagents` argument).
- [x] The behaviour change is recorded in the project's change log / ADR surface.

## DoD

- make commit passes
- changes landed on main
- the reproduction is re-run against the rebuilt carrier — a committed fix is not
  observable until `~/.local/share/meta-cc/bin/meta-cc-mcp` is rebuilt and the
  serving process restarted

## Touches

- internal/mcp/executor/query_sessions_handler.go
- internal/mcp/pipeline/pipeline.go (the stats_only construction site)
- internal/mcp/executor/query_sessions_handler_test.go (regression test asserting the composition field)
- internal/mcp/query/query.go (QueryResult.Composition, the carrier for the handler-computed breakdown)
- CHANGELOG.md (behaviour-change record)
- docs/guides/mcp-query-tools.md (documents the composition field)
- tasks/gap-query-sessions-count-composition-unreported.md
