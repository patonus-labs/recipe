package sites

import (
	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// MniamMniam ports rcpr's mniammniam.com extractor. The site publishes its
// recipe as microdata, but the recipeInstructions container also holds the
// article prose after the step list, so only the list items are used.
var mniamMniamScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": mniamMniamInstructions,
	},
}

func mniamMniamInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("[itemprop='recipeInstructions']")
	if root == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	root.Find("ul > li").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(item.Text())
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
