package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestKikkomanIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="bb-ingredients-calculator__content">
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount">2&#8239;tbsp</div>
			<div class="bb-ingredients-calculator__ingredient__label"> oil </div>
		</div>
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount">5 Slices</div>
			<div class="bb-ingredients-calculator__ingredient__label"></div>
		</div>
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount"></div>
			<div class="bb-ingredients-calculator__ingredient__label">Salt</div>
		</div>
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount"> </div>
			<div class="bb-ingredients-calculator__ingredient__label"> </div>
		</div>
	</div>
	</body></html>`)
	value, handled, err := kikkomanScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"2 tbsp oil", "5 Slices", "Salt"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestKikkomanTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="bb-recipe-detail__preparation-time__detailed-item">
		<span class="bb-recipe-detail__preparation-time__detailed-item--value">5 mins</span>
		<span class="bb-recipe-detail__preparation-time__detailed-item--detail">preparation time</span>
	</div>
	<div class="bb-recipe-detail__preparation-time__detailed-item">
		<span class="bb-recipe-detail__preparation-time__detailed-item--value">20 mins</span>
		<span class="bb-recipe-detail__preparation-time__detailed-item--detail">cooking time</span>
	</div>
	</body></html>`)
	prep, handled, err := kikkomanScraper.Fields["prep_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("prep_time: handled=%v err=%v", handled, err)
	}
	if prep != 5 {
		t.Fatalf("prep_time = %#v", prep)
	}
	cook, handled, err := kikkomanScraper.Fields["cook_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("cook_time: handled=%v err=%v", handled, err)
	}
	if cook != 20 {
		t.Fatalf("cook_time = %#v", cook)
	}
}

func TestKikkomanTimeMissingItem(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="bb-recipe-detail__preparation-time__detailed-item">
		<span class="bb-recipe-detail__preparation-time__detailed-item--value">30 mins</span>
		<span class="bb-recipe-detail__preparation-time__detailed-item--detail">marinating time</span>
	</div>
	</body></html>`)
	value, handled, err := kikkomanScraper.Fields["prep_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("prep_time: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("prep_time = %#v, want nil", value)
	}
}

func TestKikkomanNutrientsCaloriesSuffix(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["1 thing"],"recipeInstructions":[],
	 "nutrition":{"@type":"NutritionInformation","calories":"443 calories","proteinContent":"12 g"}}
	</script></head><body></body></html>`)
	value, handled, err := kikkomanScraper.Fields["nutrients"](ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	want := map[string]string{"calories": "443", "proteinContent": "12 g"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("nutrients = %#v, want %#v", value, want)
	}
}

func TestKikkomanNutrientsLabelOnly(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["1 thing"],"recipeInstructions":[],
	 "nutrition":{"@type":"NutritionInformation","calories":" calories"}}
	</script></head><body></body></html>`)
	value, handled, err := kikkomanScraper.Fields["nutrients"](ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	want := map[string]string{}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("nutrients = %#v, want %#v", value, want)
	}
}

func TestKikkomanCategory(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["1 thing"],"recipeInstructions":[],
	 "recipeCategory":"\n Main courses, \n Stir fry,\n\n Winter \n"}
	</script></head><body></body></html>`)
	value, handled, err := kikkomanScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Main courses, Stir fry, Winter" {
		t.Fatalf("category = %q", value)
	}
}

func TestKikkomanIngredientGroupsIgnoreTemplate(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["1 cup flour","1 lime"],"recipeInstructions":[]}
	</script></head><body>
	<div class="bb-ingredients-calculator__content">
		<p class="bb-ingredients-calculator__ingredient__subtitle">Marinade:</p>
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount">1 cup</div>
			<div class="bb-ingredients-calculator__ingredient__label">flour</div>
		</div>
		<p class="bb-ingredients-calculator__ingredient__subtitle">Garnish:</p>
		<div class="bb-ingredients-calculator__ingredient">
			<div class="bb-ingredients-calculator__ingredient__amount">1</div>
			<div class="bb-ingredients-calculator__ingredient__label">lime</div>
		</div>
	</div>
	<template><div class="bb-ingredients-calculator__ingredient">
		<div class="bb-ingredients-calculator__ingredient__amount"></div>
		<div class="bb-ingredients-calculator__ingredient__label"></div>
	</div></template>
	</body></html>`)
	ingredientsValue, _, err := kikkomanScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	ctx.Ingredients = ingredientsValue.([]string)
	value, handled, err := kikkomanScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "Marinade:"},
		{Ingredients: []string{"1 lime"}, Purpose: "Garnish:"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}
