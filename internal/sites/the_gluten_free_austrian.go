package sites

import "github.com/patonus-labs/recipe/internal/grouping"

// TheGlutenFreeAustrian ports recipe_scrapers.TheGlutenFreeAustrian for
// theglutenfreeaustrian.com.
var theGlutenFreeAustrianScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": theGlutenFreeAustrianIngredientGroups,
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, ".mv-create-title-wrap .mv-create-yield")
		},
	},
}

func theGlutenFreeAustrianIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients ul li")
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if !ok {
		return value, handled, nil
	}

	schemaTitle := ""
	if ctx != nil && ctx.Schema != nil {
		if title, titleErr := ctx.Schema.Title(); titleErr == nil {
			schemaTitle = title
		}
	}
	for i := range groups {
		if groups[i].Purpose == schemaTitle {
			groups[i].Purpose = ""
		}
	}
	return groups, true, nil
}
