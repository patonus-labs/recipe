package sites

// Pillsbury registers pillsbury.com as a supported site. The page publishes
// schema.org Recipe JSON-LD that the generic pipeline already extracts; no
// field override is needed.
var pillsburyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
