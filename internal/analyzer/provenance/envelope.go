package provenance

// Envelope is the shared ADR-007 provenance block carried by every analysis
// result. Embedding it anonymously flattens DataSource, EstimatedFields, and
// Warnings into the result's JSON object, so the data_source /
// estimated_fields / warnings contract is declared once instead of being
// repeated (and silently drifting) in each result struct.
type Envelope struct {
	// DataSource records the dominant provenance of the result: "measured"
	// when the values were counted or aggregated from the session trace, or
	// "estimated" when they were inferred heuristically.
	DataSource DataSource `json:"data_source"`

	// EstimatedFields lists the heuristic-derived fields by JSON name, so a
	// consumer knows exactly which values fell back to inference. Empty means
	// every field is measured; the key is then omitted.
	EstimatedFields []string `json:"estimated_fields,omitempty"`

	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}
