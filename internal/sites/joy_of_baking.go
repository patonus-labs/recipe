package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// JoyOfBaking ports recipe_scrapers.JoyOfBaking for joyofbaking.com. The site
// is an old FrontPage template with hRecipe microformat classes and no
// schema.org Recipe data, so every checked field is extracted from the
// .hrecipe markup directly.
var joyOfBakingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     joyOfBakingCategory,
		"description":  joyOfBakingDescription,
		"image":        joyOfBakingImage,
		"ingredients":  joyOfBakingIngredients,
		"instructions": joyOfBakingInstructions,
		"title":        joyOfBakingTitle,
	},
}

func joyOfBakingTitle(ctx *Context) (any, bool, error) {
	title := Text(ctx, "div.hrecipe h1.fn")
	if title == "" {
		return nil, false, nil
	}
	for _, suffix := range []string{" Recipe & Video", " Recipe"} {
		if strings.HasSuffix(title, suffix) {
			title = strings.TrimSpace(strings.TrimSuffix(title, suffix))
			break
		}
	}
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func joyOfBakingDescription(ctx *Context) (any, bool, error) {
	description := normalize.String(Attr(ctx, `meta[name="description"]`, "content"))
	if description == "" {
		description = normalize.String(Attr(ctx, `meta[property="og:description"]`, "content"))
	}
	if description == "" {
		return nil, false, nil
	}
	description = strings.TrimSpace(strings.TrimSuffix(description, " With Demo Video"))
	return description, true, nil
}

func joyOfBakingImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	src := Attr(ctx, "div.hrecipe img.photo", "src")
	if src == "" {
		if og := Attr(ctx, `meta[property="og:image"]`, "content"); og != "" {
			return og, true, nil
		}
		return nil, false, nil
	}
	resolved := joyOfBakingResolveURL(ctx.URL, src)
	if resolved == "" {
		return nil, true, nil
	}
	return resolved, true, nil
}

func joyOfBakingResolveURL(baseURL, raw string) string {
	reference, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	if reference.IsAbs() {
		return reference.String()
	}
	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme == "" {
		return reference.String()
	}
	return base.ResolveReference(reference).String()
}

func joyOfBakingIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	items := ctx.DOM.Selections(`div.hrecipe td[width="250"] p`)
	if items == nil || items.Length() == 0 {
		items = ctx.DOM.Selections("div.hrecipe p.ingredient")
	}
	if items == nil {
		return nil, false, nil
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		value := normalize.String(item.Text())
		if value == "" || strings.HasSuffix(value, ":") {
			return
		}
		out = append(out, value)
	})
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}

// joyOfBakingInstructions walks the direction cell in document order. Older
// pages wrap the first step directly in the cell instead of a paragraph, so
// direct children are handled uniformly.
func joyOfBakingInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection(`div.hrecipe td[width="353"]`)
	if container == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	first := true
	container.Contents().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		text := normalize.String(child.Text())
		if text == "" {
			return true
		}
		lower := strings.ToLower(text)
		if strings.HasPrefix(lower, "view comments") || strings.HasPrefix(lower, "reference:") {
			return false
		}
		if strings.HasPrefix(lower, "makes ") || strings.HasPrefix(lower, "serves ") {
			return true
		}
		if first {
			text = joyOfBakingStripStepLabel(text)
			first = false
		}
		if text == "" {
			return true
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

// joyOfBakingStripStepLabel removes a leading recipe title label such as
// "Chocolate Chip Cookies: " or "Pancake Recipe: " from the first step.
func joyOfBakingStripStepLabel(text string) string {
	idx := strings.Index(text, ":")
	if idx <= 0 || idx > 80 {
		return text
	}
	label := strings.TrimSpace(text[:idx])
	if label == "" || strings.ContainsAny(label, "0123456789") {
		return text
	}
	lower := strings.ToLower(label)
	if strings.HasPrefix(lower, "note") || strings.HasPrefix(lower, "tip") {
		return text
	}
	rest := strings.TrimSpace(text[idx+1:])
	if rest == "" {
		return text
	}
	return rest
}

// joyOfBakingCategory is handled as empty: the legacy pages do not publish a
// category or breadcrumb for the recipe.
func joyOfBakingCategory(*Context) (any, bool, error) {
	return []string{}, true, nil
}
