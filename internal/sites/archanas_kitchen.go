package sites

// ArchanasKitchen ports recipe_scrapers.ArchanasKitchen for archanaskitchen.com.
var archanasKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredientssubtitle", "li[itemprop='ingredients']")
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.OpenGraph == nil {
				return nil, false, nil
			}
			name, err := ctx.OpenGraph.SiteName()
			if err != nil {
				return nil, false, nil
			}
			return name, true, nil
		},
	},
}
