package sites

import (
	"errors"
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// Rezeptwelt ports recipe_scrapers.Rezeptwelt for rezeptwelt.de.
var rezeptweltScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || ctx.DOM.Selection("span#viewRecipeAuthor") == nil {
				return nil, true, errors.New("rezeptwelt: author not found")
			}
			return Text(ctx, "span#viewRecipeAuthor"), true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return rezeptweltCuisine(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return rezeptweltDescription(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return rezeptweltInstructions(ctx), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:locale']", "content"), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Rezeptwelt", true, nil
		},
	},
}

// rezeptweltCuisine mirrors the upstream method's SchemaOrgException catch.
func rezeptweltCuisine(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	value, err := ctx.Schema.Cuisine()
	if err != nil {
		return ""
	}
	return value
}

func rezeptweltDescription(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	value, err := ctx.Schema.Description()
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(value, " Mehr Thermomix ® Rezepte auf www.rezeptwelt.de", "")
}

// rezeptweltInstructions joins every paragraph text inside the preparation
// container, dropping paragraphs that normalize to an empty string.
func rezeptweltInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	paragraphs := ctx.DOM.Texts("#preparationSteps p")
	steps := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		if text := normalize.String(paragraph); text != "" {
			steps = append(steps, text)
		}
	}
	return strings.Join(steps, "\n")
}
