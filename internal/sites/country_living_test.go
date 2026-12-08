package sites

import (
	"reflect"
	"testing"
)

func TestCountryLivingAuthorFallsBackToSiteName(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Brie",
	 "recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body></body></html>`)
	value, handled, err := countryLivingAuthor(ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Country Living" {
		t.Fatalf("author = %#v", value)
	}
}

func TestCountryLivingKeywordsDropMetadata(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Brie",
	 "keywords":"appetizers, autumn, purpose: facebook, cocktail party",
	 "recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body></body></html>`)
	value, handled, err := countryLivingKeywords(ctx)
	if err != nil || !handled {
		t.Fatalf("keywords: handled=%v err=%v", handled, err)
	}
	want := []string{"appetizers", "autumn", "cocktail party"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("keywords = %#v, want %#v", value, want)
	}
}
