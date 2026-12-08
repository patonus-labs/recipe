package sites

import "testing"

func TestSharkNinjaFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="description" content="Tasty."/>
	</head><body>
	<div class="recipe-author__section"><span class="recipe-author__name"> By Ninja Test Kitchen</span></div>
	<div class="recipe-table">
		<div class="recipe-table-cell">
			<div class="recipe-table-label">Total Time</div>
			<div class="recipe-table-value">1h 5m</div>
		</div>
		<div class="recipe-table-cell">
			<div class="recipe-table-label" data-attr-icon="recipeServings"></div>
			<div class="recipe-table-value">6</div>
		</div>
	</div>
	<div class="recipe-pdp-ingredients__ingredients-body">
		<div data-method-type="visible"><ul><li><strong>3 cups</strong> water</li></ul></div>
		<div data-method-type="hidden" class="d-none"><ul><li>hidden</li></ul></div>
	</div>
	<div class="recipe-pdp-instructions__steps">
		<div data-method-type="visible">
			<p><strong>Step 1</strong><br/>Do it.</p>
			<p><strong>Step 2</strong><br/>Finish.</p>
			<p>Not a step.</p>
		</div>
		<div data-method-type="hidden" class="d-none"><p><strong>Step 1</strong><br/>Hidden.</p></div>
	</div>
	<section class="recipe-pdp-ingredients__utensils"><ul><li>Bowl</li><li> Whisk </li></ul></section>
	</body></html>`)

	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "author", "Ninja Test Kitchen")
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "description", "Tasty.")
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "equipment", []string{"Bowl", "Whisk"})
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "ingredients", []string{"3 cupswater"})
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "instructions", "Do it.\nFinish.")
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "total_time", 65)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "yields", "6 servings")
}

func TestSharkNinjaMissingContainers(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "author", nil)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "equipment", nil)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "ingredients", nil)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "instructions", "")
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "total_time", nil)
	expectP6Shard1Field(t, sharkNinjaScraper, ctx, "yields", nil)
}
