package snapshot

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/compare"
	"github.com/patonus-labs/recipe/eval/internal/config"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestCheckPreservesPassingFixturesAndPortedSites(t *testing.T) {
	previous := Snapshot{
		PortedSites:     []string{"example.com"},
		PassingFixtures: []string{"example.com/one"},
	}
	current := Snapshot{
		PortedSites:     []string{"example.com"},
		PassingFixtures: []string{"example.com/one"},
	}
	if problems := Check(previous, current); len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	current.PassingFixtures = nil
	current.PortedSites = nil
	problems := Check(previous, current)
	if len(problems) != 2 {
		t.Fatalf("problems = %v, want fixture and site regressions", problems)
	}
}

func TestBuildOnlyGatesPortedSites(t *testing.T) {
	manifest := &model.SiteManifest{Sites: []model.Site{
		{Hosts: []string{"ported.example"}, Status: "ported"},
		{Hosts: []string{"new.example"}, Status: "not_started"},
	}}
	baseline := &model.CaptureManifest{}
	baseline.Upstream.Commit = "abc"
	cases := []model.BaselineCase{
		{CaseID: "ported.example/one", Host: "ported.example"},
		{CaseID: "new.example/one", Host: "new.example"},
	}
	thresholds := &config.Thresholds{Fields: map[string]config.FieldGate{}}
	results := []compare.CaseResult{
		{CaseID: "ported.example/one", Host: "ported.example"},
		{CaseID: "new.example/one", Host: "new.example", Error: "not yet"},
	}
	got := Build("1", manifest, baseline, cases, results, thresholds)
	if len(got.PortedSites) != 1 || got.PortedSites[0] != "ported.example" {
		t.Fatalf("ported sites = %v", got.PortedSites)
	}
	if len(got.PassingFixtures) != 1 || got.PassingFixtures[0] != "ported.example/one" {
		t.Fatalf("passing fixtures = %v", got.PassingFixtures)
	}
	if got.Critical != 0 {
		t.Fatalf("critical = %d", got.Critical)
	}
}

func TestCheckCoverageRegression(t *testing.T) {
	previous := Snapshot{Coverage: map[string]float64{"root": 90, "eval": 40}}
	current := Snapshot{Coverage: map[string]float64{"root": 89, "eval": 40}}
	problems := Check(previous, current)
	if len(problems) != 1 {
		t.Fatalf("problems = %v, want one coverage regression", problems)
	}
}
