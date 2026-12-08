package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// simplyCookitScraper ports recipe_scrapers.SimplyCookit for
// simply-cookit.com.
var simplyCookitScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": simplyCookitIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return simplyCookitIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || ctx.DOM.Selection("ul.recipe_steps") == nil {
				return nil, true, errors.New("simplycookit: instructions not found")
			}
			return simplyCookitInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Simply Cookit", true, nil
		},
	},
}

func simplyCookitIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	list := ctx.DOM.Selection("ul.recipe_ingredients")
	if list == nil {
		return nil
	}
	items := list.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Find("h3").Length() > 0 {
			return
		}
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

// simplyCookitIngredientGroups walks the ingredient list, using h3 elements as
// group headings. Ingredients before the first heading form an unnamed group.
func simplyCookitIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var groups []grouping.Group
	var current *grouping.Group

	for _, item := range simplyCookitItemSelections(ctx) {
		heading := item.Find("h3").First()
		if heading.Length() > 0 {
			if current != nil {
				groups = append(groups, *current)
			}
			current = &grouping.Group{Purpose: normalize.String(heading.Text())}
			continue
		}
		text := normalize.String(item.Text())
		if text == "" {
			continue
		}
		if current != nil {
			current.Ingredients = append(current.Ingredients, text)
			continue
		}
		if len(groups) == 0 {
			groups = append(groups, grouping.Group{})
		}
		groups[0].Ingredients = append(groups[0].Ingredients, text)
	}
	if current != nil {
		groups = append(groups, *current)
	}
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: simplyCookitIngredients(ctx)}}, true, nil
	}
	return groups, true, nil
}

func simplyCookitItemSelections(ctx *Context) []*goquery.Selection {
	list := ctx.DOM.Selection("ul.recipe_ingredients")
	if list == nil {
		return nil
	}
	items := list.Find("li")
	out := make([]*goquery.Selection, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item)
	})
	return out
}

// simplyCookitInstructions joins the step list after clearing the number
// badge span from each step.
func simplyCookitInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	list := ctx.DOM.Selection("ul.recipe_steps")
	if list == nil {
		return ""
	}
	var lines []string
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		lines = append(lines, normalize.String(simplyCookitTextWithoutNumber(item)))
	})
	return strings.Join(lines, "\n")
}

// simplyCookitTextWithoutNumber mirrors clearing the first span.number before
// reading the list item text.
func simplyCookitTextWithoutNumber(item *goquery.Selection) string {
	var text strings.Builder
	clearedNumber := false
	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				text.WriteString(child.Text())
				return
			}
			if !clearedNumber && child.Is("span.number") {
				clearedNumber = true
				return
			}
			walk(child)
		})
	}
	walk(item)
	return text.String()
}
