package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KellysCleanKitchen ports recipe_scrapers.KellysCleanKitchen for
// kellyscleankitchen.com.
var kellysCleanKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenTime(ctx, "COOK TIME")
		},
		"description": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenDescription(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenTime(ctx, "PREP TIME")
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			title := ctx.DOM.Selection("h1.fusion-post-title")
			if title == nil {
				return "", true, nil
			}
			return normalize.String(title.Text()), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return kellysCleanKitchenTime(ctx, "TOTAL TIME")
		},
		"yields": kellysCleanKitchenYields,
	},
}

func kellysCleanKitchenTime(ctx *Context, keyword string) (any, bool, error) {
	element := kellysCleanKitchenFirstContaining(ctx, "span.white-text", keyword)
	if element == nil {
		return nil, true, nil
	}
	parts := strings.Split(element.Text(), ":")
	if len(parts) < 2 {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(parts[1])
	if err != nil || !ok {
		return nil, true, err
	}
	return minutes, true, nil
}

func kellysCleanKitchenYields(ctx *Context) (any, bool, error) {
	element := kellysCleanKitchenFirstContaining(ctx, "div.fusion-li-item-content", "SERVINGS")
	if element == nil {
		return nil, true, nil
	}
	parts := strings.Split(element.Text(), ":")
	if len(parts) < 2 {
		return nil, true, nil
	}
	value, err := normalize.Yields(parts[1])
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func kellysCleanKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	heading := ctx.DOM.Selection("h3[id^='ingredients']")
	if heading == nil {
		return out
	}
	list := kellysCleanKitchenFindNext(heading, "ul")
	if list == nil {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func kellysCleanKitchenInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	out := []string{}
	ctx.DOM.Selections(".recipe-steps").Each(func(_ int, step *goquery.Selection) {
		paragraph := kellysCleanKitchenFindNext(step, "p")
		if paragraph == nil {
			return
		}
		if text := normalize.String(paragraph.Text()); text != "" {
			out = append(out, text)
		}
	})
	return strings.Join(out, "\n")
}

func kellysCleanKitchenDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	heading := ctx.DOM.Selection("h1")
	if heading == nil {
		return ""
	}
	paragraph := kellysCleanKitchenFindNext(heading, "p")
	if paragraph == nil {
		return ""
	}
	return normalize.String(paragraph.Text())
}

func kellysCleanKitchenFirstContaining(ctx *Context, selector, keyword string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var found *goquery.Selection
	ctx.DOM.Selections(selector).EachWithBreak(func(_ int, element *goquery.Selection) bool {
		if !strings.Contains(element.Text(), keyword) {
			return true
		}
		found = element
		return false
	})
	return found
}

// kellysCleanKitchenFindNext finds the first following element matching the
// selector, including descendants of following siblings, like find_next.
func kellysCleanKitchenFindNext(start *goquery.Selection, selector string) *goquery.Selection {
	for node := start; node != nil && node.Length() > 0; node = node.Parent() {
		var found *goquery.Selection
		node.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if sibling.Is(selector) {
				found = sibling
				return false
			}
			match := sibling.Find(selector).First()
			if match.Length() > 0 {
				found = match
				return false
			}
			return true
		})
		if found != nil {
			return found
		}
	}
	return nil
}
