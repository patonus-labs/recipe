package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// GoldnPlump ports recipe_scrapers.GoldnPlump for goldnplump.com.
// Implemented fields: author, host, ingredient_groups, ingredients, total_time
var goldnPlumpScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Gold'n Plump", true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return goldnPlumpIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return goldnPlumpIngredients(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, true, nil
			}
			minutes, err := ctx.Schema.TotalTime()
			if err != nil {
				return nil, true, nil
			}
			return minutes, true, nil
		},
	},
}

func goldnPlumpParagraphs(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selections(".recipe-ingredeients .field-item p")
}

// goldnPlumpIsGroupHeading reports whether the first alphanumeric word starts
// with an uppercase cased character.
func goldnPlumpIsGroupHeading(text string) bool {
	first := ""
	for _, word := range strings.Fields(text) {
		if goldnPlumpHasAlnum(word) {
			first = word
			break
		}
	}
	if first == "" {
		return false
	}
	hasCased := false
	for _, r := range first {
		if !unicode.IsUpper(r) && !unicode.IsLower(r) && !unicode.IsTitle(r) {
			continue
		}
		hasCased = true
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return hasCased
}

func goldnPlumpHasAlnum(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

// goldnPlumpTitle mirrors Python's str.title().
func goldnPlumpTitle(value string) string {
	var builder strings.Builder
	previousCased := false
	for _, r := range value {
		switch {
		case unicode.IsUpper(r) || unicode.IsTitle(r):
			if previousCased {
				r = unicode.ToLower(r)
			}
		case unicode.IsLower(r):
			if !previousCased {
				r = unicode.ToUpper(r)
			}
		}
		builder.WriteRune(r)
		previousCased = unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
	}
	return builder.String()
}

func goldnPlumpIngredients(ctx *Context) []string {
	out := []string{}
	paragraphs := goldnPlumpParagraphs(ctx)
	if paragraphs == nil {
		return out
	}
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		paragraph.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "b":
				text := strings.TrimSpace(child.Text())
				if !goldnPlumpIsGroupHeading(text) {
					out = append(out, text)
				}
			case "#text":
				if text := strings.TrimSpace(child.Text()); text != "" {
					out = append(out, text)
				}
			}
		})
	})
	return out
}

func goldnPlumpIngredientGroups(ctx *Context) []grouping.Group {
	paragraphs := goldnPlumpParagraphs(ctx)
	if paragraphs == nil || paragraphs.Length() == 0 {
		return []grouping.Group{{Ingredients: goldnPlumpIngredients(ctx)}}
	}

	groups := []grouping.Group{}
	current := []string{}
	currentHeading := ""
	flush := func() {
		if len(current) == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     currentHeading,
		})
		current = []string{}
	}
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		paragraph.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "b":
				text := strings.TrimSpace(child.Text())
				if goldnPlumpIsGroupHeading(text) {
					flush()
					currentHeading = goldnPlumpTitle(text)
					return
				}
				current = append(current, text)
			case "#text":
				if text := strings.TrimSpace(child.Text()); text != "" {
					current = append(current, text)
				}
			}
		})
	})
	flush()
	return groups
}
