package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// QuakerOats ports recipe_scrapers.QuakerOats for quakeroats.com.
var quakerOatsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "The Quaker Oats Company", true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return quakerOatsCooktime(ctx, 1)
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			tag := ctx.DOM.Selection(`meta[name="description"]`)
			if tag == nil {
				return nil, true, nil
			}
			content, _ := tag.Attr("content")
			if content == "" {
				return nil, true, nil
			}
			return normalize.String(content), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingrd-txts li p strong", ".ingrd-txts li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return quakerOatsIngredients(ctx), true, nil
		},
		"instructions": quakerOatsInstructions,
		"language": func(*Context) (any, bool, error) {
			return "en-US", true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return quakerOatsCooktime(ctx, 0)
		},
		"title":      quakerOatsTitle,
		"total_time": quakerOatsTotalTime,
		"yields":     quakerOatsYields,
	},
}

func quakerOatsTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	title := ctx.DOM.Selection("title")
	if title == nil {
		return "", true, nil
	}
	text := strings.ReplaceAll(title.Text(), "Recipe | Quaker Oats", "")
	return normalize.String(strings.TrimSpace(text)), true, nil
}

func quakerOatsCooktime(ctx *Context, index int) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return 0, true, nil
	}
	times := ctx.DOM.Selections(`span[id*="lblCooktime"]`)
	if times == nil || times.Length() != 2 {
		return 0, true, nil
	}
	minutes, ok, err := normalize.Minutes(times.Eq(index).Text())
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func quakerOatsTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return 0, true, nil
	}
	times := ctx.DOM.Selections(`span[id*="lblCooktime"]`)
	if times == nil || times.Length() != 2 {
		return 0, true, nil
	}
	prep, prepOK, err := normalize.Minutes(times.Eq(0).Text())
	if err != nil {
		return nil, true, err
	}
	cook, cookOK, err := normalize.Minutes(times.Eq(1).Text())
	if err != nil {
		return nil, true, err
	}
	if !prepOK || !cookOK {
		return nil, true, nil
	}
	return prep + cook, true, nil
}

func quakerOatsYields(ctx *Context) (any, bool, error) {
	value, err := normalize.Yields(quakerOatsMetadataFromSpan(ctx, "lblServings"))
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func quakerOatsIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection(`div[id*="lblIngredients"]`)
	if container == nil {
		return out
	}
	list := container.Find("ul").First()
	if list.Length() == 0 {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		quantity := ""
		cleaned := item.Clone()
		quantityTag := cleaned.Find("span.quantity").First()
		if quantityTag.Length() > 0 {
			quantity = normalize.String(quantityTag.Text())
			quantityTag.Remove()
		}
		name := normalize.String(cleaned.Text())
		out = append(out, strings.TrimSpace(quantity+" "+name))
	})
	return out
}

func quakerOatsInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	section := ctx.DOM.Selection("div.CookingContent")
	if section == nil {
		return nil, true, nil
	}
	list := section.Find("ul.cook-desc").First()
	if list.Length() == 0 {
		return nil, true, nil
	}
	steps := []string{}
	list.Find("li").Each(func(_ int, step *goquery.Selection) {
		steps = append(steps, normalize.String(step.Text()))
	})
	return strings.Join(steps, "\n"), true, nil
}

// quakerOatsMetadataFromSpan mirrors _get_metadata_from_span: find the first
// span whose id contains the partial id and return its get_text(strip=True).
func quakerOatsMetadataFromSpan(ctx *Context, partialID string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	span := ctx.DOM.Selection(`span[id*="` + partialID + `"]`)
	if span == nil {
		return ""
	}
	return quakerOatsStrippedText(ctx, span)
}

// quakerOatsStrippedText mirrors BeautifulSoup.get_text(strip=True).
func quakerOatsStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
