package sites

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Zajadam ports rcpr's zajadam.pl extractor. The site publishes no Recipe
// JSON-LD and its OpenGraph image uses a host its TLS certificate does not
// cover, so the visible article markup is authoritative.
var zajadamScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        zajadamTitle,
		"description":  zajadamDescription,
		"image":        zajadamImage,
		"ingredients":  zajadamIngredients,
		"instructions": zajadamInstructions,
		"category":     zajadamCategories,
	},
}

const zajadamBaseURL = "https://www.zajadam.pl"

func zajadamTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	title := normalize.String(ctx.DOM.Text("article .page-title"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func zajadamDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.OpenGraph == nil {
		return nil, false, nil
	}
	description, err := ctx.OpenGraph.Description()
	if err != nil {
		return nil, false, nil //nolint:nilerr // absent OG description falls back to schema
	}
	if description == "" {
		return nil, false, nil
	}
	return normalize.String(description), true, nil
}

func zajadamImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	image := ctx.DOM.Selection("article .article__banner img")
	if image == nil {
		return nil, false, nil
	}
	raw := zajadamImageSource(image)
	resolved := zajadamResolveImage(raw)
	if resolved == "" {
		return nil, false, nil
	}
	return zajadamCleanImage(resolved), true, nil
}

func zajadamIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("article .article__ingredients-list")
	if container == nil {
		return nil, false, nil
	}
	var items []string
	container.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func zajadamInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	ctx.DOM.Selections("article .article__instruction-step").Each(func(_ int, step *goquery.Selection) {
		text := normalize.String(step.Text())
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

func zajadamCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	ctx.DOM.Selections(".article__tags a[rel=tag]").Each(func(_ int, link *goquery.Selection) {
		name := normalize.String(link.Text())
		if name == "" || strings.EqualFold(name, "przepis") {
			return
		}
		categories = append(categories, name)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func zajadamImageSource(selection *goquery.Selection) string {
	for _, attribute := range []string{"data-src", "data-lazy-src", "data-original", "src"} {
		value, _ := selection.Attr(attribute)
		value = strings.TrimSpace(value)
		if value == "" || strings.HasPrefix(strings.ToLower(value), "data:") {
			continue
		}
		return value
	}
	return ""
}

func zajadamResolveImage(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if parsed.Scheme != "" {
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return ""
		}
		return parsed.String()
	}
	base, err := url.Parse(zajadamBaseURL)
	if err != nil {
		return ""
	}
	return base.ResolveReference(parsed).String()
}

var zajadamThumbnail = regexp.MustCompile(`-(\d+)x(\d+)(\.\w+)$`)

func zajadamCleanImage(raw string) string {
	if raw == "" {
		return ""
	}
	result := raw
	if match := zajadamThumbnail.FindStringSubmatch(result); match != nil {
		width, _ := strconv.Atoi(match[1])
		height, _ := strconv.Atoi(match[2])
		if width <= 1024 && height <= 1024 {
			result = zajadamThumbnail.ReplaceAllString(result, match[3])
		}
	}
	parsed, err := url.Parse(result)
	if err != nil {
		return result
	}
	if parsed.RawQuery != "" {
		query := parsed.Query()
		changed := false
		for _, key := range []string{"w", "h", "width", "height", "resize", "fit", "size"} {
			if query.Has(key) {
				query.Del(key)
				changed = true
			}
		}
		if changed {
			parsed.RawQuery = query.Encode()
			result = parsed.String()
		}
	}
	return result
}
