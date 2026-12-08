package sites

// OneHundredOneCookBooks ports recipe_scrapers.OneHundredOneCookBooks for
// 101cookbooks.com.
var oneHundredOneCookBooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".cb101-recipe-ingredient-group-name", ".cb101-recipe-ingredient")
		},
	},
}
