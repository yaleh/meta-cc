package dispatch

import (
	"fmt"
	"regexp"
	"strings"

	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
)

// ParseTimeRangeFromArgs is the shared since/until validation path for
// consolidated content and signal queries. It is deliberately not named
// ParseTimeRange: mcquery.ParseTimeRange takes (since, until string), and the
// DIR-045 schema-wiring gate's call graph is keyed by bare function name — the
// two same-named functions would shadow each other there.
func ParseTimeRangeFromArgs(args map[string]interface{}) (mcquery.ParsedTimeRange, error) {
	return mcquery.ParseTimeRange(GetStringParam(args, "since", ""), GetStringParam(args, "until", ""))
}

// EscapeJQ escapes special characters in strings for jq expressions.
func EscapeJQ(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// PlainLiteralPattern returns pattern when it is a plain literal (no regex
// metacharacters), and "" otherwise.
func PlainLiteralPattern(pattern string) string {
	if pattern == "" || regexp.QuoteMeta(pattern) != pattern {
		return ""
	}
	return pattern
}

// ContainsClause builds a jq select() clause that keeps only records whose
// text selected by jqExpr contains `contains` as a case-insensitive LITERAL
// substring.
//
// `contains` is documented as a literal substring filter, not a regex, but
// jq's test() is a regex-match function — so the raw substring must first be
// regex-escaped via regexp.QuoteMeta (e.g. "." -> "\."), THEN jq-string-
// escaped via EscapeJQ (which only escapes `\`/`"` for jq string-literal
// safety and knows nothing about regex metacharacters). Skipping QuoteMeta
// lets unescaped metacharacters like "." match any character, so a search
// for "main.go" would also match unrelated content such as "mainXgo"
// (DIR-047).
//
// All roles of query_session_content (user/assistant/tool/all) build their
// `contains` filter through this ONE helper (DIR-062) so the escaping path
// is identical everywhere and cannot diverge per branch the way it did
// before, when only role=assistant honored `contains` at all. jqExpr selects
// the text to match per role (e.g. ".message.content // empty" for message
// records); `| tostring` lets it operate on array content too, and `// empty`
// / `// ""` guards in jqExpr skip records without a text field rather than
// erroring.
func ContainsClause(contains, jqExpr string) string {
	escaped := EscapeJQ(regexp.QuoteMeta(contains))
	return fmt.Sprintf(`select((%s | tostring) | test("%s"; "i"))`, jqExpr, escaped)
}
