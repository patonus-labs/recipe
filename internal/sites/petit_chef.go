package sites

// PetitChef ports recipe_scrapers.PetitChef.
// Hosts: en.petitchef.com
// Implemented fields: host, ingredient_groups
var petitChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "#rd-ingredients .i-title", "#rd-ingredients .il")
		},
	},
}
