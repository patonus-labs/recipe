package sites

import "testing"

func TestAldiLabeledValues(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="author" content="ALDI AU"/>
	</head><body>
	<h1>Overloaded Cheese Toastie Recipe</h1>
	<a class="tab-nav--link dropdown--list--link m-active">Breakfast Recipes <span>selected</span></a>
	<div>
		<figure class="csc-textpic-image csc-textpic-last">
			<img src="https://www.aldi.com.au/image.jpg"/>
		</figure>
	</div>
	<p><b><span>Prep Time:</span></b><br> 99 minutes</p>
	<p><b>Prep Time:</b><br> 5 minutes</p>
	<p><b>Cook Time:</b><br> 5<b> </b>minutes</p>
	<p><b>Makes:</b><br> 1</p>
	<h2>Ingredients</h2>
	<p>Not a list</p>
	<ul><li> 1 tbsp pesto </li><li> 2 slices bread </li></ul>
	<ol><li> Step one </li><li> Step two </li></ol>
	</body></html>`)

	expectP7Shard7Field(t, aldiScraper, ctx, "author", "ALDI AU")
	expectP7Shard7Field(t, aldiScraper, ctx, "title", "Overloaded Cheese Toastie Recipe")
	expectP7Shard7Field(t, aldiScraper, ctx, "category", "Breakfast")
	expectP7Shard7Field(t, aldiScraper, ctx, "prep_time", 5)
	expectP7Shard7Field(t, aldiScraper, ctx, "cook_time", 5)
	expectP7Shard7Field(t, aldiScraper, ctx, "total_time", 10)
	expectP7Shard7Field(t, aldiScraper, ctx, "yields", "1 serving")
	expectP7Shard7Field(t, aldiScraper, ctx, "image", "https://www.aldi.com.au/image.jpg")
	expectP7Shard7Field(t, aldiScraper, ctx, "ingredients", []string{"1 tbsp pesto", "2 slices bread"})
	expectP7Shard7Field(t, aldiScraper, ctx, "instructions", "Step one\nStep two")
	expectP7Shard7Field(t, aldiScraper, ctx, "site_name", "Aldi")
}

func TestAldiMissingLabels(t *testing.T) {
	ctx := testContext(t, `<html><body><h1>Soup</h1></body></html>`)
	expectP7Shard7Field(t, aldiScraper, ctx, "prep_time", nil)
	expectP7Shard7Field(t, aldiScraper, ctx, "cook_time", nil)
	expectP7Shard7Field(t, aldiScraper, ctx, "total_time", 0)
	expectP7Shard7Field(t, aldiScraper, ctx, "yields", "0 servings")
	expectP7Shard7Field(t, aldiScraper, ctx, "category", nil)
	expectP7Shard7Field(t, aldiScraper, ctx, "image", nil)
}
