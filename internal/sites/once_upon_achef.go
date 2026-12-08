package sites

// OnceUponAChef ports recipe_scrapers.OnceUponAChef for onceuponachef.com.
var onceUponAChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.postauthor"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients h4", "li.ingredient")
		},
	},
}
