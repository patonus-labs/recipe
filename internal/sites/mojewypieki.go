package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Mojewypieki ports mojewypieki.com. The site marks its article as a
// schema.org Recipe in microdata but only exposes metadata properties; the
// ingredients and instructions live as plain HTML in .article__content.
var mojewypiekiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  mojewypiekiIngredients,
		"instructions": mojewypiekiInstructions,
	},
}

type mojewypiekiBlockKind int

const (
	mojewypiekiTextBlock mojewypiekiBlockKind = iota
	mojewypiekiListBlock
)

type mojewypiekiBlock struct {
	kind  mojewypiekiBlockKind
	text  string
	items []string
}

func mojewypiekiRoot(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection(".article__content")
}

func mojewypiekiIngredients(ctx *Context) (any, bool, error) {
	root := mojewypiekiRoot(ctx)
	if root == nil {
		return nil, false, nil
	}
	var ingredients []string
	for _, block := range mojewypiekiBlocks(root) {
		if block.kind == mojewypiekiListBlock {
			ingredients = append(ingredients, block.items...)
		}
	}
	if len(ingredients) == 0 {
		return nil, false, nil
	}
	return ingredients, true, nil
}

func mojewypiekiInstructions(ctx *Context) (any, bool, error) {
	root := mojewypiekiRoot(ctx)
	if root == nil {
		return nil, false, nil
	}
	blocks := mojewypiekiBlocks(root)
	headingBeforeList := make(map[int]bool)
	for i := 1; i < len(blocks); i++ {
		if blocks[i].kind == mojewypiekiListBlock && blocks[i-1].kind == mojewypiekiTextBlock {
			headingBeforeList[i-1] = true
		}
	}

	var steps []schema.Instruction
	seenList := false
	for i, block := range blocks {
		if block.kind == mojewypiekiListBlock {
			seenList = true
			continue
		}
		// Instructions follow the first ingredient list. Anything before it
		// is the article introduction, yield line, or first list heading.
		if !seenList || headingBeforeList[i] {
			continue
		}
		lower := strings.ToLower(block.text)
		if mojewypiekiStopLine(lower) {
			break
		}
		if mojewypiekiHeading(block.text, lower) {
			continue
		}
		steps = append(steps, schema.Instruction{
			Text: block.text,
			Kind: string(instruction.Classify(block.text)),
		})
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func mojewypiekiBlocks(root *goquery.Selection) []mojewypiekiBlock {
	var blocks []mojewypiekiBlock
	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Children().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			switch name {
			case "blockquote", "script", "style", "figure":
				return
			case "ul", "ol":
				var items []string
				child.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
					if text := normalize.String(item.Text()); text != "" {
						items = append(items, text)
					}
				})
				if len(items) > 0 {
					blocks = append(blocks, mojewypiekiBlock{
						kind:  mojewypiekiListBlock,
						items: items,
					})
				}
				return
			case "p", "h1", "h2", "h3", "h4", "h5", "h6":
				if text := normalize.String(child.Text()); text != "" {
					blocks = append(blocks, mojewypiekiBlock{
						kind: mojewypiekiTextBlock,
						text: text,
					})
				}
				return
			default:
				walk(child)
			}
		})
	}
	walk(root)
	return blocks
}

func mojewypiekiHeading(text, lower string) bool {
	if strings.HasSuffix(text, ":") {
		return true
	}
	if strings.HasPrefix(lower, "składniki") || strings.HasPrefix(lower, "ingredients") {
		return true
	}
	if lower == "wykonanie" || lower == "przygotowanie" {
		return true
	}
	return strings.HasPrefix(lower, "makes ") || strings.HasPrefix(lower, "serves ")
}

func mojewypiekiStopLine(lower string) bool {
	return strings.HasPrefix(lower, "smacznego") || strings.HasPrefix(lower, "enjoy!")
}
