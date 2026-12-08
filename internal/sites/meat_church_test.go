package sites

import "testing"

func TestMeatChurchFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:title" content="Baby Back Ribs"/>
	</head><body>
	<div class="article__content">
		<ul><li>Baby Back Ribs</li><li><span>Rub</span></li></ul>
		<div></div>
		<p>Ignored between lists</p>
		<ul><li>Sauce</li></ul>
		<p>Step one</p>
		<div></div>
		<p>Step two</p>
		<p></p>
	</div>
	</body></html>`)

	expectP6Shard1Field(t, meatChurchScraper, ctx, "author", "Meat Church")
	expectP6Shard1Field(t, meatChurchScraper, ctx, "site_name", "Meat Church")
	expectP6Shard1Field(t, meatChurchScraper, ctx, "title", "Baby Back Ribs")
	expectP6Shard1Field(t, meatChurchScraper, ctx, "total_time", nil)
	expectP6Shard1Field(t, meatChurchScraper, ctx, "yields", nil)
	expectP6Shard1Field(t, meatChurchScraper, ctx, "ingredients", []string{"Baby Back Ribs", "Rub", "Sauce"})
	expectP6Shard1Field(t, meatChurchScraper, ctx, "instructions", "Step one\nStep two")
}

func TestMeatChurchMissingArticle(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No recipe</p></body></html>`)
	expectP6Shard1Field(t, meatChurchScraper, ctx, "ingredients", []string{})
	expectP6Shard1Field(t, meatChurchScraper, ctx, "instructions", "")
}
