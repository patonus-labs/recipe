package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// EditionsLarousse ports recipe_scrapers.EditionsLarousse for
// editions-larousse.fr.
var editionsLarousseScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Larousse", true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return editionsLarousseEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".Ingredients h2", ".Ingredients li, .Ingredients p")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return editionsLarousseIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return editionsLarousseInstructions(ctx), true, nil
		},
	},
}

func editionsLarousseIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections("div.Ingredients ul li, div.Ingredients div.Contents p")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		text := normalize.String(element.Text())
		if text != "" {
			out = append(out, text)
		}
	})
	return out
}

func editionsLarousseEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	seen := map[string]bool{}
	ctx.DOM.Selections("div.Equipment div.Contents p").Each(func(_ int, element *goquery.Selection) {
		text := normalize.String(element.Text())
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		out = append(out, text)
	})
	return out
}

func editionsLarousseInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	ctx.DOM.Selections("div.Step div.Contents").Each(func(_ int, container *goquery.Selection) {
		paragraphs := container.Find("p")
		if paragraphs.Length() == 0 {
			paragraphs = container
		}
		paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
			text := normalize.String(paragraph.Text())
			if strings.HasPrefix(text, "* ") {
				text = strings.TrimSpace(text[2:])
			}
			if text != "" {
				steps = append(steps, text)
			}
		})
	})
	return strings.Join(steps, "\n")
}
