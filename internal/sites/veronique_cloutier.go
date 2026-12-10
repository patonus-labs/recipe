package sites

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// VeroniqueCloutier ports recipe_scrapers.VeroniqueCloutier for
// veroniquecloutier.com.
var veroniqueCloutierScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("strong"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return normalize.String(ctx.DOM.Text("div.post-excerpt")), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return veroniqueCloutierIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return veroniqueCloutierIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return veroniqueCloutierInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			title := ctx.DOM.Selection("h1.title.-main.-page-title")
			if title == nil {
				return "", true, nil
			}
			return title.Text(), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return veroniqueCloutierYields(ctx), true, nil
		},
	},
}

func veroniqueCloutierYields(ctx *Context) any {
	start := veroniqueCloutierFindText(ctx, func(text string) bool {
		lower := strings.ToLower(text)
		return strings.Contains(lower, "portions") || strings.Contains(lower, "donne ")
	})
	if start == nil || start.Parent == nil {
		return nil
	}
	frenchNumbers := map[string]int{
		"un": 1, "deux": 2, "trois": 3, "quatre": 4, "cinq": 5,
		"six": 6, "sept": 7, "huit": 8, "neuf": 9, "dix": 10,
		"onze": 11, "douze": 12, "treize": 13, "quatorze": 14, "quinze": 15,
	}
	specialCases := map[string]int{"dizaine": 10, "douzaine": 12}

	for word := range strings.FieldsSeq(veroniqueCloutierNodeText(start.Parent)) {
		if veroniqueCloutierDigits(word) {
			number, err := strconv.Atoi(word)
			if err != nil {
				continue
			}
			return veroniqueCloutierServing(word, number)
		}
		lower := strings.ToLower(word)
		if number, ok := frenchNumbers[lower]; ok {
			return veroniqueCloutierServing(strconv.Itoa(number), number)
		}
		if number, ok := specialCases[lower]; ok {
			return veroniqueCloutierServing(strconv.Itoa(number), number)
		}
	}
	return nil
}

func veroniqueCloutierServing(word string, number int) string {
	if number == 1 {
		return word + " serving"
	}
	return word + " servings"
}

func veroniqueCloutierDigits(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func veroniqueCloutierIngredients(ctx *Context) []string {
	start := veroniqueCloutierFindText(ctx, func(text string) bool {
		return strings.ToLower(text) == "ingrédients"
	})
	out := []string{}
	if start == nil {
		return out
	}
	for _, node := range veroniqueCloutierFollowingNodes(start) {
		if veroniqueCloutierIsPreparation(node) {
			break
		}
		if node.Type != html.ElementNode || node.Data != "ul" {
			continue
		}
		out = append(out, veroniqueCloutierListItems(node)...)
	}
	return out
}

func veroniqueCloutierIngredientGroups(ctx *Context) []grouping.Group {
	start := veroniqueCloutierFindText(ctx, func(text string) bool {
		return strings.ToLower(text) == "ingrédients"
	})
	found := []string{}
	groups := []grouping.Group{}
	indexes := map[string]int{}
	if start == nil {
		return []grouping.Group{{Ingredients: found}}
	}
	heading := ""
	for _, node := range veroniqueCloutierFollowingNodes(start) {
		if veroniqueCloutierIsPreparation(node) {
			break
		}
		if node.Type != html.ElementNode {
			continue
		}
		switch node.Data {
		case "p":
			if text := strings.TrimSpace(veroniqueCloutierNodeText(node)); text != "" {
				heading = text
			}
		case "ul":
			items := veroniqueCloutierListItems(node)
			if heading != "" {
				if index, ok := indexes[heading]; ok {
					groups[index].Ingredients = append(groups[index].Ingredients, items...)
				} else {
					indexes[heading] = len(groups)
					groups = append(groups, grouping.Group{
						Purpose:     heading,
						Ingredients: append([]string{}, items...),
					})
				}
			}
			found = append(found, items...)
		}
	}
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: found}}
	}
	return groups
}

func veroniqueCloutierInstructions(ctx *Context) string {
	start := veroniqueCloutierFindText(ctx, func(text string) bool {
		return strings.ToLower(text) == "préparation"
	})
	if start == nil {
		return ""
	}
	out := []string{}
	for _, node := range veroniqueCloutierFollowingNodes(start) {
		if node.Type != html.ElementNode {
			continue
		}
		if node.Data == "div" {
			break
		}
		switch node.Data {
		case "ol":
			out = append(out, veroniqueCloutierListItems(node)...)
		case "p":
			text := veroniqueCloutierNodeText(node)
			if text == "" {
				continue
			}
			first := rune(0)
			for _, r := range text {
				first = r
				break
			}
			if !unicode.IsDigit(first) {
				continue
			}
			runes := []rune(text)
			if len(runes) > 3 {
				out = append(out, string(runes[3:]))
			} else {
				out = append(out, "")
			}
		}
	}
	return strings.Join(out, "\n")
}

func veroniqueCloutierFindText(ctx *Context, match func(string) bool) *html.Node {
	root := veroniqueCloutierRoot(ctx)
	if root == nil {
		return nil
	}
	for _, node := range veroniqueCloutierTextNodes(root) {
		if node.Data != "" && match(node.Data) {
			return node
		}
	}
	return nil
}

func veroniqueCloutierRoot(ctx *Context) *html.Node {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	selection := ctx.DOM.Selection("html")
	if selection == nil {
		return nil
	}
	node := selection.Get(0)
	for node.Parent != nil {
		node = node.Parent
	}
	return node
}

func veroniqueCloutierTextNodes(root *html.Node) []*html.Node {
	out := []*html.Node{}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			out = append(out, node)
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return out
}

// veroniqueCloutierFollowingNodes returns every node after start in document
// order, mirroring BeautifulSoup find_all_next.
func veroniqueCloutierFollowingNodes(start *html.Node) []*html.Node {
	if start == nil {
		return nil
	}
	root := start
	for root.Parent != nil {
		root = root.Parent
	}
	out := []*html.Node{}
	seen := false
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if seen {
			out = append(out, node)
		}
		if node == start {
			seen = true
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return out
}

func veroniqueCloutierIsPreparation(node *html.Node) bool {
	text := veroniqueCloutierNodeString(node)
	return text != "" && strings.Contains(strings.ToLower(text), "préparation")
}

// veroniqueCloutierNodeString ports BeautifulSoup Tag.string: the only child's
// string, or None when an element has multiple children.
func veroniqueCloutierNodeString(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return node.Data
	}
	if node.FirstChild == nil || node.FirstChild != node.LastChild {
		return ""
	}
	return veroniqueCloutierNodeString(node.FirstChild)
}

func veroniqueCloutierNodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return node.Data
	}
	var builder strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		builder.WriteString(veroniqueCloutierNodeText(child))
	}
	return builder.String()
}

func veroniqueCloutierListItems(node *html.Node) []string {
	out := []string{}
	var walk func(*html.Node)
	walk = func(current *html.Node) {
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode && child.Data == "li" {
				out = append(out, veroniqueCloutierNodeText(child))
			}
			walk(child)
		}
	}
	walk(node)
	return out
}
