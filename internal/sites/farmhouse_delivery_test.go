package sites

import (
	"reflect"
	"testing"
)

func TestFarmhouseDeliveryStyleOne(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1 class="entry-title"> Green Shakshuka </h1>
	<div class="entry-content">
		<p><img src="http://example.com/shakshuka.jpg" alt=""></p>
		<p><span style="text-decoration: underline;">Ingredients:</span></p>
		<ul>
			<li><span>1 yellow onion, slivered</span></li>
			<li>4 eggs</li>
		</ul>
		<p><span style="text-decoration: underline;">Instructions:</span></p>
		<p><span>Saute the onions.</span><span>Crack the eggs.</span></p>
	</div>
	</body></html>`)

	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "title", ctx); got != "Green Shakshuka" {
		t.Fatalf("title = %v", got)
	}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "image", ctx); got != "http://example.com/shakshuka.jpg" {
		t.Fatalf("image = %v", got)
	}
	wantIngredients := []string{"1 yellow onion, slivered", "4 eggs"}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "instructions", ctx); got != "Saute the onions.\nCrack the eggs." {
		t.Fatalf("instructions = %v", got)
	}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "total_time", ctx); got != nil {
		t.Fatalf("total_time = %v, want nil", got)
	}
}

func TestFarmhouseDeliveryStyleTwo(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="entry-content">
		<p dir="auto"><strong>Ingredients</strong></p>
		<p>1/2 lemon, juiced</p>
		<p>1 tsp spicy mustard</p>
		<hr>
		<p><strong>Instructions</strong></p>
		<p>❶ Preheat the oven.</p>
		<p><a href="http://example.com/photo.jpg"><img src="http://example.com/thumb.jpg"></a></p>
		<p>❷ Roast for 55 minutes.</p>
		<p>&nbsp;</p>
	</div></body></html>`)

	wantIngredients := []string{"1/2 lemon, juiced", "1 tsp spicy mustard"}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	wantInstructions := "❶ Preheat the oven.\n❷ Roast for 55 minutes."
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "instructions", ctx); got != wantInstructions {
		t.Fatalf("instructions = %q, want %q", got, wantInstructions)
	}
}

func TestFarmhouseDeliveryMissingMarkers(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="entry-content"><p>No recipe here.</p></div></body></html>`)
	got, ok := p5Shard4Field(t, farmhouseDeliveryScraper, "ingredients", ctx).([]string)
	if !ok || got != nil {
		t.Fatalf("ingredients = %#v, want nil", got)
	}
	if got := p5Shard4Field(t, farmhouseDeliveryScraper, "instructions", ctx); got != "" {
		t.Fatalf("instructions = %v, want empty", got)
	}
}
