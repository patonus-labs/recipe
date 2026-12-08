package sites

import (
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// MadameCuisine ports recipe_scrapers.MadameCuisine for madamecuisine.de.
var madameCuisineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, `meta[name="author"]`, "content"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return madameCuisineRawText(ctx, "span.wprm-recipe-keyword"), true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return madameCuisineRawText(ctx, "span.wprm-recipe-cuisine"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return madameCuisineRawText(ctx, "div.wprm-recipe-summary"), true, nil
		},
		"equipment": Equipment,
		"image": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, ".wp-block-image img", "src"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return madameCuisineIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(madameCuisineInstructions(ctx), "\n"), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return madameCuisineRawText(ctx, "h2.wprm-recipe-name"), true, nil
		},
		"total_time": madameCuisineTotalTime,
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "span.wprm-recipe-servings")
		},
	},
}

func madameCuisineRawText(ctx *Context, selector string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text(selector)
}

func madameCuisineIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	items := ctx.DOM.Selections("li.wprm-recipe-ingredient")
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return out
}

func madameCuisineInstructions(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	items := ctx.DOM.Selections("div.wprm-recipe-instruction-text")
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return out
}

// madameCuisineTotalTime sums the leading numeric text of every WPRM minutes
// detail, matching upstream's int(time_element.contents[0].strip()) loop.
func madameCuisineTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	items := ctx.DOM.Selections(".wprm-recipe-details.wprm-recipe-details-minutes")
	if items == nil {
		return nil, true, nil
	}
	total := 0
	var parseErr error
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		contents := item.Contents().First()
		if contents.Length() == 0 {
			return true
		}
		minutes, err := strconv.Atoi(strings.TrimSpace(contents.Text()))
		if err != nil {
			parseErr = err
			return false
		}
		total += minutes
		return true
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	return total, true, nil
}
