package sites

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Woop ports recipe_scrapers.Woop for woop.co.nz.
// Implemented fields: host, ingredients, instructions, nutrients, title, total_time, yields
var woopScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return woopIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return woopInstructions(ctx), true, nil
		},
		"nutrients": woopNutrients,
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, `meta[property="og:title"]`, "content")), true, nil
		},
		"total_time": woopTotalTime,
		"yields":     woopYields,
	},
}

func woopFirst(ctx *Context, selector string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection(selector)
}

func woopIngredients(ctx *Context) []string {
	out := []string{}
	div := woopFirst(ctx, "div.ingredients")
	if div == nil {
		return out
	}
	items := div.Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Text() == "" {
			return
		}
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func woopInstructions(ctx *Context) string {
	div := woopFirst(ctx, "div.cooking-instructions")
	if div == nil {
		return ""
	}
	normalized := []string{}
	items := div.Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		normalized = append(normalized, normalize.String(item.Text()))
	})
	parts := make([]string, 0, len(normalized))
	for _, value := range normalized {
		if value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, "\n")
}

func woopNutrients(ctx *Context) (any, bool, error) {
	out := map[string]string{}
	div := woopFirst(ctx, "div.nutritional-info")
	if div == nil {
		return out, true, nil
	}
	items := div.Find("li")
	var splitErr error
	items.Each(func(_ int, item *goquery.Selection) {
		if splitErr != nil {
			return
		}
		parts := strings.Split(item.Text(), ":")
		if len(parts) != 2 {
			splitErr = fmt.Errorf("woop: nutrient %q does not contain exactly one colon", item.Text())
			return
		}
		out[normalize.String(parts[0])] = normalize.String(parts[1])
	})
	if splitErr != nil {
		return nil, true, splitErr
	}
	return out, true, nil
}

func woopTotalTime(ctx *Context) (any, bool, error) {
	div := woopFirst(ctx, "div.cook-time")
	if div == nil {
		return nil, true, nil
	}
	paragraph := div.Find("p").First()
	if paragraph.Length() == 0 {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(paragraph.Text())
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return minutes, true, nil
}

func woopYields(ctx *Context) (any, bool, error) {
	div := woopFirst(ctx, "div.serving-amount")
	if div == nil {
		return nil, true, nil
	}
	value := div.Find("div.value").First()
	if value.Length() == 0 {
		return nil, true, nil
	}
	yields, err := normalize.Yields(value.Text())
	if err != nil {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return yields, true, nil
}
