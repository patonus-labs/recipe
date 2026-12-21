package sites

// YepRecipes registers yeprecipes.com as a supported site. The page publishes
// schema Recipe data that the generic pipeline already extracts; no field
// override is needed.
var yepRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
