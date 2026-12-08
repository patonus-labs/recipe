package sites

import "testing"

func TestFineDiningLoversSiteNameUsesHomeLinkTitle(t *testing.T) {
	ctx := mixed1NewContext(t, `<a class="header-logo" href="/" rel="home" title="Fine Dining Lovers">Home</a>`)
	got := fineDiningLoversSiteName(ctx)
	if got != "Fine Dining Lovers" {
		t.Fatalf("site_name = %q, want Fine Dining Lovers", got)
	}
}

func TestFineDiningLoversSiteNameRequiresHomeRel(t *testing.T) {
	ctx := mixed1NewContext(t, `<a href="/" title="Other">Home</a>`)
	got := fineDiningLoversSiteName(ctx)
	if got != "" {
		t.Fatalf("site_name = %q, want empty", got)
	}
}
