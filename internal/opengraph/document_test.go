package opengraph

import "testing"

func TestParseDocumentAccessors(t *testing.T) {
	html := []byte(`<html><head>
<meta property="og:title" content="Title">
<meta property="og:description" content="Description">
<meta property="og:site_name" content="Site">
<meta property="og:image" content="https://example.com/a.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="800">
</head></html>`)
	doc, err := Parse(html, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := doc.Title(); got != "Title" {
		t.Fatalf("Title = %q", got)
	}
	if got, _ := doc.Description(); got != "Description" {
		t.Fatalf("Description = %q", got)
	}
	if got, _ := doc.SiteName(); got != "Site" {
		t.Fatalf("SiteName = %q", got)
	}
	if got, _ := doc.Image(); got != "https://example.com/a.jpg" {
		t.Fatalf("Image = %q", got)
	}
	if got := doc.Images(); len(got) != 1 || got[0].Width != 1200 {
		t.Fatalf("Images = %#v", got)
	}
	if width, height := doc.ImageDimensions(); width != 1200 || height != 800 {
		t.Fatalf("ImageDimensions = %d, %d", width, height)
	}
}
