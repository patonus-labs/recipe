package sites

// BrownEyedBaker registers browneyedbaker.com as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var brownEyedBakerScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
