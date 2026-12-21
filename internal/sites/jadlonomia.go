package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Jadlonomia ports rcpr's jadlonomia.com extractor. The page marks its outer
// article as schema.org Recipe microdata, but only exposes the name and prep
// time there; description, ingredients, instructions, and dish categories need
// the site-specific markup.
var jadlonomiaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     jadlonomiaCategory,
		"description":  jadlonomiaDescription,
		"ingredients":  jadlonomiaIngredients,
		"instructions": jadlonomiaInstructions,
	},
}

func jadlonomiaDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	paragraphs := ctx.DOM.Selections("article .text-content p")
	if paragraphs == nil {
		return nil, false, nil
	}
	var description string
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if text := normalize.String(paragraph.Text()); text != "" {
			description = text
			return false
		}
		return true
	})
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}

func jadlonomiaIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#RecipeCard")
	if root == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	started := false
	root.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		name := goquery.NodeName(child)
		if child.HasClass("subtitle") {
			text := strings.ToLower(normalize.String(child.Text()))
			if strings.HasPrefix(text, "przygotowanie") || strings.HasPrefix(text, "wykonanie") ||
				strings.HasPrefix(text, "instructions") {
				return false
			}
			if strings.Contains(text, "składniki") || strings.Contains(text, "skladniki") ||
				strings.Contains(text, "ingredients") {
				started = true
			}
			return true
		}
		if name != "p" {
			return true
		}
		if !started {
			started = true
		}
		for _, line := range jadlonomiaLines(child) {
			lower := strings.ToLower(line)
			if strings.HasSuffix(line, ":") {
				continue
			}
			if strings.HasPrefix(lower, "składniki") || strings.HasPrefix(lower, "przygotowanie") {
				continue
			}
			items = append(items, line)
		}
		return true
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func jadlonomiaInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("#RecipeCard .hyphenate")
	if container == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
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
	if list := container.Find("ol").First(); list.Length() > 0 {
		list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
			appendStep(strings.Join(jadlonomiaLines(item), " "))
		})
	} else {
		container.ChildrenFiltered("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
			text := normalize.String(paragraph.Text())
			lower := strings.ToLower(text)
			if strings.HasPrefix(lower, "porady") || strings.HasPrefix(lower, "wskazówki") ||
				strings.HasPrefix(lower, "wskazowki") {
				return false
			}
			for _, line := range jadlonomiaLines(paragraph) {
				appendStep(line)
			}
			return true
		})
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func jadlonomiaCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	details := ctx.DOM.Selection("#RecipeDetails")
	if details == nil {
		return nil, false, nil
	}
	categories := make([]string, 0)
	seen := map[string]bool{}
	details.Find(".desktop-table-cell").Each(func(_ int, cell *goquery.Selection) {
		label := strings.ToLower(normalize.String(cell.Find(".detail-label").First().Text()))
		if !strings.HasPrefix(label, "danie") {
			return
		}
		cell.Find(".detail-links a").Each(func(_ int, link *goquery.Selection) {
			text := normalize.String(link.Text())
			if text == "" || seen[text] {
				return
			}
			seen[text] = true
			categories = append(categories, text)
		})
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

// jadlonomiaLines splits a selection's text on <br> elements and normalizes
// each line.
func jadlonomiaLines(selection *goquery.Selection) []string {
	if selection == nil || selection.Length() == 0 {
		return nil
	}
	var builder strings.Builder
	out := make([]string, 0)
	flush := func() {
		if text := normalize.String(builder.String()); text != "" {
			out = append(out, text)
		}
		builder.Reset()
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode {
			return
		}
		switch node.Data {
		case "br":
			flush()
			return
		case "script", "style":
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(selection.Get(0))
	flush()
	return out
}
