//nolint:misspell // Spanish fixture vocabulary
package sites

import (
	"reflect"
	"testing"
)

func TestBlogosferaThermomixFormatOne(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<link rel="canonical" href='\"https://example.test/receta\"'/>
	<meta property="og:site_name" content='\"Thermomix Ejemplo\"'/>
	</head><body>
	<nav aria-label="breadcrumb">
		<a href="/">Home</a><a href="/site">Site</a><a href="/claudia">claudia torrent</a><a href="/cat">cat</a>
	</nav>
	<h1>PAN DE PRUEBA</h1>
	<main>
		<p><a href="/receta"><img src="/images/recipeImgFallback.png"/></a></p>
		<p><img data-src="https://example.test/foto.jpg"/></p>
		<p><strong>Ingredientes</strong></p>
		<ul><li>350 g de agua</li><li>500 g de harina</li></ul>
		<p><strong>Preparación</strong></p>
		<ol><li>Paso uno.<br/>Sigue.</li><li>Paso dos.</li></ol>
		<p>Ración para:</p>
		<p>4 personas</p>
	</main>
	</body></html>`)

	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "author", "Claudia Torrent")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "canonical_url", "https://example.test/receta")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "site_name", "Thermomix Ejemplo")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "title", "PAN DE PRUEBA")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "image", "https://example.test/foto.jpg")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "language", "es")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "yields", "4 personas")
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "ingredients", []string{"350 g de agua", "500 g de harina"})
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "instructions", "Paso uno. Sigue.\nPaso dos.")
}

func TestBlogosferaThermomixParagraphFormats(t *testing.T) {
	ctx := testContext(t, `<html><body><main>
		<p>Introducción</p>
		<p>Ingredientes:</p>
		<p>350 g de agua<br/>500 g de harina<br/><br/>Accesorios: film</p>
		<p>Preparación:</p>
		<p>1. Uno.<br/><br/>2. Dos.</p>
		<p><img src="https://example.test/paso.jpg"/><br/><br/>3. Tres.</p>
		<p>Nota final</p>
	</main></body></html>`)

	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "ingredients", []string{"350 g de agua", "500 g de harina", "Accesorios: film"})
	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "instructions", "1. Uno.\n2. Dos.\n3. Tres.\nNota final")
}

func TestBlogosferaThermomixTagsStopIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body><main>
		<p>Ingredientes</p>
		<p>1 taza de harina</p>
		<p><strong>Preparación</strong></p>
		<p>No es un ingrediente</p>
	</main></body></html>`)

	expectP6Shard1Field(t, blogosferaThermomixScraper, ctx, "ingredients", []string{"1 taza de harina"})
}

func TestBlogosferaThermomixPythonTitle(t *testing.T) {
	cases := map[string]string{
		"claudia torrent": "Claudia Torrent",
		"Mª LUISA":        "Mª Luisa",
		"o'neill":         "O'Neill",
	}
	for input, want := range cases {
		if got := blogosferaThermomixPythonTitle(input); got != want {
			t.Errorf("pythonTitle(%q) = %q, want %q", input, got, want)
		}
	}
}

func expectP6Shard1Field(t *testing.T, scraper *Scraper, ctx *Context, name string, want any) {
	t.Helper()
	field, ok := scraper.Fields[name]
	if !ok {
		t.Fatalf("missing field %q", name)
	}
	got, handled, err := field(ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", name, handled, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}
