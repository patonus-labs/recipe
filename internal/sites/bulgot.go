package sites

// Bulgot registers bulgot.pl as a supported site. The page publishes schema
// data that the generic pipeline already extracts; no field override is needed.
var bulgotScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
