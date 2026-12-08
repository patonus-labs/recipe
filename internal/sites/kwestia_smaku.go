package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KwestiaSmaku ports recipe_scrapers.KwestiaSmaku for kwestiasmaku.com.
var kwestiaSmakuScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"total_time": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields":       kwestiaSmakuYields,
		"image":        kwestiaSmakuImage,
		"ingredients":  kwestiaSmakuIngredients,
		"instructions": kwestiaSmakuInstructions,
	},
}

func kwestiaSmakuYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has("div.field-name-field-ilosc-porcji") {
		return nil, true, nil
	}
	value, err := normalize.Yields(ctx.DOM.Text("div.field-name-field-ilosc-porcji"))
	if err != nil {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return value, true, nil
}

func kwestiaSmakuImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	image := ctx.DOM.Selection("div.view-zdjecia li.first img")
	if image == nil {
		return nil, true, nil
	}
	src, ok := image.Attr("src")
	if !ok {
		return nil, true, nil
	}
	return src, true, nil
}

func kwestiaSmakuIngredients(ctx *Context) (any, bool, error) {
	return kwestiaSmakuList(ctx, "div.field-name-field-skladniki"), true, nil
}

func kwestiaSmakuInstructions(ctx *Context) (any, bool, error) {
	items := kwestiaSmakuList(ctx, "div.field-name-field-przygotowanie")
	return strings.Join(items, "\n"), true, nil
}

func kwestiaSmakuList(ctx *Context, selector string) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection(selector)
	if container == nil {
		return out
	}
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}
