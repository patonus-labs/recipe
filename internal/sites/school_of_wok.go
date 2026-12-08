package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

const schoolOfWokDivClass = "flex flex-col gap-y-4 font-medium md:basis-1/2 xl:basis-2/5"

// SchoolOfWok ports recipe_scrapers.SchoolOfWok for schoolofwok.co.uk.
var schoolOfWokScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "School of Wok", true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			paragraph := schoolOfWokNextParagraph(ctx, "cuisine")
			if paragraph == nil {
				return nil, true, nil
			}
			return paragraph.Text(), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			paragraph := ctx.DOM.Selection("p.mb-2.pb-4.border-b.border-b-white.xl\\:text-lg")
			if paragraph == nil {
				return nil, true, nil
			}
			return paragraph.Text(), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			src := Attr(ctx, `img[alt="recipe"]`, "src")
			if src == "" {
				return nil, true, nil
			}
			return src, true, nil
		},
		"ingredient_groups": schoolOfWokIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return schoolOfWokIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return schoolOfWokInstructions(ctx), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "School of Wok", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("h1"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			paragraph := schoolOfWokNextParagraph(ctx, "time")
			if paragraph == nil {
				return nil, true, nil
			}
			value, ok, err := normalize.Minutes(paragraph.Text())
			if err != nil || !ok {
				return nil, true, err
			}
			return value, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			paragraph := schoolOfWokNextParagraph(ctx, "servings")
			if paragraph == nil {
				return nil, true, nil
			}
			value, err := normalize.Yields(paragraph.Text())
			if err != nil {
				return nil, true, err
			}
			return value, true, nil
		},
	},
}

// schoolOfWokSectionDivs returns the two content columns in
// section#recipe-ingredients.
func schoolOfWokSectionDivs(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	section := ctx.DOM.Selection("section#recipe-ingredients")
	if section == nil {
		return nil
	}
	return section.Find("div[class='" + schoolOfWokDivClass + "']")
}

// schoolOfWokNextParagraph mirrors BeautifulSoup's
// find(string=..., find_next(name="p")): locate a text node equal to label,
// then return the next <p> in document order after it.
func schoolOfWokNextParagraph(ctx *Context, label string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selection("html")
	if root == nil {
		return nil
	}
	found := false
	var next *goquery.Selection
	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		if next != nil {
			return
		}
		if found && goquery.NodeName(selection) == "p" {
			next = selection
			return
		}
		if goquery.NodeName(selection) == "#text" {
			if strings.ToLower(selection.Text()) == label {
				found = true
			}
			return
		}
		selection.Contents().Each(func(_ int, child *goquery.Selection) {
			walk(child)
		})
	}
	walk(root)
	return next
}

func schoolOfWokIngredients(ctx *Context) []string {
	divs := schoolOfWokSectionDivs(ctx)
	if divs == nil || divs.Length() == 0 {
		return []string{}
	}
	ingredients := []string{}
	paragraphs := divs.First().Find("p")
	if paragraphs.Length() > 0 {
		paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
			text := normalize.String(paragraph.Text())
			if text == "" || paragraph.Find("strong").Length() > 0 {
				return
			}
			ingredients = append(ingredients, text)
		})
		return ingredients
	}
	divs.First().Find("li").Each(func(_ int, item *goquery.Selection) {
		ingredients = append(ingredients, normalize.String(item.Text()))
	})
	return ingredients
}

func schoolOfWokIngredientGroups(ctx *Context) (any, bool, error) {
	divs := schoolOfWokSectionDivs(ctx)
	if divs == nil || divs.Length() == 0 {
		return []grouping.Group{}, true, nil
	}
	groups := []grouping.Group{}
	groupIndex := map[string]int{}
	currentHeading := ""
	add := func(heading, ingredient string) {
		index, ok := groupIndex[heading]
		if !ok {
			index = len(groups)
			groupIndex[heading] = index
			groups = append(groups, grouping.Group{Purpose: heading})
		}
		groups[index].Ingredients = append(groups[index].Ingredients, ingredient)
	}

	paragraphs := divs.First().Find("p")
	if paragraphs.Length() > 0 {
		paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
			text := normalize.String(paragraph.Text())
			if text == "" {
				return
			}
			if paragraph.Find("strong").Length() > 0 {
				currentHeading = text
				return
			}
			add(currentHeading, text)
		})
		return groups, true, nil
	}

	divs.First().Find("*").Each(func(_ int, item *goquery.Selection) {
		switch goquery.NodeName(item) {
		case "h3":
			text := normalize.String(item.Text())
			if strings.ToLower(text) != "ingredients" {
				currentHeading = text
			}
		case "li":
			text := normalize.String(item.Text())
			if text != "" {
				add(currentHeading, text)
			}
		}
	})
	return groups, true, nil
}

func schoolOfWokInstructions(ctx *Context) string {
	divs := schoolOfWokSectionDivs(ctx)
	if divs == nil || divs.Length() < 2 {
		return ""
	}
	instructions := []string{}
	divs.Eq(1).Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		text := normalize.String(paragraph.Text())
		if text == "" {
			return
		}
		runes := []rune(text)
		switch {
		case unicode.IsDigit(runes[0]):
			if len(runes) >= 3 {
				text = string(runes[3:])
			} else {
				text = ""
			}
		case runes[0] == '•':
			if len(runes) >= 2 {
				text = string(runes[2:])
			} else {
				text = ""
			}
		}
		instructions = append(instructions, text)
	})
	return strings.Join(instructions, "\n")
}
