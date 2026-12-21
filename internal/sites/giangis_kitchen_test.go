package sites

import (
	"os"
	"testing"
)

func TestGiangisKitchenDescription(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="description" content="  A classic risotto.  ">
	</head><body></body></html>`)
	value, handled, err := giangisKitchenScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "A classic risotto." {
		t.Fatalf("description = %#v", value)
	}
}

func TestGiangisKitchenDescriptionFallsBackToOpenGraph(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:description" content="OpenGraph summary.">
	</head><body></body></html>`)
	value, handled, err := giangisKitchenScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "OpenGraph summary." {
		t.Fatalf("description = %#v", value)
	}
}

func TestGiangisKitchenDescriptionMissing(t *testing.T) {
	ctx := testContext(t, `<html><head></head><body></body></html>`)
	_, handled, err := giangisKitchenScraper.Fields["description"](ctx)
	if err != nil || handled {
		t.Fatalf("description: handled=%v err=%v, want handled=false", handled, err)
	}
}

func TestGiangisKitchenFixtureDescriptions(t *testing.T) {
	cases := []struct {
		fixture string
		want    string
	}{
		{
			fixture: "../../testdata/sites/giangiskitchen.com/gorgonzola-risotto.html",
			want:    "Gorgonzola risotto. The magical combination of the tender rice with the sweetness of the gorgonzola, leaves your palate wanting more.",
		},
		{
			fixture: "../../testdata/sites/giangiskitchen.com/tortiglioni-alla-carbonara.html",
			want:    "Tortiglioni alla carbonara is a very classic Italian dish. This is the staple in so many families in Italy. Variation of this class" + "is dish are abound.",
		},
	}
	for _, tc := range cases {
		html, err := os.ReadFile(tc.fixture)
		if err != nil {
			t.Fatal(err)
		}
		ctx := testContext(t, string(html))
		value, handled, err := giangisKitchenScraper.Fields["description"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", tc.fixture, handled, err)
		}
		if value != tc.want {
			t.Fatalf("%s: description = %#v, want %#v", tc.fixture, value, tc.want)
		}
	}
}
