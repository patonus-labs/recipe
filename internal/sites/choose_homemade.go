package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// ChooseHomemade ports recipe_scrapers.ChooseHomemade for choosehomemade.org.
var chooseHomemadeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Choose Homemade", true, nil
		},
		"category":       chooseHomemadeSummaryField("Meal"),
		"cooking_method": chooseHomemadeSummaryField("Method"),
		"ingredients":    chooseHomemadeIngredients,
		"instructions":   chooseHomemadeInstructions,
		"keywords":       chooseHomemadeKeywords,
		"title":          chooseHomemadeTitle,
		"total_time":     chooseHomemadeTotalTime,
		"yields":         chooseHomemadeYields,
	},
}

// chooseHomemadeSummaryField mirrors the category and cooking_method methods,
// which return the summary value for a label or None.
func chooseHomemadeSummaryField(label string) FieldFunc {
	return func(ctx *Context) (any, bool, error) {
		value, _ := chooseHomemadeSummaryValue(ctx, label)
		return value, true, nil
	}
}

// chooseHomemadeSummaryValue mirrors _get_summary_value: a case-insensitive
// label match inside .recipe-layout__summary-item.
func chooseHomemadeSummaryValue(ctx *Context, label string) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	items := ctx.DOM.Selections(".recipe-layout__summary-item")
	if items == nil {
		return "", false
	}
	label = strings.ToLower(label)
	var result string
	found := false
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		title := item.Find(".recipe-layout__summary-item-title").First()
		if title.Length() == 0 {
			return true
		}
		if !strings.Contains(strings.ToLower(chooseHomemadeStrippedText(ctx, title)), label) {
			return true
		}
		value := item.Find(".recipe-layout__summary-item-value").First()
		if value.Length() == 0 {
			return true
		}
		result = chooseHomemadeStrippedText(ctx, value)
		found = true
		return false
	})
	return result, found
}

func chooseHomemadeTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	title := ctx.DOM.Selection("h1.recipe-layout__content-title")
	if title == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	return chooseHomemadeStrippedText(ctx, title), true, nil
}

func chooseHomemadeTotalTime(ctx *Context) (any, bool, error) {
	value, found := chooseHomemadeSummaryValue(ctx, "Time")
	if !found {
		return nil, true, normalize.ErrElementNotFound
	}
	minutes, ok, err := normalize.Minutes(value)
	if err != nil || !ok {
		return nil, true, err
	}
	return minutes, true, nil
}

func chooseHomemadeYields(ctx *Context) (any, bool, error) {
	value, found := chooseHomemadeSummaryValue(ctx, "Servings")
	if !found {
		return nil, true, normalize.ErrElementNotFound
	}
	yields, err := normalize.Yields(value)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func chooseHomemadeKeywords(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out, true, nil
	}
	badges := ctx.DOM.Selections(".recipe-layout__badges img.recipe-layout__badge[alt]")
	if badges == nil {
		return out, true, nil
	}
	badges.Each(func(_ int, badge *goquery.Selection) {
		alt, _ := badge.Attr("alt")
		out = append(out, strings.TrimSpace(alt))
	})
	return out, true, nil
}

// chooseHomemadeIngredients removes only leading whitespace from each label,
// matching the upstream slice at the first non-space character.
func chooseHomemadeIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out, true, nil
	}
	labels := ctx.DOM.Selections("ul.recipe-ingredients__inner-list li .recipe-ingredient__label")
	if labels == nil {
		return out, true, nil
	}
	labels.Each(func(_ int, label *goquery.Selection) {
		text := label.Text()
		if index := strings.IndexFunc(text, func(r rune) bool {
			return !chooseHomemadeSpace(r)
		}); index >= 0 {
			text = text[index:]
		} else {
			text = ""
		}
		if text != "" {
			out = append(out, text)
		}
	})
	return out, true, nil
}

func chooseHomemadeInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	steps := ctx.DOM.Selections("ol.recipe-steps__inner li .recipe-step__inner")
	if steps == nil {
		return "", true, nil
	}
	lines := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		lines = append(lines, chooseHomemadeStrippedText(ctx, step))
	})
	return strings.Join(lines, "\n"), true, nil
}

// chooseHomemadeStrippedText mirrors BeautifulSoup's get_text(strip=True):
// trim every descendant text node and concatenate without a separator.
func chooseHomemadeStrippedText(ctx *Context, selection *goquery.Selection) string {
	var builder strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(value))
	}
	return builder.String()
}

// chooseHomemadeSpace mirrors Python's str.isspace set.
func chooseHomemadeSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}
