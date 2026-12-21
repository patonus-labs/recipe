package sites

// SpoonForkBacon registers spoonforkbacon.com as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var spoonForkBaconScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
