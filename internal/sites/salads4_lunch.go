package sites

// Salads4Lunch registers salads4lunch.com as a supported site. The page
// publishes schema Recipe data that the generic pipeline already extracts; no
// field override is needed.
var salads4LunchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
