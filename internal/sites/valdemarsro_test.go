package sites

import "testing"

func TestValdemarsroCategoryAndTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-bar">
		<a href="/baalmad/">Bålmad</a>
		<a href="/tag/hvedemel/">Hvedemel</a>
		<a href="/familiefavoritter/">Familiefavoritter</a>
	</div>
	<div class="recipe-stats">
		<div class="recipe-stat"><span class="recipe-stat-label">Tid i alt</span><strong>1 time 40 min.</strong></div>
		<div class="recipe-stat"><span class="recipe-stat-label">Arbejdstid</span><strong>20 min.</strong></div>
		<div class="recipe-stat"><span class="recipe-stat-label">Holdbarhed</span><strong>2 dage</strong></div>
	</div>
	</body></html>`)

	value, handled, err := valdemarsroScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Bålmad,Familiefavoritter" {
		t.Fatalf("category = %#v", value)
	}

	value, _, err = valdemarsroScraper.Fields["total_time"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != 100 {
		t.Fatalf("total_time = %#v, want 100", value)
	}

	value, _, err = valdemarsroScraper.Fields["cook_time"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != 20 {
		t.Fatalf("cook_time = %#v, want 20", value)
	}
}

func TestValdemarsroInstructionsAndDescription(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="recipeInstructions">
		<p>Step one</p>
		<p>Step <strong>two</strong></p>
	</div>
	<div itemprop="description">
		<img src="logo.png">
		<p>Intro paragraph</p>
		<p> Second   paragraph </p>
		<p><strong>Læs også:</strong> more recipes</p>
	</div>
	</body></html>`)

	value, handled, err := valdemarsroScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Step one\nStep two" {
		t.Fatalf("instructions = %#v", value)
	}

	value, _, err = valdemarsroScraper.Fields["description"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Intro paragraph\nSecond   paragraph" {
		t.Fatalf("description = %#v", value)
	}
}

func TestValdemarsroParseMinutes(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"40 min.", 40},
		{"1 time 20 min.", 80},
		{"2 timer", 120},
		{"2 dage", 0},
		{"no duration", 0},
	}
	for _, test := range tests {
		if got := valdemarsroParseMinutes(test.text); got != test.want {
			t.Fatalf("parseMinutes(%q) = %d, want %d", test.text, got, test.want)
		}
	}
}
