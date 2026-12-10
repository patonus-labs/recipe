package sites

import "strings"

// FranzoesischKochen ports recipe_scrapers.FranzoesischKochen for
// franzoesischkochen.de.
var franzoesischKochenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[name='author']", "content"), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return "", true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return franzoesischKochenInstructions(ctx), true, nil
		},
	},
}

func franzoesischKochenInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	instructions := ctx.Schema.Instructions()
	filtered := make([]string, 0)
	for line := range strings.SplitSeq(instructions, "\n") {
		if strings.HasPrefix(line, "Schritt") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
