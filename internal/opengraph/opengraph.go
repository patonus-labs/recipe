// Package opengraph parses the OpenGraph metadata subset used by
// recipe-scrapers.
package opengraph

import (
	"errors"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/dom"
)

// ErrNotAvailable means the requested OpenGraph property is absent.
var ErrNotAvailable = errors.New("opengraph: property not available")

// Data is the parsed OpenGraph metadata.
type Data struct {
	title       string
	description string
	siteName    string
	image       string
	imageWidth  int
	imageHeight int
	images      []ImageCandidate
}

// ImageCandidate is one OpenGraph or Twitter image with optional dimensions.
type ImageCandidate struct {
	URL    string
	Width  int
	Height int
	Source string
}

// Parse extracts OpenGraph metadata from HTML.
func Parse(html []byte, sourceURL string) (*Data, error) {
	doc, err := dom.Parse(html)
	if err != nil {
		return nil, err
	}
	data := &Data{
		title:       metaContent(doc, "og:title"),
		description: metaContent(doc, "og:description"),
		siteName:    metaContent(doc, "og:site_name"),
		image:       metaContent(doc, "og:image"),
		imageWidth:  metaInt(doc, "og:image:width"),
		imageHeight: metaInt(doc, "og:image:height"),
	}
	data.images = collectImages(doc)
	if len(data.images) > 0 {
		data.image = data.images[0].URL
		data.imageWidth = data.images[0].Width
		data.imageHeight = data.images[0].Height
	}
	_ = sourceURL
	return data, nil
}

func metaContent(doc *dom.Document, property string) string {
	sel := doc.Selections("meta")
	if sel == nil {
		return ""
	}
	var out string
	sel.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		prop, _ := item.Attr("property")
		if prop == "" {
			prop, _ = item.Attr("name")
		}
		if strings.EqualFold(prop, property) {
			out, _ = item.Attr("content")
			return false
		}
		return true
	})
	return out
}

// Title returns the og:title value.
func (d *Data) Title() (string, error) {
	if d == nil || d.title == "" {
		return "", fmt.Errorf("%w: title", ErrNotAvailable)
	}
	return d.title, nil
}

// Description returns the og:description value.
func (d *Data) Description() (string, error) {
	if d == nil || d.description == "" {
		return "", fmt.Errorf("%w: description", ErrNotAvailable)
	}
	return d.description, nil
}

// SiteName returns the og:site_name value.
func (d *Data) SiteName() (string, error) {
	if d == nil || d.siteName == "" {
		return "", fmt.Errorf("%w: site_name", ErrNotAvailable)
	}
	return d.siteName, nil
}

// Image returns the og:image value.
func (d *Data) Image() (string, error) {
	if d == nil || d.image == "" {
		return "", fmt.Errorf("%w: image", ErrNotAvailable)
	}
	return d.image, nil
}

// Images returns all OpenGraph and Twitter image candidates in document order.
func (d *Data) Images() []ImageCandidate {
	if d == nil {
		return nil
	}
	return append([]ImageCandidate(nil), d.images...)
}

// ImageDimensions returns the declared og:image width and height, or zeroes.
func (d *Data) ImageDimensions() (int, int) {
	if d == nil {
		return 0, 0
	}
	return d.imageWidth, d.imageHeight
}

func collectImages(doc *dom.Document) []ImageCandidate {
	sel := doc.Selections("meta")
	if sel == nil {
		return nil
	}
	var images []ImageCandidate
	index := map[string]int{}
	current := ""
	sel.Each(func(_ int, item *goquery.Selection) {
		property, _ := item.Attr("property")
		if property == "" {
			property, _ = item.Attr("name")
		}
		property = strings.ToLower(property)
		content, _ := item.Attr("content")
		switch property {
		case "og:image", "og:image:url", "og:image:secure_url", "twitter:image", "twitter:image:src":
			if content == "" {
				return
			}
			current = content
			if _, exists := index[content]; exists {
				return
			}
			source := "opengraph"
			if strings.HasPrefix(property, "twitter:") {
				source = "twitter"
			}
			index[content] = len(images)
			images = append(images, ImageCandidate{URL: content, Source: source})
		case "og:image:width", "og:image:height":
			if current == "" || content == "" {
				return
			}
			position, exists := index[current]
			if !exists {
				return
			}
			value := 0
			_, _ = fmt.Sscanf(content, "%d", &value)
			if property == "og:image:width" {
				images[position].Width = value
			} else {
				images[position].Height = value
			}
		}
	})
	return images
}

func metaInt(doc *dom.Document, property string) int {
	value := metaContent(doc, property)
	if value == "" {
		return 0
	}
	var parsed int
	_, _ = fmt.Sscanf(value, "%d", &parsed)
	return parsed
}

// Present reports whether any OpenGraph metadata exists.
func (d *Data) Present() bool {
	return d != nil && (d.title != "" || d.description != "" || d.siteName != "" || d.image != "")
}
