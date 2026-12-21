package sites

// SaltySideDish registers saltysidedish.com as a supported site. The page
// publishes schema Recipe data that the generic pipeline already extracts; no
// field override is needed.
var saltySideDishScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
