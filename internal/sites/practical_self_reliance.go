package sites

// PracticalSelfReliance ports recipe_scrapers.PracticalSelfReliance for
// practicalselfreliance.com. It inherits CreativeCanning, which is a WPRMMixin.
var practicalSelfRelianceScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
