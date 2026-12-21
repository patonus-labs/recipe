package sites

// ASpicyPerspective registers aspicyperspective.com as a supported site. The
// page publishes schema.org Recipe data that the generic pipeline already
// extracts; no field override is needed.
var aSpicyPerspectiveScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
