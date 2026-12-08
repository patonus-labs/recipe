package sites

import (
	"reflect"
	"testing"
)

func TestLidiasItalyFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h3 class="print" data-name="  Strawberry Gelato  "></h3>
	<div class="recipe-image" style="background-image:url('https://example.com/gelato.png');"></div>
	<div class="box-ingredients"><ul>
		<li>2 cups cream</li>
		<li class="category">For the base</li>
		<li>1/4 teaspoon almond extract</li>
	</ul></div>
	<div class="box-directions"><div class="recipe-text">
		<p> Whisk the cream. </p>
		<p>Freeze until firm.</p>
	</div></div>
	<h3 class="servings">Serves&nbsp;4 to 6<span class="icon"></span></h3>
	</body></html>`)

	if got := p5Shard4Field(t, lidiasItalyScraper, "author", ctx); got != "LIDIA'S RESTAURANT" {
		t.Fatalf("author = %v", got)
	}
	if got := p5Shard4Field(t, lidiasItalyScraper, "image", ctx); got != "https://example.com/gelato.png" {
		t.Fatalf("image = %v", got)
	}
	if got := p5Shard4Field(t, lidiasItalyScraper, "title", ctx); got != "Strawberry Gelato" {
		t.Fatalf("title = %v", got)
	}
	if got := p5Shard4Field(t, lidiasItalyScraper, "ingredients", ctx); !reflect.DeepEqual(got, []string{
		"2 cups cream",
		"1/4 teaspoon almond extract",
	}) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := p5Shard4Field(t, lidiasItalyScraper, "instructions", ctx); got != "Whisk the cream.\nFreeze until firm." {
		t.Fatalf("instructions = %v", got)
	}
	if got := p5Shard4Field(t, lidiasItalyScraper, "yields", ctx); got != "6 servings" {
		t.Fatalf("yields = %v", got)
	}
}

func TestLidiasItalyImageWithoutStyle(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="recipe-image"></div></body></html>`)
	if got := p5Shard4Field(t, lidiasItalyScraper, "image", ctx); got != "" {
		t.Fatalf("image = %v", got)
	}
}

func p5Shard4Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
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
