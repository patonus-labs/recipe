// Package dom wraps goquery with the small subset of BeautifulSoup-like
// helpers needed by site scrapers and schema extraction.
package dom

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Document is a parsed HTML document.
type Document struct {
	doc *goquery.Document
	raw []byte
}

// Parse parses UTF-8 HTML.
func Parse(html []byte) (*Document, error) {
	doc, err := newDocument(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}
	doc.raw = html
	return doc, nil
}

func newDocument(reader io.Reader) (*Document, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	return &Document{doc: doc}, nil
}

// Selection returns the first match for selector, or nil.
func (d *Document) Selection(selector string) *goquery.Selection {
	if d == nil || d.doc == nil {
		return nil
	}
	sel := d.doc.Find(selector)
	if sel.Length() == 0 {
		return nil
	}
	return sel.First()
}

// Selections returns all matches for selector.
func (d *Document) Selections(selector string) *goquery.Selection {
	if d == nil || d.doc == nil {
		return nil
	}
	return d.doc.Find(selector)
}

// Text returns the combined text of the first match, or "".
func (d *Document) Text(selector string) string {
	sel := d.Selection(selector)
	if sel == nil {
		return ""
	}
	return sel.Text()
}

// Texts returns the combined text of each match.
func (d *Document) Texts(selector string) []string {
	sel := d.Selections(selector)
	if sel == nil {
		return nil
	}
	out := make([]string, 0, sel.Length())
	sel.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item.Text())
	})
	return out
}

// Attr returns the attribute of the first match, or "".
func (d *Document) Attr(selector, attr string) string {
	sel := d.Selection(selector)
	if sel == nil {
		return ""
	}
	value, _ := sel.Attr(attr)
	return value
}

// Attrs returns the named attribute of each match.
func (d *Document) Attrs(selector, attr string) []string {
	sel := d.Selections(selector)
	if sel == nil {
		return nil
	}
	out := make([]string, 0, sel.Length())
	sel.Each(func(_ int, item *goquery.Selection) {
		value, _ := item.Attr(attr)
		out = append(out, value)
	})
	return out
}

// HTML returns the inner HTML of the first match.
func (d *Document) HTML(selector string) string {
	sel := d.Selection(selector)
	if sel == nil {
		return ""
	}
	out, err := sel.Html()
	if err != nil {
		return ""
	}
	return out
}

// Has reports whether selector matches at least one element.
func (d *Document) Has(selector string) bool {
	return d.Selection(selector) != nil
}

// Find returns all matches inside selection.
func (d *Document) Find(selection *goquery.Selection, selector string) *goquery.Selection {
	if selection == nil {
		return nil
	}
	return selection.Find(selector)
}

// TextNodes returns the direct text nodes of selection, normalized later by
// callers. It mirrors BeautifulSoup's find_all(string=True).
func (d *Document) TextNodes(selection *goquery.Selection) []string {
	if selection == nil {
		return nil
	}
	var out []string
	var walk func(*goquery.Selection)
	walk = func(sel *goquery.Selection) {
		sel.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				out = append(out, child.Text())
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return out
}

// Contains reports whether raw reports the given byte sequence. It is a cheap
// pre-check before running selectors that are usually absent.
func (d *Document) Contains(marker string) bool {
	return d != nil && bytes.Contains(d.raw, []byte(marker))
}

// RootElement returns the document's html element.
func (d *Document) RootElement() *html.Node {
	if d == nil || d.doc == nil || len(d.doc.Nodes) == 0 {
		return nil
	}
	var find func(*html.Node) *html.Node
	find = func(node *html.Node) *html.Node {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode && child.Data == "html" {
				return child
			}
			if found := find(child); found != nil {
				return found
			}
		}
		return nil
	}
	return find(d.doc.Nodes[0])
}

// CanonicalHref returns the href of the first link[rel="canonical"].
func (d *Document) CanonicalHref() string {
	if d == nil {
		return ""
	}
	var href string
	d.WalkTags("link", func(node *html.Node) {
		if href != "" {
			return
		}
		if NodeAttr(node, "rel") == "canonical" {
			href = NodeAttr(node, "href")
		}
	})
	return href
}

// WalkTags visits every element with the given tag in document order.
func (d *Document) WalkTags(tag string, fn func(*html.Node)) {
	if d == nil || d.doc == nil || len(d.doc.Nodes) == 0 {
		return
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode && child.Data == tag {
				fn(child)
			}
			walk(child)
		}
	}
	walk(d.doc.Nodes[0])
}

// NodeAttr returns an attribute from a raw DOM node, or "".
func NodeAttr(node *html.Node, name string) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

// NodeText returns the concatenated text beneath a raw DOM node.
func NodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.FirstChild != nil && node.FirstChild == node.LastChild && node.FirstChild.Type == html.TextNode {
		return node.FirstChild.Data
	}
	var builder strings.Builder
	var walk func(*html.Node)
	walk = func(current *html.Node) {
		if current.Type == html.TextNode {
			builder.WriteString(current.Data)
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return builder.String()
}

// JoinText mirrors BeautifulSoup text concatenation for a selection.
func JoinText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	return selection.Text()
}

// SplitStepLines is a convenience for selectors that return list items.
func SplitStepLines(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
