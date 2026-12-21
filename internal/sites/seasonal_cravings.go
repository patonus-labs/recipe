package sites

// SeasonalCravings registers seasonalcravings.com as a supported site. The
// page publishes Recipe JSON-LD that the generic pipeline already extracts; no
// field override is needed.
var seasonalCravingsScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
