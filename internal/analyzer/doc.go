// Package analyzer is the facade for meta-cc's analysis domains.
//
// Architecture:
//
//	internal/analysis  (service facade)
//	   ↓ injects via Analyzers struct
//	internal/analyzer.DefaultAnalyzer  (interface adapter + re-exports)
//	   ↓ delegates to
//	internal/analyzer/<domain>         (pure functions, no I/O)
//
// # Domain packages
//
// Each analysis domain lives in its own subpackage with its own go test target:
//
//	internal/analyzer/bugs         — error+fix bug patterns
//	internal/analyzer/editseq      — per-file edit sequences
//	internal/analyzer/errs         — error grouping and error classification
//	internal/analyzer/quality      — quality dimensions
//	internal/analyzer/session      — tool sequences, churn, idle periods, stats
//	internal/analyzer/techdebt     — debt-marker scanning
//	internal/analyzer/timeline     — session timelines
//	internal/analyzer/workpatterns — work-pattern aggregates
//	internal/analyzer/provenance   — the shared ADR-007 DataSource type
//
// This package keeps only the domain interfaces, DefaultAnalyzer, the shared
// DataSource re-export, and the compatibility facade (type aliases + delegating
// functions) so existing analyzer.* callers are unaffected.
//
// Domain interfaces (BugAnalyzer, ErrorAnalyzer, QualityScanner,
// WorkPatternsAnalyzer, TimelineAnalyzer, TechDebtAnalyzer) use
// []parser.SessionEntry and []parser.ToolCall — these are type aliases
// for []types.SessionEntry and []types.ToolCall defined in
// internal/parser/aliases.go. No type conversion occurs at the boundary.
//
// DefaultAnalyzer is a thin adapter that allows cmd/mcp-server tests
// to substitute mock implementations via the six interface types.
// Business logic lives exclusively in the domain subpackages;
// DefaultAnalyzer adds no logic of its own.
package analyzer
