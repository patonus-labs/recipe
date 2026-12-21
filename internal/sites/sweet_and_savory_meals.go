package sites

// SweetAndSavoryMeals registers sweetandsavorymeals.com as a supported site.
// The page publishes schema data that the generic pipeline already extracts;
// no field override is needed.
var sweetAndSavoryMealsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": schemaStructuredInstructions,
	},
}
