package sites

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var (
	myKitchen101YieldPattern       = regexp.MustCompile(`分量：`)
	myKitchen101IngredientPattern  = regexp.MustCompile(`材料：`)
	myKitchen101InstructionPattern = regexp.MustCompile(`做法：`)
)

// myKitchen101Scraper ports recipe_scrapers.MyKitchen101 for mykitchen101.com.
var myKitchen101Scraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       myKitchen101Author,
		"equipment":    Equipment,
		"ingredients":  myKitchen101Ingredients,
		"instructions": myKitchen101Instructions,
		"title":        myKitchen101Title,
		"yields":       myKitchen101Yields,
	},
}

func myKitchen101Author(ctx *Context) (any, bool, error) {
	return Text(ctx, `a[rel~="author"]`), true, nil
}

func myKitchen101Title(ctx *Context) (any, bool, error) {
	return Text(ctx, "h1.entry-title"), true, nil
}

func myKitchen101Yields(ctx *Context) (any, bool, error) {
	paragraph := myKitchen101Paragraph(ctx, myKitchen101YieldPattern)
	if paragraph == nil {
		return nil, true, nil
	}
	value, err := normalize.Yields(paragraph.Text())
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

// myKitchen101Ingredients starts at the "材料：" paragraph and reads the first
// following unordered list.
func myKitchen101Ingredients(ctx *Context) (any, bool, error) {
	paragraph := myKitchen101Paragraph(ctx, myKitchen101IngredientPattern)
	if paragraph == nil {
		return nil, true, nil
	}
	list := myKitchen101NextElement(paragraph, "ul")
	if list == nil {
		return nil, true, nil
	}
	items := list.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out, true, nil
}

// myKitchen101Instructions collects the paragraphs after "做法：" and keeps
// only the ones that start with a digit.
func myKitchen101Instructions(ctx *Context) (any, bool, error) {
	paragraph := myKitchen101Paragraph(ctx, myKitchen101InstructionPattern)
	if paragraph == nil {
		return nil, true, nil
	}
	var lines []string
	for _, step := range myKitchen101Following(paragraph, "p") {
		text := step.Text()
		if !myKitchen101StartsWithDigit(text) {
			continue
		}
		lines = append(lines, normalize.String(text))
	}
	return strings.Join(lines, "\n"), true, nil
}

// myKitchen101Paragraph returns the first paragraph whose text matches the
// upstream `p` with a string= regex filter.
func myKitchen101Paragraph(ctx *Context, pattern *regexp.Regexp) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil
	}
	var found *goquery.Selection
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if pattern.MatchString(paragraph.Text()) {
			found = paragraph
			return false
		}
		return true
	})
	return found
}

// myKitchen101NextElement finds the first following element matching selector,
// including descendants of following siblings, like BeautifulSoup find_next.
func myKitchen101NextElement(start *goquery.Selection, selector string) *goquery.Selection {
	following := myKitchen101Following(start, selector)
	if len(following) == 0 {
		return nil
	}
	return following[0]
}

// myKitchen101Following returns matching elements after start in document
// order, mirroring BeautifulSoup's find_all_next traversal.
func myKitchen101Following(start *goquery.Selection, selector string) []*goquery.Selection {
	var out []*goquery.Selection
	for node := start; node != nil && node.Length() > 0; node = node.Parent() {
		node.NextAll().Each(func(_ int, sibling *goquery.Selection) {
			if sibling.Is(selector) {
				out = append(out, sibling)
			}
			sibling.Find(selector).Each(func(_ int, found *goquery.Selection) {
				out = append(out, found)
			})
		})
	}
	return out
}

func myKitchen101StartsWithDigit(text string) bool {
	for _, r := range text {
		return unicode.IsDigit(r)
	}
	return false
}
