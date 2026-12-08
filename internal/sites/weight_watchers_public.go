package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// weightWatchersPublicScraper ports recipe_scrapers.WeightWatchersPublic for
// weightwatchers.com.
var weightWatchersPublicScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "WeightWatchers", true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return weightWatchersPublicIngredients(ctx), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "html", "xml:lang"), true, nil
		},
		"nutrients": weightWatchersPublicNutrients,
		"site_name": func(ctx *Context) (any, bool, error) {
			return weightWatchersPublicSiteName(ctx), true, nil
		},
	},
}

// weightWatchersPublicSiteName takes the text after the last pipe in the page
// title, falling back to the fixed value when there is no title element.
func weightWatchersPublicSiteName(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return "WeightWatchers"
	}
	title := ctx.DOM.Selection("title")
	if title == nil {
		return "WeightWatchers"
	}
	text := title.Text()
	if index := strings.LastIndex(text, "|"); index >= 0 {
		text = text[index+1:]
	}
	return strings.TrimLeftFunc(text, unicode.IsSpace)
}

// weightWatchersPublicNutrients adds the Points coin value to the schema
// nutrients, removing the literal registered-trademark entity.
func weightWatchersPublicNutrients(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	nutrients := map[string]string{}
	if ctx.Schema != nil {
		for key, value := range ctx.Schema.Nutrients() {
			nutrients[key] = value
		}
	}
	if ctx.DOM != nil {
		if coin := ctx.DOM.Selection("div.Coin_text__3UOb0"); coin != nil {
			if points, ok := coin.Attr("aria-label"); ok {
				nutrients["points"] = strings.ReplaceAll(points, "&reg;", "")
			}
		}
	}
	return nutrients, true, nil
}

// weightWatchersPublicIngredients parses the public recipe card's ingredient
// name and portion spans into the site's "amount unit name; comment" format.
func weightWatchersPublicIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	card := ctx.DOM.Selection("div.IngredientsCard_card__VSY4x")
	if card == nil {
		return nil
	}
	list := card.Find(`div[data-e2e-name="vertical_list_items"]`).First()
	if list.Length() == 0 {
		return nil
	}

	var out []string
	list.ChildrenFiltered("div").Each(func(_ int, item *goquery.Selection) {
		nameElement := item.Find(`p[data-e2e-name="ingredient_name"]`).First()
		description := item.Find(`p[data-e2e-name="ingredient_description"]`).First()
		if nameElement.Length() == 0 || description.Length() == 0 {
			return
		}
		name := normalize.String(nameElement.Text())
		amount, unit, comment, ok := weightWatchersPublicPortion(description)
		if !ok {
			return
		}
		ingredient := amount + " " + unit + " " + name
		if comment != "" {
			ingredient += "; " + comment
		}
		out = append(out, ingredient)
	})
	return out
}

// weightWatchersPublicPortion ports the public class's two-branch span parser.
func weightWatchersPublicPortion(description *goquery.Selection) (amount, unit, comment string, ok bool) {
	tags := description.Find("span")
	if tags.Length() < 2 {
		return "", "", "", false
	}
	amount = normalize.String(tags.Eq(0).Text())
	if tags.Length() > 2 {
		comment = normalize.String(strings.Replace(tags.Eq(2).Text(), ", ", "", 1))
		unit = normalize.String(tags.Eq(1).Text())
		return amount, unit, comment, true
	}
	parts := strings.SplitN(normalize.String(tags.Eq(1).Text()), ", ", 2)
	unit = parts[0]
	if len(parts) > 1 {
		comment = parts[1]
	}
	return amount, unit, comment, true
}
