package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// OttolenghiBooks ports recipe_scrapers.OttolenghiBooks for
// books.ottolenghi.co.uk.
var ottolenghiBooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Ottolenghi", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksCategory(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksDescription(ctx), true, nil
		},
		"dietary_restrictions": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksDietaryRestrictions(ctx), true, nil
		},
		"ingredient_groups": ottolenghiBooksIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksKeywords(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return ottolenghiBooksTitle(ctx), true, nil
		},
		"yields": ottolenghiBooksYields,
	},
}

var ottolenghiBooksYieldReplacements = []struct {
	pattern *regexp.Regexp
	number  string
}{
	{regexp.MustCompile(`\bone\b`), "1"},
	{regexp.MustCompile(`\btwo\b`), "2"},
	{regexp.MustCompile(`\bthree\b`), "3"},
	{regexp.MustCompile(`\bfour\b`), "4"},
	{regexp.MustCompile(`\bfive\b`), "5"},
	{regexp.MustCompile(`\bsix\b`), "6"},
	{regexp.MustCompile(`\bseven\b`), "7"},
	{regexp.MustCompile(`\beight\b`), "8"},
	{regexp.MustCompile(`\bnine\b`), "9"},
	{regexp.MustCompile(`\bten\b`), "10"},
	{regexp.MustCompile(`\beleven\b`), "11"},
	{regexp.MustCompile(`\btwelve\b`), "12"},
	{regexp.MustCompile(`\bthirteen\b`), "13"},
	{regexp.MustCompile(`\bfourteen\b`), "14"},
	{regexp.MustCompile(`\bfifteen\b`), "15"},
	{regexp.MustCompile(`\bsixteen\b`), "16"},
	{regexp.MustCompile(`\bseventeen\b`), "17"},
	{regexp.MustCompile(`\beighteen\b`), "18"},
	{regexp.MustCompile(`\bnineteen\b`), "19"},
	{regexp.MustCompile(`\btwenty\b`), "20"},
}

func ottolenghiBooksTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	title := ctx.DOM.Selection("h1")
	if title == nil {
		return ""
	}
	return normalize.String(title.Text())
}

// ottolenghiBooksYields rewrites spelled-out numbers before parsing the yield.
func ottolenghiBooksYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	element := ctx.DOM.Selection(`[itemprop="recipeYield"]`)
	if element == nil {
		return nil, true, nil
	}
	text := strings.ToLower(element.Text())
	for _, replacement := range ottolenghiBooksYieldReplacements {
		text = replacement.pattern.ReplaceAllString(text, replacement.number)
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

// ottolenghiBooksIngredients normalizes every list item in the recipe aside,
// removing the quantity/name separator.
func ottolenghiBooksIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	aside := ctx.DOM.Selection(".recipe__aside")
	if aside == nil {
		return out
	}
	aside.Find("li").Each(func(_ int, item *goquery.Selection) {
		text := strings.ReplaceAll(item.Text(), " - ", " ")
		out = append(out, normalize.String(text))
	})
	return out
}

// ottolenghiBooksIngredientGroups groups only within the recipe aside, as
// upstream passes that element as the selection root.
func ottolenghiBooksIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := []string(nil)
	if ctx != nil {
		ingredients = ctx.Ingredients
	}
	if ingredients == nil {
		ingredients = ottolenghiBooksIngredients(ctx)
	}
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{}, true, nil
	}
	aside := ctx.DOM.Selection(".recipe__aside")
	if aside == nil {
		return []grouping.Group{}, true, nil
	}
	html, err := goquery.OuterHtml(aside)
	if err != nil {
		return nil, true, err
	}
	groups, err := grouping.WithSelectors(ingredients, []byte(html), "h3", "li")
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

func ottolenghiBooksInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	recipe := ctx.DOM.Selection(".recipe-list")
	if recipe == nil {
		return ""
	}
	steps := []string{}
	recipe.Find("li").Each(func(_ int, item *goquery.Selection) {
		steps = append(steps, normalize.String(item.Text()))
	})
	return strings.Join(steps, "\n")
}

func ottolenghiBooksDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	recipe := ctx.DOM.Selection(".recipe")
	if recipe == nil {
		return ""
	}
	paragraphs := []string{}
	recipe.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		paragraphs = append(paragraphs, normalize.String(paragraph.Text()))
	})
	return strings.Join(paragraphs, "\n")
}

func ottolenghiBooksDietaryRestrictions(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	types := ctx.DOM.Selection(".recipe__types")
	if types == nil {
		return out
	}
	types.Find(`a[href^='/simple/'], a[href^='/sweet/']`).Each(func(_ int, diet *goquery.Selection) {
		out = append(out, normalize.String(strings.ToLower(diet.Text())))
	})
	return out
}

// ottolenghiBooksKeywords combines "Simple" book icons with the non-diet type
// links, keeping upstream's order.
func ottolenghiBooksKeywords(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	icons := ctx.DOM.Selections(".simple-icon")
	if icons != nil {
		icons.Each(func(_ int, icon *goquery.Selection) {
			text := strings.ReplaceAll(icon.Text(), "Simple ", "")
			out = append(out, normalize.String(text))
		})
	}
	types := ctx.DOM.Selection(".recipe__types")
	if types == nil {
		return out
	}
	types.Find(`a:not([href^='/simple/']):not([href^='/sweet/'])`).Each(func(_ int, keyword *goquery.Selection) {
		out = append(out, normalize.String(keyword.Text()))
	})
	return out
}

func ottolenghiBooksCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	meta := ctx.DOM.Selection(".recipe-meta")
	if meta == nil {
		return ""
	}
	return normalize.String(meta.Text())
}
