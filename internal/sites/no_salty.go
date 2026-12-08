package sites

// NoSalty ports recipe_scrapers.NoSalty.
// Hosts: nosalty.hu
// Implemented fields: host, ingredient_groups
var noSaltyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".p-recipe__ingredients .m-list__title",
				".p-recipe__ingredients .m-list__item",
			)
		},
	},
}
