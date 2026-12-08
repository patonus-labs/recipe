package sites

import (
	"reflect"
	"testing"
)

func TestEatWell101Fields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Test",
	 "recipeCategory":"Chicken, Cooking &amp; Meals,","recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body>
	<div class="saveurteaser print-no"><h2>These meatballs are keto-friendly.</h2></div>
	<h2>Ingredients list for the meatballs</h2>
	<ul>
		<li>1/2 lb&nbsp;<a href="/x"><strong>ground turkey</strong></a></li>
		<li>1 crumbled bouillon cube, optional</li>
	</ul>
	<h2>Directions</h2>
	<p><strong>1.</strong>&nbsp;Combine the ingredients.</p>
	<p><strong>2.</strong>&nbsp;Cook for 10 minutes.</p>
	<p><img src="http://example.com/step.jpg"></p>
	<p><strong>3.</strong>&nbsp;This step must be ignored.</p>
	</body></html>`)

	if got := p5Shard4Field(t, eatWell101Scraper, "category", ctx); got != "Chicken, Cooking & Meals," {
		t.Fatalf("category = %v", got)
	}
	if got := p5Shard4Field(t, eatWell101Scraper, "description", ctx); got != "These meatballs are keto-friendly." {
		t.Fatalf("description = %v", got)
	}
	wantIngredients := []string{"1/2 lb ground turkey", "1 crumbled bouillon cube, optional"}
	if got := p5Shard4Field(t, eatWell101Scraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	wantInstructions := "1. Combine the ingredients.\n2. Cook for 10 minutes."
	if got := p5Shard4Field(t, eatWell101Scraper, "instructions", ctx); got != wantInstructions {
		t.Fatalf("instructions = %q, want %q", got, wantInstructions)
	}
}

func TestEatWell101CategoryFromCDATAScript(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	// <![CDATA[
	{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeCategory":"Chicken, Cooking &amp; Meals,"}
	// ]]>
	</script></head><body></body></html>`)

	if got := p5Shard4Field(t, eatWell101Scraper, "category", ctx); got != "Chicken, Cooking & Meals," {
		t.Fatalf("category = %v", got)
	}
}
