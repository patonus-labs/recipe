package sites

// persnicketyPlatesScraper ports recipe_scrapers.PersnicketyPlates.
var persnicketyPlatesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
