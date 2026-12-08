package sites

import (
	"reflect"
	"testing"
)

func p6s4Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestChooseHomemadeSummaryFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h1 class="recipe-layout__content-title">  Fresca Street Tacos  </h1>
		<div class="recipe-layout__summary-item">
			<div class="recipe-layout__summary-item-title">TOTAL TIME</div>
			<div class="recipe-layout__summary-item-value"> 25 minutes </div>
		</div>
		<div class="recipe-layout__summary-item">
			<div class="recipe-layout__summary-item-title">Servings</div>
			<div class="recipe-layout__summary-item-value">6</div>
		</div>
		<div class="recipe-layout__summary-item">
			<div class="recipe-layout__summary-item-title">Meal</div>
			<div class="recipe-layout__summary-item-value"> Entrée </div>
		</div>
		<div class="recipe-layout__summary-item">
			<div class="recipe-layout__summary-item-title">Method</div>
			<div class="recipe-layout__summary-item-value">Stovetop</div>
		</div>
	</body></html>`)

	if got := p6s4Field(t, chooseHomemadeScraper, "title", ctx); got != "Fresca Street Tacos" {
		t.Fatalf("title = %q", got)
	}
	if got := p6s4Field(t, chooseHomemadeScraper, "total_time", ctx); got != 25 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := p6s4Field(t, chooseHomemadeScraper, "yields", ctx); got != "6 servings" {
		t.Fatalf("yields = %q", got)
	}
	if got := p6s4Field(t, chooseHomemadeScraper, "category", ctx); got != "Entrée" {
		t.Fatalf("category = %q", got)
	}
	if got := p6s4Field(t, chooseHomemadeScraper, "cooking_method", ctx); got != "Stovetop" {
		t.Fatalf("cooking_method = %q", got)
	}
}

func TestChooseHomemadeIngredientsPreserveTrailingWhitespace(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<ul class="recipe-ingredients__inner-list">
			<li><span class="recipe-ingredient__label">
				2 Tbsp canola oil   </span></li>
			<li><span class="recipe-ingredient__label">   </span></li>
		</ul>
	</body></html>`)
	got := p6s4Field(t, chooseHomemadeScraper, "ingredients", ctx)
	want := []string{"2 Tbsp canola oil   "}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestChooseHomemadeInstructionsAndKeywords(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<ol class="recipe-steps__inner">
			<li><div class="recipe-step__inner"> Mix <strong>well</strong>. </div></li>
			<li><div class="recipe-step__inner"> Bake. </div></li>
		</ol>
		<div class="recipe-layout__badges">
			<img class="recipe-layout__badge" alt=" Quick ">
			<img class="recipe-layout__badge" alt="Kid Friendly">
		</div>
	</body></html>`)

	if got := p6s4Field(t, chooseHomemadeScraper, "instructions", ctx); got != "Mixwell.\nBake." {
		t.Fatalf("instructions = %q", got)
	}
	keywords := p6s4Field(t, chooseHomemadeScraper, "keywords", ctx)
	want := []string{"Quick", "Kid Friendly"}
	if !reflect.DeepEqual(keywords, want) {
		t.Fatalf("keywords = %#v, want %#v", keywords, want)
	}
}
