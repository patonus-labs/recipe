package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Smakosze ports rcpr's smakosze.pl extractor. Recipe articles publish
// NewsArticle metadata rather than a Recipe schema; the article body inside
// article#content carries ingredient lists under "Składniki..." headings and
// steps as paragraphs or lists under a preparation heading.
var smakoszeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        smakoszeTitle,
		"description":  smakoszeDescription,
		"image":        smakoszeImage,
		"category":     smakoszeCategories,
		"ingredients":  smakoszeIngredients,
		"instructions": smakoszeInstructions,
	},
}

func smakoszeTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if title := Text(ctx, "article#content h1"); title != "" {
		return title, true, nil
	}
	if title := Text(ctx, "h1"); title != "" {
		return title, true, nil
	}
	if title := normalize.String(Attr(ctx, "meta[property='og:title']", "content")); title != "" {
		return title, true, nil
	}
	return nil, false, nil
}

func smakoszeDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[name='description']", "meta[property='og:description']"} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func smakoszeImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[property='og:image']", "meta[name='twitter:image']"} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func smakoszeCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if section := normalize.String(Attr(ctx, "meta[property='article:section']", "content")); section != "" {
		return []string{section}, true, nil
	}
	return nil, false, nil
}

type smakoszeBlock struct {
	tag   string
	text  string
	items []string
}

func smakoszeContentBlocks(ctx *Context) []smakoszeBlock {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selection("article#content div.break-words")
	if root == nil {
		root = ctx.DOM.Selection("article#content")
	}
	if root == nil {
		return nil
	}
	var blocks []smakoszeBlock
	root.Children().Each(func(_ int, node *goquery.Selection) {
		switch goquery.NodeName(node) {
		case "h1", "h2", "h3", "h4":
			if text := normalize.String(node.Text()); text != "" {
				blocks = append(blocks, smakoszeBlock{tag: "heading", text: text})
			}
		case "p":
			if text := normalize.String(node.Text()); text != "" {
				blocks = append(blocks, smakoszeBlock{tag: "paragraph", text: text})
			}
		case "ul", "ol":
			items := make([]string, 0)
			node.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				if text := normalize.String(item.Text()); text != "" {
					items = append(items, text)
				}
			})
			if len(items) > 0 {
				blocks = append(blocks, smakoszeBlock{tag: goquery.NodeName(node), items: items})
			}
		}
	})
	return blocks
}

func smakoszeIsIngredientsHeading(text string) bool {
	return strings.HasPrefix(strings.ToLower(normalize.String(text)), "składniki")
}

func smakoszeIsInstructionsHeading(text string) bool {
	lower := strings.ToLower(normalize.String(text))
	return strings.Contains(lower, "sposób przygotowania") ||
		strings.HasPrefix(lower, "sposob przygotowania") ||
		strings.HasPrefix(lower, "przygotowanie") ||
		strings.Contains(lower, "sposób wykonania") ||
		strings.HasPrefix(lower, "wykonanie")
}

func smakoszeNoiseLine(text string) bool {
	lower := strings.ToLower(normalize.String(text))
	for _, prefix := range []string{"zobacz też", "przeczytaj też", "sprawdź też", "polecamy"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func smakoszeIngredients(ctx *Context) (any, bool, error) {
	blocks := smakoszeContentBlocks(ctx)
	if len(blocks) == 0 {
		return nil, false, nil
	}
	const (
		stateNone = iota
		stateIngredients
		stateInstructions
	)
	state := stateNone
	var items []string
	for _, block := range blocks {
		if block.tag == "heading" || block.tag == "paragraph" {
			if smakoszeIsIngredientsHeading(block.text) {
				if state == stateNone {
					state = stateIngredients
				}
				continue
			}
			if state == stateIngredients && smakoszeIsInstructionsHeading(block.text) {
				state = stateInstructions
				continue
			}
			if state == stateInstructions && smakoszeNoiseLine(block.text) {
				break
			}
			continue
		}
		if state == stateIngredients && (block.tag == "ul" || block.tag == "ol") {
			items = append(items, block.items...)
		}
	}
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func smakoszeInstructions(ctx *Context) (any, bool, error) {
	blocks := smakoszeContentBlocks(ctx)
	if len(blocks) == 0 {
		return nil, false, nil
	}
	const (
		stateNone = iota
		stateIngredients
		stateInstructions
	)
	state := stateNone
	var steps []schema.Instruction
	for _, block := range blocks {
		if block.tag == "heading" {
			if state == stateNone && smakoszeIsIngredientsHeading(block.text) {
				state = stateIngredients
				continue
			}
			if state == stateIngredients && smakoszeIsInstructionsHeading(block.text) {
				state = stateInstructions
				continue
			}
			if state == stateInstructions {
				break
			}
			continue
		}
		if block.tag == "paragraph" {
			if state == stateNone && smakoszeIsIngredientsHeading(block.text) {
				state = stateIngredients
				continue
			}
			if state == stateIngredients && smakoszeIsInstructionsHeading(block.text) {
				state = stateInstructions
				continue
			}
			if state == stateInstructions {
				if smakoszeNoiseLine(block.text) {
					break
				}
				steps = append(steps, schema.Instruction{
					Text: block.text,
					Kind: string(instruction.Classify(block.text)),
				})
			}
			continue
		}
		if state == stateInstructions && (block.tag == "ul" || block.tag == "ol") {
			for _, text := range block.items {
				steps = append(steps, schema.Instruction{
					Text: text,
					Kind: string(instruction.Classify(text)),
				})
			}
		}
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
