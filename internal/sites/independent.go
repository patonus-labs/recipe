package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Independent ports rcpr's independent.co.uk extractor. Recipe articles on
// this host carry NewsArticle schema rather than Recipe schema; the recipe
// title, ingredients and numbered method are read from the article body.
var independentScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     independentCategory,
		"description":  independentDescription,
		"image":        independentImage,
		"ingredients":  independentIngredients,
		"instructions": independentInstructions,
		"title":        independentTitle,
	},
}

var (
	independentStepNumber   = regexp.MustCompile(`^\s*\d+\s*[\.\):\-]\s*`)
	independentNumberedStep = regexp.MustCompile(`^\s*\d+\s*[\.\):\-]\s+`)
)

func independentLabel(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	strong := selection.Find("strong").First()
	if strong.Length() == 0 {
		return ""
	}
	label := normalize.String(strong.Text())
	label = strings.TrimSpace(strings.TrimRight(label, ":;"))
	return strings.ToLower(label)
}

func independentTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	current := ""
	found := ""
	ctx.DOM.Selections("h2, p").EachWithBreak(func(_ int, node *goquery.Selection) bool {
		switch goquery.NodeName(node) {
		case "h2":
			if text := normalize.String(node.Text()); text != "" {
				current = text
			}
		case "p":
			if independentLabel(node) == "ingredients" {
				found = current
				return false
			}
		}
		return true
	})
	if found != "" {
		return found, true, nil
	}
	if value := normalize.String(Attr(ctx, `meta[property="og:title"]`, "content")); value != "" {
		return value, true, nil
	}
	if value := Text(ctx, "h1"); value != "" {
		return value, true, nil
	}
	return "", true, nil
}

func independentDescription(ctx *Context) (any, bool, error) {
	for _, selector := range []string{`meta[name="description"]`, `meta[property="og:description"]`} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return "", true, nil
}

func independentImage(ctx *Context) (any, bool, error) {
	for _, selector := range []string{`meta[property="og:image"]`, `meta[name="twitter:image"]`} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func independentCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if value := normalize.String(Attr(ctx, `meta[name="category"]`, "content")); value != "" {
		return []string{value}, true, nil
	}
	return nil, false, nil
}

func independentIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil, false, nil
	}
	started := false
	items := make([]string, 0)
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		label := independentLabel(paragraph)
		if !started {
			if label == "ingredients" {
				started = true
			}
			return true
		}
		if label != "" {
			if strings.HasPrefix(label, "for ") || label == "to serve" || label == "to garnish" ||
				label == "for serving" || label == "for garnish" || label == "to finish" {
				return true
			}
			return false
		}
		if paragraph.Find("em").Length() > 0 {
			if text := normalize.String(paragraph.Text()); text != "" {
				items = append(items, text)
			}
			return true
		}
		if normalize.String(paragraph.Text()) == "" {
			return true
		}
		return false
	})
	if !started {
		return nil, false, nil
	}
	return items, true, nil
}

func independentInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil, false, nil
	}
	started := false
	steps := make([]schema.Instruction, 0)
	var fallback []string
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		label := independentLabel(paragraph)
		if !started {
			if label == "method" || label == "instructions" || label == "directions" || label == "preparation" {
				started = true
			}
			return true
		}
		if label != "" || paragraph.Find("em").Length() > 0 {
			return false
		}
		text := normalize.String(paragraph.Text())
		if text == "" {
			return true
		}
		if independentNumberedStep.MatchString(text) {
			text = normalize.String(independentStepNumber.ReplaceAllString(text, ""))
			if text != "" {
				steps = append(steps, schema.Instruction{
					Text: text,
					Kind: string(instruction.Classify(text)),
				})
			}
			return true
		}
		fallback = append(fallback, text)
		return true
	})
	if !started {
		return nil, false, nil
	}
	if len(steps) == 0 && len(fallback) > 0 {
		for _, text := range fallback {
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Classify(text)),
			})
		}
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
