package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// PrzyslijPrzepis ports rcpr's przyslijprzepis.pl extractor. The JSON-LD only
// carries a truncated ingredient list, and its nested HowToSection tips
// produce a bogus instruction; the visible ingredient and preparation blocks
// are authoritative.
var przyslijPrzepisScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  przyslijPrzepisIngredients,
		"instructions": przyslijPrzepisInstructions,
	},
}

func przyslijPrzepisIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("#recpie-ingredient")
	if container == nil {
		container = ctx.DOM.Selection(".recpie-ingredient")
	}
	if container == nil {
		return nil, false, nil
	}
	var items []string
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		for _, line := range przyslijPrzepisLines(item) {
			if przyslijPrzepisIngredientHeading(line) {
				continue
			}
			items = append(items, line)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func przyslijPrzepisIngredientHeading(line string) bool {
	if strings.HasPrefix(line, "***") {
		return true
	}
	if strings.HasSuffix(line, ":") {
		return true
	}
	hasLetter := false
	hasLower := false
	for _, r := range line {
		if unicode.IsDigit(r) {
			return false
		}
		if unicode.IsLetter(r) {
			hasLetter = true
			if unicode.IsLower(r) {
				hasLower = true
			}
		}
	}
	return hasLetter && !hasLower
}

func przyslijPrzepisInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	if root := ctx.DOM.Selection(".preparationSteps"); root != nil {
		root.Find("ul > li").Each(func(_ int, item *goquery.Selection) {
			var text string
			if content := item.ChildrenFiltered("span").Not(".position").First(); content.Length() > 0 {
				text = normalize.String(przyslijPrzepisText(content, " "))
			} else {
				text = normalize.String(przyslijPrzepisText(item, " "))
			}
			if text == "" {
				return
			}
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Classify(text)),
			})
		})
	}
	if tips := ctx.DOM.Selection("blockquote.tips"); tips != nil {
		found := false
		tips.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
			text := normalize.String(przyslijPrzepisText(paragraph, " "))
			if text == "" {
				return
			}
			found = true
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Tip),
			})
		})
		if !found {
			if text := normalize.String(tips.Find("span").Text()); text != "" {
				steps = append(steps, schema.Instruction{
					Text: text,
					Kind: string(instruction.Tip),
				})
			}
		}
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func przyslijPrzepisLines(root *goquery.Selection) []string {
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

func przyslijPrzepisText(root *goquery.Selection, breakText string) string {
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
			builder.WriteString(breakText)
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
