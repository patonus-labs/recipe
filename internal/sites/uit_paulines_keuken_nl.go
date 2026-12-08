package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// UitPaulinesKeukenNL ports recipe_scrapers.UitPaulinesKeukenNL for
// uitpaulineskeuken.nl.
var uitPaulinesKeukenNLScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return uitPaulinesKeukenNLDescription(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "#ingredienten > h2", "#ingredienten > ul > li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return uitPaulinesKeukenNLIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return uitPaulinesKeukenNLInstructions(ctx), true, nil
		},
	},
}

func uitPaulinesKeukenNLIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("#ingredienten li").Each(func(_ int, ingredient *goquery.Selection) {
		out = append(out, normalize.String(ingredient.Text()))
	})
	return out
}

func uitPaulinesKeukenNLInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.preparation-list")
	if container == nil {
		return ""
	}
	out := []string{}
	container.Find("p").Each(func(_ int, instruction *goquery.Selection) {
		out = append(out, normalize.String(instruction.Text()))
	})
	return strings.Join(out, "\n")
}

// uitPaulinesKeukenNLDescription takes the first element after the description
// section's opening tag, matching BeautifulSoup's find_next(name=True).
func uitPaulinesKeukenNLDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	article := ctx.DOM.Selection("article.single-recipe")
	if article == nil {
		return ""
	}
	section := article.Find("section.text").First()
	if section.Length() == 0 {
		return ""
	}
	next := section.Children().First()
	if next.Length() == 0 {
		next = section.NextAll().First()
	}
	if next.Length() == 0 {
		return ""
	}
	return normalize.String(next.Text())
}
