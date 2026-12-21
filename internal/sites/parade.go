package sites

import "github.com/patonus-labs/recipe/internal/normalize"

// Parade registers parade.com as a supported site. Recipe pages publish
// schema.org Recipe data, but newer /recipes/ pages leave the Recipe
// description and category blank; those fields fall back to the page metadata.
var paradeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":    paradeCategory,
		"description": paradeDescription,
	},
}

func paradeDescription(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Description(); err == nil {
			if value = normalize.String(value); value != "" {
				return value, true, nil
			}
		}
	}
	if ctx != nil && ctx.DOM != nil {
		for _, selector := range []string{
			`meta[name="description"]`,
			`meta[property="og:description"]`,
		} {
			if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
				return value, true, nil
			}
		}
	}
	return "", true, nil
}

func paradeCategory(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Category(); err == nil {
			if value = normalize.String(value); value != "" {
				return value, true, nil
			}
		}
	}
	if ctx != nil && ctx.DOM != nil {
		if value := normalize.String(Attr(ctx, `meta[property="article:section"]`, "content")); value != "" {
			return value, true, nil
		}
	}
	return "", true, nil
}
