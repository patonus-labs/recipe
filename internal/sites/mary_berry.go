package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// MaryBerry ports rcpr's maryberry.co.uk extractor. Recipe pages do not publish
// schema.org data, so all extension-checked fields are read from the page
// markup.
var maryBerryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     maryBerryCategory,
		"description":  maryBerryDescription,
		"image":        maryBerryImage,
		"ingredients":  maryBerryIngredients,
		"instructions": maryBerryInstructions,
		"title":        maryBerryTitle,
	},
}

func maryBerryTitle(ctx *Context) (any, bool, error) {
	title := Text(ctx, ".RecipeOverview h1")
	if title == "" {
		title = Text(ctx, "h1")
	}
	return title, true, nil
}

func maryBerryDescription(ctx *Context) (any, bool, error) {
	return Text(ctx, ".RecipeOverview .Description"), true, nil
}

func maryBerryImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	style := Attr(ctx, ".RecipeOverview .ImCellIm", "style")
	raw := maryBerryStyleURL(style)
	if raw == "" {
		return "", true, nil
	}
	return maryBerryResolveURL(ctx.URL, raw), true, nil
}

func maryBerryIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	for _, value := range Texts(ctx, ".IngredientsList li") {
		if value != "" {
			out = append(out, value)
		}
	}
	return out, true, nil
}

func maryBerryInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	list := ctx.DOM.Selection(".NumberedList ul")
	if list == nil {
		return nil, false, nil
	}
	steps := []schema.Instruction{}
	currentName := ""
	list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
		if item.HasClass("Heading") {
			if heading := normalize.String(item.Text()); heading != "" {
				currentName = heading
			}
			return
		}
		if !item.HasClass("Item") {
			return
		}
		text := ""
		if divs := item.ChildrenFiltered("div"); divs.Length() > 0 {
			text = normalize.String(divs.Last().Text())
		}
		if text == "" {
			text = normalize.String(item.Text())
		}
		if text == "" {
			return
		}
		step := schema.Instruction{
			Name: currentName,
			Text: text,
			Kind: string(instruction.Classify(text)),
		}
		steps = append(steps, step)
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func maryBerryCategory(ctx *Context) (any, bool, error) {
	out := []string{}
	for _, value := range Texts(ctx, ".CourseList a.Active") {
		if value != "" {
			out = append(out, value)
		}
	}
	return out, true, nil
}

func maryBerryStyleURL(style string) string {
	start := strings.Index(strings.ToLower(style), "url(")
	if start < 0 {
		return ""
	}
	value := style[start+len("url("):]
	if end := strings.Index(value, ")"); end >= 0 {
		value = value[:end]
	}
	return strings.TrimSpace(strings.Trim(value, `'"`))
}

func maryBerryResolveURL(base, reference string) string {
	if reference == "" {
		return ""
	}
	if base == "" {
		base = "https://maryberry.co.uk/"
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return reference
	}
	referenceURL, err := url.Parse(reference)
	if err != nil {
		return reference
	}
	return baseURL.ResolveReference(referenceURL).String()
}
