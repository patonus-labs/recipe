package schema

import (
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
)

func TestParseModeDocumentReusesDOM(t *testing.T) {
	html := []byte(`<html><head>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebSite","name":"Example"}</script>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Reuse","recipeIngredient":["1 thing"],"recipeInstructions":["do it"]}</script>
</head></html>`)
	doc, err := dom.Parse(html)
	if err != nil {
		t.Fatal(err)
	}
	data, err := ParseModeDocument(html, doc, DefaultMode)
	if err != nil {
		t.Fatal(err)
	}
	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got, _ := data.Title(); got != "Reuse" {
		t.Fatalf("Title = %q", got)
	}
	if got, _ := data.SiteName(); got != "Example" {
		t.Fatalf("SiteName = %q", got)
	}
}

func TestSanitizeJSONFastAndSlowPaths(t *testing.T) {
	clean := `{"name":"Clean"}`
	if got := sanitizeJSON(clean); got != clean {
		t.Fatalf("clean = %q", got)
	}
	dirty := "{\"name\":\"line\nbreak\",}"
	got := sanitizeJSON(dirty)
	if strings.Contains(got, "\n") || !strings.Contains(got, `line\nbreak`) {
		t.Fatalf("dirty = %q", got)
	}
	if strings.Contains(got, ",}") {
		t.Fatalf("trailing comma retained: %q", got)
	}
}
