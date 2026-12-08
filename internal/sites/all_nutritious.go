//nolint:nilerr // schema/parse errors map to unavailable values
package sites

// AllNutritious ports recipe_scrapers.AllNutritious for allnutritious.com.
// Every field is a direct pass-through to the schema.org Recipe data, matching
// the upstream methods that only call self.schema.
var allNutritiousScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       allNutritiousAuthor,
		"category":     allNutritiousCategory,
		"cuisine":      allNutritiousCuisine,
		"description":  allNutritiousDescription,
		"image":        allNutritiousImage,
		"ingredients":  allNutritiousIngredients,
		"instructions": allNutritiousInstructions,
		"ratings":      allNutritiousRatings,
		"title":        allNutritiousTitle,
		"total_time":   allNutritiousTotalTime,
		"yields":       allNutritiousYields,
	},
}

func allNutritiousAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Author()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Category()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousCuisine(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Cuisine()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Description()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Image()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return []string{}, true, nil
	}
	return ctx.Schema.Ingredients(), true, nil
}

func allNutritiousInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	return ctx.Schema.Instructions(), true, nil
}

func allNutritiousRatings(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Ratings()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Title()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.TotalTime()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}

func allNutritiousYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Yields()
	if err != nil {
		return nil, true, nil
	}
	return value, true, nil
}
