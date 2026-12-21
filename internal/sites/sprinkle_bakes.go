package sites

// SprinkleBakes registers sprinklebakes.com as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var sprinkleBakesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
