package sites

// HowToCook ports recipe_scrapers.HowToCook for howtocook.recipes.
var howToCookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
