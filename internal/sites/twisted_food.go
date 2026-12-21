package sites

// TwistedFood registers twistedfood.co.uk as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var twistedFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
