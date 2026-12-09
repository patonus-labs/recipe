package sites

// Gotujmy registers gotujmy.pl as a supported site. The page publishes schema
// microdata that the generic pipeline already extracts; no field override is
// needed.
var gotujmyScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
