package sites

import (
	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// DomoweWypieki registers domowe-wypieki.pl as a supported site. The page
// publishes a schema.org Recipe without a category, and its schema ingredients
// and instructions mix section headings and a trailing note into the lists; the
// overrides read the dedicated recipe markup instead.
var domoweWypiekiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     domoweWypiekiCategory,
		"ingredients":  domoweWypiekiIngredients,
		"instructions": domoweWypiekiInstructions,
	},
}

func domoweWypiekiCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	items := ctx.DOM.Selections("ol.mod-breadcrumbs li.mod-breadcrumbs__item")
	if items == nil || items.Length() == 0 {
		return nil, false, nil
	}
	value := normalize.String(items.Last().Text())
	if value == "" {
		return nil, false, nil
	}
	return value, true, nil
}

func domoweWypiekiIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe-ingredients")
	if root == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	root.Find("li[itemprop='recipeIngredient']").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func domoweWypiekiInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe-instructions")
	if root == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
	root.Find("ol li").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(item.Text())
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	})
	steps = filterNoiseSteps(steps)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}
