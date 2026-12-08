package sites

import "strings"

// McCormick ports recipe_scrapers.McCormick for mccormick.com.
var mcCormickScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".recipe-about-list .substitutions-title",
				".recipe-about-list li:not(.substitutions-title):not(.substitutions-content li)",
			)
		},
		"instructions": mcCormickInstructions,
	},
}

// mcCormickInstructions drops schema instruction lines that start with "step".
func mcCormickInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if !strings.HasPrefix(strings.ToLower(line), "step") {
			filtered = append(filtered, line)
		}
	}
	return strings.Join(filtered, "\n"), true, nil
}
