package sites

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Billa ports recipe_scrapers.Billa for billa.at.
var billaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       billaAuthor,
		"image":        billaImage,
		"ingredients":  billaIngredients,
		"instructions": billaInstructions,
		"site_name":    billaSiteName,
		"title":        billaTitle,
		"total_time":   billaTotalTime,
		"yields":       billaYields,
	},
}

func billaSiteName(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.SiteName(); err == nil {
			return value, true, nil
		}
	}
	return "BILLA", true, nil
}

func billaAuthor(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Author(); err == nil && value != "" {
			return value, true, nil
		}
	}
	return "BILLA AG", true, nil
}

func billaTitle(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Title(); err == nil && value != "" {
			return value, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	if h1 := ctx.DOM.Selection("h1"); h1 != nil {
		return normalize.String(billaSpacedText(ctx, h1)), true, nil
	}
	if title := ctx.DOM.Selection("title"); title != nil {
		raw := normalize.String(title.Text())
		return strings.TrimSpace(strings.Split(raw, "|")[0]), true, nil
	}
	return nil, true, nil
}

func billaIngredients(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value := ctx.Schema.Ingredients(); len(value) > 0 {
			return value, true, nil
		}
	}
	items := []string{}
	if ctx == nil || ctx.DOM == nil {
		return items, true, nil
	}
	billaIngredientsFrom(ctx, ".ws-recipe-ingredients li", &items)
	if len(items) > 0 {
		return items, true, nil
	}
	billaIngredientsFrom(ctx, "main ul li", &items)
	return items, true, nil
}

func billaIngredientsFrom(ctx *Context, selector string, items *[]string) {
	selections := ctx.DOM.Selections(selector)
	if selections == nil {
		return
	}
	selections.Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(billaSpacedText(ctx, item)); text != "" {
			*items = append(*items, text)
		}
	})
}

func billaInstructions(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value := ctx.Schema.Instructions(); value != "" {
			return value, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	steps := []string{}
	nodes := ctx.DOM.Selections(".ws-recipe-steps__description")
	if nodes != nil {
		nodes.Each(func(_ int, node *goquery.Selection) {
			if text := normalize.String(billaSpacedText(ctx, node)); text != "" {
				steps = append(steps, text)
			}
		})
	}
	if len(steps) > 0 {
		return strings.Join(steps, "\n"), true, nil
	}

	list := ctx.DOM.Selection("main ol")
	if list == nil {
		return nil, true, nil
	}
	items := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(billaSpacedText(ctx, item)); text != "" {
			items = append(items, text)
		}
	})
	if len(items) == 0 {
		return nil, true, nil
	}
	return strings.Join(items, "\n"), true, nil
}

func billaYields(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Yields(); err == nil && value != "" {
			return value, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	quantity := ctx.DOM.Selection(`.ws-select-quantity__container__input[aria-label="Portionen"]`)
	if quantity == nil {
		quantity = ctx.DOM.Selection(".ws-select-quantity__container__input")
	}
	if quantity != nil {
		if value, _ := quantity.Attr("value"); value != "" {
			yields, err := normalize.Yields(value)
			if err != nil {
				return nil, true, err
			}
			return yields, true, nil
		}
	}

	calculator := ctx.DOM.Selections(".ws-recipe-ingredients-serving-calculator__item")
	if calculator != nil {
		var result any
		var resultErr error
		calculator.EachWithBreak(func(_ int, item *goquery.Selection) bool {
			text := normalize.String(billaSpacedText(ctx, item))
			if !billaHasDigit(text) {
				return true
			}
			yields, err := normalize.Yields(text)
			if err != nil {
				resultErr = err
				return false
			}
			result = yields
			return false
		})
		if resultErr != nil {
			return nil, true, resultErr
		}
		if result != nil {
			return result, true, nil
		}
	}
	return nil, true, nil
}

func billaTotalTime(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.TotalTime(); err == nil && value != 0 {
			return value, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	nodes := ctx.DOM.Selections(".ws-recipe-time")
	if nodes == nil {
		return nil, true, nil
	}
	preferred := []string{"fertig", "gesamt", "total"}
	var result any
	var resultErr error
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		text := strings.ToLower(normalize.String(billaSpacedText(ctx, node)))
		for _, label := range preferred {
			if !strings.Contains(text, label) {
				continue
			}
			minutes, ok, err := normalize.Minutes(text)
			if err != nil {
				resultErr = err
				return false
			}
			if ok && minutes != 0 {
				result = minutes
				return false
			}
			return true
		}
		return true
	})
	if resultErr != nil {
		return nil, true, resultErr
	}
	if result != nil {
		return result, true, nil
	}
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		text := normalize.String(billaSpacedText(ctx, node))
		minutes, ok, err := normalize.Minutes(text)
		if err != nil {
			resultErr = err
			return false
		}
		if ok && minutes != 0 {
			result = minutes
			return false
		}
		return true
	})
	if resultErr != nil {
		return nil, true, resultErr
	}
	return result, true, nil
}

func billaImage(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if image, err := ctx.Schema.Image(); err == nil && image != "" {
			return billaURLJoin(ctx.URL, image), true, nil
		}
	}
	if ctx != nil && ctx.OpenGraph != nil {
		if image, err := ctx.OpenGraph.Image(); err == nil && image != "" {
			return billaURLJoin(ctx.URL, image), true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	img := ctx.DOM.Selection(".ws-recipe-slug__image img")
	if img == nil {
		return nil, true, nil
	}
	for _, attribute := range []string{"src", "data-src", "data-original", "currentsrc"} {
		if source, _ := img.Attr(attribute); source != "" {
			return billaURLJoin(ctx.URL, source), true, nil
		}
	}
	return nil, true, nil
}

// billaSpacedText mirrors BeautifulSoup's get_text(" ", strip=True): every
// stripped non-empty text node is joined with one space.
func billaSpacedText(ctx *Context, selection *goquery.Selection) string {
	parts := []string{}
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

func billaHasDigit(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsDigit(r) || unicode.IsNumber(r)
	})
}

// billaURLJoin mirrors urllib.parse.urljoin for the URL shapes used by the
// image fallbacks.
func billaURLJoin(base, reference string) string {
	if reference == "" {
		return ""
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
