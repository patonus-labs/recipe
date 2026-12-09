package recipe

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/sites"
)

const (
	maxFuzzHTML = 512 << 10
	maxFuzzURL  = 4 << 10
)

// fuzzScrapeSeeds mixes the input shapes the library is expected to accept:
// JSON-LD, microdata, OpenGraph-only pages, malformed HTML, invalid UTF-8, and
// URLs that exercise host routing and canonicalization.
var fuzzScrapeSeeds = []struct {
	html      []byte
	sourceURL string
	flags     uint8
}{
	{nil, "", 0},
	{[]byte("<html></html>"), "", 0},
	{[]byte(simpleSchemaHTML), "", 0},
	{[]byte(fuzzGraphHTML), "", 0},
	{[]byte(fuzzMicrodataHTML), "", 0},
	{[]byte(fuzzOpenGraphHTML), "", 2}, // WithSimpleOpenGraph
	{[]byte(fuzzWPRMHTML), "", 0},
	{[]byte(fuzzMalformedHTML), "", 0},
	{[]byte(fuzzTruncatedHTML), "", 0},
	{[]byte(strings.Repeat("<style>", 60000)), "", 0}, // unclosed raw-text flood
	{[]byte{0xff, 0xfe, '<', 'h', 't', 'm', 'l', '>'}, "", 0},
	{[]byte(fuzzCanonicalHTML), "https://example.com/recipe", 0},
	{[]byte(simpleSchemaHTML), "https://allrecipes.com/recipe", 1}, // supported-only routing
	{[]byte(simpleSchemaHTML), "", 4},                              // WithRequireComplete
	{[]byte(simpleSchemaHTML), "", 8},                              // WithBestImage(false)
	{[]byte(fuzzOpenGraphHTML), "", 15},                            // all option bits
	{[]byte(simpleSchemaHTML), "://bad", 0},
}

const fuzzGraphHTML = `<html lang="en"><head><script type="application/ld+json">{
  "@context": "https://schema.org",
  "@graph": [
    {"@type": "WebSite", "name": "Example Kitchen"},
    {"@type": "Person", "@id": "#author", "name": "A. Cook"},
    {"@type": "Recipe", "@id": "#recipe", "name": "Graph Recipe",
     "author": {"@id": "#author"},
     "recipeIngredient": ["1 cup flour", {"@type": "PropertyValue", "value": 2, "name": "eggs"}],
     "recipeInstructions": [
       {"@type": "HowToSection", "name": "Bake",
        "itemListElement": [{"@type": "HowToStep", "text": "Mix."}]}
     ],
     "aggregateRating": {"@type": "AggregateRating", "ratingValue": "4.5", "ratingCount": "10"},
     "nutrition": {"@type": "NutritionInformation", "calories": "100 kcal"},
     "image": [{"@type": "ImageObject", "url": "https://example.com/a.jpg", "width": 1200, "height": 800}],
     "suitableForDiet": "https://schema.org/VegetarianDiet",
     "keywords": "easy, dinner",
     "recipeYield": ["4 servings", "4 people"],
     "totalTime": "PT1H"}
  ]
}</script></head></html>`

const fuzzMicrodataHTML = `<html><body>
<div itemscope itemtype="https://schema.org/Recipe">
  <h1 itemprop="name">Microdata Recipe</h1>
  <meta itemprop="description" content="Fresh &amp; simple">
  <div itemprop="author" itemscope itemtype="https://schema.org/Person"><span itemprop="name">M. Data</span></div>
  <meta itemprop="recipeYield" content="6 servings">
  <meta itemprop="totalTime" content="PT25M">
  <ul>
    <li itemprop="recipeIngredient">2 cups flour</li>
    <li itemprop="recipeIngredient"><span itemprop="name">salt</span></li>
  </ul>
  <div itemprop="recipeInstructions"><ol>
    <li itemprop="itemListElement" itemscope itemtype="https://schema.org/HowToStep"><span itemprop="text">Knead.</span></li>
    <li itemprop="itemListElement" itemscope itemtype="https://schema.org/HowToStep"><span itemprop="text">Bake.</span></li>
  </ol></div>
  <div itemprop="nutrition" itemscope itemtype="https://schema.org/NutritionInformation"><span itemprop="calories">200</span></div>
</div>
</body></html>`

const fuzzOpenGraphHTML = `<html><head>
<meta property="og:title" content="OG Recipe">
<meta property="og:description" content="OG description">
<meta property="og:site_name" content="OG Kitchen">
<meta property="og:image" content="https://example.com/og.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="900">
<meta name="twitter:image" content="https://example.com/twitter.jpg">
</head></html>`

const fuzzWPRMHTML = `<html><body>
<div class="wprm-recipe-ingredients">
  <div class="wprm-recipe-ingredient-group"><h4>For the dough</h4><ul>
    <li class="wprm-recipe-ingredient">2 cups flour</li>
    <li class="wprm-recipe-ingredient">1 egg</li>
  </ul></div>
</div>
<div class="wprm-recipe-notes"><p>Rest the dough.</p></div>
<div class="wprm-recipe-equipment-name">Mixer</div>
<div class="wprm-recipe-total-time">PT30M</div>
</body></html>`

const fuzzMalformedHTML = `<!doctype html><html><head><style>.a{content:"</style>"}</style><!-- unterminated
<script>var x = "<!--";</script><body><p><div><table><tr><td>Recipe?`

const fuzzTruncatedHTML = `<html><body><div class="wprm-recipe-ingredients"><ul><li>1 cup`

const fuzzCanonicalHTML = `<html lang="de"><head><link rel="canonical" href="/de/rezept">
<meta property="og:image" content="/img.jpg"></head><body>
<script type="application/ld+json">{"@type":"Recipe","name":"Kuchen","recipeIngredient":"1 Ei","recipeInstructions":"Backen"}</script>
</body></html>`

// FuzzScrape exercises the public extraction pipeline with malformed and
// hostile HTML. The target checks error classification, recipe invariants, and
// determinism rather than exact extracted values; exact values are covered by
// fixture and unit tests.
func FuzzScrape(f *testing.F) {
	for _, seed := range fuzzScrapeSeeds {
		f.Add(seed.html, seed.sourceURL, seed.flags)
	}

	f.Fuzz(func(t *testing.T, html []byte, sourceURL string, flags uint8) {
		if len(html) > maxFuzzHTML || len(sourceURL) > maxFuzzURL {
			return
		}

		options := fuzzScrapeOptions(flags)
		got, err := Scrape(html, sourceURL, options...)
		checkScrapeResult(t, got, err, sourceURL)

		again, againErr := Scrape(html, sourceURL, options...)
		if !reflect.DeepEqual(got, again) {
			t.Fatalf("Scrape is not deterministic\nfirst:  %#v\nsecond: %#v", got, again)
		}
		if !sameFuzzError(err, againErr) {
			t.Fatalf("Scrape error is not deterministic\nfirst:  %v\nsecond: %v", err, againErr)
		}
	})
}

func fuzzScrapeOptions(flags uint8) []Option {
	options := []Option{
		WithSupportedOnly(flags&1 != 0),
		WithBestImage(flags&8 == 0),
	}
	if flags&2 != 0 {
		options = append(options, WithSimpleOpenGraph())
	}
	if flags&4 != 0 {
		options = append(options, WithRequireComplete())
	}
	return options
}

func sameFuzzError(first, second error) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	return first.Error() == second.Error()
}

// FuzzScrapeSite routes arbitrary HTML through every registered site scraper.
// The host is selected by index so the fuzzer can explore all 600+ site field
// implementations without having to guess exact hostnames.
func FuzzScrapeSite(f *testing.F) {
	hosts := fuzzRegistryHosts()
	if len(hosts) == 0 {
		f.Skip("site registry is empty")
	}

	htmlSeeds := [][]byte{
		[]byte(simpleSchemaHTML),
		[]byte(fuzzMicrodataHTML),
		[]byte(fuzzOpenGraphHTML),
		[]byte(fuzzWPRMHTML),
		[]byte(fuzzMalformedHTML),
	}
	for i, html := range htmlSeeds {
		f.Add(html, i%len(hosts))
	}

	for _, host := range []string{
		"allrecipes.com",
		"bbcgoodfood.com",
		"chefkoch.de",
		"einfachkochen.de",
		"madame.lefigaro.fr",
		"pauladeen.com",
		"seriouseats.com",
		"zeit.de",
	} {
		if index := slices.Index(hosts, host); index >= 0 {
			f.Add([]byte(simpleSchemaHTML), index)
			f.Add([]byte(fuzzWPRMHTML), index)
		}
	}

	f.Fuzz(func(t *testing.T, html []byte, hostIndex int) {
		if len(html) > maxFuzzHTML {
			return
		}

		// Normalize negative indices without relying on division semantics.
		index := ((hostIndex % len(hosts)) + len(hosts)) % len(hosts)
		host := hosts[index]
		sourceURL := "https://" + host + "/fuzz-recipe"

		got, err := Scrape(html, sourceURL, WithSupportedOnly(true))
		checkScrapeResult(t, got, err, sourceURL)
	})
}

func fuzzRegistryHosts() []string {
	hosts := make([]string, 0, len(sites.Registry))
	for host := range sites.Registry {
		hosts = append(hosts, host)
	}
	slices.Sort(hosts)
	return hosts
}

// checkScrapeResult asserts the contract that must hold for every input:
// non-incomplete errors never return a partial recipe, incomplete errors always
// do, Missing is sorted and deduplicated, and SourceURL is preserved.
func checkScrapeResult(t *testing.T, got *Recipe, err error, sourceURL string) {
	t.Helper()

	if err != nil {
		if !isKnownScrapeError(err) {
			t.Fatalf("unexpected error category: %v", err)
		}
		if errors.Is(err, ErrIncomplete) {
			if got == nil {
				t.Fatal("ErrIncomplete returned a nil recipe")
			}
			checkMissingFields(t, got.Missing)
		} else if got != nil {
			t.Fatalf("non-incomplete error returned a recipe: %v", err)
		}
		return
	}

	if got == nil {
		t.Fatal("nil recipe with nil error")
	}
	if got.SourceURL != sourceURL {
		t.Fatalf("SourceURL = %q, want %q", got.SourceURL, sourceURL)
	}
	if sourceURL != "" && got.Host == "" {
		t.Fatalf("Host is empty for non-empty source URL %q", sourceURL)
	}
	checkMissingFields(t, got.Missing)
}

func isKnownScrapeError(err error) bool {
	return errors.Is(err, ErrInvalidURL) ||
		errors.Is(err, ErrUnsupportedSite) ||
		errors.Is(err, ErrNotFound) ||
		errors.Is(err, ErrIncomplete)
}

// fuzzFieldRank is the public Missing ordering, written out independently of
// sortedMissing so the fuzz target can detect an ordering regression.
var fuzzFieldRank = map[Field]int{
	FieldTitle:            1,
	FieldDescription:      2,
	FieldAuthor:           3,
	FieldSiteName:         4,
	FieldLanguage:         5,
	FieldCanonicalURL:     6,
	FieldImage:            7,
	FieldIngredients:      8,
	FieldInstructions:     9,
	FieldCategories:       10,
	FieldCuisine:          11,
	FieldYields:           12,
	FieldPrepTime:         13,
	FieldCookTime:         14,
	FieldTotalTime:        15,
	FieldRatings:          16,
	FieldRatingsCount:     17,
	FieldNutrients:        18,
	FieldEquipment:        19,
	FieldKeywords:         20,
	FieldDiets:            21,
	FieldCookingMethod:    22,
	FieldNotes:            23,
	FieldIngredientGroups: 24,
}

func checkMissingFields(t *testing.T, missing []Field) {
	t.Helper()

	previous := 0
	for _, field := range missing {
		rank, ok := fuzzFieldRank[field]
		if !ok {
			t.Fatalf("Missing contains unknown field %q", field)
		}
		if rank == previous {
			t.Fatalf("Missing contains duplicate field %q", field)
		}
		if rank < previous {
			t.Fatalf("Missing is not sorted: %v", missing)
		}
		previous = rank
		if field == FieldNotes {
			t.Fatalf("Missing contains %q, but notes are always resolved", FieldNotes)
		}
	}
}
