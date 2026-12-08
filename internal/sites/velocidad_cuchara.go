package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// VelocidadCuchara ports recipe_scrapers.VelocidadCuchara for
// velocidadcuchara.com.
// Implemented fields: host, ingredient_groups, ingredients
var velocidadCucharaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return velocidadCucharaIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return velocidadCucharaIngredientGroups(ctx), true, nil
		},
	},
}

func velocidadCucharaIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".ERSIngredients li.ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if velocidadCucharaIsGroupHeader(element) {
			return
		}
		out = append(out, normalize.String(element.Text()))
	})
	return out
}

func velocidadCucharaIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	elements := ctx.DOM.Selections(".ERSIngredients li.ingredient")
	if elements == nil {
		return groups
	}
	purpose := ""
	current := []string{}
	flush := func() {
		if len(current) == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     purpose,
		})
		current = []string{}
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		text := normalize.String(element.Text())
		if velocidadCucharaIsGroupHeader(element) {
			flush()
			purpose = strings.TrimRight(text, ":")
			return
		}
		current = append(current, text)
	})
	flush()
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: velocidadCucharaIngredients(ctx)}}
	}
	return groups
}

func velocidadCucharaIsGroupHeader(element *goquery.Selection) bool {
	strong := element.Find("strong").First()
	if strong.Length() == 0 {
		return false
	}
	return normalize.String(element.Text()) == normalize.String(strong.Text())
}
