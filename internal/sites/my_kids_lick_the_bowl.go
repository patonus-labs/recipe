package sites

// MyKidsLickTheBowl ports recipe_scrapers.mykidslickthebowl.
// Hosts: mykidslickthebowl.com
// Implemented fields: equipment, host
var myKidsLickTheBowlScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
