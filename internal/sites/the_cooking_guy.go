package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// theCookingGuyScraper ports recipe_scrapers.TheCookingGuy for
// thecookingguy.com.
var theCookingGuyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			value, ok := theCookingGuyDescription(ctx)
			if !ok {
				return nil, true, errors.New("thecookingguy: description not found")
			}
			return value, true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return theCookingGuyIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return theCookingGuyIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return theCookingGuyInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Sam The Cooking Guy", true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": theCookingGuyYields,
	},
}

func theCookingGuyIngredientsContainer(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("div.w-layout-vflex.card-text-holder.ingredients")
}

func theCookingGuyIngredients(ctx *Context) []string {
	out := []string{}
	container := theCookingGuyIngredientsContainer(ctx)
	if container == nil {
		return out
	}
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func theCookingGuyIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	container := theCookingGuyIngredientsContainer(ctx)
	if container == nil {
		return groups
	}

	ungrouped := []string{}
	container.Find("ul").Each(func(_ int, list *goquery.Selection) {
		items := []string{}
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			items = append(items, normalize.String(item.Text()))
		})

		previous := list.Prev()
		if previous.Length() > 0 && goquery.NodeName(previous) == "p" {
			strong := previous.Find("strong").First()
			if strong.Length() > 0 {
				groups = append(groups, grouping.Group{
					Ingredients: items,
					Purpose:     normalize.String(strong.Text()),
				})
				return
			}
		}
		ungrouped = append(ungrouped, items...)
	})

	if len(ungrouped) > 0 {
		groups = append(groups, grouping.Group{Ingredients: ungrouped})
	}
	return groups
}

func theCookingGuyDescription(ctx *Context) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	container := ctx.DOM.Selection("div.richintro.w-richtext")
	if container == nil {
		return "", false
	}
	paragraph := container.Find("p").First()
	if paragraph.Length() == 0 {
		return "", false
	}
	return normalize.String(paragraph.Text()), true
}

func theCookingGuyInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.w-layout-vflex.card-text-holder.directions")
	if container == nil {
		return ""
	}
	inner := container.Find("div").First()
	if inner.Length() == 0 {
		return ""
	}

	lines := []string{}
	inner.Children().Each(func(_ int, child *goquery.Selection) {
		if child.Length() == 0 {
			return
		}
		switch goquery.NodeName(child) {
		case "p":
			strong := child.Find("strong").First()
			if strong.Length() > 0 && strings.TrimSpace(theCookingGuyASCII(strong.Text())) != "" {
				lines = append(lines, normalize.String(strong.Text()))
			}
		case "ol":
			child.Find("li").Each(func(_ int, item *goquery.Selection) {
				lines = append(lines, normalize.String(item.Text()))
			})
		}
	})
	return strings.Join(lines, "\n")
}

// theCookingGuyASCII mirrors str.encode("ascii", "ignore"): non-ASCII runes
// are dropped before the emptiness check.
func theCookingGuyASCII(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))
	for _, r := range text {
		if r <= 0x7f {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func theCookingGuyYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	element := ctx.DOM.Selection("div.text-block-7")
	if element == nil {
		return nil, true, nil
	}
	yields, err := normalize.Yields(element.Text())
	if err != nil {
		return nil, true, nil //nolint:nilerr // upstream raises when no yield is parseable
	}
	return yields, true, nil
}
