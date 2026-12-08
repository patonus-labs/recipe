package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// QuiToque ports recipe_scrapers.QuiToque for quitoque.fr.
var quiToqueScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "QuiToque", true, nil
		},
		"canonical_url": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, `meta[property="og:url"]`, "content"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return Text(ctx, ".primary-ghost"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.container.body-2.regular.mt-2.mb-4"), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "#equipment .ingredient-list li"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return quiToqueImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return quiToqueIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "#preparation-steps li"), "\n"), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return quiToqueKeywords(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return quiToqueNutrients(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return quiToqueTime(ctx, "En cuisine")
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1.title-2"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return quiToqueTime(ctx, "Total")
		},
		"yields": quiToqueYields,
	},
}

// quiToqueImage mirrors soup.find(class_="image").find("img")["src"].
func quiToqueImage(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection(".image")
	if container == nil {
		return nil
	}
	image := container.Find("img").First()
	if image.Length() == 0 {
		return nil
	}
	src, ok := image.Attr("src")
	if !ok {
		return nil
	}
	return src
}

func quiToqueIngredients(ctx *Context) []string {
	out := Texts(ctx, "#ingredients .ingredient-list li")
	return append(out, Texts(ctx, ".kitchen-list li")...)
}

func quiToqueKeywords(ctx *Context) []string {
	tags := []string{}
	if ctx == nil || ctx.DOM == nil {
		return tags
	}
	container := ctx.DOM.Selection("#product-tags")
	if container == nil {
		return tags
	}
	container.Find(".badge").Each(func(_ int, tag *goquery.Selection) {
		tags = append(tags, normalize.String(tag.Text()))
	})
	return normalize.CSVTags(strings.Join(tags, ","), false)
}

// quiToqueNutrients reads the seven labels upstream reports from #portion.
func quiToqueNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection("#portion")
	if section == nil {
		return out
	}
	nutrients := []struct {
		key   string
		label string
	}{
		{"calories", "Énergie (kCal)"},
		{"fatContent", "Matières grasses"},
		{"saturatedFatContent", "dont acides gras saturés"},
		{"carbohydrateContent", "Glucides"},
		{"sugarContent", "dont sucre"},
		{"fiberContent", "Fibres"},
		{"proteinContent", "Protéines"},
	}
	for _, nutrient := range nutrients {
		out[nutrient.key] = quiToqueNutrient(section, nutrient.label)
	}
	return out
}

// quiToqueNutrient finds the bold label paragraph and reads the sibling value.
func quiToqueNutrient(section *goquery.Selection, label string) string {
	var target *goquery.Selection
	section.Find("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if paragraph.Text() == label {
			target = paragraph
			return false
		}
		return true
	})
	if target == nil {
		return ""
	}
	value := target.Parent().Find("p.regular").First()
	if value.Length() == 0 {
		return ""
	}
	return normalize.String(value.Text())
}

// quiToqueTime scans every div for the label and keeps the normalized text of
// the last match, as upstream's find_all("div") loop does.
func quiToqueTime(ctx *Context, label string) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	value := ""
	found := false
	ctx.DOM.Selections("div, .recipe-infos-short .item-info").Each(func(_ int, item *goquery.Selection) {
		if !strings.Contains(item.Text(), label) {
			return
		}
		value = strings.ReplaceAll(normalize.String(item.Text()), label, "")
		found = true
	})
	if !found {
		return nil, false, nil
	}
	minutes, ok, err := normalize.Minutes(value)
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func quiToqueYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	ingredients := ctx.DOM.Selection("#ingredients")
	if ingredients == nil {
		return nil, false, nil
	}
	serving := ingredients.Find("p.body-2").First()
	if serving.Length() == 0 {
		return nil, false, nil
	}
	value, err := normalize.Yields(normalize.String(serving.Text()))
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
