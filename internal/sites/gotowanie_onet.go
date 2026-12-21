package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// GotowanieOnet ports the gotowanie.onet.pl extractor. Recipe articles on this
// host carry no Recipe schema data; the headline, meta description and image
// come from standard markup, categories from the relatedTaxonomies links, and
// ingredients/instructions from the article body recipe blocks.
var gotowanieOnetScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     gotowanieOnetCategory,
		"description":  gotowanieOnetDescription,
		"image":        gotowanieOnetImage,
		"ingredients":  gotowanieOnetIngredients,
		"instructions": gotowanieOnetInstructions,
		"title":        gotowanieOnetTitle,
	},
}

func gotowanieOnetTitle(ctx *Context) (any, bool, error) {
	if value := Text(ctx, "h1.mainTitle"); value != "" {
		return value, true, nil
	}
	if value := Text(ctx, "h1"); value != "" {
		return value, true, nil
	}
	if value := normalize.String(Attr(ctx, `meta[property="og:title"]`, "content")); value != "" {
		return value, true, nil
	}
	return nil, false, nil
}

func gotowanieOnetDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{`meta[name="description"]`, `meta[property="og:description"]`} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	if value := Text(ctx, "#lead"); value != "" {
		return value, true, nil
	}
	return "", true, nil
}

func gotowanieOnetImage(ctx *Context) (any, bool, error) {
	value := normalize.String(Attr(ctx, `meta[property="og:image"]`, "content"))
	if value == "" {
		return nil, false, nil
	}
	return value, true, nil
}

func gotowanieOnetCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	seen := map[string]bool{}
	ctx.DOM.Selections(`.relatedTaxonomies a[href^="/rodzaj/"]`).Each(func(_ int, item *goquery.Selection) {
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

func gotowanieOnetIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var ingredients []string
	ctx.DOM.Selections(".recipeIngredientsList li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			ingredients = append(ingredients, text)
		}
	})
	if len(ingredients) == 0 {
		return nil, false, nil
	}
	return ingredients, true, nil
}

func gotowanieOnetInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#detail")
	if root == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	passedIngredients := false
	add := func(text string) {
		text = normalize.String(text)
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	}

	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Children().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			if name == "script" || name == "style" || name == "noscript" ||
				name == "aside" || name == "figure" || name == "svg" {
				return
			}
			if child.HasClass("recipeIngredients") {
				passedIngredients = true
				return
			}
			if !passedIngredients {
				walk(child)
				return
			}
			switch name {
			case "ol":
				child.Find("li").Each(func(_ int, item *goquery.Selection) {
					if item.ParentsFiltered("li").Length() > 0 {
						return
					}
					add(item.Text())
				})
			case "ul":
				return
			case "p":
				add(gotowanieOnetTextWithBreaks(child))
			case "h1", "h2", "h3", "h4", "h5", "h6":
				return
			default:
				walk(child)
			}
		})
	}
	walk(root)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

// gotowanieOnetTextWithBreaks joins br-separated paragraph lines with a space.
func gotowanieOnetTextWithBreaks(selection *goquery.Selection) string {
	var buffer strings.Builder
	var walk func(*goquery.Selection)
	walk = func(sel *goquery.Selection) {
		sel.Contents().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			switch name {
			case "#text":
				buffer.WriteString(child.Text())
			case "br":
				buffer.WriteString(" ")
			case "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return buffer.String()
}
