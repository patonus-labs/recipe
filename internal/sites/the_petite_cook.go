package sites

// ThePetiteCook registers thepetitecook.com as a supported site. The page
// publishes schema Recipe data that the generic pipeline already extracts; no
// field override is needed.
var thePetiteCookScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
