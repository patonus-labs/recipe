package sites

// LifestyleOfAFoodie ports recipe_scrapers.LifestyleOfAFoodie for
// lifestyleofafoodie.com.
var lifestyleOfAFoodieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "div.wprm-recipe-ingredient-group h4", "ul.wprm-recipe-ingredients li")
		},
	},
}
