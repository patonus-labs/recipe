package sites

// Smaker registers smaker.pl as a supported site. The page publishes schema
// data that the generic pipeline already extracts; no field override is
// needed.
var smakerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
