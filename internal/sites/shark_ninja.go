package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// SharkNinja ports recipe_scrapers.SharkNinja for sharkninja.com.
var sharkNinjaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			author := ctx.DOM.Selection("div.recipe-author__section span.recipe-author__name")
			if author == nil {
				return nil, true, nil
			}
			text := sharkNinjaStrippedText(author)
			return strings.Replace(text, "By ", "", 1), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			meta := ctx.DOM.Selection(`meta[name="description"]`)
			if meta == nil {
				return nil, true, nil
			}
			content, _ := meta.Attr("content")
			return content, true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			container := ctx.DOM.Selection("section.recipe-pdp-ingredients__utensils")
			if container == nil {
				return nil, true, nil
			}
			out := []string{}
			container.Find("ul > li").Each(func(_ int, item *goquery.Selection) {
				out = append(out, sharkNinjaStrippedText(item))
			})
			return out, true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			container := ctx.DOM.Selection("div.recipe-pdp-ingredients__ingredients-body div[data-method-type]:not(.d-none)")
			if container == nil {
				return nil, true, nil
			}
			out := []string{}
			container.Find("ul > li").Each(func(_ int, item *goquery.Selection) {
				out = append(out, sharkNinjaStrippedText(item))
			})
			return out, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return sharkNinjaInstructions(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return sharkNinjaTableValue(ctx, func(label *goquery.Selection) bool {
				return strings.Contains(strings.ToLower(sharkNinjaStrippedText(label)), "total time")
			}, func(value string) (any, bool, error) {
				minutes, ok, err := normalize.Minutes(value)
				if err != nil || !ok {
					return nil, true, err
				}
				return minutes, true, nil
			})
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return sharkNinjaTableValue(ctx, func(label *goquery.Selection) bool {
				icon, _ := label.Attr("data-attr-icon")
				return strings.Contains(strings.ToLower(icon), "servings")
			}, func(value string) (any, bool, error) {
				yield, err := normalize.Yields(value)
				if err != nil {
					return nil, true, err
				}
				return yield, true, nil
			})
		},
	},
}

func sharkNinjaInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.recipe-pdp-instructions__steps div[data-method-type]:not(.d-none)")
	if container == nil {
		return ""
	}
	out := []string{}
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		parts := strings.SplitN(sharkNinjaSpacedText(paragraph), " ", 3)
		if len(parts) != 3 || !strings.EqualFold(parts[0], "step") {
			return
		}
		out = append(out, strings.TrimSpace(parts[2]))
	})
	return strings.Join(out, "\n")
}

func sharkNinjaTableValue(ctx *Context, matchLabel func(*goquery.Selection) bool, parse func(string) (any, bool, error)) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	table := ctx.DOM.Selection("div.recipe-table")
	if table == nil {
		return nil, true, nil
	}
	var value any
	var found bool
	var parseErr error
	table.Find("div.recipe-table-cell").EachWithBreak(func(_ int, cell *goquery.Selection) bool {
		label := cell.Find("div.recipe-table-label").First()
		if label.Length() == 0 || !matchLabel(label) {
			return true
		}
		valueElement := cell.Find("div.recipe-table-value").First()
		if valueElement.Length() == 0 {
			return true
		}
		parsed, ok, err := parse(sharkNinjaStrippedText(valueElement))
		if err != nil {
			parseErr = err
			return false
		}
		if !ok {
			return true
		}
		value = parsed
		found = true
		return false
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func sharkNinjaStrippedText(selection *goquery.Selection) string {
	return strings.Join(sharkNinjaTextChunks(selection), "")
}

func sharkNinjaSpacedText(selection *goquery.Selection) string {
	return strings.Join(sharkNinjaTextChunks(selection), " ")
}

func sharkNinjaTextChunks(selection *goquery.Selection) []string {
	chunks := []string{}
	if selection == nil || selection.Length() == 0 {
		return chunks
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			chunks = append(chunks, strings.TrimSpace(node.Data))
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(selection.Get(0))
	return chunks
}
