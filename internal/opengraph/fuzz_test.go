package opengraph

import (
	"testing"
)

// FuzzParse checks OpenGraph metadata extraction on arbitrary HTML. The target
// asserts internal consistency between the first-image accessors and the full
// candidate list, and that Present agrees with the individual getters.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"",
		"<html></html>",
		`<html><head><meta property="og:title" content="T"><meta property="og:description" content="D"><meta property="og:site_name" content="S"><meta property="og:image" content="https://example.com/i.jpg"></head></html>`,
		`<html><head><meta name="og:title" content="Name fallback"><meta property="og:image" content="a.jpg"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="900"></head></html>`,
		`<html><head><meta property="og:image" content="https://example.com/a.jpg"><meta property="og:image:secure_url" content="https://example.com/b.jpg"><meta name="twitter:image" content="https://example.com/c.jpg"><meta name="twitter:image:src" content="https://example.com/d.jpg"></head></html>`,
		`<html><head><meta property="og:image" content="https://example.com/a.jpg"><meta property="og:image" content="https://example.com/a.jpg"><meta property="og:image:width" content="not-a-number"><meta property="og:image:height" content="-1"></head></html>`,
		`<html><head><meta property="og:image" content=""><meta property="og:title" content=""><meta property="og:description" content=" "></head></html>`,
		`<html><head><meta property="og:image"><meta property="og:image:width"><meta property="og:image:height" content="></head></html>`,
		`<meta property="OG:TITLE" content="Upper"><meta property="og:image:width" content="10"><meta property="og:image" content="x">`,
		string([]byte{0xff, 0xfe, '<', 'm', 'e', 't', 'a', '>'}),
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, html []byte) {
		if len(html) > 512<<10 {
			return
		}

		data, err := Parse(html, "https://example.com/recipe")
		if err != nil {
			t.Fatalf("Parse returned an error for arbitrary HTML: %v", err)
		}
		if data == nil {
			t.Fatal("Parse returned nil data and nil error")
		}

		images := data.Images()
		if len(images) > 0 {
			if images[0].URL == "" {
				t.Fatal("first image candidate has an empty URL")
			}
			image, err := data.Image()
			if err != nil || image != images[0].URL {
				t.Fatalf("Image() = (%q, %v), want first candidate %q", image, err, images[0].URL)
			}
			width, height := data.ImageDimensions()
			if width != images[0].Width || height != images[0].Height {
				t.Fatalf("ImageDimensions() = (%d, %d), want (%d, %d)", width, height, images[0].Width, images[0].Height)
			}
		}
		for _, candidate := range images {
			if candidate.Source != "opengraph" && candidate.Source != "twitter" {
				t.Fatalf("unexpected image source %q", candidate.Source)
			}
		}

		_, titleErr := data.Title()
		_, descriptionErr := data.Description()
		_, siteNameErr := data.SiteName()
		_, imageErr := data.Image()
		anyAvailable := titleErr == nil || descriptionErr == nil || siteNameErr == nil || imageErr == nil
		if data.Present() != anyAvailable {
			t.Fatalf("Present() = %v, getters available = %v", data.Present(), anyAvailable)
		}
	})
}
