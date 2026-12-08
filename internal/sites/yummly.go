package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

const yummlyIngredientSpanSelector = `span[class^=amount], span[class^=unit], span[class^=ingredient], span[class^=remainder]`

// yummlyScraper ports recipe_scrapers.Yummly for yummly.com.
var yummlyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "a.markdown-link"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return yummlyIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return yummlyInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return yummlySiteName(ctx), true, nil
		},
	},
}

func yummlyIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	lines := ctx.DOM.Selections("li.IngredientLine")
	if lines == nil || lines.Length() == 0 {
		return nil
	}
	out := make([]string, 0, lines.Length())
	lines.Each(func(_ int, line *goquery.Selection) {
		spans := line.Find(yummlyIngredientSpanSelector)
		parts := make([]string, 0, spans.Length())
		spans.Each(func(_ int, span *goquery.Selection) {
			parts = append(parts, normalize.String(span.Text()))
		})
		out = append(out, strings.Join(parts, " "))
	})
	return out
}

func yummlyInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := ctx.DOM.Selections("li.prep-step")
	if steps == nil || steps.Length() == 0 {
		return ""
	}
	parts := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		parts = append(parts, normalize.String(step.Text()))
	})
	return strings.Join(parts, "\n")
}

// yummlySiteName takes the text after the last pipe in the page title,
// falling back to the fixed value when there is no title element.
func yummlySiteName(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return "Yummly"
	}
	title := ctx.DOM.Selection("title")
	if title == nil {
		return "Yummly"
	}
	text := title.Text()
	if index := strings.LastIndex(text, "|"); index >= 0 {
		text = text[index+1:]
	}
	return strings.TrimLeftFunc(text, unicode.IsSpace)
}
