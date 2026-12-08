package sites

import "testing"

func TestSouthernLivingYieldsPrefersSchema(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Cake","recipeYield":"8 servings"}
		</script>
	</head><body>
		<div class="mntl-recipe-details__item">
			<div class="mntl-recipe-details__label">Yield:</div>
			<div class="mntl-recipe-details__value">20 to 22</div>
		</div>
	</body></html>`)
	value, handled, err := southernLivingYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: value=%v handled=%v err=%v", value, handled, err)
	}
	if value != "8 servings" {
		t.Fatalf("yields = %v, want 8 servings", value)
	}
}

func TestSouthernLivingYieldsFallsBackToDetails(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="mntl-recipe-details__item">
		<div class="mntl-recipe-details__label">Active Time:</div>
		<div class="mntl-recipe-details__value">10 mins</div>
	</div>
	<div class="mntl-recipe-details__item">
		<div class="mntl-recipe-details__label">Yield:</div>
		<div class="mntl-recipe-details__value">20 to 22 </div>
	</div>`)
	value, handled, err := southernLivingYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: value=%v handled=%v err=%v", value, handled, err)
	}
	if value != "22 servings" {
		t.Fatalf("yields = %v, want 22 servings", value)
	}
}
