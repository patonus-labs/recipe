package sites

// TheSpiceTrain ports recipe_scrapers.thespicetrain.
// Hosts: thespicetrain.com
// Implemented fields: equipment, host
var theSpiceTrainScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
