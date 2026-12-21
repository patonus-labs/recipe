package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// MojeGotowanie registers mojegotowanie.pl as a supported site. The page
// publishes schema.org Recipe data; the only override cleans the stray "of"
// separator the site emits between each quantity and ingredient name.
var mojeGotowanieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  mojeGotowanieIngredients,
		"instructions": schemaStructuredInstructions,
	},
}

func mojeGotowanieIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	values := ctx.Schema.Ingredients()
	if len(values) == 0 {
		return nil, false, nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		cleaned := normalize.String(strings.ReplaceAll(value, " of ", " "))
		if cleaned != "" {
			out = append(out, cleaned)
		}
	}
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}
