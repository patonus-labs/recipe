package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var flavorsByLinbieSpaceBeforePunctuation = regexp.MustCompile(`\s+([.!?,;:])`)

// FlavorsByLinbie ports recipe_scrapers.FlavorsByLinbie for
// flavorsbylinbie.com.
var flavorsByLinbieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       flavorsByLinbieAuthor,
		"category":     flavorsByLinbieCategory,
		"cook_time":    flavorsByLinbieCookTime,
		"description":  func(ctx *Context) (any, bool, error) { return flavorsByLinbieDescription(ctx), true, nil },
		"image":        flavorsByLinbieImage,
		"ingredients":  flavorsByLinbieIngredients,
		"instructions": func(ctx *Context) (any, bool, error) { return flavorsByLinbieInstructions(ctx), true, nil },
		"prep_time":    flavorsByLinbiePrepTime,
		"title":        func(ctx *Context) (any, bool, error) { return flavorsByLinbieTitle(ctx), true, nil },
		"total_time":   flavorsByLinbieTotalTime,
		"yields":       flavorsByLinbieYields,
	},
}

// flavorsByLinbieText mirrors BeautifulSoup's get_text(separator, strip=True)
// by walking text nodes in document order.
func flavorsByLinbieText(selection *goquery.Selection, separator string) string {
	if selection == nil {
		return ""
	}
	parts := []string{}
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				parts = append(parts, strings.TrimSpace(child.Text()))
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return strings.Join(parts, separator)
}

func flavorsByLinbieSpacedText(selection *goquery.Selection) string {
	return flavorsByLinbieText(selection, " ")
}

func flavorsByLinbieStrippedText(selection *goquery.Selection) string {
	return flavorsByLinbieText(selection, "")
}

func flavorsByLinbieAuthor(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author, true, nil
		}
	}
	if ctx != nil && ctx.DOM != nil {
		if link := ctx.DOM.Selection(`a[href*="/author/"]`); link != nil {
			if text := flavorsByLinbieStrippedText(link); text != "" {
				return normalize.String(text), true, nil
			}
		}
	}
	return "Flavors By Linbie", true, nil
}

func flavorsByLinbieTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	if title := ctx.DOM.Selection("title"); title != nil {
		return normalize.String(flavorsByLinbieSpacedText(title))
	}
	if heading := ctx.DOM.Selection("h1"); heading != nil {
		return normalize.String(flavorsByLinbieSpacedText(heading))
	}
	return ""
}

func flavorsByLinbieCategory(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if category, err := ctx.Schema.Category(); err == nil && category != "" {
			return category, true, nil
		}
	}
	if ctx != nil && ctx.DOM != nil {
		meta := ctx.DOM.Selection(`meta[property="article:section"]`)
		if meta != nil {
			if content, ok := meta.Attr("content"); ok && content != "" {
				return normalize.String(content), true, nil
			}
		}
	}
	return nil, true, nil
}

func flavorsByLinbieImage(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if image, err := ctx.Schema.Image(); err == nil {
			return image, true, nil
		}
	}
	if ctx != nil && ctx.OpenGraph != nil {
		if image, err := ctx.OpenGraph.Image(); err == nil {
			return image, true, nil
		}
	}
	return "", true, nil
}

// flavorsByLinbieNextParagraph mirrors find_next_sibling() followed by a walk
// to the next p element.
func flavorsByLinbieNextParagraph(heading *goquery.Selection) *goquery.Selection {
	if heading == nil {
		return nil
	}
	sibling := heading.Next()
	for sibling.Length() > 0 && goquery.NodeName(sibling) != "p" {
		sibling = sibling.Next()
	}
	if sibling.Length() == 0 || goquery.NodeName(sibling) != "p" {
		return nil
	}
	return sibling
}

func flavorsByLinbieHeadingMinutes(ctx *Context, heading string) (int, bool) {
	if ctx == nil || ctx.DOM == nil {
		return 0, false
	}
	minutes := 0
	found := false
	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return 0, false
	}
	headings.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		normalized := strings.TrimSpace(strings.ToLower(flavorsByLinbieSpacedText(item)))
		if normalized != heading {
			return true
		}
		paragraph := flavorsByLinbieNextParagraph(item)
		if paragraph == nil {
			return true
		}
		value, ok := flavorsByLinbieMinutes(flavorsByLinbieSpacedText(paragraph))
		if ok && value != 0 {
			minutes = value
			found = true
			return false
		}
		return true
	})
	return minutes, found
}

// flavorsByLinbieServingsTimeParagraph returns the paragraph following a
// "Servings & Time" heading, or the first paragraph that contains both
// "serves:" and "total time".
func flavorsByLinbieServingsTimeParagraph(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	headings := ctx.DOM.Selections("h2")
	if headings != nil {
		var result string
		stop := false
		headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
			text := strings.ToLower(flavorsByLinbieSpacedText(heading))
			if !strings.Contains(text, "servings") || !strings.Contains(text, "time") {
				return true
			}
			paragraph := flavorsByLinbieNextParagraph(heading)
			if paragraph == nil {
				return true
			}
			result = flavorsByLinbieSpacedText(paragraph)
			stop = true
			return false
		})
		if stop {
			return result
		}
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return ""
	}
	result := ""
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		text := flavorsByLinbieSpacedText(paragraph)
		lower := strings.ToLower(text)
		if strings.Contains(lower, "serves:") && strings.Contains(lower, "total time") {
			result = text
			return false
		}
		return true
	})
	return result
}

// flavorsByLinbieSliceField mirrors the lowercased split used upstream.
func flavorsByLinbieSliceField(paragraph, label string) string {
	lower := strings.ToLower(paragraph)
	index := strings.Index(lower, label)
	if index < 0 {
		return ""
	}
	value := lower[index+len(label):]
	for _, delimiter := range []string{
		"prep time:",
		"cook time:",
		"total time:",
		"serves:",
		"\n",
		"<",
		"<br",
	} {
		if delimiterIndex := strings.Index(value, delimiter); delimiterIndex >= 0 {
			value = value[:delimiterIndex]
			break
		}
	}
	return strings.TrimSpace(value)
}

// flavorsByLinbieNormalizeTimePhrase picks the upper end of ranges and drops
// slow-cooker temperature suffixes.
func flavorsByLinbieNormalizeTimePhrase(text string) string {
	value := text
	if strings.Contains(value, " or ") {
		value = strings.TrimSpace(strings.SplitN(value, " or ", 2)[0])
	} else if strings.Contains(value, ", or ") {
		value = strings.TrimSpace(strings.SplitN(value, ", or ", 2)[0])
	}

	value = strings.ReplaceAll(value, "–", "-")
	if strings.Contains(value, "-") {
		parts := strings.SplitN(value, "-", 2)
		if len(parts) == 2 {
			value = strings.TrimSpace(parts[1])
		}
	}

	lower := strings.ToLower(value)
	for _, phrase := range []string{" on low", " on high", " on medium"} {
		if index := strings.Index(lower, phrase); index >= 0 {
			value = strings.TrimSpace(value[:index])
			break
		}
	}
	return value
}

func flavorsByLinbieMinutes(value string) (int, bool) {
	minutes, ok, err := normalize.Minutes(value)
	if err != nil || !ok {
		return 0, false
	}
	return minutes, true
}

func flavorsByLinbieParagraphTime(paragraph, label string) (int, bool) {
	field := flavorsByLinbieSliceField(paragraph, label)
	if field == "" {
		return 0, false
	}
	return flavorsByLinbieMinutes(flavorsByLinbieNormalizeTimePhrase(field))
}

func flavorsByLinbieTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if minutes, ok := flavorsByLinbieHeadingMinutes(ctx, "total time"); ok && minutes != 0 {
		return minutes, true, nil
	}

	paragraph := flavorsByLinbieServingsTimeParagraph(ctx)
	if paragraph == "" {
		return nil, true, nil
	}

	if total, ok := flavorsByLinbieParagraphTime(paragraph, "total time:"); ok && total != 0 {
		return total, true, nil
	}

	prep, prepOK := flavorsByLinbieParagraphTime(paragraph, "prep time:")
	cook, cookOK := flavorsByLinbieParagraphTime(paragraph, "cook time:")
	if prepOK && cookOK && prep != 0 && cook != 0 {
		return prep + cook, true, nil
	}
	if prepOK && prep != 0 {
		return prep, true, nil
	}
	if cookOK && cook != 0 {
		return cook, true, nil
	}
	return nil, true, nil
}

func flavorsByLinbiePrepTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	paragraph := flavorsByLinbieServingsTimeParagraph(ctx)
	if paragraph == "" {
		return nil, true, nil
	}
	if minutes, ok := flavorsByLinbieParagraphTime(paragraph, "prep time:"); ok {
		return minutes, true, nil
	}
	return nil, true, nil
}

func flavorsByLinbieCookTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	paragraph := flavorsByLinbieServingsTimeParagraph(ctx)
	if paragraph == "" {
		return nil, true, nil
	}
	if minutes, ok := flavorsByLinbieParagraphTime(paragraph, "cook time:"); ok {
		return minutes, true, nil
	}
	return nil, true, nil
}

func flavorsByLinbieYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if paragraph := flavorsByLinbieServingsTimeParagraph(ctx); paragraph != "" {
		if value := flavorsByLinbieSliceField(paragraph, "serves:"); value != "" {
			if yields, err := normalize.Yields(value); err == nil {
				return yields, true, nil
			}
		}
	}

	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return nil, true, nil
	}
	result := ""
	found := false
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		normalized := strings.ToLower(strings.TrimSpace(flavorsByLinbieSpacedText(heading)))
		if normalized != "makes" && normalized != "servings" && normalized != "serves" {
			return true
		}
		paragraph := flavorsByLinbieNextParagraph(heading)
		if paragraph == nil {
			return true
		}
		value := flavorsByLinbieSpacedText(paragraph)
		if value == "" {
			return true
		}
		yields, err := normalize.Yields(value)
		if err != nil {
			return true
		}
		result = yields
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	return result, true, nil
}

func flavorsByLinbieIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return nil, false, nil
	}
	items := []string{}
	found := false
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		text := flavorsByLinbieSpacedText(heading)
		normalized := strings.ReplaceAll(strings.ReplaceAll(text, "’", "'"), "‘", "'")
		if !strings.Contains(strings.ToLower(normalized), "what you'll need") {
			return true
		}
		found = true
		sibling := heading.Next()
		for sibling.Length() > 0 {
			name := goquery.NodeName(sibling)
			if name == "h2" {
				break
			}
			if name == "ul" {
				sibling.Find("li").Each(func(_ int, item *goquery.Selection) {
					items = append(items, normalize.String(flavorsByLinbieSpacedText(item)))
				})
			}
			sibling = sibling.Next()
		}
		return false
	})
	if !found {
		return nil, true, nil
	}
	return items, true, nil
}

func flavorsByLinbieInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	entry := ctx.DOM.Selection(".entry-content")
	if entry == nil {
		entry = ctx.DOM.Selection(`[itemprop="text"]`)
	}
	if entry == nil {
		return ""
	}

	var heading *goquery.Selection
	entry.Find("h2").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		text := strings.ToLower(flavorsByLinbieSpacedText(item))
		if strings.Contains(text, "instructions") || strings.Contains(text, "how to make") {
			heading = item
			return false
		}
		return true
	})
	if heading == nil {
		return ""
	}

	instructions := []string{}
	sibling := heading.Next()
	for sibling.Length() > 0 {
		name := goquery.NodeName(sibling)
		if name == "h2" {
			break
		}
		if name == "p" {
			if text := normalize.String(flavorsByLinbieSpacedText(sibling)); text != "" {
				instructions = append(instructions, text)
			}
		}
		sibling = sibling.Next()
	}
	return strings.Join(instructions, "\n")
}

func flavorsByLinbieDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	entry := ctx.DOM.Selection(".entry-content")
	if entry == nil {
		entry = ctx.DOM.Selection(`[itemprop="text"]`)
	}
	if entry == nil {
		return ""
	}
	description := ""
	found := false
	entry.Find("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		text := normalize.String(flavorsByLinbieSpacedText(paragraph))
		if text == "" {
			return true
		}
		if strings.HasPrefix(strings.ToLower(text), "serves:") {
			return true
		}
		text = flavorsByLinbieSpaceBeforePunctuation.ReplaceAllString(text, "$1")
		description = text
		found = true
		return false
	})
	if !found {
		return ""
	}
	return description
}
