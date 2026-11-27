package techdebt

import "bytes"

// langSyntax describes the cheap lexical cues markerScanner uses for one
// file extension. It is NOT a language parser — just enough state to keep
// markers inside string/regex literals out of the count while admitting
// markers inside comments.
type langSyntax struct {
	lineComment  string // token that starts a comment running to end-of-line ("//" or "#"; "" = none)
	blockComment bool   // supports /* ... */ block comments that may span lines
	rawString    bool   // supports backtick raw strings that may span lines
	singleQuote  bool   // treats ' as a string delimiter (false for Rust, where ' starts lifetimes)
}

// extSyntax maps scanned file extensions to their comment/lexical syntax.
// All extensions are covered; an extension missing here would fall back to
// counting markers anywhere on the line (legacy behavior).
var extSyntax = map[string]langSyntax{
	".go":   {lineComment: "//", blockComment: true, rawString: true, singleQuote: true},
	".ts":   {lineComment: "//", blockComment: true, rawString: true, singleQuote: true},
	".js":   {lineComment: "//", blockComment: true, rawString: true, singleQuote: true},
	".tsx":  {lineComment: "//", blockComment: true, rawString: true, singleQuote: true},
	".jsx":  {lineComment: "//", blockComment: true, rawString: true, singleQuote: true},
	".java": {lineComment: "//", blockComment: true, singleQuote: true},
	".rs":   {lineComment: "//", blockComment: true},
	".c":    {lineComment: "//", blockComment: true, singleQuote: true},
	".h":    {lineComment: "//", blockComment: true, singleQuote: true},
	".cpp":  {lineComment: "//", blockComment: true, singleQuote: true},
	".hpp":  {lineComment: "//", blockComment: true, singleQuote: true},
	".py":   {lineComment: "#", singleQuote: true},
	".sh":   {lineComment: "#", singleQuote: true},
	".yaml": {lineComment: "#", singleQuote: true},
	".yml":  {lineComment: "#", singleQuote: true},
	".toml": {lineComment: "#", singleQuote: true},
}

// knownCodeExtensions is the set of file extensions scanned during a
// source-dir walk, derived from extSyntax so every scanned extension has a
// known comment syntax. NOTE (DIR-055): .md and .json were removed — prose
// and data files are documentation, not code debt, and previously dominated
// the hotspot ranking (e.g. tasks/*.md task prose, JSON fixtures).
var knownCodeExtensions = func() map[string]bool {
	m := make(map[string]bool, len(extSyntax))
	for ext := range extSyntax {
		m[ext] = true
	}
	return m
}()

// hiddenDirNames is the set of directory names skipped during source-dir walk.
var hiddenDirNames = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".venv": true, "__pycache__": true,
}

// markerScanner is a line-oriented heuristic that decides whether debt
// markers on a source line appear in a comment context. It does NOT parse
// the language; per extension it tracks // or # line comments, /* */ block
// comments (spanning lines), backtick raw strings (spanning lines), and
// "..." / '...' quoted spans (within a line, with backslash escapes).
// Markers inside quoted spans — string literals, regex literals, tool
// description strings, test fixtures — are excluded; markers inside
// comments are counted. It does NOT model nested or exotic syntax (Java
// text blocks, Python triple-quoted strings, shell heredocs); where such
// constructs matter it conservatively under-counts rather than reporting
// literal text as debt.
type markerScanner struct {
	syntax         langSyntax
	inBlockComment bool // carried across lines
	inRawString    bool // carried across lines
}

var (
	blockCommentStart = []byte("/*")
	blockCommentEnd   = []byte("*/")
)

// newMarkerScanner returns a scanner for the file extension ext. Unknown
// extensions get a zero syntax, which counts markers anywhere (legacy
// fallback); unreachable in practice since knownCodeExtensions is derived
// from extSyntax.
func newMarkerScanner(ext string) *markerScanner {
	return &markerScanner{syntax: extSyntax[ext]}
}

// countLine returns the debt-marker labels found in comment context on line.
// Scanner state (open block comment / raw string) carries across calls.
func (m *markerScanner) countLine(line []byte) []string {
	var found []string
	s := m.syntax
	for i := 0; i < len(line); {
		switch {
		case m.inBlockComment:
			// Marker text inside a block comment counts; scan up to */.
			if j := bytes.Index(line[i:], blockCommentEnd); j >= 0 {
				found = appendMarkerLabels(found, line[i:i+j])
				i += j + len(blockCommentEnd)
				m.inBlockComment = false
			} else {
				return appendMarkerLabels(found, line[i:])
			}
		case m.inRawString:
			// Marker text inside a raw string never counts; skip to closing `.
			if j := bytes.IndexByte(line[i:], '`'); j >= 0 {
				i += j + 1
				m.inRawString = false
			} else {
				return found
			}
		case s.blockComment && bytes.HasPrefix(line[i:], blockCommentStart):
			m.inBlockComment = true
			i += len(blockCommentStart)
		case s.rawString && line[i] == '`':
			m.inRawString = true
			i++
		case s.lineComment != "" && bytes.HasPrefix(line[i:], []byte(s.lineComment)):
			// Rest of line is a comment: count markers from here.
			return appendMarkerLabels(found, line[i:])
		case line[i] == '"':
			i = skipQuotedSpan(line, i)
		case s.singleQuote && line[i] == '\'':
			i = skipQuotedSpan(line, i)
		default:
			i++
		}
	}
	return found
}

// skipQuotedSpan consumes a quoted span starting at the opening quote at
// line[i], honoring backslash escapes. Returns the index after the closing
// quote, or len(line) if the span is unterminated on this line (quoted
// spans are not carried across lines: terminating early is the
// conservative direction for unterminated multi-line strings).
func skipQuotedSpan(line []byte, i int) int {
	quote := line[i]
	for j := i + 1; j < len(line); j++ {
		if line[j] == '\\' {
			j++ // skip escaped char
			continue
		}
		if line[j] == quote {
			return j + 1
		}
	}
	return len(line)
}

// appendMarkerLabels appends the debt-marker labels matched in segment.
func appendMarkerLabels(found []string, segment []byte) []string {
	for _, m := range markerPattern.FindAll(segment, -1) {
		found = append(found, string(m))
	}
	return found
}
