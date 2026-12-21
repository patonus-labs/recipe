package sites

// Nigella registers nigella.com as a supported site. The page publishes
// schema.org Recipe microdata that the generic pipeline already extracts; no
// field override is needed.
var nigellaScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
