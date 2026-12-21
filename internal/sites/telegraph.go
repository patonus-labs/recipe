package sites

import "regexp"

// Telegraph ports rcpr's telegraph.co.uk extractor. The page publishes schema
// Recipe data for the main fields; the recipe category comes from the site
// breadcrumb and the schema's generic "Step N" names are dropped.
var telegraphScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     telegraphCategory,
		"instructions": telegraphInstructions,
	},
}

var telegraphStepName = regexp.MustCompile(`^Step \d+$`)

func telegraphCategory(ctx *Context) (any, bool, error) {
	for _, selector := range []string{
		".site-header__breadcrumbs a.secondary-or-tertiary-channel-name",
		".site-header__breadcrumbs a[data-test='secondary-or-tertiary-channel-name']",
		".site-header__breadcrumbs a[data-test='secondary-channel-name']",
	} {
		if value := Text(ctx, selector); value != "" {
			return []string{value}, true, nil
		}
	}
	return nil, false, nil
}

func telegraphInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	steps := ctx.Schema.StructuredInstructions()
	if len(steps) == 0 {
		return nil, false, nil
	}
	for i := range steps {
		if telegraphStepName.MatchString(steps[i].Name) {
			steps[i].Name = ""
		}
	}
	return filterNoiseSteps(steps), true, nil
}
