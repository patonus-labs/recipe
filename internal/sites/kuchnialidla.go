package sites

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Kuchnialidla ports rcpr's kuchnialidla.pl extractor. JSON-LD supplies the
// metadata, but its description and instructions are embedded HTML and its
// ingredient names repeat the ingredient after the quantity.
var kuchnialidlaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description":  kuchnialidlaDescription,
		"ingredients":  kuchnialidlaIngredients,
		"instructions": kuchnialidlaInstructions,
	},
}

func kuchnialidlaDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := normalize.String(ctx.DOM.Text(".lead .article"))
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}

func kuchnialidlaIngredients(ctx *Context) (any, bool, error) {
	container := (*goquery.Selection)(nil)
	if ctx != nil && ctx.DOM != nil {
		container = ctx.DOM.Selection(".skladniki")
	}
	if container != nil {
		var items []string
		container.Find("ul").Each(func(_ int, list *goquery.Selection) {
			list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				if text := normalize.String(item.Text()); text != "" {
					items = append(items, text)
				}
			})
		})
		if len(items) > 0 {
			return items, true, nil
		}
	}
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	raw := ctx.Schema.Ingredients()
	if len(raw) == 0 {
		return nil, false, nil
	}
	items := make([]string, 0, len(raw))
	for _, item := range raw {
		items = append(items, kuchnialidlaDeduplicate(item))
	}
	return items, true, nil
}

func kuchnialidlaInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	root := ctx.DOM.Selection("#opis")
	if root != nil {
		var steps []schema.Instruction
		currentName := ""
		addStep := func(text string) {
			text = normalize.String(text)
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
			selection.Children().Each(func(_ int, child *goquery.Selection) {
				if child.HasClass("fb-share-button") || child.HasClass("product_subtext_banner") {
					return
				}
				switch goquery.NodeName(child) {
				case "h2":
					currentName = normalize.String(child.Text())
				case "p":
					addStep(child.Text())
				case "ul":
					var items []string
					child.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
						if text := normalize.String(item.Text()); text != "" {
							items = append(items, text)
						}
					})
					if len(items) > 0 {
						addStep(strings.Join(items, "; "))
					}
				default:
					walk(child)
				}
			})
		}
		walk(root)
		if len(steps) > 0 {
			return filterNoiseSteps(steps), true, nil
		}
	}
	if ctx.Schema == nil {
		return nil, false, nil
	}
	text := ctx.Schema.Instructions()
	if text == "" {
		return nil, false, nil
	}
	sentences := kuchnialidlaSentences(text)
	steps := make([]schema.Instruction, 0, len(sentences))
	for _, sentence := range sentences {
		steps = append(steps, schema.Instruction{
			Text: sentence,
			Kind: string(instruction.Classify(sentence)),
		})
	}
	return filterNoiseSteps(steps), true, nil
}

func kuchnialidlaDeduplicate(value string) string {
	parts := strings.SplitN(value, " - ", 2)
	if len(parts) != 2 {
		return value
	}
	name := parts[0]
	rest := parts[1]
	if strings.HasSuffix(rest, " "+name) {
		rest = strings.TrimSuffix(rest, " "+name)
		return name + " - " + rest
	}
	return value
}

func kuchnialidlaSentences(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i < len(value); {
		idx := strings.Index(value[i:], ". ")
		if idx < 0 {
			break
		}
		pos := i + idx
		after := value[pos+2:]
		r, size := utf8.DecodeRuneInString(after)
		if size > 0 && unicode.IsUpper(r) {
			out = append(out, strings.TrimSpace(value[start:pos+1]))
			start = pos + 2
			i = start
			continue
		}
		i = pos + 2
	}
	if tail := strings.TrimSpace(value[start:]); tail != "" {
		out = append(out, tail)
	}
	return out
}
