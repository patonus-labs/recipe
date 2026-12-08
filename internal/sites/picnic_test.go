package sites

import (
	"encoding/json"
	"testing"
)

const p7Shard7PicnicHTML = `<html><body><script>
var data = {\"recipe\":{\"id\":\"abc\",\"name\":\"Test Bowl\",\"description\":\"A test description\",\"preparationTimeInMinutes\":20,\"activePreparationTimeInMinutes\":10,\"ingredients\":[{\"name\":\"Pak Choi\",\"displayIngredientQuantity\":3,\"displayUnitOfMeasurement\":\"Stk.\"},{\"name\":\"Ingwer\",\"displayIngredientQuantity\":null,\"displayUnitOfMeasurement\":null},{\"name\":\"Öl\",\"displayIngredientQuantity\":0.5,\"displayUnitOfMeasurement\":\"EL\"},{\"name\":\"Wasser\",\"displayIngredientQuantity\":1.5,\"displayUnitOfMeasurement\":\"l\"}],\"preparationInstructions\":[{\"body\":\"Step <b>one</b>\"},{\"body\":\"Step two\"}]},\"mobileView\":false,\"locale\":\"de\"};
</script></body></html>`

func TestPicnicRecipePayload(t *testing.T) {
	ctx := testContext(t, p7Shard7PicnicHTML)

	expectP7Shard7Field(t, picnicScraper, ctx, "author", "Picnic")
	expectP7Shard7Field(t, picnicScraper, ctx, "site_name", "Picnic")
	expectP7Shard7Field(t, picnicScraper, ctx, "title", "Test Bowl")
	expectP7Shard7Field(t, picnicScraper, ctx, "description", "A test description")
	expectP7Shard7Field(t, picnicScraper, ctx, "language", "de")
	expectP7Shard7Field(t, picnicScraper, ctx, "total_time", 20)
	expectP7Shard7Field(t, picnicScraper, ctx, "prep_time", 10)
	expectP7Shard7Field(t, picnicScraper, ctx, "yields", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "ingredients", []string{
		"3 Stk. Pak Choi",
		"Ingwer",
		"0.5 EL Öl",
		"1.5 l Wasser",
	})
	expectP7Shard7Field(t, picnicScraper, ctx, "instructions", "Step one\nStep two")
}

func TestPicnicMissingPayload(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No recipe here</p></body></html>`)
	expectP7Shard7Field(t, picnicScraper, ctx, "title", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "description", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "ingredients", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "instructions", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "language", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "total_time", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "prep_time", nil)
	expectP7Shard7Field(t, picnicScraper, ctx, "yields", nil)
}

func TestPicnicNumberFormatting(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{json.Number("3"), "3"},
		{json.Number("3.0"), "3.0"},
		{json.Number("0.5"), "0.5"},
		{json.Number("1.5"), "1.5"},
		{json.Number("1e+20"), "1e+20"},
		{1.0 / 3.0, "0.3333333333333333"},
	}
	for _, tc := range cases {
		if got := picnicNumberString(tc.value); got != tc.want {
			t.Errorf("picnicNumberString(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}
