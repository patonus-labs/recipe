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

// Rozkoszny ports rcpr's rozkoszny.pl extractor. The blog only publishes
// BlogPosting schema, so all recipe fields come from the article markup. The
// ingredient block and steps are formatted as ordinary paragraphs.
var rozkosznyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     rozkosznyCategory,
		"description":  rozkosznyDescription,
		"image":        rozkosznyImage,
		"ingredients":  rozkosznyIngredients,
		"instructions": rozkosznyInstructions,
		"title":        rozkosznyTitle,
	},
}

func rozkosznyContent(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection(".elementor-widget-theme-post-content .elementor-widget-container")
}

func rozkosznyTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if title := normalize.String(ctx.DOM.Text("h1.elementor-heading-title")); title != "" {
		return title, true, nil
	}
	if title := normalize.String(ctx.DOM.Text("article h1")); title != "" {
		return title, true, nil
	}
	return nil, false, nil
}

func rozkosznyDescription(ctx *Context) (any, bool, error) {
	content := rozkosznyContent(ctx)
	if content == nil {
		return nil, false, nil
	}
	var description string
	content.ChildrenFiltered("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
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

func rozkosznyImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[property='og:image']", "meta[name='twitter:image']"} {
		if image := normalize.String(Attr(ctx, selector, "content")); image != "" {
			return image, true, nil
		}
	}
	return nil, false, nil
}

func rozkosznyCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	links := ctx.DOM.Selections("a.elementor-post-info__terms-list-item")
	if links == nil {
		return nil, false, nil
	}
	seen := map[string]bool{}
	categories := make([]string, 0, links.Length())
	links.Each(func(_ int, link *goquery.Selection) {
		text := normalize.String(link.Text())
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

type rozkosznyLine struct {
	text       string
	emphasized bool
}

func rozkosznyIngredientParagraph(selection *goquery.Selection) bool {
	return selection != nil && selection.HasClass("has-text-align-center") && selection.HasClass("has-background")
}

func rozkosznyIngredients(ctx *Context) (any, bool, error) {
	content := rozkosznyContent(ctx)
	if content == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	content.ChildrenFiltered("p").Each(func(_ int, paragraph *goquery.Selection) {
		if !rozkosznyIngredientParagraph(paragraph) {
			return
		}
		lines := rozkosznyLines(paragraph)
		for i, line := range lines {
			if line.emphasized {
				continue
			}
			text := line.text
			if text == "" || strings.HasSuffix(text, ":") {
				continue
			}
			if !rozkosznyHasQuantity(text) && !strings.Contains(text, ",") &&
				!strings.Contains(strings.ToLower(text), " to serve") &&
				i+1 < len(lines) && rozkosznyHasQuantity(lines[i+1].text) {
				continue
			}
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func rozkosznyHasQuantity(text string) bool {
	if strings.ContainsAny(text, "0123456789½¼¾⅓⅔⅕⅖⅗⅘⅙⅚⅐⅑⅒⅛⅜⅝⅞") {
		return true
	}
	for _, r := range text {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func rozkosznyInstructions(ctx *Context) (any, bool, error) {
	content := rozkosznyContent(ctx)
	if content == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
	seenIngredient := false
	content.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		if goquery.NodeName(child) != "p" {
			return true
		}
		if rozkosznyIngredientParagraph(child) {
			seenIngredient = true
			return true
		}
		if !seenIngredient {
			return true
		}
		if child.HasClass("has-background") {
			return false
		}
		text := normalize.String(child.Text())
		if text == "" {
			return true
		}
		lower := strings.ToLower(text)
		if strings.HasPrefix(lower, "advice") || strings.HasPrefix(lower, "tips") ||
			strings.HasPrefix(lower, "do not forget") || strings.HasPrefix(lower, "yours") ||
			strings.HasPrefix(lower, "smacznego") {
			return false
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
		return true
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func rozkosznyLines(selection *goquery.Selection) []rozkosznyLine {
	if selection == nil || selection.Length() == 0 {
		return nil
	}
	var builder strings.Builder
	emphasized := false
	out := make([]rozkosznyLine, 0)
	flush := func() {
		if text := normalize.String(builder.String()); text != "" {
			out = append(out, rozkosznyLine{text: text, emphasized: emphasized})
		}
		builder.Reset()
		emphasized = false
	}
	var walk func(*html.Node, bool)
	walk = func(node *html.Node, inEmphasis bool) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
			if inEmphasis && strings.TrimSpace(node.Data) != "" {
				emphasized = true
			}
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
		childEmphasis := inEmphasis
		switch node.Data {
		case "strong", "b", "em", "i":
			childEmphasis = true
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child, childEmphasis)
		}
	}
	walk(selection.Get(0), false)
	flush()
	return out
}
