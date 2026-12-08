package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var itDoesntTasteLikeChickenFractions = strings.NewReplacer(
	"½", "1/2",
	"⅓", "1/3",
	"⅔", "2/3",
	"¼", "1/4",
	"¾", "3/4",
	"⅕", "1/5",
	"⅖", "2/5",
	"⅗", "3/5",
	"⅘", "4/5",
	"⅙", "1/6",
	"⅚", "5/6",
	"⅛", "1/8",
	"⅜", "3/8",
	"⅝", "5/8",
	"⅞", "7/8",
)

var itDoesntTasteLikeChickenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return itDoesntTasteLikeChickenIngredients(ctx), true, nil
		},
	},
}

func itDoesntTasteLikeChickenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".wprm-recipe-ingredients li")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		amount := item.Find(".wprm-recipe-ingredient-amount").First()
		unit := item.Find(".wprm-recipe-ingredient-unit").First()
		name := item.Find(".wprm-recipe-ingredient-name").First()
		notes := item.Find(".wprm-recipe-ingredient-notes").First()

		parts := []string{}
		if amount.Length() > 0 {
			parts = append(parts, itDoesntTasteLikeChickenFractions.Replace(amount.Text()))
		}
		if unit.Length() > 0 {
			parts = append(parts, unit.Text())
		}
		if name.Length() > 0 {
			parts = append(parts, name.Text())
		}
		if notes.Length() > 0 && len(parts) > 0 {
			parts[len(parts)-1] += " (" + notes.Text() + ")"
		}
		if len(parts) > 0 {
			out = append(out, normalize.String(strings.Join(parts, " ")))
		}
	})
	return out
}
