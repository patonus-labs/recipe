package sites

import (
	"os"
	"reflect"
	"testing"
)

func TestTastingTableFixtureCategories(t *testing.T) {
	tests := []struct {
		path string
		want []string
	}{
		{
			path: "../../testdata/sites/tastingtable.com/herbes-de-provence.html",
			want: []string{"spice blend"},
		},
		{
			path: "../../testdata/sites/tastingtable.com/schmorkohl.html",
			want: []string{"dinner", "side dish"},
		},
	}
	for _, test := range tests {
		data, err := os.ReadFile(test.path)
		if err != nil {
			t.Fatal(err)
		}
		ctx := testContext(t, string(data))
		value, handled, err := tastingTableScraper.Fields["category"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", test.path, handled, err)
		}
		if !reflect.DeepEqual(value, test.want) {
			t.Fatalf("%s category = %#v, want %#v", test.path, value, test.want)
		}
	}
}
