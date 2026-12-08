package sites

import (
	"reflect"
	"testing"
)

func TestDrTitleAuthorAndIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
<span class="dre-title-text">Millionaires’ Shortbread</span>
<div class="dre-byline__contribution-details"><span itemProp="name">Brdr. Price</span></div>
<div class="dre-list dre-variables"><ul class="dre-list__list">
<li class="dre-list-item"><span class="dre-list-item__content"><p>130 g mel</p></span></li>
<li class="dre-list-item"><span class="dre-list-item__content"><p>50 g farin</p></span></li>
</ul><ul class="dre-list__list">
<li class="dre-list-item"><span class="dre-list-item__content"><p>ignored second list</p></span></li>
</ul></div>
</body></html>`)

	if got := shard4Field(t, drScraper, "title", ctx); got != "Millionaires’ Shortbread" {
		t.Fatalf("title = %#v", got)
	}
	if got := shard4Field(t, drScraper, "author", ctx); got != "Brdr. Price" {
		t.Fatalf("author = %#v", got)
	}
	ingredients := shard4Field(t, drScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, []string{"130 g mel", "50 g farin"}) {
		t.Fatalf("ingredients = %#v", ingredients)
	}
}

func TestDrInstructionsUsesSectionAfterHeading(t *testing.T) {
	ctx := testContext(t, `<html><body>
<section>
  <div class="dre-article-body-emphasized-list-sub-heading__title">Fremgangsmåde</div>
  <div class="dre-speech"><p class="dre-article-body-paragraph">First step.</p></div>
  <div class="dre-speech"><p class="dre-article-body-paragraph">Second step.</p></div>
</section>
<section><div class="dre-speech"><p class="dre-article-body-paragraph">Other section.</p></div></section>
</body></html>`)

	got := shard4Field(t, drScraper, "instructions", ctx)
	if got != "First step.\nSecond step." {
		t.Fatalf("instructions = %#v", got)
	}
}
