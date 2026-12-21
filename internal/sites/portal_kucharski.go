package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// PortalKucharski ports rcpr's portalkucharski.pl extractor. The recipe page
// has no schema.org metadata; its fields come from the server-rendered
// pk-recipe markup, and relative image paths resolve against the recipe URL.
var portalKucharskiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        portalKucharskiTitle,
		"description":  portalKucharskiDescription,
		"image":        portalKucharskiImage,
		"ingredients":  portalKucharskiIngredients,
		"instructions": portalKucharskiInstructions,
		"category":     portalKucharskiCategories,
	},
}

const portalKucharskiBaseURL = "https://portalkucharski.pl/"

func portalKucharskiTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	title := normalize.String(ctx.DOM.Text(".pk-recipe-header h1"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func portalKucharskiDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := normalize.String(ctx.DOM.Text(".pk-recipe-header__lead"))
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}

func portalKucharskiImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	raw := normalize.String(Attr(ctx, ".pk-recipe-photo img", "src"))
	if raw == "" {
		raw = normalize.String(Attr(ctx, ".pk-recipe-photo", "href"))
	}
	if raw == "" {
		return nil, false, nil
	}
	resolved := portalKucharskiResolveURL(ctx.URL, raw)
	if resolved == "" {
		return nil, false, nil
	}
	return resolved, true, nil
}

func portalKucharskiResolveURL(baseRaw, raw string) string {
	baseRaw = strings.TrimSpace(baseRaw)
	if baseRaw == "" {
		baseRaw = portalKucharskiBaseURL
	}
	base, err := url.Parse(baseRaw)
	if err != nil {
		return ""
	}
	reference, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return base.ResolveReference(reference).String()
}

func portalKucharskiIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var items []string
	ctx.DOM.Selections(".pk-ingredient-list li").Each(func(_ int, item *goquery.Selection) {
		name := normalize.String(item.Find("span").First().Text())
		amount := normalize.String(item.Find("strong").First().Text())
		text := normalize.String(strings.TrimSpace(name + " " + amount))
		if text == "" {
			text = normalize.String(item.Text())
		}
		if text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func portalKucharskiInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	ctx.DOM.Selections(".pk-recipe-preparation").Each(func(_ int, item *goquery.Selection) {
		text := portalKucharskiTrimSignoff(normalize.String(item.Text()))
		if text == "" {
			return
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

// portalKucharskiTrimSignoff removes a trailing "Smacznego" sign-off that the
// site appends directly to the method paragraph.
func portalKucharskiTrimSignoff(text string) string {
	lower := strings.ToLower(text)
	const signoff = "smacznego"
	index := strings.LastIndex(lower, signoff)
	if index <= 0 {
		return text
	}
	tail := strings.TrimSpace(lower[index+len(signoff):])
	if tail != "" && tail != "." && tail != "!" {
		return text
	}
	prefix := strings.TrimSpace(text[:index])
	if prefix == "" {
		return text
	}
	return prefix
}

func portalKucharskiCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	ctx.DOM.Selections(".pk-recipe-header .pk-eyebrow").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			categories = append(categories, text)
		}
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}
