package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// USDAMyPlate ports recipe_scrapers.USDAMyPlate for myplate.gov.
var uSDAMyPlateScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time":         uSDAMyPlateCookTime,
		"ingredient_groups": uSDAMyPlateIngredientGroups,
		"ingredients":       uSDAMyPlateIngredients,
		"instructions":      uSDAMyPlateInstructions,
		"nutrients":         uSDAMyPlateNutrients,
		"prep_time":         uSDAMyPlatePrepTime,
		"site_name": func(*Context) (any, bool, error) {
			return "MyPlate", true, nil
		},
		"total_time": uSDAMyPlateTotalTime,
	},
}

func uSDAMyPlateCookTime(ctx *Context) (any, bool, error) {
	minutes, ok, err := uSDAMyPlateTime(ctx, "mp-recipe-full__detail--cook-time")
	if err != nil || !ok {
		return nil, true, err
	}
	return minutes, true, nil
}

func uSDAMyPlatePrepTime(ctx *Context) (any, bool, error) {
	minutes, ok, err := uSDAMyPlateTime(ctx, "mp-recipe-full__detail--prep-time")
	if err != nil || !ok {
		return nil, true, err
	}
	return minutes, true, nil
}

func uSDAMyPlateTotalTime(ctx *Context) (any, bool, error) {
	cook, cookOK, err := uSDAMyPlateTime(ctx, "mp-recipe-full__detail--cook-time")
	if err != nil {
		return nil, true, err
	}
	prep, prepOK, err := uSDAMyPlateTime(ctx, "mp-recipe-full__detail--prep-time")
	if err != nil {
		return nil, true, err
	}
	if !cookOK || !prepOK {
		return nil, true, errors.New("usdamyplate: time information unavailable")
	}
	return cook + prep, true, nil
}

// uSDAMyPlateTime mirrors cook_time and prep_time: a missing container raises
// upstream, while a missing data span returns zero.
func uSDAMyPlateTime(ctx *Context, className string) (int, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return 0, false, normalize.ErrElementNotFound
	}
	container := ctx.DOM.Selection("div." + className)
	if container == nil {
		return 0, false, normalize.ErrElementNotFound
	}
	span := container.Find("span.mp-recipe-full__detail--data").First()
	if span.Length() == 0 {
		return 0, true, nil
	}
	minutes, ok, err := normalize.Minutes(span.Text())
	if err != nil {
		return 0, true, err
	}
	return minutes, ok, nil
}

func uSDAMyPlateIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	container := ctx.DOM.Selection("div.field--name-field-ingredients")
	if container == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	out := []string{}
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out, true, nil
}

func uSDAMyPlateIngredientGroups(ctx *Context) (any, bool, error) {
	return Grouped(ctx, "b", "li.field__item")
}

func uSDAMyPlateInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	container := ctx.DOM.Selection("div.clearfix.text-formatted.field.field--name-field-instructions.field--type-text-long.field--label-above")
	if container == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	field := container.Find("div.field__item").First()
	if field.Length() == 0 {
		return nil, true, normalize.ErrElementNotFound
	}
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(field) {
		if text := strings.TrimSpace(node); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n"), true, nil
}

func uSDAMyPlateNutrients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	form := ctx.DOM.Selection("form.mp-recipe-full__nutrition-form")
	if form == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	table := form.Find("table").First()
	if table.Length() == 0 {
		return nil, true, normalize.ErrElementNotFound
	}
	out := map[string]string{}
	table.Find("tr").Each(func(_ int, row *goquery.Selection) {
		columns := []string{}
		row.Find("td").Each(func(_ int, column *goquery.Selection) {
			if text := strings.TrimSpace(column.Text()); text != "" {
				columns = append(columns, text)
			}
		})
		if len(columns) > 1 {
			out[columns[0]] = columns[1]
		}
	})
	return out, true, nil
}
