package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// DonalSkehan ports recipe_scrapers.DonalSkehan for donalskehan.com.
var donalSkehanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "img.img-fluid", "alt"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("h6.catColour.dk-label"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, `meta[name="description"]`, "content"), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return donalSkehanEquipment(ctx), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "img.img-fluid.shadow", "src"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "div.tab-pane#metric p strong", "div.tab-pane#metric p:not(:has(strong))")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return donalSkehanIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return donalSkehanInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return donalSkehanKeywords(ctx), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Donal Skehan", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("title"), true, nil
		},
		"total_time": donalSkehanTotalTime,
		"yields":     donalSkehanYields,
	},
}

func donalSkehanIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection("div.tab-pane.fade.show.active#metric")
	if section == nil {
		return out
	}
	section.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		if strong := paragraph.Find("strong").First(); strong.Length() > 0 {
			if strings.HasSuffix(donalSkehanStrippedText(ctx, strong), ":") {
				return
			}
		}
		if text := donalSkehanSpacedText(ctx, paragraph); text != "" {
			out = append(out, text)
		}
	})
	return out
}

func donalSkehanInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	section := ctx.DOM.Selection("div.recipe.steps.container-fluid")
	if section == nil {
		return ""
	}
	lines := []string{}
	section.Find("li.list-group-item").Each(func(_ int, step *goquery.Selection) {
		lines = append(lines, strings.TrimSpace(step.Text()))
	})
	return strings.Join(lines, "\n")
}

func donalSkehanKeywords(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection("ul#tag")
	if section == nil {
		return out
	}
	section.Find("li.list-inline-item.mb-2").Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return out
}

func donalSkehanEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection("div.need")
	if section == nil {
		return out
	}
	section.Find("p").Each(func(_ int, item *goquery.Selection) {
		if text := strings.TrimSpace(item.Text()); text != "" {
			out = append(out, text)
		}
	})
	return out
}

func donalSkehanTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value any
	var parseErr error
	found := false
	ctx.DOM.Selections("li.list-inline-item.mb-2").Each(func(_ int, item *goquery.Selection) {
		if found || item.Find(`img[alt="time"]`).Length() == 0 {
			return
		}
		found = true
		minutes, ok, err := normalize.Minutes(item.Text())
		if err != nil {
			parseErr = err
			return
		}
		if ok {
			value = minutes
		}
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	return value, true, nil
}

func donalSkehanYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value any
	var parseErr error
	found := false
	ctx.DOM.Selections("li.list-inline-item.mb-2").Each(func(_ int, item *goquery.Selection) {
		text := item.Text()
		if found || !strings.Contains(strings.ToLower(text), "serves") {
			return
		}
		found = true
		yield, err := normalize.Yields(text)
		if err != nil {
			parseErr = err
			return
		}
		value = yield
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	return value, true, nil
}

// donalSkehanSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func donalSkehanSpacedText(ctx *Context, selection *goquery.Selection) string {
	parts := []string{}
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

// donalSkehanStrippedText mirrors BeautifulSoup.get_text(strip=True).
func donalSkehanStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
