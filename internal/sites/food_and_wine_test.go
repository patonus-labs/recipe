package sites

import "testing"

func TestFoodAndWineYieldsFindsYieldLabel(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="mntl-recipe-details__item">
		<div class="mntl-recipe-details__label">Total Time:</div>
		<div class="mntl-recipe-details__value">20 mins</div>
	</div>
	<div class="mntl-recipe-details__item">
		<div class="mntl-recipe-details__label">Yield:</div>
		<div class="mntl-recipe-details__value">4 </div>
	</div>`)
	value, handled, err := foodAndWineYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: value=%v handled=%v err=%v", value, handled, err)
	}
	if value != "4 servings" {
		t.Fatalf("yields = %v, want 4 servings", value)
	}
}

func TestFoodAndWineYieldsWithoutLabel(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="mntl-recipe-details__item">
		<div class="mntl-recipe-details__label">Total Time:</div>
		<div class="mntl-recipe-details__value">20 mins</div>
	</div>`)
	value, handled, err := foodAndWineYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: value=%v handled=%v err=%v", value, handled, err)
	}
	if value != "" {
		t.Fatalf("yields = %v, want empty", value)
	}
}
