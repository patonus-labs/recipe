package sites

// MyPurePlants registers mypureplants.com as a supported site. The page
// publishes schema Recipe data that the generic pipeline already extracts; no
// field override is needed.
var myPurePlantsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
