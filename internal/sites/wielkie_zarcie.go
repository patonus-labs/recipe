package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// WielkieZarcie ports the wielkiezarcie.com extractor. The site publishes
// Recipe microdata, but ingredients are stored as br-separated lines in a
// single element and category properties resolve to link URLs instead of
// their visible labels, so those fields need custom extraction.
var wielkieZarcieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     wielkieZarcieCategory,
		"description":  wielkieZarcieDescription,
		"ingredients":  wielkieZarcieIngredients,
		"instructions": wielkieZarcieInstructions,
	},
}

func wielkieZarcieCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	seen := map[string]bool{}
	ctx.DOM.Selections(`[itemprop="recipeCategory"]`).Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(item.Text())
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		categories = append(categories, text)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func wielkieZarcieDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{`meta[name="description"]`, `meta[property="og:description"]`} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func wielkieZarcieIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection(`[itemprop="ingredients"]`)
	if root == nil {
		return nil, false, nil
	}
	items := wielkieZarcieLines(root)
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func wielkieZarcieInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection(`[itemprop="recipeInstructions"]`)
	if root == nil {
		return nil, false, nil
	}
	lines := wielkieZarcieLines(root)
	steps := make([]schema.Instruction, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "smacznego") {
			continue
		}
		steps = append(steps, schema.Instruction{
			Text: line,
			Kind: string(instruction.Classify(line)),
		})
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

// wielkieZarcieLines collects br-separated text lines while ignoring ad and
// script blocks embedded in the recipe containers.
func wielkieZarcieLines(selection *goquery.Selection) []string {
	if selection == nil {
		return nil
	}
	var lines []string
	var buffer strings.Builder
	flush := func() {
		text := normalize.String(buffer.String())
		buffer.Reset()
		if text != "" {
			lines = append(lines, text)
		}
	}

	var walk func(*goquery.Selection)
	walk = func(sel *goquery.Selection) {
		sel.Contents().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			if name == "#text" {
				buffer.WriteString(child.Text())
				return
			}
			switch name {
			case "script", "style", "noscript", "img", "iframe":
				return
			case "br":
				flush()
			case "div":
				if id, _ := child.Attr("id"); id == "relative" {
					return
				}
				if class, _ := child.Attr("class"); strings.Contains(class, "notPrinted") {
					return
				}
				flush()
				walk(child)
				flush()
			case "p", "li", "h1", "h2", "h3", "h4", "h5", "h6":
				flush()
				walk(child)
				flush()
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	flush()
	return lines
}
