package sites

import (
	"reflect"
	"testing"
)

func TestReishungerFilterIngredientsSplitsEquipment(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h2 id="zutaten">Zutaten</h2>
		<div class="portions">Portionen</div>
		<div class="container">
			<div><div><div> 200   g
			rice </div></div></div>
			<div>Hilfreich für die Zubereitung</div>
			<div><div><div>Wok</div></div></div>
		</div>
	</body></html>`)
	ingredients, equipment := reishungerFilterIngredients(ctx)
	if want := []string{"200 g rice"}; !reflect.DeepEqual(ingredients, want) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, want)
	}
	if want := []string{"Wok"}; !reflect.DeepEqual(equipment, want) {
		t.Fatalf("equipment = %#v, want %#v", equipment, want)
	}
}

func TestReishungerInstructionsChoosesFirstMethodAndSplitsBreaks(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h2 id="zubereitung">Zubereitung</h2>
		<div>
			<div id="schritt">Schritt 01</div>
			<div>
				<p><span>Ausgewählte Sorte:</span></p>
				<section>
					<div id="kochtopf">
						<p>Zubereitung im
Kochtopf:</p>
						<ul><li>Reis waschen.</li><li>Kochen.</li></ul>
					</div>
					<div id="reiskocher"><p>Andere</p><ul><li>Skip.</li></ul></div>
				</section>
			</div>
			<div class="leading-normal">Schritt 02</div>
			<div>Erster Schritt.<br>Zweiter Schritt.</div>
			<div><p><span>Ausgewählte Sorte:</span></p><section><div id="other"><p>Skip</p></div></section></div>
		</div>
	</body></html>`)
	got := reishungerInstructions(ctx)
	want := "Zubereitung im Kochtopf:\nReis waschen.\nKochen.\nErster Schritt.\nZweiter Schritt."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
