package sites

import (
	"html"
	"testing"
)

func TestFoodNetworkLegacyInstructions(t *testing.T) {
	payload := `{"props":{"resource":{"instructions":{"method_legacy":"Preheat the oven to 200&amp;deg;C\/gas mark 6.\r\n&lt;BR&gt;&lt;BR&gt;\r\n1) Mix the filling.\r\n&lt;BR&gt;&lt;BR&gt;\r\n2) Bake for 20 minutes."}}}}`
	ctx := testContext(t, `<html><body><div id="app" data-page="`+html.EscapeString(payload)+`"></div></body></html>`)
	value, handled, err := foodNetworkScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Preheat the oven to 200°C/gas mark 6.\nMix the filling.\nBake for 20 minutes."
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}
