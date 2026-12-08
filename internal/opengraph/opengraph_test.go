package opengraph

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	html := `<html><head>
<meta property="og:title" content="Test recipe">
<meta name="og:description" content="Description">
<meta property="og:site_name" content="Example">
<meta property="og:image" content="https://example.org/image.png">
</head></html>`
	data, err := Parse([]byte(html), "")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := data.Title(); got != "Test recipe" {
		t.Fatalf("Title = %q", got)
	}
	if got, _ := data.Description(); got != "Description" {
		t.Fatalf("Description = %q", got)
	}
	if got, _ := data.SiteName(); got != "Example" {
		t.Fatalf("SiteName = %q", got)
	}
	if got, _ := data.Image(); got != "https://example.org/image.png" {
		t.Fatalf("Image = %q", got)
	}
}

func TestMissing(t *testing.T) {
	data, err := Parse([]byte(`<html></html>`), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := data.Title(); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("Title error = %v", err)
	}
	if data.Present() {
		t.Fatal("Present = true")
	}
}
