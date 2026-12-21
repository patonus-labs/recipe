package sites

// OnMyKidsPlate registers onmykidsplate.com as a supported site. The page
// publishes Recipe JSON-LD that the generic pipeline already extracts; no
// field override is needed.
var onMyKidsPlateScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
