package sites

// DoradcaSmaku registers doradcasmaku.pl as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var doradcaSmakuScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
