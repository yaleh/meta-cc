---
id: gap-edit-sequences-unreadable-input-indistinguishable-from-empty
title: "query_edit_sequences: an unreadable path is byte-identical to a resolved
  path with no events"
status: ready
labels:
  - gap
  - defect
  - mcp
  - analyzer
parent: null
children: []
extra:
  schema: execution
  scope:
    owner_repo: meta-cc
  acceptance: make commit
---
## Proposal

**Defect.** `query_edit_sequences` gives byte-identical output for "I could not
read this input" and "I read it and there is nothing there", and has no
"not evaluated" state at all. A typo'd path is therefore reported with exactly
the same answer as a path that was genuinely never touched.

Reproduced on this workspace:

```
query_edit_sequences{files:["/nonexistent/nope-does-not-exist.ts"]}
  -> {"files":{},"summary":{"totalFiles":0,"patternDistribution":{"A":0,"B":0,"C":0}},
      "data_source":"measured","estimated_fields":["summary.patternDistribution"]}

query_edit_sequences{files:["/data/home/yale/work/meta-cc/Makefile"]}
  -> identical, byte for byte
```

A file that does have recorded events returns `totalFiles: 1` with
`reads`/`edits`/`coAccessedDocs`/`docVoid` populated. So three distinct
situations — unreadable, resolved-but-no-events, resolved-with-events — are
collapsed onto two outputs, and the first two cannot be told apart by the caller
or by anything downstream. This is the same defect class as
`gap-path-normalization-bypassed-in-query-sessions-filter`: the failure signal is
an empty value, so an instrument fault is indistinguishable from a real reading
(hard rule 3b / the "constant-zero reading must not share an output with a
healthy reading" rule).

## Plan

1. Carry a per-file resolution status through the handler so the response can say
   which of {unresolved, resolved-no-events, resolved-with-events} each entry is.
2. Emit it even when nothing matched — e.g. an explicit `unresolved: [...]` list,
   or per-file `status` entries — rather than relying on `totalFiles`.
3. Make "not evaluated" a distinct value from "zero", so no caller has to infer
   it from an empty container.

## Acceptance Criteria

- [x] A nonexistent path is distinguishable, in the response, from a real path
      with no recorded events. (The two currently produce byte-identical output.)
- [x] The "unresolved" signal is present on the empty path AND on a mixed input
      (one real file with events + one nonexistent path) — a mixed input must not
      hide the unreadable entry behind a non-zero `totalFiles`.
- [x] "Not evaluated" is a distinct value from "count is zero"; no caller has to
      infer it from an empty object.
- [x] Regression test uses a fixture corpus, not this host's transcripts.

## DoD

- make commit passes
- changes landed on main
- the reproduction above is re-run against the rebuilt carrier — a committed fix
  is not observable until `~/.local/share/meta-cc/bin/meta-cc-mcp` is rebuilt and
  the serving process restarted (paid for once already on 2026-10-01)

## Touches

- internal/mcp/executor/edit_sequences_handler.go
- internal/analyzer/edit_sequences.go (only if the resolution status is produced there)
- internal/mcp/executor/edit_sequences_handler_test.go (regression test for the three-way distinction)
- tasks/gap-edit-sequences-unreadable-input-indistinguishable-from-empty.md
