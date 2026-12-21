package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// KuchniaWp ports the kuchnia.wp.pl extractor. Article-style recipe pages on
// this host do not publish Recipe schema data, so every tested field is read
// from the article markup: OpenGraph/article meta, the breadcrumb trail and
// the wp-content-part sections that hold the ingredients and directions.
var kuchniaWpScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     kuchniaWpCategory,
		"description":  kuchniaWpDescription,
		"image":        kuchniaWpImage,
		"ingredients":  kuchniaWpIngredients,
		"instructions": kuchniaWpInstructions,
		"title":        kuchniaWpTitle,
	},
}

func kuchniaWpTitle(ctx *Context) (any, bool, error) {
	if value := Text(ctx, "h1"); value != "" {
		return value, true, nil
	}
	if value := normalize.String(Attr(ctx, `meta[property="og:title"]`, "content")); value != "" {
		return value, true, nil
	}
	return nil, false, nil
}

func kuchniaWpDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{`meta[name="description"]`, `meta[property="og:description"]`} {
		if value := normalize.String(Attr(ctx, selector, "content")); value != "" {
			return value, true, nil
		}
	}
	return "", true, nil
}

func kuchniaWpImage(ctx *Context) (any, bool, error) {
	value := normalize.String(Attr(ctx, `meta[property="og:image"]`, "content"))
	if value == "" {
		return nil, false, nil
	}
	return value, true, nil
}

func kuchniaWpCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	seen := map[string]bool{}
	ctx.DOM.Selections(`ul.breadcrumbs li.breadcrumbs-item a span[itemprop="name"]`).Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(item.Text())
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		categories = append(categories, text)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func kuchniaWpIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var items []string
	ctx.DOM.Selections(".wp-article-content .wp-content-part").Each(func(_ int, section *goquery.Selection) {
		raw := section.Find(".wp-content-text-raw").First()
		if raw.Length() == 0 {
			return
		}
		if !kuchniaWpIsIngredients(kuchniaWpHeading(section), raw) {
			return
		}
		raw.Find("li").Each(func(_ int, item *goquery.Selection) {
			if item.ParentsFiltered("li").Length() > 0 {
				return
			}
			if text := normalize.String(item.Text()); text != "" {
				items = append(items, text)
			}
		})
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func kuchniaWpInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var steps []schema.Instruction
	ctx.DOM.Selections(".wp-article-content .wp-content-part").Each(func(_ int, section *goquery.Selection) {
		raw := section.Find(".wp-content-text-raw").First()
		if raw.Length() == 0 {
			return
		}
		heading := kuchniaWpHeading(section)
		if kuchniaWpIsIngredients(heading, raw) || !kuchniaWpIsInstructions(heading, raw) {
			return
		}
		if lists := raw.Find("ol"); lists.Length() > 0 {
			lists.Each(func(_ int, list *goquery.Selection) {
				list.Find("li").Each(func(_ int, item *goquery.Selection) {
					if item.ParentsFiltered("li").Length() > 0 {
						return
					}
					if text := normalize.String(item.Text()); text != "" {
						steps = append(steps, schema.Instruction{
							Text: text,
							Kind: string(instruction.Classify(text)),
						})
					}
				})
			})
			return
		}
		raw.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
			text := kuchniaWpTextWithBreaks(paragraph)
			if text == "" || strings.HasSuffix(text, ":") {
				return
			}
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Classify(text)),
			})
		})
	})
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}

func kuchniaWpHeading(section *goquery.Selection) string {
	heading := section.ChildrenFiltered("h1, h2, h3, h4, h5, h6").First()
	if heading.Length() == 0 {
		return ""
	}
	return normalize.String(heading.Text())
}

func kuchniaWpIsIngredients(heading string, raw *goquery.Selection) bool {
	lower := strings.ToLower(heading)
	if strings.Contains(lower, "składnik") || strings.Contains(lower, "skladnik") {
		return true
	}
	label := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(kuchniaWpFirstParagraph(raw), ":")))
	return strings.HasPrefix(label, "składnik") || strings.HasPrefix(label, "skladnik")
}

func kuchniaWpIsInstructions(heading string, raw *goquery.Selection) bool {
	if raw.Find("ol").Length() > 0 {
		return true
	}
	lower := strings.ToLower(heading)
	if lower == "przepis" || strings.HasPrefix(lower, "przepis ") ||
		strings.Contains(lower, "przygotowanie") || strings.Contains(lower, "wykonanie") {
		return true
	}
	label := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(kuchniaWpFirstParagraph(raw), ":")))
	for _, prefix := range []string{"sposób przygotowania", "sposob przygotowania", "przygotowanie", "wykonanie"} {
		if strings.HasPrefix(label, prefix) {
			return true
		}
	}
	return false
}

func kuchniaWpFirstParagraph(raw *goquery.Selection) string {
	paragraph := raw.Find("p").First()
	if paragraph.Length() == 0 {
		return ""
	}
	return normalize.String(paragraph.Text())
}

// kuchniaWpTextWithBreaks turns br-separated lines into one normalized block.
func kuchniaWpTextWithBreaks(selection *goquery.Selection) string {
	var buffer strings.Builder
	var walk func(*goquery.Selection)
	walk = func(sel *goquery.Selection) {
		sel.Contents().Each(func(_ int, child *goquery.Selection) {
			name := goquery.NodeName(child)
			switch name {
			case "#text":
				buffer.WriteString(child.Text())
			case "br":
				buffer.WriteString(" ")
			case "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return normalize.String(buffer.String())
}
