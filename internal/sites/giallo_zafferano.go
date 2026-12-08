package sites

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var gialloZafferanoNutrientKeys = []string{
	"calories",
	"fatContent",
	"saturatedFatContent",
	"carbohydrateContent",
	"sugarContent",
	"sodiumContent",
	"fiberContent",
	"cholesterolContent",
}

// GialloZafferano ports recipe_scrapers.GialloZafferano for
// ricette.giallozafferano.it.
var gialloZafferanoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return gialloZafferanoIngredients(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return gialloZafferanoNutrients(ctx), true, nil
		},
	},
}

func gialloZafferanoIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	items := ctx.DOM.Selections("dd.gz-ingredient")
	if items == nil {
		return nil
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		quantity := ""
		if span := item.Find("span").First(); span.Length() > 0 {
			quantity = normalize.String(span.Text())
		}
		name := normalize.String(gialloZafferanoTextOutsideSpan(item))
		if gialloZafferanoQuantityFirst(quantity) {
			out = append(out, quantity+" "+name)
			return
		}
		out = append(out, normalize.String(name+" "+quantity))
	})
	return out
}

// gialloZafferanoTextOutsideSpan concatenates the item's text nodes that are
// not inside a span, preserving the whitespace between them.
func gialloZafferanoTextOutsideSpan(item *goquery.Selection) string {
	if item == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				parts = append(parts, child.Text())
			case "span":
				return
			default:
				walk(child)
			}
		})
	}
	walk(item)
	return strings.Join(parts, " ")
}

func gialloZafferanoQuantityFirst(quantity string) bool {
	for _, r := range quantity {
		return unicode.IsNumber(r)
	}
	return false
}

func gialloZafferanoNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	var nutrition map[string]any
	if ctx != nil && ctx.Schema != nil {
		nutrition, _ = ctx.Schema.Raw()["nutrition"].(map[string]any)
	}
	for _, key := range gialloZafferanoNutrientKeys {
		value, ok := nutrition[key]
		if !ok || value == nil {
			continue
		}
		text, ok := value.(string)
		if ok {
			out[key] = strings.TrimSpace(strings.ReplaceAll(text, ",", "."))
			continue
		}
		out[key] = fmt.Sprint(value)
	}
	return out
}
