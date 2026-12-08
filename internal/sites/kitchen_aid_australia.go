package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KitchenAidAustralia ports recipe_scrapers.KitchenAidAustralia for
// kitchenaid.com.au.
// Implemented fields: host, ingredient_groups, ingredients, instructions, instructions_list, total_time, yields
var kitchenAidAustraliaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return kitchenAidAustraliaIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kitchenAidAustraliaIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(kitchenAidAustraliaInstructionsList(ctx), "\n"), true, nil
		},
		"instructions_list": func(ctx *Context) (any, bool, error) {
			return kitchenAidAustraliaInstructionsList(ctx), true, nil
		},
		"total_time": kitchenAidAustraliaTotalTime,
		"yields":     kitchenAidAustraliaYields,
	},
}

func kitchenAidAustraliaRecipe(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("article")
}

func kitchenAidAustraliaSummary(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("div.blogRecipe-summary")
}

func kitchenAidAustraliaLeftPanel(ctx *Context) *goquery.Selection {
	recipe := kitchenAidAustraliaRecipe(ctx)
	if recipe == nil {
		return nil
	}
	return recipe.Find("div.leftPanel").First()
}

func kitchenAidAustraliaRightPanel(ctx *Context) *goquery.Selection {
	recipe := kitchenAidAustraliaRecipe(ctx)
	if recipe == nil {
		return nil
	}
	return recipe.Find("div.rightPanel").First()
}

// kitchenAidAustraliaParseList returns the raw text of every li descendant.
func kitchenAidAustraliaParseList(container *goquery.Selection) []string {
	out := []string{}
	if container == nil {
		return out
	}
	items := container.Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item.Text())
	})
	return out
}

func kitchenAidAustraliaSummaryValue(ctx *Context, label string) string {
	summary := kitchenAidAustraliaSummary(ctx)
	if summary == nil {
		return ""
	}
	var value string
	strongs := summary.Find("strong")
	strongs.EachWithBreak(func(_ int, strong *goquery.Selection) bool {
		if strong.Text() != label {
			return true
		}
		paragraph := strong.NextAllFiltered("p").First()
		if paragraph.Length() > 0 {
			value = paragraph.Text()
		}
		return false
	})
	return value
}

func kitchenAidAustraliaYields(ctx *Context) (any, bool, error) {
	return kitchenAidAustraliaSummaryValue(ctx, "Makes"), true, nil
}

func kitchenAidAustraliaTotalTime(ctx *Context) (any, bool, error) {
	summary := kitchenAidAustraliaSummary(ctx)
	if summary == nil {
		return nil, true, nil
	}
	var last *goquery.Selection
	strongs := summary.Find("strong")
	strongs.Each(func(_ int, strong *goquery.Selection) {
		if strings.Contains(strings.ToLower(strong.Text()), "time") {
			last = strong
		}
	})
	if last == nil {
		return nil, true, nil
	}
	paragraph := last.NextAllFiltered("p").First()
	if paragraph.Length() == 0 {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(paragraph.Text())
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return minutes, true, nil
}

func kitchenAidAustraliaIngredients(ctx *Context) []string {
	return kitchenAidAustraliaParseList(kitchenAidAustraliaLeftPanel(ctx))
}

func kitchenAidAustraliaIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	leftPanel := kitchenAidAustraliaLeftPanel(ctx)
	if leftPanel == nil {
		return groups
	}
	headings := leftPanel.Find("h2")
	headings.Each(func(_ int, heading *goquery.Selection) {
		ul := heading.NextAllFiltered("ul").First()
		if ul.Length() == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: kitchenAidAustraliaParseList(ul),
			Purpose:     heading.Text(),
		})
	})
	return groups
}

func kitchenAidAustraliaInstructionsList(ctx *Context) []string {
	return kitchenAidAustraliaParseList(kitchenAidAustraliaRightPanel(ctx))
}
