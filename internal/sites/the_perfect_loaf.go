package sites

// ThePerfectLoaf registers theperfectloaf.com as a supported site. The page
// publishes schema.org Recipe data that the generic pipeline already extracts.
// Its recipe instructions carry separate step names in schema, so instructions
// are overridden to preserve them as structured step names without exposing
// them as extra flat instruction lines.
var thePerfectLoafScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": thePerfectLoafInstructions,
	},
}

func thePerfectLoafInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	steps := ctx.Schema.StructuredInstructions()
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
