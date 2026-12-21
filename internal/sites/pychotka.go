package sites

import (
	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Pychotka ports rcpr's pychotka.pl extractor. The WordPress page has no
// schema.org Recipe; title, description, ingredients, steps, category, and
// image are read from the visible entry markup and OpenGraph metadata.
var pychotkaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        pychotkaTitle,
		"description":  pychotkaDescription,
		"image":        pychotkaImage,
		"ingredients":  pychotkaIngredients,
		"instructions": pychotkaInstructions,
		"category":     pychotkaCategories,
	},
}

func pychotkaTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	title := normalize.String(ctx.DOM.Text("h1.entry-title"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func pychotkaDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := normalize.String(ctx.DOM.Text(".entry-content .opisprzepisu"))
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}

func pychotkaImage(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.OpenGraph != nil {
		if value, err := ctx.OpenGraph.Image(); err == nil && value != "" {
			return normalize.String(value), true, nil
		}
	}
	if ctx.DOM == nil {
		return nil, false, nil
	}
	if value := normalize.String(Attr(ctx, "meta[property='og:image']", "content")); value != "" {
		return value, true, nil
	}
	return nil, false, nil
}

func pychotkaIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	list := ctx.DOM.Selection(".entry-content ul")
	if list == nil {
		return nil, false, nil
	}
	var items []string
	list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func pychotkaInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	list := ctx.DOM.Selection("ol[itemprop='recipeInstructions']")
	if list == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	appendStep := func(text string) {
		text = normalize.String(text)
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		divs := item.ChildrenFiltered("div")
		if divs.Length() == 0 {
			appendStep(item.Text())
			return
		}
		divs.Each(func(_ int, div *goquery.Selection) {
			appendStep(div.Text())
		})
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func pychotkaCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	ctx.DOM.Selections(".post-category a").Each(func(_ int, link *goquery.Selection) {
		if text := normalize.String(link.Text()); text != "" {
			categories = append(categories, text)
		}
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}
