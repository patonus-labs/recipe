package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Pysznosci ports rcpr's pysznosci.pl extractor. Article pages publish no
// recipe schema; the dish name, summary, image, and breadcrumb categories live
// in the page header while the recipe is written as headings, a plain list of
// ingredients, and an ordered list of steps inside .wp-article-content.
var pysznosciScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        pysznosciTitle,
		"description":  pysznosciDescription,
		"image":        pysznosciImage,
		"category":     pysznosciCategories,
		"ingredients":  pysznosciIngredients,
		"instructions": pysznosciInstructions,
	},
}

func pysznosciTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if title := Text(ctx, "h1"); title != "" {
		return title, true, nil
	}
	if title := normalize.String(Attr(ctx, "meta[property='og:title']", "content")); title != "" {
		return title, true, nil
	}
	return nil, false, nil
}

func pysznosciDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[name='description']", "meta[property='og:description']"} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	if lead := Text(ctx, ".article-lead p"); lead != "" {
		return lead, true, nil
	}
	return nil, false, nil
}

func pysznosciImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[property='og:image']", "meta[name='twitter:image']"} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	if value := normalize.String(Attr(ctx, ".wp-article-content img.wp-media-image", "src")); value != "" {
		return value, true, nil
	}
	return nil, false, nil
}

func pysznosciCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	items := ctx.DOM.Selections("nav.wp-author-card-breadcrumbs ul.breadcrumbs li.breadcrumbs-item")
	if items == nil || items.Length() == 0 {
		return nil, false, nil
	}
	categories := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if item.HasClass("breadcrumbs-home") || item.HasClass("breadcrumbs-material") {
			return
		}
		link := item.Find("a").First()
		if link.Length() == 0 {
			return
		}
		if text := normalize.String(link.Text()); text != "" {
			categories = append(categories, text)
		}
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

type pysznosciBlock struct {
	tag   string
	text  string
	items []string
}

func pysznosciContentBlocks(ctx *Context) []pysznosciBlock {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selection(".wp-article-content")
	if root == nil {
		return nil
	}
	var blocks []pysznosciBlock
	root.Find("h1, h2, h3, h4, p, ul, ol").Each(func(_ int, node *goquery.Selection) {
		switch goquery.NodeName(node) {
		case "h1", "h2", "h3", "h4":
			if text := normalize.String(node.Text()); text != "" {
				blocks = append(blocks, pysznosciBlock{tag: "heading", text: text})
			}
		case "p":
			if text := normalize.String(node.Text()); text != "" {
				blocks = append(blocks, pysznosciBlock{tag: "paragraph", text: text})
			}
		case "ul", "ol":
			items := make([]string, 0)
			node.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				if text := normalize.String(item.Text()); text != "" {
					items = append(items, text)
				}
			})
			if len(items) > 0 {
				blocks = append(blocks, pysznosciBlock{tag: goquery.NodeName(node), items: items})
			}
		}
	})
	return blocks
}

func pysznosciIsIngredientsHeading(text string) bool {
	return strings.HasPrefix(strings.ToLower(normalize.String(text)), "składniki")
}

func pysznosciIsInstructionsHeading(text string) bool {
	lower := strings.ToLower(normalize.String(text))
	return strings.HasPrefix(lower, "sposób przygotowania") ||
		strings.HasPrefix(lower, "sposob przygotowania") ||
		strings.HasPrefix(lower, "przygotowanie") ||
		strings.HasPrefix(lower, "wykonanie")
}

func pysznosciNoiseLine(text string) bool {
	lower := strings.ToLower(normalize.String(text))
	for _, prefix := range []string{"zobacz też", "przeczytaj też", "sprawdź też", "polecamy"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func pysznosciIngredients(ctx *Context) (any, bool, error) {
	blocks := pysznosciContentBlocks(ctx)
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
			if pysznosciIsIngredientsHeading(block.text) {
				if state == stateNone {
					state = stateIngredients
				}
				continue
			}
			if state == stateIngredients && pysznosciIsInstructionsHeading(block.text) {
				state = stateInstructions
				continue
			}
			if state == stateInstructions && pysznosciNoiseLine(block.text) {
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

func pysznosciInstructions(ctx *Context) (any, bool, error) {
	blocks := pysznosciContentBlocks(ctx)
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
		if block.tag == "heading" || block.tag == "paragraph" {
			if state == stateNone && pysznosciIsIngredientsHeading(block.text) {
				state = stateIngredients
				continue
			}
			if state == stateIngredients && pysznosciIsInstructionsHeading(block.text) {
				state = stateInstructions
				continue
			}
			if state == stateInstructions && pysznosciNoiseLine(block.text) {
				break
			}
			continue
		}
		if state == stateInstructions && (block.tag == "ol" || block.tag == "ul") {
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
