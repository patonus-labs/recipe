package sites

import (
	"reflect"
	"testing"
)

func TestPopSugarIngredientsSkipBoldHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-card">
		<section>
			<h3>Ingredients</h3>
			<ol>
				<li><b>For the sauce</b>:<br>1 cup cream<br>2 eggs</li>
				<li>Salt</li>
			</ol>
		</section>
	</div>
	</body></html>`)

	value, handled, err := popSugarScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 cup cream", "2 eggs", "Salt"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestPopSugarMetadataAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-card">
		<h2 class="recipe-title"> Rainbow   Pasta </h2>
		<section>
			<h3>Directions</h3>
			<ol><li><strong>Step</strong>: Mix.</li><li>Bake.</li></ol>
		</section>
		<dl>
			<dt>Yield</dt><dd>Serves 4-6</dd>
			<dt>Total Time</dt><dd>49 minutes, 59 seconds</dd>
		</dl>
	</div>
	<article data-share-image="share.jpg"></article>
	</body></html>`)

	value, handled, err := popSugarScraper.Fields["title"](ctx)
	if err != nil || !handled {
		t.Fatalf("title: handled=%v err=%v", handled, err)
	}
	if value != "Rainbow Pasta" {
		t.Fatalf("title = %#v", value)
	}

	value, _, err = popSugarScraper.Fields["total_time"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != 50 {
		t.Fatalf("total_time = %#v, want 50", value)
	}

	value, _, err = popSugarScraper.Fields["yields"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "6 servings" {
		t.Fatalf("yields = %#v", value)
	}

	value, _, err = popSugarScraper.Fields["instructions"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Step: Mix.\nBake." {
		t.Fatalf("instructions = %#v", value)
	}

	value, _, err = popSugarScraper.Fields["image"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "share.jpg" {
		t.Fatalf("image = %#v", value)
	}
}
