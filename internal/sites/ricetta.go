package sites

import "strings"

// Ricetta ports recipe_scrapers.Ricetta for ricetta.it.
var ricettaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Ricetta.it", true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return ricettaInstructions(ctx), true, nil
		},
	},
}

func ricettaInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	var instructions []string
	current := ""
	for sentence := range strings.SplitSeq(ctx.Schema.Instructions(), ".") {
		if strings.TrimSpace(sentence) != "" {
			current += sentence + "."
		}
		if strings.Contains(sentence, "[") && strings.Contains(sentence, "]") {
			instructions = append(instructions, strings.TrimLeft(current, " "))
			current = ""
		}
	}
	if current != "" {
		instructions = append(instructions, strings.TrimLeft(current, " "))
	}
	return strings.Join(instructions, "\n")
}
