package sites

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// JulieGoodwin ports recipe_scrapers.JulieGoodwin for juliegoodwin.com.au.
// Hosts: juliegoodwin.com.au
// Implemented fields: author, cook_time, image, ingredients, instructions,
// prep_time, title, total_time, yields
var julieGoodwinScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Julie Goodwin", true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return julieGoodwinExtractTime(ctx, "Cooking time"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return julieGoodwinImage(ctx), true, nil
		},
		"ingredients":  julieGoodwinIngredients,
		"instructions": julieGoodwinInstructions,
		"prep_time": func(ctx *Context) (any, bool, error) {
			return julieGoodwinExtractTime(ctx, "Prep time"), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return julieGoodwinExtractTime(ctx, "Prep time") + julieGoodwinExtractTime(ctx, "Cooking time"), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return julieGoodwinYields(ctx), true, nil
		},
	},
}

var julieGoodwinTimePatterns = map[string]*regexp.Regexp{
	"Prep time":    regexp.MustCompile(`(?i)Prep time[\s\p{Zs}]*[|=]?[\s\p{Zs}]*([0-9]+)[\s\p{Zs}]*(min|mins|minutes)`),
	"Cooking time": regexp.MustCompile(`(?i)Cooking time[\s\p{Zs}]*[|=]?[\s\p{Zs}]*([0-9]+)[\s\p{Zs}]*(min|mins|minutes)`),
}

// julieGoodwinExtractTime sums the first duration match in every h3/h4,
// mirroring extract_time().
func julieGoodwinExtractTime(ctx *Context, keyword string) int {
	pattern := julieGoodwinTimePatterns[keyword]
	if ctx == nil || ctx.DOM == nil || pattern == nil {
		return 0
	}
	total := 0
	ctx.DOM.Selections("h3, h4").Each(func(_ int, element *goquery.Selection) {
		text := julieGoodwinStrippedText(element.Get(0))
		match := pattern.FindStringSubmatch(text)
		if len(match) < 2 {
			return
		}
		minutes, err := strconv.Atoi(match[1])
		if err != nil {
			return
		}
		total += minutes
	})
	return total
}

// julieGoodwinImage finds the first img[src] after the first div.inner-wrap.
func julieGoodwinImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.inner-wrap")
	if container == nil {
		return ""
	}
	node := container.Get(0)
	if node == nil {
		return ""
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if image := julieGoodwinFirstMatching(child, julieGoodwinIsImage); image != nil {
			return julieGoodwinAttr(image, "src")
		}
	}
	for current := node; current != nil; current = current.Parent {
		for sibling := current.NextSibling; sibling != nil; sibling = sibling.NextSibling {
			if image := julieGoodwinFirstMatching(sibling, julieGoodwinIsImage); image != nil {
				return julieGoodwinAttr(image, "src")
			}
		}
	}
	return ""
}

func julieGoodwinIsImage(node *html.Node) bool {
	return node.Type == html.ElementNode && node.Data == "img" && julieGoodwinHasAttr(node, "src")
}

// julieGoodwinIngredients prefers ul.ingredients, then the bullet list under an
// exact "Ingredients" heading.
func julieGoodwinIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, errors.New("juliegoodwin: could not find ingredients")
	}
	if list := ctx.DOM.Selection("ul.ingredients"); list != nil {
		items := list.Find("li")
		out := make([]string, 0, items.Length())
		items.Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
		return out, true, nil
	}

	heading := julieGoodwinFindTextNode(ctx, func(text string) bool {
		return text == "Ingredients"
	})
	if heading != nil {
		list := julieGoodwinNextElement(heading, func(node *html.Node) bool {
			return node.Type == html.ElementNode && node.Data == "h5"
		})
		if list == nil {
			return nil, true, errors.New("juliegoodwin: could not find ingredients")
		}
		var out []string
		for line := range strings.SplitSeq(julieGoodwinNodeText(list), "\n") {
			parts := strings.SplitN(line, "•", 2)
			if len(parts) != 2 {
				return nil, true, errors.New("juliegoodwin: ingredient line has no bullet")
			}
			out = append(out, normalize.String(parts[1]))
		}
		return out, true, nil
	}
	return nil, true, errors.New("juliegoodwin: could not find ingredients")
}

// julieGoodwinInstructions prefers "STEP ..." text nodes and falls back to the
// paragraphs after a "Method" heading.
func julieGoodwinInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, errors.New("juliegoodwin: could not find instructions")
	}
	root := julieGoodwinDocumentRoot(ctx)
	if root == nil {
		return nil, true, errors.New("juliegoodwin: could not find instructions")
	}

	var steps []*html.Node
	julieGoodwinWalkTextNodes(root, func(node *html.Node) {
		if strings.Contains(node.Data, "STEP ") {
			steps = append(steps, node)
		}
	})
	if len(steps) > 0 {
		out := make([]string, 0, len(steps))
		for _, step := range steps {
			text := julieGoodwinNextPageElementText(step)
			parts := strings.SplitN(text, "|", 2)
			if len(parts) != 2 {
				return nil, true, errors.New("juliegoodwin: instruction step has no pipe")
			}
			out = append(out, normalize.String(parts[1]))
		}
		return strings.Join(out, "\n"), true, nil
	}

	header := julieGoodwinFindTextNode(ctx, func(text string) bool {
		return strings.Contains(text, "Method")
	})
	if header == nil || header.Parent == nil {
		return nil, true, errors.New("juliegoodwin: could not find instructions")
	}
	var out []string
	for sibling := header.Parent.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type != html.ElementNode || sibling.Data != "p" {
			continue
		}
		parts := strings.SplitN(julieGoodwinNodeText(sibling), ".", 2)
		if len(parts) != 2 {
			return nil, true, errors.New("juliegoodwin: instruction paragraph has no period")
		}
		out = append(out, normalize.String(parts[1]))
	}
	return strings.Join(out, "\n"), true, nil
}

// julieGoodwinYields reads the text after the cutlery icon, then falls back to
// the first h4.
func julieGoodwinYields(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	if icon := ctx.DOM.Selection("i.fa-cutlery"); icon != nil {
		node := icon.Get(0)
		if node != nil && node.NextSibling != nil {
			return normalize.String(julieGoodwinNodeText(node.NextSibling))
		}
		return ""
	}
	if heading := ctx.DOM.Selection("h4"); heading != nil {
		return normalize.String(julieGoodwinNodeText(heading.Get(0)))
	}
	return ""
}

func julieGoodwinDocumentRoot(ctx *Context) *html.Node {
	for _, selector := range []string{"html", "body"} {
		selection := ctx.DOM.Selection(selector)
		if selection != nil {
			if node := selection.Get(0); node != nil {
				return node
			}
		}
	}
	return nil
}

func julieGoodwinWalkTextNodes(node *html.Node, visit func(*html.Node)) {
	if node == nil {
		return
	}
	if node.Type == html.TextNode {
		visit(node)
		return
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		julieGoodwinWalkTextNodes(child, visit)
	}
}

func julieGoodwinFindTextNode(ctx *Context, match func(string) bool) *html.Node {
	root := julieGoodwinDocumentRoot(ctx)
	if root == nil {
		return nil
	}
	var found *html.Node
	julieGoodwinWalkTextNodes(root, func(node *html.Node) {
		if found == nil && match(node.Data) {
			found = node
		}
	})
	return found
}

func julieGoodwinNextPageElementText(node *html.Node) string {
	if node.NextSibling != nil {
		return julieGoodwinNodeText(node.NextSibling)
	}
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if parent.NextSibling != nil {
			return julieGoodwinNodeText(parent.NextSibling)
		}
	}
	return ""
}

func julieGoodwinNextElement(node *html.Node, match func(*html.Node) bool) *html.Node {
	for current := node; current != nil; current = current.Parent {
		for sibling := current.NextSibling; sibling != nil; sibling = sibling.NextSibling {
			if found := julieGoodwinFirstMatching(sibling, match); found != nil {
				return found
			}
		}
	}
	return nil
}

func julieGoodwinFirstMatching(node *html.Node, match func(*html.Node) bool) *html.Node {
	if node == nil {
		return nil
	}
	if match(node) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := julieGoodwinFirstMatching(child, match); found != nil {
			return found
		}
	}
	return nil
}

func julieGoodwinNodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return node.Data
	}
	var b strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(julieGoodwinNodeText(child))
	}
	return b.String()
}

// julieGoodwinStrippedText mirrors BeautifulSoup get_text(strip=True).
func julieGoodwinStrippedText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}
	var b strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(julieGoodwinStrippedText(child))
	}
	return b.String()
}

func julieGoodwinAttr(node *html.Node, name string) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

func julieGoodwinHasAttr(node *html.Node, name string) bool {
	for _, attr := range node.Attr {
		if attr.Key == name {
			return true
		}
	}
	return false
}
