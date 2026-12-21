package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Coles registers coles.com.au as a supported site. Coles recipe pages publish
// an empty Recipe JSON-LD placeholder and render the recipe in HTML, so the
// checked fields are read from the dedicated recipe markup.
var colesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        colesTitle,
		"description":  colesDescription,
		"image":        colesImage,
		"ingredients":  colesIngredients,
		"instructions": colesInstructions,
		"category":     colesCategory,
	},
}

func colesTitle(ctx *Context) (any, bool, error) {
	title := Text(ctx, "#recipe-summary-title")
	if title == "" {
		title = Text(ctx, "h1")
	}
	return title, true, nil
}

func colesDescription(ctx *Context) (any, bool, error) {
	description := colesCleanDescription(Attr(ctx, `meta[name="description"]`, "content"))
	if description == "" {
		description = colesCleanDescription(Attr(ctx, `meta[property="og:description"]`, "content"))
	}
	return description, true, nil
}

func colesCleanDescription(value string) string {
	value = normalize.String(value)
	for {
		trimmed := strings.TrimSpace(value)
		for _, suffix := range []string{`\r\n`, `\r`, `\n`} {
			trimmed = strings.TrimSuffix(trimmed, suffix)
		}
		trimmed = strings.TrimSpace(trimmed)
		if trimmed == value {
			return trimmed
		}
		value = trimmed
	}
}

func colesImage(ctx *Context) (any, bool, error) {
	src := strings.TrimSpace(Attr(ctx, `img[itemprop="image"]`, "src"))
	if src == "" {
		src = strings.TrimSpace(Attr(ctx, `meta[property="og:image"]`, "content"))
	}
	if src == "" {
		return nil, true, nil
	}
	return colesAbsoluteURL(src), true, nil
}

func colesAbsoluteURL(raw string) string {
	base, err := url.Parse("https://www.coles.com.au")
	if err != nil {
		return raw
	}
	reference, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return base.ResolveReference(reference).String()
}

func colesIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	items := make([]string, 0)
	ctx.DOM.Selections("#recipe-ingredients li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func colesInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#recipe-method")
	if root == nil {
		return nil, false, nil
	}
	steps := make([]schema.Instruction, 0)
	root.Find("li").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(item.Find("div").First().Text())
		if text == "" {
			text = normalize.String(item.Text())
		}
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	})
	steps = filterNoiseSteps(steps)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}

func colesCategory(ctx *Context) (any, bool, error) {
	return []string{}, true, nil
}
