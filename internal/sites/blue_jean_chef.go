package sites

// BlueJeanChef ports recipe_scrapers.BlueJeanChef for bluejeanchef.com.
var blueJeanChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-ingredient-group h5", ".wprm-recipe-ingredients li")
		},
	},
}
