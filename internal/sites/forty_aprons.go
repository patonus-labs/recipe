package sites

// FortyAprons ports recipe_scrapers.FortyAprons for 40aprons.com.
var fortyApronsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "h4.wprm-recipe-group-name", "li.wprm-recipe-ingredient")
		},
	},
}
