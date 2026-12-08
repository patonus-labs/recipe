package sites

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GrandFrais ports recipe_scrapers.GrandFrais for grandfrais.com.
var grandFraisScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Grand Frais", true, nil
		},
		"category": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"cook_time": grandFraisCookTime,
		"cuisine": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"description": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"image":        grandFraisImage,
		"ingredients":  grandFraisIngredients,
		"instructions": grandFraisInstructions,
		"nutrients": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"prep_time": grandFraisPrepTime,
		"ratings": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"total_time": grandFraisTotalTime,
	},
}

func grandFraisCookTime(ctx *Context) (any, bool, error) {
	text, ok := grandFraisRequirementText(ctx, "Cuisson")
	if !ok {
		return nil, true, nil
	}
	return grandFraisMinutes(text)
}

func grandFraisPrepTime(ctx *Context) (any, bool, error) {
	text, ok := grandFraisRequirementText(ctx, "Préparation")
	if !ok {
		return nil, true, nil
	}
	return grandFraisMinutes(text)
}

func grandFraisMinutes(text string) (any, bool, error) {
	minutes, ok, err := normalize.Minutes(text)
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func grandFraisRequirementText(ctx *Context, label string) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	var text string
	ctx.DOM.Selections("div.pre-requie-item").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		candidate := item.Text()
		if strings.Contains(candidate, label) {
			text = candidate
			return false
		}
		return true
	})
	return text, text != ""
}

func grandFraisTotalTime(ctx *Context) (any, bool, error) {
	cook, _, err := grandFraisCookTime(ctx)
	if err != nil {
		return nil, true, err
	}
	prep, _, err := grandFraisPrepTime(ctx)
	if err != nil {
		return nil, true, err
	}
	cookMinutes, _ := cook.(int)
	prepMinutes, _ := prep.(int)
	if cookMinutes != 0 && prepMinutes != 0 {
		return cookMinutes + prepMinutes, true, nil
	}
	if prepMinutes != 0 {
		return prepMinutes, true, nil
	}
	return nil, true, nil
}

func grandFraisImage(ctx *Context) (any, bool, error) {
	title := ""
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Title(); err == nil {
			title = value
		}
	}
	if title == "" || ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	src := ""
	found := false
	ctx.DOM.Selections("img").EachWithBreak(func(_ int, image *goquery.Selection) bool {
		alt, _ := image.Attr("alt")
		if alt != title {
			return true
		}
		src, _ = image.Attr("src")
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	canonical, err := url.Parse(grandFraisCanonicalURL(ctx))
	if err != nil {
		return nil, true, err
	}
	return canonical.Scheme + "://" + canonical.Host + src, true, nil
}

func grandFraisCanonicalURL(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	href := ""
	if ctx.DOM != nil {
		href = ctx.DOM.Attr(`link[rel="canonical"]`, "href")
	}
	if href == "" {
		return ctx.URL
	}
	base, err := url.Parse(ctx.URL)
	if err != nil {
		return href
	}
	relative, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(relative).String()
}

func grandFraisIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	div := ctx.DOM.Selection(`div[itemprop="ingredients"]`)
	if div == nil {
		return []string{}, true, nil
	}
	lines := strings.Split(div.Text(), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, grandFraisIngredient(line))
	}
	return out, true, nil
}

var grandFraisDecimalPattern = regexp.MustCompile(`^([0-9]+),([0-9]+)`)

var grandFraisFractions = []struct {
	glyph       string
	replacement string
}{
	{"½", "0.5"},
	{"⅓", "0.3333333333333333"},
	{"⅔", "0.6666666666666666"},
	{"¼", "0.25"},
	{"¾", "0.75"},
	{"⅕", "0.2"},
	{"⅖", "0.4"},
	{"⅗", "0.6"},
	{"⅘", "0.8"},
	{"⅙", "0.16666666666666666"},
	{"⅚", "0.8333333333333334"},
	{"⅛", "0.125"},
	{"⅜", "0.375"},
	{"⅝", "0.625"},
	{"⅞", "0.875"},
}

// grandFraisIngredient mirrors __normalize_ingredient: strip whitespace, drop
// leading dashes, normalize, convert a leading decimal comma, then replace
// unicode fractions.
func grandFraisIngredient(line string) string {
	cleaned := strings.TrimSpace(strings.TrimLeft(line, "-"))
	cleaned = normalize.String(cleaned)
	cleaned = grandFraisDecimalPattern.ReplaceAllString(cleaned, "$1.$2")
	for _, fraction := range grandFraisFractions {
		cleaned = strings.ReplaceAll(cleaned, fraction.glyph, fraction.replacement)
	}
	return cleaned
}

func grandFraisInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	div := ctx.DOM.Selection(`div[itemprop="recipeInstructions"]`)
	if div == nil {
		return "", true, nil
	}
	steps := make([]string, 0)
	div.Find("ul").Each(func(_ int, list *goquery.Selection) {
		steps = append(steps, normalize.String(list.Text()))
	})
	return strings.Join(steps, "\n"), true, nil
}
