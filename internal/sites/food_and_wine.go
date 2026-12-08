package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var foodAndWineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"yields": foodAndWineYields,
	},
}

func foodAndWineYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	labels := ctx.DOM.Selections("div.mntl-recipe-details__label")
	if labels == nil {
		return "", true, nil
	}
	text := ""
	found := false
	labels.EachWithBreak(func(_ int, label *goquery.Selection) bool {
		if label.Text() != "Yield:" {
			return true
		}
		value := label.Parent().Find(".mntl-recipe-details__value").First()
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
	yield, err := normalize.Yields(normalize.String(text))
	if err != nil {
		return nil, true, err
	}
	return yield, true, nil
}
