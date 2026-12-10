package sites

import (
	"bytes"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

var alittleBitYummyNutrientMapping = []struct {
	label  string
	target string
}{
	{"calories", "calories"},
	{"fat", "fatContent"},
	{"saturates", "saturatedFatContent"},
	{"protein", "proteinContent"},
	{"carbs", "carbohydrateContent"},
	{"sugars", "sugarContent"},
	{"fibre", "fiberContent"},
	{"salt", "sodiumContent"},
	{"cholesterol", "cholesterolContent"},
	{"trans fat", "transFatContent"},
	{"unsaturated fat", "unsaturatedFatContent"},
}

// ALittleBitYummy ports recipe_scrapers.ALittleBitYummy for
// alittlebityummy.com.
var aLittleBitYummyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": alittleBitYummyAuthor,
		"cook_time": func(ctx *Context) (any, bool, error) {
			minutes, ok := alittleBitYummyMetaMinutes(ctx, "COOKS IN")
			if !ok {
				return nil, true, nil
			}
			return minutes, true, nil
		},
		"ingredient_groups": alittleBitYummyIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return alittleBitYummyIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return alittleBitYummyInstructions(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return alittleBitYummyNutrients(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			minutes, ok := alittleBitYummyMetaMinutes(ctx, "PREP IN")
			if !ok {
				return nil, true, nil
			}
			return minutes, true, nil
		},
		"total_time": alittleBitYummyTotalTime,
	},
}

func alittleBitYummyAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var author *goquery.Selection
	ctx.DOM.Selections("h4").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if strings.Contains(heading.Text(), "Author:") {
			author = heading
			return false
		}
		return true
	})
	if author == nil {
		return nil, true, nil
	}
	return strings.TrimSpace(strings.ReplaceAll(author.Text(), "Author:", "")), true, nil
}

// alittleBitYummyIngredients builds ingredients from the data attributes on
// each block, preserving the primary and secondary amounts.
func alittleBitYummyIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	seen := map[string]bool{}
	ctx.DOM.Selections(".ingredients-tab-content div:has(b.ingredient-unit-display)").Each(func(_ int, block *goquery.Selection) {
		unit := block.Find("b.ingredient-unit-display").First()
		name := block.Find("span.ingredient-name-display").First()
		if unit.Length() == 0 || name.Length() == 0 {
			return
		}

		primaryAmount := strings.TrimSpace(alittleBitYummyAttr(unit, "data-primary-amount"))
		primaryUnit := strings.TrimSpace(alittleBitYummyAttr(unit, "data-primary-unit"))
		secondaryAmount := strings.TrimSpace(alittleBitYummyAttr(unit, "data-secondary-amount"))
		secondaryUnit := strings.TrimSpace(alittleBitYummyAttr(unit, "data-secondary-unit"))

		amount := strings.TrimSpace(primaryAmount + " " + primaryUnit)
		if secondaryAmount != "" {
			amount += " (" + secondaryAmount + " " + secondaryUnit + ")"
		}
		ingredient := strings.TrimSpace(amount + " " + alittleBitYummyStrippedText(name))
		if seen[ingredient] {
			return
		}
		seen[ingredient] = true
		out = append(out, ingredient)
	})
	return out
}

func alittleBitYummyAttr(selection *goquery.Selection, name string) string {
	if selection == nil {
		return ""
	}
	value, _ := selection.Attr(name)
	return value
}

// alittleBitYummyStrippedText mirrors BeautifulSoup's get_text(strip=True):
// text nodes are stripped and concatenated without a separator.
func alittleBitYummyStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			b.WriteString(strings.TrimSpace(child.Text()))
			return
		}
		b.WriteString(alittleBitYummyStrippedText(child))
	})
	return b.String()
}

func alittleBitYummyInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := alittleBitYummyTokenSteps(ctx.HTML)
	if steps == nil {
		ctx.DOM.Selections("#method ol li").Each(func(_ int, step *goquery.Selection) {
			steps = append(steps, step.Text())
		})
	}
	lines := []string{}
	for _, step := range steps {
		if step == "" {
			continue
		}
		lines = append(lines, normalize.String(step))
	}
	return strings.Join(lines, "\n")
}

// alittleBitYummyTokenSteps reads the #method ordered-list items from the raw
// token stream. The HTML parser used by goquery closes <li> elements that are
// nested inside another <li>, while BeautifulSoup keeps the nesting; tokenizing
// the source preserves the upstream step structure and text.
//
// The tokenizer deliberately has limits: nested <li> items make upstream's
// "append every text token to every open frame" behavior quadratic, and the
// raw tokenizer bypasses the HTML tree parser's depth cap. maxTokenFrames and
// maxTokenBytes bound the work and output for hostile or pathological pages.
func alittleBitYummyTokenSteps(htmlBytes []byte) []string {
	const (
		maxTokenFrames = 512
		maxTokenBytes  = 1 << 20
	)
	if len(htmlBytes) == 0 {
		return nil
	}
	type frame struct {
		text strings.Builder
	}
	tokenizer := html.NewTokenizer(bytes.NewReader(htmlBytes))
	inMethod := false
	divDepth := 0
	olDepth := 0
	frames := []*frame{}
	stack := []*frame{}
	written := 0

	returnFrames := func() []string {
		if len(frames) == 0 {
			return nil
		}
		out := make([]string, len(frames))
		for i, item := range frames {
			out[i] = item.text.String()
		}
		return out
	}

	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return returnFrames()
		case html.TextToken:
			if !inMethod {
				continue
			}
			text := string(tokenizer.Text())
			for _, item := range stack {
				if written+len(text) > maxTokenBytes {
					return returnFrames()
				}
				item.text.WriteString(text)
				written += len(text)
			}
		case html.StartTagToken:
			token := tokenizer.Token()
			if !inMethod {
				if token.Data == "div" && alittleBitYummyAttrValue(token, "id") == "method" {
					inMethod = true
					divDepth = 0
					olDepth = 0
				}
				continue
			}
			switch token.Data {
			case "div":
				divDepth++
			case "ol":
				olDepth++
			case "li":
				if olDepth > 0 {
					if len(frames) >= maxTokenFrames {
						return returnFrames()
					}
					item := &frame{}
					frames = append(frames, item)
					stack = append(stack, item)
				}
			}
		case html.EndTagToken:
			token := tokenizer.Token()
			if !inMethod {
				continue
			}
			switch token.Data {
			case "div":
				if divDepth == 0 {
					inMethod = false
					olDepth = 0
					continue
				}
				divDepth--
			case "ol":
				if olDepth > 0 {
					olDepth--
				}
			case "li":
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		case html.SelfClosingTagToken:
			tokenizer.Token()
		}
	}
}

func alittleBitYummyAttrValue(token html.Token, name string) string {
	for _, attr := range token.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

// alittleBitYummyIngredientGroups walks the highlighted headings and ingredient
// blocks in document order, consuming the flat ingredient list.
func alittleBitYummyIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{}, true, nil
	}
	ingredients := ctx.Ingredients
	if ingredients == nil {
		ingredients = alittleBitYummyIngredients(ctx)
	}

	groups := []grouping.Group{}
	current := []string{}
	purpose := ""
	index := 0
	ctx.DOM.Selections(".ingredients-tab-content h4.highlighted, .ingredients-tab-content div:has(b.ingredient-unit-display)").Each(func(_ int, node *goquery.Selection) {
		if goquery.NodeName(node) == "h4" {
			if len(current) > 0 {
				groups = append(groups, grouping.Group{Ingredients: current, Purpose: purpose})
				current = []string{}
			}
			purpose = alittleBitYummyStrippedText(node)
			return
		}
		if index < len(ingredients) {
			current = append(current, ingredients[index])
			index++
		}
	})
	if len(current) > 0 {
		groups = append(groups, grouping.Group{Ingredients: current, Purpose: purpose})
	}
	if len(groups) <= 1 {
		return []grouping.Group{{Ingredients: append([]string(nil), ingredients...)}}, true, nil
	}
	return groups, true, nil
}

// alittleBitYummyMetaMinutes reads a PREP IN / COOKS IN value from the
// .recipe-meta block.
func alittleBitYummyMetaMinutes(ctx *Context, label string) (int, bool) {
	if ctx == nil || ctx.DOM == nil {
		return 0, false
	}
	meta := ctx.DOM.Selection(".recipe-meta")
	if meta == nil {
		return 0, false
	}
	minutes := 0
	found := false
	meta.Find("span").EachWithBreak(func(_ int, span *goquery.Selection) bool {
		if !strings.Contains(span.Text(), label) {
			return true
		}
		value := span.Find("span").First()
		if value.Length() == 0 {
			return true
		}
		parsed, ok, err := normalize.Minutes(strings.ToLower(strings.TrimSpace(value.Text())))
		if err == nil && ok {
			minutes = parsed
			found = true
		}
		return false
	})
	return minutes, found
}

func alittleBitYummyTotalTime(ctx *Context) (any, bool, error) {
	prep, prepOK := alittleBitYummyMetaMinutes(ctx, "PREP IN")
	cook, cookOK := alittleBitYummyMetaMinutes(ctx, "COOKS IN")
	if !prepOK && !cookOK {
		return nil, true, nil
	}
	total := prep + cook
	if total == 0 {
		return nil, true, nil
	}
	return total, true, nil
}

func alittleBitYummyNutrients(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	meta := ctx.DOM.Selection(".recipe-nutrition")
	if meta == nil {
		return nil
	}
	tab := meta.Find(".nutrition-tab-content.current").First()
	if tab.Length() == 0 {
		tab = meta.Find(".nutrition-tab-content").First()
	}
	if tab.Length() == 0 {
		return nil
	}

	nutrients := map[string]string{}
	tab.Find(".nutrition-block").Each(func(_ int, block *goquery.Selection) {
		name := block.Find(".nutrition-name").First()
		value := block.Find(".nutrition-weight").First()
		if name.Length() == 0 || value.Length() == 0 {
			return
		}
		nameText := strings.ToLower(alittleBitYummyStrippedText(name))
		valueText := alittleBitYummyCleanNutrient(alittleBitYummyStrippedText(value))

		target := ""
		for _, mapping := range alittleBitYummyNutrientMapping {
			if strings.Contains(nameText, mapping.label) {
				target = mapping.target
				break
			}
		}
		if target == "" {
			target = nameText
		}
		nutrients[target] = valueText
	})
	if len(nutrients) == 0 {
		return nil
	}
	return nutrients
}

// alittleBitYummyCleanNutrient keeps only digits and periods.
func alittleBitYummyCleanNutrient(value string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if unicode.IsDigit(r) || r == '.' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
