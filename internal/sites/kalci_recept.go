package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KalciRecept ports recipe_scrapers.KalciRecept for kalcirecept.hu.
// Implemented fields: host, image, ingredients, instructions, site_name, title
var kalciReceptScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has(`meta[property="og:image"]`) {
				return nil, true, nil
			}
			return Attr(ctx, `meta[property="og:image"]`, "content"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kalciReceptIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return kalciReceptInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has(`meta[property="og:site_name"]`) {
				return "Kálci receptjei", true, nil
			}
			return Attr(ctx, `meta[property="og:site_name"]`, "content"), true, nil
		},
		"title": kalciReceptTitle,
	},
}

// kalciReceptStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// text node is trimmed and concatenated without a separator.
func kalciReceptStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var builder strings.Builder
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				builder.WriteString(strings.TrimSpace(child.Text()))
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return builder.String()
}

func kalciReceptFindHeading(ctx *Context, want string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var found *goquery.Selection
	headings := ctx.DOM.Selections("h1")
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if kalciReceptStrippedText(heading) != want {
			return true
		}
		found = heading
		return false
	})
	return found
}

func kalciReceptTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	if heading := ctx.DOM.Selection("h1.text-white"); heading != nil {
		return normalize.String(heading.Text()), true, nil
	}
	if !ctx.DOM.Has(`meta[property="og:title"]`) {
		return nil, true, nil
	}
	title := Attr(ctx, `meta[property="og:title"]`, "content")
	if separator := strings.LastIndex(title, " - "); separator != -1 {
		title = title[:separator]
	}
	return normalize.String(title), true, nil
}

func kalciReceptIngredients(ctx *Context) []string {
	out := []string{}
	heading := kalciReceptFindHeading(ctx, "Hozzávalók")
	if heading == nil {
		return out
	}
	container := heading.Next()
	if container.Length() == 0 {
		return out
	}
	items := container.Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		spans := item.Find("span")
		if spans.Length() == 0 {
			return
		}
		parts := []string{}
		spans.Each(func(_ int, span *goquery.Selection) {
			if kalciReceptStrippedText(span) == "" {
				return
			}
			parts = append(parts, normalize.String(span.Text()))
		})
		text := strings.Join(parts, " ")
		if text != "" {
			out = append(out, text)
		}
	})
	return out
}

func kalciReceptInstructions(ctx *Context) string {
	heading := kalciReceptFindHeading(ctx, "A recept")
	if heading == nil {
		return ""
	}
	container := heading.Next()
	if container.Length() == 0 {
		return ""
	}
	steps := []string{}
	paragraphs := container.Find("p")
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		text := normalize.String(paragraph.Text())
		if text != "" {
			steps = append(steps, text)
		}
	})
	return strings.Join(steps, "\n")
}
