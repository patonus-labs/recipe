package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// WhitePlate ports rcpr's whiteplate.com extractor. The blog publishes no
// schema.org recipe data; recipes live in a #recipe block with subtitle
// headings for ingredients and instructions.
var whitePlateScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     whitePlateCategory,
		"description":  whitePlateDescription,
		"image":        whitePlateImage,
		"ingredients":  whitePlateIngredients,
		"instructions": whitePlateInstructions,
		"title":        whitePlateTitle,
	},
}

func whitePlateTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if title := normalize.String(ctx.DOM.Text("#recipe .recipe-title")); title != "" {
		return title, true, nil
	}
	if title := normalize.String(ctx.DOM.Text("article h1.entry-title")); title != "" {
		return title, true, nil
	}
	return nil, false, nil
}

func whitePlateDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe")
	if root == nil {
		return nil, false, nil
	}
	parts := make([]string, 0, 2)
	root.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		if child.HasClass("recipe-subtitle") {
			return false
		}
		if goquery.NodeName(child) != "p" {
			return true
		}
		text := normalize.String(child.Text())
		if text == "" {
			return true
		}
		lower := strings.ToLower(text)
		if strings.HasPrefix(lower, "ilość:") || strings.HasPrefix(lower, "ilosc:") ||
			strings.HasPrefix(lower, "porcje:") {
			return true
		}
		parts = append(parts, text)
		return true
	})
	if len(parts) == 0 {
		return nil, false, nil
	}
	return strings.Join(parts, " "), true, nil
}

func whitePlateImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if image := normalize.String(Attr(ctx, "meta[property='og:image']", "content")); image != "" {
		return image, true, nil
	}
	image := ctx.DOM.Selection("article .entry-content img")
	if image == nil {
		return nil, false, nil
	}
	for _, attr := range []string{"src", "data-src"} {
		if value := normalize.String(whitePlateAttr(image, attr)); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func whitePlateIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe")
	if root == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	inSection := false
	root.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		name := goquery.NodeName(child)
		if child.HasClass("recipe-subtitle") || name == "h1" || name == "h2" || name == "h3" || name == "h4" {
			text := strings.ToLower(normalize.String(child.Text()))
			if strings.Contains(text, "składniki") || strings.Contains(text, "skladniki") || strings.Contains(text, "ingredients") {
				inSection = true
				return true
			}
			if inSection {
				return false
			}
			return true
		}
		if !inSection {
			return true
		}
		switch name {
		case "ul", "ol":
			child.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				text := normalize.String(strings.Join(whitePlateLines(item), " "))
				if text != "" {
					items = append(items, text)
				}
			})
		case "p":
			if whitePlateParagraphHeading(child) {
				return true
			}
			for _, line := range whitePlateLines(child) {
				if whitePlateIngredientLine(line) {
					items = append(items, line)
				}
			}
		}
		return true
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func whitePlateParagraphHeading(selection *goquery.Selection) bool {
	text := normalize.String(selection.Text())
	if text == "" {
		return true
	}
	if strings.HasSuffix(text, ":") {
		return true
	}
	spans := selection.Find("span[style]")
	if selection.Find("br").Length() == 0 && spans.Length() > 0 {
		style, _ := spans.First().Attr("style")
		spanText := normalize.String(spans.First().Text())
		if spanText == text && strings.Contains(strings.ToLower(style), "underline") {
			return true
		}
	}
	return false
}

func whitePlateIngredientLine(line string) bool {
	if line == "" {
		return false
	}
	if strings.HasPrefix(line, "/") && strings.HasSuffix(line, "/") {
		return false
	}
	if strings.HasSuffix(line, ":") {
		return false
	}
	lower := strings.ToLower(line)
	return !strings.HasPrefix(lower, "ilość:") && !strings.HasPrefix(lower, "ilosc:")
}

func whitePlateInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe")
	if root == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
	inSection := false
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
	root.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		name := goquery.NodeName(child)
		if child.HasClass("recipe-subtitle") || name == "h1" || name == "h2" || name == "h3" || name == "h4" {
			text := strings.ToLower(normalize.String(child.Text()))
			if strings.Contains(text, "przepis") || strings.Contains(text, "wykonanie") ||
				strings.Contains(text, "przygotowanie") || strings.Contains(text, "instructions") {
				inSection = true
				return true
			}
			if inSection {
				return false
			}
			return true
		}
		if !inSection {
			return true
		}
		switch name {
		case "ul", "ol":
			child.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				appendStep(strings.Join(whitePlateLines(item), " "))
			})
		case "p":
			if whitePlateParagraphHeading(child) {
				return true
			}
			appendStep(strings.Join(whitePlateLines(child), " "))
		}
		return true
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func whitePlateCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	links := ctx.DOM.Selections("article .entry-header .entry-category a, article .entry-content__footer a[rel='category tag']")
	if links == nil {
		return nil, false, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, links.Length())
	links.Each(func(_ int, link *goquery.Selection) {
		text := normalize.String(link.Text())
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		out = append(out, text)
	})
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}

func whitePlateAttr(selection *goquery.Selection, name string) string {
	if selection == nil {
		return ""
	}
	value, _ := selection.Attr(name)
	return value
}

// whitePlateLines splits a selection's text on <br> elements and normalizes
// each line.
func whitePlateLines(selection *goquery.Selection) []string {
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
