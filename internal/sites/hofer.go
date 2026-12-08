package sites

// Hofer ports recipe_scrapers.Hofer for hofer.at and hofer.si. It inherits the
// AldiSued field implementations.
var hoferScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  aldiSuedIngredients,
		"instructions": aldiSuedInstructions,
	},
}
