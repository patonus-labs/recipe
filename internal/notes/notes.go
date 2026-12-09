package notes

import (
	"html"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/dom"
)

// Extract returns the recipe notes found in html.
//
// It supports the two plugin formats recognised upstream:
// WP Recipe Maker (div.wprm-recipe-notes) and Tasty Recipes
// (div.tasty-recipes-notes). WPRM wins when both are present. When neither is
// present the result is an empty slice.
func Extract(html []byte) ([]string, error) {
	doc, err := dom.Parse(html)
	if err != nil {
		return nil, err
	}
	return ExtractDocument(doc)
}

// ExtractDocument returns recipe notes from an already parsed DOM.
func ExtractDocument(doc *dom.Document) ([]string, error) {
	hasWPRM := doc.Contains("wprm-recipe-notes")
	hasTasty := doc.Contains("tasty-recipes-notes")
	if !hasWPRM && !hasTasty {
		return []string{}, nil
	}
	if hasWPRM {
		if wprm := doc.Selection(".wprm-recipe-notes"); wprm != nil {
			return extractWPRM(wprm), nil
		}
	}
	if hasTasty {
		if tasty := doc.Selection(".tasty-recipes-notes"); tasty != nil {
			return extractTasty(tasty), nil
		}
	}
	return []string{}, nil
}

func extractWPRM(container *goquery.Selection) []string {
	notes := []string{}
	collectWPRM(container, &notes)
	return notes
}

// collectWPRM walks the direct children of a WPRM notes container. Plain divs
// are unwrapped recursively; divs that contain no note structure are treated
// as leaf notes; nutrition and section-header widgets are skipped.
func collectWPRM(container *goquery.Selection, notes *[]string) {
	container.Children().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "span", "p", "ul", "ol", "li":
			collect(child, notes)
		case "div":
			if isNonNoteWidget(child) {
				return
			}
			if child.Find("span, p, ul, ol, li, div").Length() > 0 {
				collectWPRM(child, notes)
				return
			}
			collectText(child, notes)
		}
	})
}

// collect appends the note text of element. Lists contribute one note per
// leaf list item, while a wrapper list item contributes its own direct text
// and leaves the nested items to be collected separately.
func collect(element *goquery.Selection, notes *[]string) {
	switch goquery.NodeName(element) {
	case "ul", "ol":
		element.Find("li").Each(func(_ int, item *goquery.Selection) {
			if item.Find("li, p").Length() > 0 {
				if own := normalizeString(directText(item)); own != "" {
					*notes = append(*notes, own)
				}
				return
			}
			collectText(item, notes)
		})
	default:
		collectText(element, notes)
	}
}

func collectText(element *goquery.Selection, notes *[]string) {
	if text := normalizeString(textContent(element)); text != "" {
		*notes = append(*notes, text)
	}
}

// textContent mirrors BeautifulSoup's get_text(), which ignores the contents
// of script and style tags by default.
func textContent(element *goquery.Selection) string {
	var builder strings.Builder
	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				builder.WriteString(child.Text())
			case "script", "style":
				return
			default:
				walk(child)
			}
		})
	}
	walk(element)
	return builder.String()
}

// directText mirrors BeautifulSoup's find_all(string=True, recursive=False):
// only text nodes that are direct children of element are concatenated.
func directText(element *goquery.Selection) string {
	var builder strings.Builder
	element.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			builder.WriteString(child.Text())
		}
	})
	return builder.String()
}

// isNonNoteWidget reports whether element carries a class identifying a WPRM
// nutrition label or section header.
func isNonNoteWidget(element *goquery.Selection) bool {
	classes, _ := element.Attr("class")
	for _, class := range strings.Fields(classes) {
		if strings.Contains(class, "nutrition") || strings.Contains(class, "header") {
			return true
		}
	}
	return false
}

func extractTasty(container *goquery.Selection) []string {
	notes := []string{}
	container.Find("p, li").Each(func(_ int, element *goquery.Selection) {
		if element.Find("p, li").Length() > 0 {
			return
		}
		collectText(element, &notes)
	})
	return notes
}

var (
	htmlTagPattern    = regexp.MustCompile(`<[^>]*>`)
	whitespacePattern = regexp.MustCompile(`[\s\p{Z}]+`)
)

// normalizeString reproduces upstream's normalize_string, including its
// repeated HTML unescaping and the conditional "((" / "))" cleanup.
func normalizeString(value string) string {
	previous := ""
	unescaped := value
	for previous != unescaped {
		previous = unescaped
		unescaped = html.UnescapeString(unescaped)
	}

	cleaned := htmlTagPattern.ReplaceAllString(unescaped, "")
	cleaned = strings.ReplaceAll(cleaned, "\u00c2\u00a0", " ")
	cleaned = strings.ReplaceAll(cleaned, "\u00a0", " ")
	cleaned = strings.ReplaceAll(cleaned, "\u200b", "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")
	cleaned = strings.ReplaceAll(cleaned, "u0026#039;", "'")
	cleaned = strings.TrimSpace(cleaned)

	if strings.Contains(cleaned, "((") && strings.Contains(cleaned, "))") {
		cleaned = strings.ReplaceAll(cleaned, "((", "(")
		cleaned = strings.ReplaceAll(cleaned, "))", ")")
	}

	cleaned = whitespacePattern.ReplaceAllString(cleaned, " ")
	return strings.TrimSpace(cleaned)
}
