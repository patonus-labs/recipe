package sites

import "github.com/patonus-labs/recipe/internal/grouping"

// ADozenSundays ports recipe_scrapers.ADozenSundays for adozensundays.com.
var aDozenSundaysScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment":         Equipment,
		"ingredient_groups": adoSundaysIngredientGroups,
	},
}

// adoSundaysIngredientGroups ports the upstream single-group purpose quirk.
func adoSundaysIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(ctx, ".wprm-recipe-ingredient-group h4", ".wprm-recipe-ingredient")
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if !ok {
		return value, true, nil
	}
	if len(groups) == 1 {
		groups[0].Purpose = ""
	}
	return groups, true, nil
}
