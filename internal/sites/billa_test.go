package sites

import (
	"reflect"
	"testing"
)

func TestBillaTitleFallbacks(t *testing.T) {
	schemaCtx := testContext(t, `<html><head><script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Schema Name"}
	</script></head><body><h1>H1 Name</h1><title>Tag Name | BILLA</title></body></html>`)
	if got := p6s4Field(t, billaScraper, "title", schemaCtx); got != "Schema Name" {
		t.Fatalf("schema title = %q", got)
	}

	headingCtx := testContext(t, `<html><head><title>Tag Name | BILLA</title></head><body>
		<h1> Austrian <b>Käsekrainer</b> Hot Dog </h1>
	</body></html>`)
	if got := p6s4Field(t, billaScraper, "title", headingCtx); got != "Austrian Käsekrainer Hot Dog" {
		t.Fatalf("heading title = %q", got)
	}

	tagCtx := testContext(t, `<html><head><title> Wiener Zwiebelrostbraten | BILLA </title></head><body></body></html>`)
	if got := p6s4Field(t, billaScraper, "title", tagCtx); got != "Wiener Zwiebelrostbraten" {
		t.Fatalf("tag title = %q", got)
	}
}

func TestBillaIngredientsUseSpacedText(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<ul class="ws-recipe-ingredients">
			<li>4 <strong>Ja!</strong> Natürlich Käsekrainer</li>
			<li>   </li>
			<li>20 ml <span>Rapsöl</span></li>
		</ul>
	</body></html>`)
	got := p6s4Field(t, billaScraper, "ingredients", ctx)
	want := []string{"4 Ja! Natürlich Käsekrainer", "20 ml Rapsöl"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestBillaTotalTimePrefersFertigIn(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="ws-recipe-time">Zubereitung access_time 5 min</div>
		<div class="ws-recipe-time">fertig in access_time 15 min</div>
		<div class="ws-recipe-time">access_time 30 min</div>
	</body></html>`)
	if got := p6s4Field(t, billaScraper, "total_time", ctx); got != 15 {
		t.Fatalf("total_time = %#v, want 15", got)
	}
}

func TestBillaYieldsFromQuantityInput(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<input class="ws-select-quantity__container__input" aria-label="Portionen" value="8">
	</body></html>`)
	if got := p6s4Field(t, billaScraper, "yields", ctx); got != "8 servings" {
		t.Fatalf("yields = %q", got)
	}
}

func TestBillaImageJoinsRelativeSource(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="ws-recipe-slug__image">
			<img src="../img/photo.jpg" data-src="/ignored.jpg">
		</div>
	</body></html>`)
	ctx.URL = "https://www.billa.at/frischgekocht/rezept/example"
	if got := p6s4Field(t, billaScraper, "image", ctx); got != "https://www.billa.at/frischgekocht/img/photo.jpg" {
		t.Fatalf("image = %q", got)
	}
}
