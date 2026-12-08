package sites

import "testing"

func TestHilahCookingMissingDescription(t *testing.T) {
	ctx := testContext(t, `<html><head></head><body></body></html>`)
	if _, _, err := hilahCookingScraper.Fields["description"](ctx); err == nil {
		t.Fatal("description error = nil, want unavailable")
	}
}
