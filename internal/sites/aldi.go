package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Aldi ports recipe_scrapers.Aldi for aldi.com.au.
var aldiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       aldiAuthor,
		"category":     aldiCategory,
		"cook_time":    aldiCookTime,
		"image":        aldiImage,
		"ingredients":  aldiIngredients,
		"instructions": aldiInstructions,
		"prep_time":    aldiPrepTime,
		"site_name": func(*Context) (any, bool, error) {
			return "Aldi", true, nil
		},
		"title":      aldiTitle,
		"total_time": aldiTotalTime,
		"yields":     aldiYields,
	},
}

var (
	aldiPrepPattern        = regexp.MustCompile(`(?i)prep`)
	aldiCookPattern        = regexp.MustCompile(`(?i)cook`)
	aldiYieldsPattern      = regexp.MustCompile(`(?i)(makes)|(serves)`)
	aldiIngredientsPattern = regexp.MustCompile(`Ingredients`)
)

func aldiAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	meta := ctx.DOM.Selection(`meta[name="author"]`)
	if meta == nil {
		return nil, true, nil
	}
	content, _ := meta.Attr("content")
	return content, true, nil
}

func aldiCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	element := ctx.DOM.Selection("a.tab-nav--link.dropdown--list--link.m-active")
	if element == nil {
		return nil, true, nil
	}
	title := element.Text()
	if position := strings.Index(title, " Recipe"); position != -1 {
		return title[:position], true, nil
	}
	return nil, true, nil
}

func aldiTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	return ctx.DOM.Text("h1"), true, nil
}

func aldiImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	figure := ctx.DOM.Selection("figure.csc-textpic-image.csc-textpic-last")
	if figure == nil {
		return nil, true, nil
	}
	image := figure.Find("img").First()
	if image.Length() == 0 {
		return nil, true, nil
	}
	src, _ := image.Attr("src")
	return src, true, nil
}

func aldiIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	heading := aldiFindTagWithString(ctx, "h2", aldiIngredientsPattern)
	if heading == nil {
		return []string{}, true, nil
	}
	list := aldiNextSiblingTag(heading, "ul")
	if list == nil {
		return []string{}, true, nil
	}
	out := make([]string, 0)
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return out, true, nil
}

func aldiInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	list := ctx.DOM.Selection("ol")
	if list == nil {
		return "", true, nil
	}
	steps := make([]string, 0)
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		steps = append(steps, strings.TrimSpace(item.Text()))
	})
	return strings.Join(steps, "\n"), true, nil
}

func aldiPrepTime(ctx *Context) (any, bool, error) {
	return aldiLabeledMinutes(ctx, aldiPrepPattern)
}

func aldiCookTime(ctx *Context) (any, bool, error) {
	return aldiLabeledMinutes(ctx, aldiCookPattern)
}

func aldiLabeledMinutes(ctx *Context, pattern *regexp.Regexp) (any, bool, error) {
	value, ok := aldiLabeledValue(ctx, pattern)
	if !ok {
		return nil, true, nil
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

func aldiTotalTime(ctx *Context) (any, bool, error) {
	prep, _, err := aldiPrepTime(ctx)
	if err != nil {
		return nil, true, err
	}
	cook, _, err := aldiCookTime(ctx)
	if err != nil {
		return nil, true, err
	}
	prepMinutes, _ := prep.(int)
	cookMinutes, _ := cook.(int)
	return prepMinutes + cookMinutes, true, nil
}

func aldiYields(ctx *Context) (any, bool, error) {
	value, ok := aldiLabeledValue(ctx, aldiYieldsPattern)
	if !ok {
		// Upstream passes str(None) to get_yields when the label is absent.
		value = "None"
	}
	yields, err := normalize.Yields(value)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

// aldiLabeledValue ports _get_value: find the first <b> whose single string
// child matches the label, then concatenate the parent's remaining content.
func aldiLabeledValue(ctx *Context, pattern *regexp.Regexp) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	var label *goquery.Selection
	ctx.DOM.Selections("b").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Contents().Length() != 1 {
			return true
		}
		child := candidate.Contents().First()
		if goquery.NodeName(child) != "#text" {
			return true
		}
		if pattern.MatchString(child.Text()) {
			label = candidate
			return false
		}
		return true
	})
	if label == nil {
		return "", false
	}
	parent := label.Parent()
	if parent.Length() == 0 {
		return "", false
	}
	var value strings.Builder
	capture := false
	labelNode := label.Get(0)
	parent.Contents().Each(func(_ int, child *goquery.Selection) {
		if !capture {
			if child.Get(0) == labelNode {
				capture = true
			}
			return
		}
		value.WriteString(child.Text())
	})
	result := strings.TrimSpace(value.String())
	return result, result != ""
}

func aldiFindTagWithString(ctx *Context, tag string, pattern *regexp.Regexp) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var found *goquery.Selection
	ctx.DOM.Selections(tag).EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Contents().Length() != 1 {
			return true
		}
		child := candidate.Contents().First()
		if goquery.NodeName(child) != "#text" || !pattern.MatchString(child.Text()) {
			return true
		}
		found = candidate
		return false
	})
	return found
}

func aldiNextSiblingTag(element *goquery.Selection, tag string) *goquery.Selection {
	if element == nil {
		return nil
	}
	for sibling := element.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		if goquery.NodeName(sibling) == tag {
			return sibling
		}
	}
	return nil
}
