package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Aniagotuje ports rcpr's aniagotuje.pl extractor. The site publishes most
// metadata as microdata; the custom fields are ingredients and the structured
// or article-shaped instructions.
var aniagotujeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  aniagotujeIngredients,
		"instructions": aniagotujeInstructions,
	},
}

func aniagotujeIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has("#recipeIngredients") {
		return nil, false, nil
	}
	items := make([]string, 0)
	ctx.DOM.Selections("#recipeIngredients ul.recipe-ing-list").Each(func(_ int, list *goquery.Selection) {
		list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
			if text := normalize.String(item.Text()); text != "" {
				items = append(items, text)
			}
		})
	})
	return items, true, nil
}

func aniagotujeInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if steps := aniagotujeStructuredSteps(ctx); len(steps) > 0 {
		return filterNoiseSteps(steps), true, nil
	}
	steps := filterNoiseSteps(aniagotujeUnstructuredSteps(ctx))
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}

func aniagotujeStructuredSteps(ctx *Context) []schema.Instruction {
	container := ctx.DOM.Selection(".steps")
	if container == nil {
		return nil
	}
	var steps []schema.Instruction
	container.ChildrenFiltered(".step").Each(func(_ int, step *goquery.Selection) {
		name := normalize.String(aniagotujeItemprop(step, "name"))
		text := normalize.String(aniagotujeItemprop(step, "text"))
		image := normalize.String(aniagotujeItemprop(step, "image"))
		if text == "" {
			text = name
			name = ""
		}
		if text == "" {
			return
		}
		if name != "" && strings.HasPrefix(text, strings.TrimRight(name, ".…")) {
			name = ""
		}
		steps = append(steps, schema.Instruction{
			Name:     name,
			Text:     text,
			ImageURL: image,
			Kind:     string(instruction.Classify(text)),
		})
	})
	return steps
}

func aniagotujeItemprop(root *goquery.Selection, property string) string {
	node := root.Find("[itemprop='" + property + "']").First()
	if node.Length() == 0 {
		return ""
	}
	switch goquery.NodeName(node) {
	case "meta":
		value, _ := node.Attr("content")
		return value
	case "link":
		value, _ := node.Attr("href")
		return value
	case "img":
		value, _ := node.Attr("src")
		return value
	default:
		return node.Text()
	}
}

func aniagotujeUnstructuredSteps(ctx *Context) []schema.Instruction {
	root := ctx.DOM.Selection("[itemprop='recipeInstructions']")
	if root == nil {
		return nil
	}
	ingredients := root.Find("#recipeIngredients")
	collecting := ingredients.Length() == 0
	currentName := ""
	var buffer strings.Builder
	var steps []schema.Instruction

	flush := func() {
		text := normalize.String(buffer.String())
		buffer.Reset()
		if text == "" {
			return
		}
		step := schema.Instruction{Text: text}
		if currentName != "" {
			step.Name = normalize.String(currentName)
			currentName = ""
		}
		step.Kind = string(instruction.Classify(step.Text))
		steps = append(steps, step)
	}

	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Contents().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			if name == "#text" {
				if collecting {
					if buffer.Len() > 0 {
						buffer.WriteString(" ")
					}
					buffer.WriteString(child.Text())
				}
				return
			}
			if aniagotujeNoise(child) {
				return
			}
			if !collecting {
				if id, _ := child.Attr("id"); id == "recipeIngredients" {
					collecting = true
					return
				}
				walk(child)
				return
			}
			switch name {
			case "h2", "h3":
				flush()
				if text := normalize.String(child.Text()); text != "" {
					currentName = text
				}
			case "p":
				flush()
				if text := normalize.String(child.Text()); text != "" {
					step := schema.Instruction{Text: text}
					if currentName != "" {
						step.Name = normalize.String(currentName)
						currentName = ""
					}
					step.Kind = string(instruction.Classify(step.Text))
					steps = append(steps, step)
				}
			case "br":
				flush()
			default:
				walk(child)
			}
		})
	}
	walk(root)
	flush()
	return steps
}

func aniagotujeNoise(selection *goquery.Selection) bool {
	if selection.HasClass("img-placeholder") || selection.HasClass("ads-slot-article") ||
		selection.HasClass("copy-share-lock-con") || selection.HasClass("article-intro") ||
		selection.HasClass("recipe-info") {
		return true
	}
	if goquery.NodeName(selection) == "iframe" {
		return true
	}
	value, _ := selection.Attr("data-read-milestone")
	return value == "body_ext"
}
