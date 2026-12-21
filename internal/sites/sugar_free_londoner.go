package sites

// SugarFreeLondoner registers sugarfreelondoner.com as a supported site. The
// page publishes Recipe JSON-LD that the generic pipeline already extracts; no
// field override is needed.
var sugarFreeLondonerScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
