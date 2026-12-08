package sites

import "testing"

func TestSizzleFishDescriptionReadsNestedNextTag(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="rk_description"><h3>  A tasty dish </h3><p>Longer text.</p></div>
	</body></html>`)
	value, handled, err := sizzleFishDescription(ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "A tasty dish" {
		t.Fatalf("description = %#v", value)
	}
}

func TestSizzleFishCategoryUsesSchema(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Fish",
	 "recipeCategory":"Entree","recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body></body></html>`)
	value, handled, err := sizzleFishCategory(ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Entree" {
		t.Fatalf("category = %#v", value)
	}
}
