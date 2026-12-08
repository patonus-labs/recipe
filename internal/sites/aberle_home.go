//nolint:nilerr // schema/parse errors map to unavailable values
package sites

import (
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// aberleHomeNutrientSelectors mirrors upstream NUTRIENT_MAP.
var aberleHomeNutrientSelectors = []struct {
	target   string
	selector string
}{
	{"calories", ".mv-create-nutrition-calories"},
	{"fatContent", ".mv-create-nutrition-total-fat"},
	{"saturatedFatContent", ".mv-create-nutrition-saturated-fat"},
	{"unsaturatedFatContent", ".mv-create-nutrition-unsaturated-fat"},
	{"transFatContent", ".mv-create-nutrition-trans-fat"},
	{"carbohydrateContent", ".mv-create-nutrition-carbohydrates"},
	{"sugarContent", ".mv-create-nutrition-sugar"},
	{"proteinContent", ".mv-create-nutrition-protein"},
	{"sodiumContent", ".mv-create-nutrition-sodium"},
	{"fiberContent", ".mv-create-nutrition-fiber"},
	{"cholesterolContent", ".mv-create-nutrition-cholesterol"},
}

// AberleHome ports recipe_scrapers.AberleHome for aberlehome.com.
var aberleHomeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":   aberleHomeAuthor,
		"category": aberleHomeCategory,
		"cook_time": func(ctx *Context) (any, bool, error) {
			return aberleHomeTime(ctx, "cook", ".mv-create-time-active .mv-time-part")
		},
		"description": aberleHomeDescription,
		"ingredients": aberleHomeIngredients,
		"instructions": func(ctx *Context) (any, bool, error) {
			return aberleHomeInstructions(ctx), true, nil
		},
		"nutrients": aberleHomeNutrients,
		"prep_time": func(ctx *Context) (any, bool, error) {
			return aberleHomeTime(ctx, "prep", ".mv-create-time-prep .mv-time-part")
		},
		"ratings": aberleHomeRatings,
		"ratings_count": func(ctx *Context) (any, bool, error) {
			return aberleHomeRatingsCount(ctx), true, nil
		},
		"title": aberleHomeTitle,
		"total_time": func(ctx *Context) (any, bool, error) {
			return aberleHomeTime(ctx, "total", ".mv-create-time-total .mv-time-part")
		},
		"yields": aberleHomeYields,
	},
}

func aberleHomeTitle(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if title, err := ctx.Schema.Title(); err == nil && title != "" {
			return title, true, nil
		}
	}
	return Text(ctx, ".entry-title"), true, nil
}

func aberleHomeAuthor(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author, true, nil
		}
	}
	return Attr(ctx, `meta[name="author"]`, "content"), true, nil
}

func aberleHomeCategory(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if category, err := ctx.Schema.Category(); err == nil && category != "" {
			return category, true, nil
		}
	}
	category := Text(ctx, ".mv-create-category")
	category = strings.TrimPrefix(category, "Category: ")
	return strings.TrimSpace(category), true, nil
}

func aberleHomeIngredients(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if ingredients := ctx.Schema.Ingredients(); len(ingredients) > 0 {
			return ingredients, true, nil
		}
	}
	return Texts(ctx, ".mv-create-ingredients li"), true, nil
}

// aberleHomeTime reads a schema duration first, then the MV Create fallback
// text. The fallback is parsed into minutes to fix PYBUG-0002..0004.
func aberleHomeTime(ctx *Context, kind, selector string) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		var minutes int
		var err error
		switch kind {
		case "total":
			minutes, err = ctx.Schema.TotalTime()
		case "cook":
			minutes, err = ctx.Schema.CookTime()
		case "prep":
			minutes, err = ctx.Schema.PrepTime()
		}
		if err == nil && minutes > 0 {
			return minutes, true, nil
		}
	}
	text := Text(ctx, selector)
	if text == "" {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(text)
	if err != nil || !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func aberleHomeDescription(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if description, err := ctx.Schema.Description(); err == nil && description != "" {
			return description, true, nil
		}
	}
	return Text(ctx, ".mv-create-description p"), true, nil
}

func aberleHomeInstructions(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if instructions := ctx.Schema.Instructions(); instructions != "" {
			return instructions
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	if items := ctx.DOM.Selections(".mv-create-instructions li"); items != nil && items.Length() > 0 {
		lines := make([]string, 0, items.Length())
		items.Each(func(_ int, item *goquery.Selection) {
			lines = append(lines, normalize.String(item.Text()))
		})
		return strings.Join(lines, "\n")
	}
	if paragraphs := ctx.DOM.Selections(".mv-create-instructions p"); paragraphs != nil && paragraphs.Length() > 0 {
		lines := make([]string, 0, paragraphs.Length())
		paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
			lines = append(lines, normalize.String(paragraph.Text()))
		})
		return strings.Join(lines, "\n")
	}
	return ""
}

func aberleHomeRatings(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if rating, err := ctx.Schema.Ratings(); err == nil {
			return rating, true, nil
		}
	}
	raw := Attr(ctx, ".mv-create-reviews", "data-mv-create-rating")
	if raw == "" {
		return nil, true, nil
	}
	rating, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return nil, true, nil
	}
	return rating, true, nil
}

// aberleHomeRatingsCount reads the fallback rating count as an integer to fix
// PYBUG-0006.
func aberleHomeRatingsCount(ctx *Context) any {
	if ctx != nil && ctx.Schema != nil {
		if count, err := ctx.Schema.RatingsCount(); err == nil {
			return count
		}
	}
	raw := Attr(ctx, ".mv-create-reviews", "data-mv-create-total-ratings")
	if raw == "" {
		return nil
	}
	count, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return nil
	}
	return int(count)
}

func aberleHomeYields(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if yields, err := ctx.Schema.Yields(); err == nil && yields != "" {
			return yields, true, nil
		}
	}
	return Text(ctx, ".mv-create-time-yield .mv-create-time-format"), true, nil
}

func aberleHomeNutrients(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if nutrients := ctx.Schema.Nutrients(); len(nutrients) > 0 {
			return nutrients, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	nutrients := map[string]string{}
	for _, item := range aberleHomeNutrientSelectors {
		selection := ctx.DOM.Selection(item.selector)
		if selection == nil {
			continue
		}
		// Upstream decomposes the label element before reading the stripped
		// item text, so "Calories: 242" becomes "242".
		cleaned := selection.Clone()
		cleaned.Find(".mv-create-nutrition-label").Remove()
		nutrients[item.target] = aberleHomeStrippedText(cleaned)
	}
	if len(nutrients) == 0 {
		return nil, true, nil
	}
	return nutrients, true, nil
}

// aberleHomeStrippedText mirrors BeautifulSoup's get_text(strip=True): each
// descendant text node is trimmed and concatenated without a separator.
func aberleHomeStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			b.WriteString(strings.TrimSpace(child.Text()))
			return
		}
		b.WriteString(aberleHomeStrippedText(child))
	})
	return b.String()
}
