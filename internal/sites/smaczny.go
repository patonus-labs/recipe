package sites

// Smaczny ports rcpr's smaczny.pl extractor. The Nuxt page publishes a schema
// Recipe, but its instructions string separates steps with CRLF and ends with a
// "Smacznego." sign-off, so the generic split leaves stray carriage returns
// and boilerplate. The override normalizes the steps and filters the sign-off.
var smacznyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": smacznyInstructions,
	},
}

func smacznyInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil || !ctx.Schema.Available() {
		return nil, false, nil
	}
	steps := ctx.Schema.StructuredInstructions()
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
