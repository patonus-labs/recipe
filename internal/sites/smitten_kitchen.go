package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// SmittenKitchen ports recipe_scrapers.SmittenKitchen for smittenkitchen.com.
// The page marks up its Jetpack recipe with hRecipe microdata, which supplies
// the title, image, ingredients, and yield, while the description, directions,
// and categories live in OpenGraph metadata, .jetpack-recipe-directions, and
// WordPress category links.
var smittenKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     smittenKitchenCategory,
		"description":  smittenKitchenDescription,
		"instructions": smittenKitchenInstructions,
	},
}

func smittenKitchenDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{
		`meta[property="og:description"]`,
		`meta[name="description"]`,
	} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func smittenKitchenCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	links := ctx.DOM.Selections(`a[rel="category tag"]`)
	if links == nil || links.Length() == 0 {
		return nil, false, nil
	}
	out := make([]string, 0, links.Length())
	seen := map[string]bool{}
	links.Each(func(_ int, link *goquery.Selection) {
		value := normalize.String(link.Text())
		if value == "" || seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}

// smittenKitchenInstructions reads the contents of .jetpack-recipe-directions
// in document order. The WordPress markup opens with a bare text node before
// the first paragraph, so both text nodes and paragraph/list elements matter.
func smittenKitchenInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("div.jetpack-recipe-directions")
	if container == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	container.Contents().Each(func(_ int, node *goquery.Selection) {
		switch goquery.NodeName(node) {
		case "#text", "p", "li":
		default:
			return
		}
		text := normalize.String(node.Text())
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
