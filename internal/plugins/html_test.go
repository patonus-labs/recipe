package plugins

import "testing"

func TestStripHTML(t *testing.T) {
	if got := StripHTML("3 tbsp. <p>extra-virgin olive oil, divided</p>"); got != "3 tbsp. extra-virgin olive oil, divided" {
		t.Fatalf("StripHTML = %q", got)
	}
	if got := StripHTML("Sticky Pomegranate &amp;amp; Black Pepper Chicken Wing"); got != "Sticky Pomegranate & Black Pepper Chicken Wing" {
		t.Fatalf("StripHTML entity = %q", got)
	}
}

func TestStripValues(t *testing.T) {
	got := StripValues([]string{"<p>one</p>", "two"})
	if len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("StripValues = %v", got)
	}
}
