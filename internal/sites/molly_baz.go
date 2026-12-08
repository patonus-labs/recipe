package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// MollyBaz ports recipe_scrapers.MollyBaz for mollybaz.com.
var mollyBazScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Molly Baz", true, nil
		},
		"category":    mollyBazCategory,
		"description": mollyBazDescription,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return mollyBazIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return mollyBazIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return mollyBazInstructions(ctx), true, nil
		},
		"title":      mollyBazTitle,
		"total_time": mollyBazTotalTime,
		"yields":     mollyBazYields,
	},
}

// mollyBazRows returns the top-level Beaver Builder rows. data-node is present
// only on top-level rows, not on nested wrappers sharing the fl-row class.
func mollyBazRows(ctx *Context) []*goquery.Selection {
	rows := []*goquery.Selection{}
	if ctx == nil || ctx.DOM == nil {
		return rows
	}
	ctx.DOM.Selections(".fl-row").Each(func(_ int, row *goquery.Selection) {
		if node, ok := row.Attr("data-node"); ok && node != "" {
			rows = append(rows, row)
		}
	})
	return rows
}

func mollyBazHeroRow(rows []*goquery.Selection) *goquery.Selection {
	for _, row := range rows {
		if row.HasClass("recipe-hero") {
			return row
		}
	}
	return nil
}

// mollyBazModules collects modules carrying a data-node marker.
func mollyBazModules(scope *goquery.Selection) []*goquery.Selection {
	modules := []*goquery.Selection{}
	if scope == nil {
		return modules
	}
	scope.Find(".fl-module").Each(func(_ int, module *goquery.Selection) {
		if node, ok := module.Attr("data-node"); ok && node != "" {
			modules = append(modules, module)
		}
	})
	return modules
}

func mollyBazHeroModules(ctx *Context) []*goquery.Selection {
	hero := mollyBazHeroRow(mollyBazRows(ctx))
	if hero == nil {
		return nil
	}
	return mollyBazModules(hero)
}

// mollyBazIngredientColumn finds the two-column row whose first column holds
// the grouped ingredient list.
func mollyBazIngredientColumn(ctx *Context) []*goquery.Selection {
	for _, row := range mollyBazRows(ctx) {
		if row.HasClass("recipe-hero") {
			continue
		}
		colGroup := row.Find(".fl-col-group").First()
		if colGroup.Length() == 0 {
			continue
		}
		columns := colGroup.ChildrenFiltered(".fl-col")
		if columns.Length() != 2 {
			continue
		}
		modules := mollyBazModules(columns.Eq(0))
		for _, module := range modules {
			if module.HasClass("fl-module-rich-text") && module.Find("li").Length() > 0 {
				return modules
			}
		}
	}
	return nil
}

func mollyBazIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	heading := ""
	hasHeading := false
	items := []string{}

	appendGroup := func() {
		if hasHeading && len(items) > 0 {
			groups = append(groups, grouping.Group{
				Ingredients: append([]string(nil), items...),
				Purpose:     heading,
			})
		}
	}

	for _, module := range mollyBazIngredientColumn(ctx) {
		switch {
		case module.HasClass("fl-module-heading"):
			appendGroup()
			heading = normalize.String(module.Text())
			hasHeading = true
			items = nil
		case module.HasClass("fl-module-rich-text"):
			listItems := module.Find("li")
			if listItems.Length() > 0 {
				items = make([]string, 0, listItems.Length())
				listItems.Each(func(_ int, item *goquery.Selection) {
					items = append(items, normalize.String(item.Text()))
				})
			}
		}
	}
	appendGroup()
	return groups
}

func mollyBazIngredients(ctx *Context) []string {
	out := []string{}
	for _, group := range mollyBazIngredientGroups(ctx) {
		out = append(out, group.Ingredients...)
	}
	return out
}

func mollyBazTitle(ctx *Context) (any, bool, error) {
	hero := mollyBazHeroRow(mollyBazRows(ctx))
	if hero == nil {
		return "", true, nil
	}
	title := hero.Find("h1").First()
	if title.Length() == 0 {
		return "", true, nil
	}
	return normalize.String(title.Text()), true, nil
}

func mollyBazYields(ctx *Context) (any, bool, error) {
	for _, module := range mollyBazHeroModules(ctx) {
		text := strings.TrimSpace(module.Text())
		upper := strings.ToUpper(text)
		if !strings.HasPrefix(upper, "SERVES") && !strings.HasPrefix(upper, "MAKES") {
			continue
		}
		value, err := normalize.Yields(text)
		if err != nil {
			return nil, true, nil //nolint:nilerr // upstream raises when no yield is parseable
		}
		return value, true, nil
	}
	return nil, true, nil
}

func mollyBazDescription(ctx *Context) (any, bool, error) {
	for _, module := range mollyBazHeroModules(ctx) {
		if module.HasClass("fl-module-rich-text") {
			return normalize.String(module.Text()), true, nil
		}
	}
	return "", true, nil
}

func mollyBazTotalTime(ctx *Context) (any, bool, error) {
	for _, module := range mollyBazHeroModules(ctx) {
		text := strings.TrimSpace(module.Text())
		if !strings.Contains(text, "Total Time:") {
			continue
		}
		minutes, ok, err := normalize.Minutes(text)
		if err != nil || !ok {
			return nil, true, nil //nolint:nilerr // upstream raises when no time is parseable
		}
		return minutes, true, nil
	}
	return nil, true, nil
}

func mollyBazInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	instructions := ctx.DOM.Selection(".instructions")
	if instructions == nil {
		return ""
	}
	richText := instructions.Find(".fl-rich-text").First()
	if richText.Length() == 0 {
		return ""
	}

	steps := []string{}
	richText.Children().Each(func(_ int, child *goquery.Selection) {
		if child.Length() == 0 || child.Nodes[0].Type != html.ElementNode {
			return
		}
		switch goquery.NodeName(child) {
		case "h2", "h3", "h4":
			steps = append(steps, normalize.String(child.Text()))
		case "ul":
			child.Find("li").Each(func(_ int, item *goquery.Selection) {
				steps = append(steps, normalize.String(item.Text()))
			})
		}
	})
	return strings.Join(steps, "\n")
}

func mollyBazCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	link := mollyBazCategoryLink(ctx, "Filed Under:")
	if link == nil || link.Length() == 0 {
		return "", true, nil
	}
	return normalize.String(link.Text()), true, nil
}

// mollyBazCategoryLink mirrors BeautifulSoup's find(string=...).find_parent()
// followed by parent.find("a") by walking text nodes in document order.
func mollyBazCategoryLink(ctx *Context, needle string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selection("html")
	if root == nil || root.Length() == 0 {
		return nil
	}

	var parent *html.Node
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if parent != nil {
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.TextNode || child.Type == html.CommentNode {
				if strings.Contains(child.Data, needle) && child.Parent != nil {
					parent = child.Parent
					return
				}
				continue
			}
			if child.Type == html.ElementNode {
				walk(child)
			}
		}
	}
	walk(root.Nodes[0])
	if parent == nil {
		return nil
	}
	return goquery.NewDocumentFromNode(parent).Find("a").First()
}
