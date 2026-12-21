package sites

// DeliciousAU registers delicious.com.au as a supported site. The page
// publishes schema data that the generic pipeline already extracts, but some
// posts name their HowToStep entries ("Step 1", ...); the override keeps the
// structured steps so the flat instruction list contains only step text.
var deliciousAUScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": deliciousAUInstructions,
	},
}

func deliciousAUInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	steps := ctx.Schema.StructuredInstructions()
	if len(steps) == 0 {
		return nil, false, nil
	}
	steps = filterNoiseSteps(steps)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}
