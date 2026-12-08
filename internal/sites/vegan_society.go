package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// VeganSociety ports recipe_scrapers.VeganSociety for vegansociety.com.
var veganSocietyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       veganSocietyAuthor,
		"category":     veganSocietyCategory,
		"description":  veganSocietyDescription,
		"image":        veganSocietyImage,
		"ingredients":  veganSocietyIngredients,
		"instructions": veganSocietyInstructions,
		"title":        veganSocietyTitle,
	},
}

func veganSocietyAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return veganSocietySiteName(ctx), true, nil
	}
	if instructions := veganSocietyContentList(ctx, "Method", true); instructions != nil {
		authors := []string{}
		instructions.NextAllFiltered("p").Each(func(_ int, paragraph *goquery.Selection) {
			emphasis := paragraph.Find("em").First()
			if emphasis.Length() > 0 && strings.Contains(emphasis.Text(), " by ") {
				authors = append(authors, strings.TrimSpace(emphasis.Text()))
			}
		})
		if len(authors) > 0 {
			return strings.Join(authors, "; "), true, nil
		}
	}
	return veganSocietySiteName(ctx), true, nil
}

// veganSocietySiteName mirrors the schema/OpenGraph site_name fallback used by
// the upstream plugins.
func veganSocietySiteName(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	if ctx.Schema != nil {
		if name, err := ctx.Schema.SiteName(); err == nil && name != "" {
			return name
		}
	}
	if ctx.OpenGraph != nil {
		if name, err := ctx.OpenGraph.SiteName(); err == nil && name != "" {
			return name
		}
	}
	return ""
}

func veganSocietyIngredients(ctx *Context) (any, bool, error) {
	list := veganSocietyContentList(ctx, "Ingredients", false)
	if list == nil {
		return nil, true, errors.New("vegansociety: could not find ingredients")
	}
	out := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return out, true, nil
}

func veganSocietyInstructions(ctx *Context) (any, bool, error) {
	list := veganSocietyContentList(ctx, "Method", true)
	if list == nil {
		return nil, true, errors.New("vegansociety: could not find instructions")
	}
	steps := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		steps = append(steps, strings.TrimSpace(item.Text()))
	})
	return strings.Join(steps, "\n"), true, nil
}

func veganSocietyTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	value, err := ctx.Schema.Title()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func veganSocietyCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	value, err := ctx.Schema.Category()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func veganSocietyImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	value, err := ctx.Schema.Image()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func veganSocietyDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	value, err := ctx.Schema.Description()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

// veganSocietyContentHeading returns the first h2/h3 containing the title.
func veganSocietyContentHeading(ctx *Context, title string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var heading *goquery.Selection
	ctx.DOM.Selections("h2, h3").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if strings.Contains(candidate.Text(), title) {
			heading = candidate
			return false
		}
		return true
	})
	return heading
}

// veganSocietyContentList finds the first ol/ul sibling after the content
// heading.
func veganSocietyContentList(ctx *Context, title string, ordered bool) *goquery.Selection {
	heading := veganSocietyContentHeading(ctx, title)
	if heading == nil {
		return nil
	}
	tag := "ul"
	if ordered {
		tag = "ol"
	}
	list := heading.NextAllFiltered(tag).First()
	if list.Length() == 0 {
		return nil
	}
	return list
}
