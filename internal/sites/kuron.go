package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Kuron ports rcpr's kuron.com.pl extractor. Recipe pages publish BlogPosting
// metadata rather than Recipe schema; ingredients and "Krok N" steps are read
// from the article markup.
var kuronScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     kuronCategory,
		"description":  kuronDescription,
		"image":        kuronImage,
		"ingredients":  kuronIngredients,
		"instructions": kuronInstructions,
		"title":        kuronTitle,
	},
}

func kuronContent(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("article .jku-post-content-wrapper")
}

func kuronTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"article .jku-recipe-top h1", "article h1", "h1"} {
		if title := normalize.String(ctx.DOM.Text(selector)); title != "" {
			return title, true, nil
		}
	}
	return nil, false, nil
}

func kuronDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{"meta[name='description']", "meta[property='og:description']"} {
		if description := normalize.String(Attr(ctx, selector, "content")); description != "" {
			return description, true, nil
		}
	}
	return nil, false, nil
}

func kuronImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if image := normalize.String(Attr(ctx, "meta[property='og:image']", "content")); image != "" {
		return image, true, nil
	}
	image := ctx.DOM.Selection(".jku-recipe-top img.jku-recipe-featured-image")
	if image == nil {
		return nil, false, nil
	}
	for _, attr := range []string{"data-src", "src"} {
		value, _ := image.Attr(attr)
		if value = normalize.String(value); value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func kuronCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	links := ctx.DOM.Selections(".jku-recipe-top .jku-post-grid-categories a")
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

func kuronIngredients(ctx *Context) (any, bool, error) {
	content := kuronContent(ctx)
	if content == nil {
		return nil, false, nil
	}
	var heading *goquery.Selection
	content.Find("h2, h3, h4, h5").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		text := strings.ToLower(normalize.String(candidate.Text()))
		if strings.HasPrefix(text, "składniki") || strings.HasPrefix(text, "skladniki") ||
			strings.HasPrefix(text, "ingredients") {
			heading = candidate
			return false
		}
		return true
	})
	if heading == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	for sibling := heading.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		name := goquery.NodeName(sibling)
		if kuronIsHeading(name) {
			text := strings.ToLower(normalize.String(sibling.Text()))
			if strings.HasPrefix(text, "sposób") || strings.HasPrefix(text, "sposob") ||
				strings.HasPrefix(text, "przygotowanie") || strings.HasPrefix(text, "wykonanie") ||
				strings.HasPrefix(text, "instructions") {
				break
			}
			if name == "h2" {
				break
			}
			continue
		}
		if name != "ul" && name != "ol" {
			continue
		}
		sibling.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
			if text := normalize.String(item.Text()); text != "" {
				items = append(items, text)
			}
		})
	}
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func kuronInstructions(ctx *Context) (any, bool, error) {
	content := kuronContent(ctx)
	if content == nil {
		return nil, false, nil
	}
	var heading *goquery.Selection
	content.Find("h2, h3, h4").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		text := strings.ToLower(normalize.String(candidate.Text()))
		if strings.HasPrefix(text, "sposób przygotowania") || strings.HasPrefix(text, "sposob przygotowania") ||
			strings.HasPrefix(text, "przygotowanie") || strings.HasPrefix(text, "wykonanie") {
			heading = candidate
			return false
		}
		return true
	})
	if heading == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
	currentName := ""
	expectStep := false
	for sibling := heading.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		name := goquery.NodeName(sibling)
		if kuronIsHeading(name) {
			text := normalize.String(sibling.Text())
			lower := strings.ToLower(text)
			if strings.HasPrefix(lower, "krok") {
				currentName = strings.TrimSpace(strings.TrimSuffix(text, ":"))
				expectStep = true
				continue
			}
			expectStep = false
			if name == "h2" {
				break
			}
			currentName = ""
			continue
		}
		if !expectStep {
			continue
		}
		var text string
		switch name {
		case "p", "div":
			text = normalize.String(sibling.Text())
		default:
			continue
		}
		if text == "" {
			continue
		}
		steps = append(steps, schema.Instruction{
			Name: currentName,
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
		expectStep = false
		currentName = ""
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func kuronIsHeading(name string) bool {
	switch name {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return true
	default:
		return false
	}
}
