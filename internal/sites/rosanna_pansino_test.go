package sites

import (
	"reflect"
	"testing"
)

func TestRosannaPansinoFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:title" content="  Marshmallow Fondant  ">
	</head><body>
	<div class="recipe-main-image-caption">
		<p>A delicious and easy Marshmallow Fondant recipe!</p>
		<p><em>Makes 24 ounces</em></p>
	</div>
	<div class="recipe-left">
		<h4>Things you'll need</h4>
		<em>Ingredients</em>
		<ul>
			<li>1 bag (10 ounces) mini marshmallows</li>
			<li>3 tablespoons water</li>
		</ul>
	</div>
	<div class="recipe-right">
		<ol>
			<li>Pour the marshmallows into a bowl.</li>
			<li>Microwave for 30 seconds.</li>
		</ol>
	</div>
	</body></html>`)

	if got := p5Shard4Field(t, rosannaPansinoScraper, "title", ctx); got != "Marshmallow Fondant" {
		t.Fatalf("title = %v", got)
	}
	wantIngredients := []string{"1 bag (10 ounces) mini marshmallows", "3 tablespoons water"}
	if got := p5Shard4Field(t, rosannaPansinoScraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := p5Shard4Field(t, rosannaPansinoScraper, "instructions", ctx); got != "Pour the marshmallows into a bowl.\nMicrowave for 30 seconds." {
		t.Fatalf("instructions = %v", got)
	}
	if got := p5Shard4Field(t, rosannaPansinoScraper, "description", ctx); got != "A delicious and easy Marshmallow Fondant recipe!\nMakes 24 ounces" {
		t.Fatalf("description = %v", got)
	}
	if got := p5Shard4Field(t, rosannaPansinoScraper, "total_time", ctx); got != nil {
		t.Fatalf("total_time = %v, want nil", got)
	}
}
