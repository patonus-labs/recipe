// Package grouping ports recipe-scrapers' ingredient grouping helpers,
// including the default WPRM/Tasty selectors used by ingredient_groups().
package grouping

import (
	"fmt"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/dom"
)

// Group is a set of ingredients sharing an optional purpose heading, such as
// "For the dressing". Purpose is empty when upstream's purpose would be None.
type Group struct {
	Ingredients []string
	Purpose     string
}

type defaultGrouping struct {
	headings []string
	elements []string
}

// defaultGroupings mirrors DEFAULT_GROUPINGS from upstream. Order matters:
// the first heading/element pair present in the document wins.
var defaultGroupings = []defaultGrouping{
	{
		headings: []string{
			".wprm-recipe-ingredient-group h4",
			".wprm-recipe-group-name",
		},
		elements: []string{
			".wprm-recipe-ingredient",
			".wprm-recipe-ingredients li",
		},
	},
	{
		headings: []string{
			".tasty-recipes-ingredients-body p strong",
			".tasty-recipes-ingredients h4",
		},
		elements: []string{
			".tasty-recipes-ingredients-body ul li",
			".tasty-recipes-ingredients ul li",
		},
	},
}

// Default groups ingredients using the WPRM/Tasty selector auto-detection. If
// no known grouping selectors are found, it returns one group with no purpose.
func Default(ingredients []string, htmlBytes []byte) ([]Group, error) {
	return WithSelectors(ingredients, htmlBytes, "", "")
}

// DefaultDocument groups ingredients using an already parsed DOM.
func DefaultDocument(ingredients []string, doc *dom.Document) ([]Group, error) {
	return WithSelectorsDocument(ingredients, doc, "", "")
}

// WithSelectors groups ingredients using the provided CSS selectors. If either
// selector is empty, both are auto-detected like upstream's group_ingredients.
// A count mismatch between selected elements and ingredients is an error.
func WithSelectors(ingredients []string, htmlBytes []byte, headingSelector, elementSelector string) ([]Group, error) {
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		return nil, err
	}
	return WithSelectorsDocument(ingredients, doc, headingSelector, elementSelector)
}

// WithSelectorsDocument groups ingredients using an already parsed DOM.
func WithSelectorsDocument(ingredients []string, doc *dom.Document, headingSelector, elementSelector string) ([]Group, error) {
	if headingSelector == "" || elementSelector == "" {
		headingSelector, elementSelector = detectSelectors(doc)
	}
	if headingSelector == "" || elementSelector == "" {
		return []Group{{Ingredients: ingredients}}, nil
	}

	return groupIngredients(ingredients, doc, headingSelector, elementSelector)
}

func detectSelectors(doc *dom.Document) (string, string) {
	if !doc.Contains("wprm-recipe-ingredient") && !doc.Contains("wprm-recipe-group-name") && !doc.Contains("wprm-recipe-ingredients") && !doc.Contains("tasty-recipes-ingredients") {
		return "", ""
	}
	for _, grouping := range defaultGroupings {
		if grouping.headings[0] == ".wprm-recipe-ingredient-group h4" {
			if !doc.Contains("wprm-recipe-ingredient") && !doc.Contains("wprm-recipe-group-name") && !doc.Contains("wprm-recipe-ingredients") {
				continue
			}
		}
		if grouping.headings[0] == ".tasty-recipes-ingredients-body p strong" && !doc.Contains("tasty-recipes-ingredients") {
			continue
		}
		for _, headingSelector := range grouping.headings {
			for _, elementSelector := range grouping.elements {
				if hasMatches(doc, headingSelector) && hasMatches(doc, elementSelector) {
					return headingSelector, elementSelector
				}
			}
		}
	}
	return "", ""
}

func hasMatches(doc *dom.Document, selector string) bool {
	selections := doc.Selections(selector)
	return selections != nil && selections.Length() > 0
}

// maxGroupingItems bounds the Hungarian assignment. The matrix is N×N and the
// algorithm is O(N³); a hostile page can otherwise force hundreds of megabytes
// and seconds of CPU from a few hundred KiB of HTML.
const maxGroupingItems = 512

func groupIngredients(ingredients []string, doc *dom.Document, headingSelector, elementSelector string) ([]Group, error) {
	foundIngredients := doc.Selections(elementSelector)
	foundCount := 0
	if foundIngredients != nil {
		foundCount = foundIngredients.Length()
	}
	if foundCount != len(ingredients) {
		return nil, fmt.Errorf(
			"grouping: found %d grouped ingredients but was expecting to find %d",
			foundCount,
			len(ingredients),
		)
	}
	if len(ingredients) > maxGroupingItems {
		return nil, fmt.Errorf("grouping: %d ingredients exceeds limit %d", len(ingredients), maxGroupingItems)
	}

	type item struct {
		heading string
		text    string
	}

	var items []item
	var order []string
	seen := make(map[string]bool)
	currentHeading := ""

	ensureGroup := func(heading string) {
		if !seen[heading] {
			seen[heading] = true
			order = append(order, heading)
		}
	}

	// Goquery returns this union in document order, like BeautifulSoup's
	// soup.select("heading, element"). Classifying each match as a heading or
	// an ingredient reproduces upstream's
	// `element in element.parent.select(group_heading)` check: an element is a
	// heading when it matches the heading selector in the document context.
	elements := doc.Selections(headingSelector + ", " + elementSelector)
	if elements != nil {
		elements.Each(func(_ int, element *goquery.Selection) {
			if element.Is(headingSelector) {
				currentHeading = normalizeString(element.Text())
				ensureGroup(currentHeading)
				return
			}

			ensureGroup(currentHeading)
			items = append(items, item{
				heading: currentHeading,
				text:    normalizeString(element.Text()),
			})
		})
	}

	// Match every selected ingredient element to an ingredient from the flat
	// list with an optimal one-to-one assignment, so an ingredient is never
	// reused across elements. Scores use fraction-normalized text, but the
	// original ingredient strings are returned.
	assignment := make([]int, len(items))
	if len(items) > 0 {
		scores := make([][]float64, len(items))
		ingredientSets := make([]bigramSet, len(ingredients))
		for j, ingredient := range ingredients {
			ingredientSets[j] = newBigramSet(normalizeFractions(ingredient))
		}
		for i, ingredientItem := range items {
			scores[i] = make([]float64, len(ingredients))
			itemSet := newBigramSet(normalizeFractions(ingredientItem.text))
			for j := range ingredients {
				scores[i][j] = scoreBigramSets(itemSet, ingredientSets[j])
			}
		}
		assignment = optimalAssignment(scores)
	}

	grouped := make(map[string][]string, len(order))
	for i, ingredientItem := range items {
		index := 0
		if i < len(assignment) {
			index = assignment[i]
		}
		if index < 0 || index >= len(ingredients) {
			continue
		}
		grouped[ingredientItem.heading] = append(grouped[ingredientItem.heading], ingredients[index])
	}

	groups := make([]Group, 0, len(order))
	for _, heading := range order {
		groupIngredients := grouped[heading]
		if len(groupIngredients) == 0 {
			continue
		}
		groups = append(groups, Group{
			Ingredients: groupIngredients,
			Purpose:     heading,
		})
	}
	return groups, nil
}
