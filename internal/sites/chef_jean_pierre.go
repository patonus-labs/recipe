package sites

// chefJeanPierreScraper ports recipe_scrapers.ChefJeanPierre.
var chefJeanPierreScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
