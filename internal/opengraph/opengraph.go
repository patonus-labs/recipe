// Package opengraph parses the OpenGraph metadata subset used by
// recipe-scrapers.
package opengraph

import (
	"errors"
	"fmt"
	"strings"

	"github.com/patonus-labs/recipe/internal/dom"
	"golang.org/x/net/html"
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
	return ParseDocument(doc, sourceURL)
}

// ParseDocument extracts OpenGraph metadata from an already parsed DOM.
func ParseDocument(doc *dom.Document, sourceURL string) (*Data, error) {
	data := &Data{}
	images := make([]ImageCandidate, 0)
	index := map[string]int{}
	current := ""
	var seenTitle, seenDescription, seenSiteName, seenWidth, seenHeight bool
	doc.WalkTags("meta", func(meta *html.Node) {
		property := dom.NodeAttr(meta, "property")
		if property == "" {
			property = dom.NodeAttr(meta, "name")
		}
		property = strings.ToLower(property)
		content := dom.NodeAttr(meta, "content")
		switch property {
		case "og:title":
			if !seenTitle {
				data.title = content
				seenTitle = true
			}
		case "og:description":
			if !seenDescription {
				data.description = content
				seenDescription = true
			}
		case "og:site_name":
			if !seenSiteName {
				data.siteName = content
				seenSiteName = true
			}
		case "og:image:width":
			if !seenWidth {
				_, _ = fmt.Sscanf(content, "%d", &data.imageWidth)
				seenWidth = true
			}
			if current != "" && content != "" {
				if position, exists := index[current]; exists {
					_, _ = fmt.Sscanf(content, "%d", &images[position].Width)
				}
			}
		case "og:image:height":
			if !seenHeight {
				_, _ = fmt.Sscanf(content, "%d", &data.imageHeight)
				seenHeight = true
			}
			if current != "" && content != "" {
				if position, exists := index[current]; exists {
					_, _ = fmt.Sscanf(content, "%d", &images[position].Height)
				}
			}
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
		}
	})
	data.images = images
	if len(images) > 0 {
		data.image = images[0].URL
		data.imageWidth = images[0].Width
		data.imageHeight = images[0].Height
	}
	_ = sourceURL
	return data, nil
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

// Present reports whether any OpenGraph metadata exists.
func (d *Data) Present() bool {
	return d != nil && (d.title != "" || d.description != "" || d.siteName != "" || d.image != "")
}
