package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Haps ports rcpr's haps.pl extractor. Older /Haps/przepis pages publish a
// Recipe JSON-LD, while newer recipe articles are NewsArticle pages whose
// ingredients and steps live in art_uList/art_oList markup. Both variants are
// read from the visible DOM, with schema/OpenGraph metadata fallbacks.
var hapsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        hapsTitle,
		"description":  hapsDescription,
		"image":        hapsImage,
		"category":     hapsCategories,
		"ingredients":  hapsIngredients,
		"instructions": hapsInstructions,
	},
}

func hapsTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	title := normalize.String(ctx.DOM.Text("h1"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func hapsDescription(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.Schema != nil && ctx.Schema.Available() {
		if value, err := ctx.Schema.Description(); err == nil && value != "" {
			return normalize.String(value), true, nil
		}
	}
	if ctx.OpenGraph != nil {
		if value, err := ctx.OpenGraph.Description(); err == nil && value != "" {
			return normalize.String(value), true, nil
		}
	}
	return nil, false, nil
}

func hapsImage(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.Schema != nil && ctx.Schema.Available() {
		if value, err := ctx.Schema.Image(); err == nil && value != "" {
			return normalize.String(value), true, nil
		}
	}
	if ctx.OpenGraph != nil {
		if value, err := ctx.OpenGraph.Image(); err == nil && value != "" {
			return normalize.String(value), true, nil
		}
	}
	return nil, false, nil
}

func hapsCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	items := ctx.DOM.Selections("ul.breadcrumbs li")
	if items == nil || items.Length() < 3 {
		return nil, false, nil
	}
	var categories []string
	last := items.Length() - 1
	items.Each(func(index int, item *goquery.Selection) {
		if index == 0 || index == last {
			return
		}
		if value := normalize.String(item.Text()); value != "" {
			categories = append(categories, value)
		}
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func hapsIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if lists := ctx.DOM.Selections("ul.art_uList"); lists != nil && lists.Length() > 0 {
		var items []string
		lists.Each(func(_ int, list *goquery.Selection) {
			list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				for _, line := range hapsLines(item) {
					if cleaned := hapsCleanIngredient(line); cleaned != "" {
						items = append(items, cleaned)
					}
				}
			})
		})
		if len(items) > 0 {
			return items, true, nil
		}
	}
	containers := ctx.DOM.Selections("div.recipeIngredient__container")
	if containers == nil || containers.Length() == 0 {
		return nil, false, nil
	}
	var items []string
	containers.Each(func(_ int, container *goquery.Selection) {
		text := normalize.String(hapsText(container))
		if cleaned := hapsCleanIngredient(text); cleaned != "" {
			items = append(items, cleaned)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func hapsCleanIngredient(value string) string {
	value = normalize.String(value)
	return strings.TrimSpace(strings.TrimRight(value, ",;"))
}

func hapsInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if lists := ctx.DOM.Selections("ol.art_oList"); lists != nil && lists.Length() > 0 {
		var steps []schema.Instruction
		lists.Each(func(_ int, list *goquery.Selection) {
			list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				text := normalize.String(hapsText(item))
				if text == "" {
					return
				}
				steps = append(steps, schema.Instruction{
					Text: text,
					Kind: string(instruction.Classify(text)),
				})
			})
		})
		if len(steps) > 0 {
			return filterNoiseSteps(steps), true, nil
		}
	}

	var steps []schema.Instruction
	ctx.DOM.Selections(".preparationSteps__description p").Each(func(_ int, paragraph *goquery.Selection) {
		text := normalize.String(hapsText(paragraph))
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	})
	if len(steps) == 0 {
		if body := ctx.DOM.Selection(".preparationSteps__description"); body != nil {
			if text := normalize.String(hapsText(body)); text != "" {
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

func hapsLines(root *goquery.Selection) []string {
	var lines []string
	var buffer strings.Builder
	flush := func() {
		if text := normalize.String(buffer.String()); text != "" {
			lines = append(lines, text)
		}
		buffer.Reset()
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			buffer.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode {
			return
		}
		if node.Data == "br" {
			flush()
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	if root != nil {
		for _, node := range root.Nodes {
			walk(node)
		}
	}
	flush()
	return lines
}

func hapsText(root *goquery.Selection) string {
	if root == nil || root.Length() == 0 {
		return ""
	}
	var builder strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode {
			return
		}
		if node.Data == "br" {
			builder.WriteString(" ")
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	for _, node := range root.Nodes {
		walk(node)
	}
	return builder.String()
}
