package sites

import (
	"errors"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// LekkerEnSimpel ports recipe_scrapers.LekkerEnSimpel for lekkerensimpel.com.
var lekkerEnSimpelScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[name=author]", "content"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return lekkerEnSimpelDescription(ctx), true, nil
		},
		"ingredients":  lekkerEnSimpelIngredients,
		"instructions": lekkerEnSimpelInstructions,
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1.hero__title"), true, nil
		},
	},
}

var lekkerEnSimpelBereidingswijze = regexp.MustCompile(`Bereidingswijze`)

// lekkerEnSimpelStrippedText mirrors BeautifulSoup's get_text(strip=True): the
// stripped descendant text nodes are concatenated without separators.
func lekkerEnSimpelStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var builder strings.Builder
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				builder.WriteString(strings.TrimSpace(child.Text()))
			case "#comment", "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return builder.String()
}

// lekkerEnSimpelStringElement finds a tag whose BeautifulSoup .string equals
// want. It mirrors Tag.string for a single text node or a single child tag.
func lekkerEnSimpelStringElement(ctx *Context, selector, want string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var found *goquery.Selection
	ctx.DOM.Selections(selector).EachWithBreak(func(_ int, item *goquery.Selection) bool {
		text, ok := lekkerEnSimpelTagString(item)
		if ok && text == want {
			found = item
			return false
		}
		return true
	})
	return found
}

func lekkerEnSimpelTagString(item *goquery.Selection) (string, bool) {
	if item == nil {
		return "", false
	}
	contents := item.Contents()
	if contents.Length() != 1 {
		return "", false
	}
	child := contents.First()
	switch goquery.NodeName(child) {
	case "#text":
		return child.Text(), true
	case "#comment", "script", "style", "noscript":
		return "", false
	default:
		return lekkerEnSimpelTagString(child)
	}
}

// lekkerEnSimpelNextMatch returns the first element matching selector after
// ref in document order, mirroring BeautifulSoup's find_next.
func lekkerEnSimpelNextMatch(ctx *Context, ref *goquery.Selection, selector string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil || ref == nil || ref.Length() == 0 {
		return nil
	}
	target := ref.Get(0)
	passed := false
	var found *goquery.Selection
	ctx.DOM.Selections("*").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if !passed {
			if item.Get(0) == target {
				passed = true
			}
			return true
		}
		if item.Is(selector) {
			found = item
			return false
		}
		return true
	})
	return found
}

// lekkerEnSimpelTextParent returns the element containing the first text node
// that matches pattern, mirroring soup.find(string=re.compile(...)).
func lekkerEnSimpelTextParent(ctx *Context, pattern *regexp.Regexp) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selections("*").First()
	if root.Length() == 0 {
		return nil
	}
	var found *goquery.Selection
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().EachWithBreak(func(_ int, child *goquery.Selection) bool {
			switch goquery.NodeName(child) {
			case "#text":
				if pattern.MatchString(child.Text()) {
					found = parent
					return false
				}
				return true
			case "#comment", "script", "style", "noscript":
				return true
			default:
				walk(child)
				return found == nil
			}
		})
	}
	walk(root)
	return found
}

// lekkerEnSimpelTextWithNewlines mirrors get_text(separator="\n", strip=True).
func lekkerEnSimpelTextWithNewlines(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	parts := make([]string, 0)
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				if text := strings.TrimSpace(child.Text()); text != "" {
					parts = append(parts, text)
				}
			case "#comment", "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return strings.Join(parts, "\n")
}

func lekkerEnSimpelDescription(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if description, err := ctx.Schema.Description(); err == nil {
			return description
		}
	}
	if ctx != nil && ctx.DOM != nil {
		if meta := ctx.DOM.Selection("meta[name=description]"); meta != nil {
			if content, ok := meta.Attr("content"); ok {
				return content
			}
		}
	}
	return ""
}

func lekkerEnSimpelIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	if ctx.Schema != nil {
		if ingredients := ctx.Schema.Ingredients(); len(ingredients) > 0 {
			return ingredients, true, nil
		}
	}

	findList := func(container *goquery.Selection) *goquery.Selection {
		return lekkerEnSimpelNextMatch(ctx, container, "ul")
	}

	header := lekkerEnSimpelStringElement(ctx, "strong", "Benodigdheden:")
	if header != nil {
		if list := findList(header.Parent().Parent()); list != nil {
			ingredients := make([]string, 0)
			list.Find("li").Each(func(_ int, item *goquery.Selection) {
				ingredients = append(ingredients, normalize.String(item.Text()))
			})
			return ingredients, true, nil
		}
	}

	header = lekkerEnSimpelStringElement(ctx, "p", "Benodigdheden:")
	if header != nil {
		if list := findList(header.Parent()); list != nil {
			ingredients := make([]string, 0)
			list.Find("li").Each(func(_ int, item *goquery.Selection) {
				ingredients = append(ingredients, normalize.String(item.Text()))
			})
			return ingredients, true, nil
		}
	}

	if necessities := ctx.DOM.Selection("div.recipe__necessities"); necessities != nil {
		if list := necessities.Find("ul").First(); list.Length() > 0 {
			ingredients := make([]string, 0)
			list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				parts := make([]string, 0, 4)
				appendSpan := func(className string, parenthesize bool) {
					span := item.Find("span." + className).First()
					if span.Length() == 0 {
						return
					}
					value := lekkerEnSimpelStrippedText(span)
					if value == "" {
						return
					}
					if parenthesize {
						value = "(" + value + ")"
					}
					parts = append(parts, value)
				}
				appendSpan("value", false)
				appendSpan("measure", false)
				appendSpan("ingredient", false)
				appendSpan("description", true)
				if len(parts) == 0 {
					if text := lekkerEnSimpelStrippedText(item); text != "" {
						parts = append(parts, text)
					}
				}
				if len(parts) > 0 {
					ingredients = append(ingredients, normalize.String(strings.Join(parts, " ")))
				}
			})
			if len(ingredients) > 0 {
				return ingredients, true, nil
			}
		}
	}
	return nil, true, normalize.ErrElementNotFound
}

func lekkerEnSimpelInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	if ctx.Schema != nil {
		if instructions := ctx.Schema.Instructions(); instructions != "" {
			return instructions, true, nil
		}
	}

	if header := lekkerEnSimpelStringElement(ctx, "strong", "Bereidingswijze:"); header != nil {
		if paragraph := lekkerEnSimpelNextMatch(ctx, header.Parent(), "p"); paragraph != nil {
			lines := make([]string, 0)
			paragraph.Contents().EachWithBreak(func(_ int, child *goquery.Selection) bool {
				switch goquery.NodeName(child) {
				case "#text":
					if text := strings.TrimSpace(child.Text()); text != "" {
						lines = append(lines, text)
					}
				case "#comment", "script", "style", "noscript":
					return true
				case "b":
					return false
				default:
					if text := lekkerEnSimpelStrippedText(child); text != "" {
						lines = append(lines, text)
					}
				}
				return true
			})
			return strings.Join(lines, "\n"), true, nil
		}
	}

	if parent := lekkerEnSimpelTextParent(ctx, lekkerEnSimpelBereidingswijze); parent != nil {
		if grandparent := parent.Parent(); grandparent.Length() > 0 {
			return lekkerEnSimpelTextWithNewlines(grandparent), true, nil
		}
	}

	if heading := ctx.DOM.Selection("h2.wp-block-heading"); heading != nil {
		headingNode := heading.Get(0)
		passed := false
		lines := make([]string, 0)
		ctx.DOM.Selections("*").EachWithBreak(func(_ int, tag *goquery.Selection) bool {
			if !passed {
				if tag.Get(0) == headingNode {
					passed = true
				}
				return true
			}
			name := goquery.NodeName(tag)
			if strings.HasPrefix(name, "h") {
				return false
			}
			switch name {
			case "p":
				if tag.Find("strong").Length() > 0 {
					return false
				}
				lines = append(lines, lekkerEnSimpelStrippedText(tag))
			case "strong":
				return false
			case "br":
				next := tag.Get(0).NextSibling
				if next != nil && next.Type == html.TextNode {
					if text := strings.TrimSpace(next.Data); text != "" {
						lines = append(lines, text)
					}
				}
			}
			return true
		})
		if len(lines) > 0 {
			return strings.Join(lines, "\n"), true, nil
		}
	}

	return nil, true, errors.New("lekkerensimpel: could not find instructions")
}
