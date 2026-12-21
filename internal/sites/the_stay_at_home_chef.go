package sites

// TheStayAtHomeChef registers thestayathomechef.com as a supported site. The
// page publishes schema data that the generic pipeline already extracts; no
// field override is needed.
var theStayAtHomeChefScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
