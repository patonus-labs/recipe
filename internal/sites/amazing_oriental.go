package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// AmazingOriental ports recipe_scrapers.AmazingOriental for
// amazingoriental.com.
var amazingOrientalScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     amazingOrientalCategory,
		"cuisine":      amazingOrientalCuisine,
		"ingredients":  amazingOrientalIngredients,
		"instructions": amazingOrientalInstructions,
		"title":        amazingOrientalTitle,
		"total_time":   amazingOrientalTotalTime,
		"yields":       amazingOrientalYields,
	},
}

func amazingOrientalTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	title := ctx.DOM.Selection("h1")
	if title == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	return title.Text(), true, nil
}

func amazingOrientalCategory(ctx *Context) (any, bool, error) {
	value, err := amazingOrientalFirstText(ctx, "div.recipe-info .meal-type")
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func amazingOrientalCuisine(ctx *Context) (any, bool, error) {
	value, err := amazingOrientalFirstText(ctx, "div.sidebar span.category")
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func amazingOrientalTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	value := ctx.DOM.Selection("dl.prepare-time dd")
	if value == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	minutes, ok, err := normalize.Minutes(value.Text())
	if err != nil || !ok {
		return nil, true, err
	}
	return minutes, true, nil
}

func amazingOrientalYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	value := ctx.DOM.Selection(".person-amount")
	if value == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	yields, err := normalize.Yields(value.Text())
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func amazingOrientalIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out, true, nil
	}
	elements := ctx.DOM.Selections(".sidebar .ingredients-wrap ul li")
	if elements == nil {
		return out, true, nil
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		out = append(out, strings.Join(strings.Fields(element.Text()), " "))
	})
	return out, true, nil
}

func amazingOrientalInstructions(ctx *Context) (any, bool, error) {
	lines := []string{}
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	elements := ctx.DOM.Selections(".main-wrap ul li")
	if elements == nil {
		return "", true, nil
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		lines = append(lines, element.Text())
	})
	return strings.Join(lines, "\n"), true, nil
}

func amazingOrientalFirstText(ctx *Context, selector string) (string, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", normalize.ErrElementNotFound
	}
	value := ctx.DOM.Selection(selector)
	if value == nil {
		return "", normalize.ErrElementNotFound
	}
	return value.Text(), nil
}
