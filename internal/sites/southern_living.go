package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var southernLivingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"yields": southernLivingYields,
	},
}

func southernLivingYields(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return "", true, nil
	}
	if ctx.Schema != nil {
		if value, err := ctx.Schema.Yields(); err == nil && value != "" {
			return value, true, nil
		}
	}
	if ctx.DOM == nil {
		return "", true, nil
	}
	items := ctx.DOM.Selections("div.mntl-recipe-details__item")
	if items == nil {
		return "", true, nil
	}
	text := ""
	found := false
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		label := item.Find(".mntl-recipe-details__label").First()
		if label.Length() == 0 {
			return true
		}
		name := strings.TrimSpace(label.Text())
		if name != "Servings:" && name != "Yield:" {
			return true
		}
		value := item.Find(".mntl-recipe-details__value").First()
		if value.Length() == 0 {
			return true
		}
		text = value.Text()
		found = true
		return false
	})
	if !found {
		return "", true, nil
	}
	yield, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return yield, true, nil
}
