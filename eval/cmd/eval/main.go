// Command eval runs the pinned recipe eval harness and correctness gates.

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/patonus-labs/recipe/eval/internal/baseline"
	"github.com/patonus-labs/recipe/eval/internal/compare"
	"github.com/patonus-labs/recipe/eval/internal/config"
	"github.com/patonus-labs/recipe/eval/internal/corpus"
	"github.com/patonus-labs/recipe/eval/internal/manifest"
	"github.com/patonus-labs/recipe/eval/internal/model"
	"github.com/patonus-labs/recipe/eval/internal/portcard"
	"github.com/patonus-labs/recipe/eval/internal/report"
	"github.com/patonus-labs/recipe/eval/internal/snapshot"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch os.Args[1] {
	case "capture-baseline":
		err = cmdCapture(ctx, os.Args[2:])
	case "lock-fixtures":
		err = cmdLockFixtures(os.Args[2:])
	case "report":
		err = cmdReport(os.Args[2:])
	case "snapshot":
		err = cmdSnapshot(ctx, os.Args[2:])
	case "run":
		err = cmdRun(ctx, os.Args[2:], false)
	case "gate":
		err = cmdRun(ctx, os.Args[2:], true)
	case "diff":
		err = cmdDiff(os.Args[2:])
	case "portcard":
		err = cmdPortcard(os.Args[2:])
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "manifest":
		err = cmdManifest(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "recipe-eval:", err)
		os.Exit(1) //nolint:gocritic // the CLI exits immediately; signal stop is process teardown.
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: recipe-eval <command> [flags]

commands:
  capture-baseline   capture the pinned Python baseline
  validate           validate locks, manifest, bugs, and baseline
  report             write reports from a captured baseline
  snapshot           record the current phase results for regression checks
  run                compare a candidate or report the baseline
  gate               fail unless ported sites match the baseline
  diff               print one baseline case
  portcard           print an implementation brief for a site class
  manifest init      generate a site manifest from a baseline

The command is named recipe-eval because "eval" is a shell builtin.`)
}

func cmdLockFixtures(args []string) error {
	fs := flag.NewFlagSet("lock-fixtures", flag.ContinueOnError)
	lockPath := fs.String("lock", "baseline/upstream.lock", "upstream lock path")
	corpusDir := fs.String("corpus", "datasets/recipe-scrapers-15.14.0", "upstream checkout")
	out := fs.String("out", "baseline/fixtures.lock", "fixture lock output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	lock, err := baseline.LockFixtures(*lockPath, *corpusDir, *out)
	if err != nil {
		return err
	}
	fmt.Printf("locked %d files (%s)\n", len(lock.Files), lock.Combined)
	return nil
}

func cmdCapture(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("capture-baseline", flag.ContinueOnError)
	evalRoot := fs.String("eval-root", ".", "eval module root")
	lockPath := fs.String("lock", "baseline/upstream.lock", "upstream lock path")
	corpusDir := fs.String("corpus", "datasets/recipe-scrapers-15.14.0", "upstream checkout")
	outDir := fs.String("out", "datasets/baseline-15.14.0", "baseline output directory")
	fixturesLock := fs.String("fixtures-lock", "baseline/fixtures.lock", "fixture lock path")
	python := fs.String("python", ".venv/bin/python", "Python interpreter")
	script := fs.String("script", "baseline/capture.py", "capture script")
	limit := fs.Int("limit", 0, "limit cases for a smoke run")
	progress := fs.Int("progress-every", 100, "progress interval")
	verify := fs.Bool("verify-fixtures", false, "verify the existing fixture lock")
	timeout := fs.Duration("timeout", time.Hour, "capture timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	if *limit > 0 && *fixturesLock == "baseline/fixtures.lock" {
		*fixturesLock = filepath.Join(*outDir, "fixtures.lock")
	}
	if *limit == 0 {
		if _, err := os.Stat(filepath.Join(*evalRoot, *fixturesLock)); err == nil {
			*verify = true
		}
	}
	m, err := baseline.Capture(ctx, baseline.CaptureOptions{
		EvalRoot:       *evalRoot,
		LockPath:       *lockPath,
		CorpusDir:      *corpusDir,
		OutDir:         *outDir,
		FixturesLock:   *fixturesLock,
		Python:         *python,
		Script:         *script,
		Limit:          *limit,
		ProgressEvery:  *progress,
		VerifyFixtures: *verify,
	})
	if err != nil {
		return err
	}
	fmt.Printf("captured %d cases in %.1fs\n", m.Cases, m.DurationSeconds)
	fmt.Printf("baseline: %s\n", filepath.Join(*outDir, "baseline.jsonl"))
	fmt.Printf("sha256: %s\n", m.BaselineSHA256)
	return nil
}

func cmdReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	dir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	out := fs.String("out", "reports/baseline", "report output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var m model.CaptureManifest
	if err := corpus.ReadJSON(filepath.Join(*dir, "manifest.json"), &m); err != nil {
		return fmt.Errorf("read baseline manifest: %w", err)
	}
	cases, err := baseline.Load(filepath.Join(*dir, "baseline.jsonl"))
	if err != nil {
		return err
	}
	return writeBaselineReport(cases, &m, *out)
}

func writeBaselineReport(cases []model.BaselineCase, m *model.CaptureManifest, out string) error {
	summary := baseline.Summarize(cases, 100)
	if err := baseline.WriteSummary(filepath.Join(out, "summary.json"), summary); err != nil {
		return err
	}
	md := report.BaselineMarkdown(summary, m)
	if err := report.WriteMarkdown(filepath.Join(out, "report.md"), md); err != nil {
		return err
	}
	if err := report.WriteHTML(filepath.Join(out, "report.html"), "Python baseline report", md); err != nil {
		return err
	}
	printBaselineSummary(summary)
	fmt.Printf("report: %s\n", filepath.Join(out, "report.md"))
	return nil
}

func printBaselineSummary(s baseline.Summary) {
	fmt.Printf("cases=%d sites=%d schema=%d/%d opengraph=%d/%d top_errors=%d\n",
		s.Cases, s.Sites, s.SchemaPresent, s.Cases, s.OpenGraphPresent, s.Cases, s.TopLevelErrors)
	for _, f := range s.FieldStats {
		if f.ExpectedMismatch > 0 || f.Errors > 0 {
			fmt.Printf("  %-22s present=%4d missing=%4d errors=%4d expected_mismatch=%d\n",
				f.Field, f.Present, f.Missing, f.Errors, f.ExpectedMismatch)
		}
	}
}

func cmdSnapshot(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	dir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	out := fs.String("out", "snapshots/phase.json", "snapshot output")
	phase := fs.String("phase", "", "phase name")
	candidate := fs.String("candidate-command", "", "candidate JSONL command")
	mode := fs.String("mode", "correctness", "parity or correctness")
	manifestPath := fs.String("manifest", "manifest/sites.json", "site manifest")
	thresholdPath := fs.String("thresholds", "configs/thresholds.yaml", "thresholds")
	bugsDir := fs.String("bugs", "bugs", "bug registry directory")
	coveragePath := fs.String("coverage", "", "coverage JSON map")
	timeout := fs.Duration("timeout", 30*time.Minute, "snapshot timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	if *candidate == "" {
		return fmt.Errorf("snapshot requires --candidate-command")
	}
	var baselineManifest model.CaptureManifest
	if err := corpus.ReadJSON(filepath.Join(*dir, "manifest.json"), &baselineManifest); err != nil {
		return fmt.Errorf("read baseline manifest: %w", err)
	}
	cases, err := baseline.Load(filepath.Join(*dir, "baseline.jsonl"))
	if err != nil {
		return err
	}
	thresholds, err := config.LoadThresholds(*thresholdPath)
	if err != nil {
		return err
	}
	modeThreshold, ok := thresholds.Modes[*mode]
	if !ok {
		return fmt.Errorf("unknown mode %q", *mode)
	}
	if err = applyCorrectnessFixesForMode(*mode, *bugsDir, cases); err != nil {
		return err
	}
	results, err := executeComparison(ctx, cases, *candidate, modeThreshold)
	if err != nil {
		return err
	}
	siteManifest, err := manifest.Load(*manifestPath)
	if err != nil {
		return err
	}
	snap := snapshot.Build(*phase, siteManifest, &baselineManifest, cases, results, thresholds)
	if *coveragePath != "" {
		var coverage map[string]float64
		if err := corpus.ReadJSON(*coveragePath, &coverage); err != nil {
			return fmt.Errorf("read coverage: %w", err)
		}
		snap.Coverage = coverage
	}
	if err := snapshot.Write(*out, snap); err != nil {
		return err
	}
	fmt.Printf("snapshot %s: ported_sites=%d passing_fixtures=%d critical=%d major=%d minor=%d\n",
		snap.Phase, len(snap.PortedSites), len(snap.PassingFixtures), snap.Critical, snap.Major, snap.Minor)
	return nil
}

func cmdRun(ctx context.Context, args []string, gate bool) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	dir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	out := fs.String("out", "reports/parity", "report output directory")
	candidate := fs.String("candidate-command", "", "candidate JSONL command; omit for baseline-only")
	site := fs.String("site", "", "only this host")
	status := fs.String("status", "all", "all, ported, verified, not_started, in_progress")
	mode := fs.String("mode", "correctness", "parity or correctness")
	limit := fs.Int("limit", 0, "limit cases")
	manifestPath := fs.String("manifest", "manifest/sites.json", "site manifest")
	thresholdPath := fs.String("thresholds", "configs/thresholds.yaml", "thresholds")
	bugsDir := fs.String("bugs", "bugs", "bug registry directory")
	since := fs.String("since", "", "previous phase snapshot")
	coveragePath := fs.String("coverage", "", "coverage JSON map for regression checks")
	timeout := fs.Duration("timeout", 30*time.Minute, "run/gate timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	var m model.CaptureManifest
	if err := corpus.ReadJSON(filepath.Join(*dir, "manifest.json"), &m); err != nil {
		return fmt.Errorf("read baseline manifest: %w", err)
	}
	if err := verifyCaptureFiles(*dir, &m); err != nil {
		return err
	}
	cases, err := baseline.Load(filepath.Join(*dir, "baseline.jsonl"))
	if err != nil {
		return err
	}
	cases, err = filterCases(cases, *site, *status, *manifestPath)
	if err != nil {
		return err
	}
	if *limit > 0 && *limit < len(cases) {
		cases = cases[:*limit]
	}
	if len(cases) == 0 {
		return fmt.Errorf("no cases matched the filters")
	}
	if *since != "" && (*limit > 0 || *site != "" || (*status != "all" && *status != "ported")) {
		return fmt.Errorf("--since requires the full case set; do not combine it with --limit, --site, or a narrow --status")
	}
	if *candidate == "" {
		if gate {
			return fmt.Errorf("gate requires --candidate-command")
		}
		fmt.Println("no candidate command supplied; writing Python baseline report")
		return writeBaselineReport(cases, &m, *out)
	}
	thresholds, err := config.LoadThresholds(*thresholdPath)
	if err != nil {
		return err
	}
	modeThreshold, ok := thresholds.Modes[*mode]
	if !ok {
		return fmt.Errorf("unknown mode %q", *mode)
	}
	if err = applyCorrectnessFixesForMode(*mode, *bugsDir, cases); err != nil {
		return err
	}
	started := time.Now()
	results, err := executeComparison(ctx, cases, *candidate, modeThreshold)
	if err != nil {
		return err
	}
	summary := compare.Summarize(results)
	if err := writeCompareReport(results, summary, *out, *mode, m, time.Since(started)); err != nil {
		return err
	}
	fmt.Printf("cases=%d passed=%d failed=%d critical=%d major=%d minor=%d\n",
		summary.Cases, summary.Passed, summary.Failed, summary.Critical, summary.Major, summary.Minor)
	if gate {
		failed := gateFailures(results, thresholds)
		if failed > 0 {
			return fmt.Errorf("%d cases failed the gate", failed)
		}
	}
	if *since != "" {
		previous, err := snapshot.Load(*since)
		if err != nil {
			return fmt.Errorf("read previous snapshot: %w", err)
		}
		siteManifest, err := manifest.Load(*manifestPath)
		if err != nil {
			return fmt.Errorf("read site manifest: %w", err)
		}
		current := snapshot.Build("current", siteManifest, &m, cases, results, thresholds)
		if *coveragePath != "" {
			var coverage map[string]float64
			if err := corpus.ReadJSON(*coveragePath, &coverage); err != nil {
				return fmt.Errorf("read coverage: %w", err)
			}
			current.Coverage = coverage
		}
		problems := snapshot.Check(previous, current)
		if len(problems) > 0 {
			for _, problem := range problems {
				fmt.Fprintln(os.Stderr, "REGRESSION:", problem)
			}
			return fmt.Errorf("%d regression(s) against %s", len(problems), *since)
		}
		fmt.Printf("no regressions against %s\n", *since)
	}
	return nil
}

func gateFailures(results []compare.CaseResult, thresholds *config.Thresholds) int {
	failed := 0
	for _, result := range results {
		if !snapshot.GatePass(result, thresholds) {
			failed++
		}
	}
	return failed
}

func applyCorrectnessFixesForMode(mode, bugsDir string, cases []model.BaselineCase) error {
	if mode != "correctness" {
		return nil
	}
	bugs, err := manifest.LoadBugs(bugsDir)
	if err != nil {
		return fmt.Errorf("load bugs: %w", err)
	}
	applyBugFixes(cases, bugs)
	return nil
}

func applyBugFixes(cases []model.BaselineCase, bugs []model.Bug) {
	index := make(map[string]int, len(cases))
	for i := range cases {
		index[cases[i].CaseID] = i
	}
	for _, bug := range bugs {
		if bug.PortStatus != "fixed" {
			continue
		}
		for _, fix := range bug.Fixes {
			position, ok := index[fix.CaseID]
			if !ok {
				continue
			}
			field, ok := cases[position].Fields[fix.Field]
			if !ok {
				continue
			}
			field.Value = fix.ExpectedValue
			field.Error = nil
			cases[position].Fields[fix.Field] = field
		}
	}
}

func executeComparison(ctx context.Context, cases []model.BaselineCase, candidate string, modeThreshold config.ModeThreshold) ([]compare.CaseResult, error) {
	modelCases := make([]model.Case, 0, len(cases))
	for _, c := range cases {
		modelCases = append(modelCases, model.Case{
			ID: c.CaseID, Host: c.Host, URL: c.URL,
			HTMLPath: c.HTMLPath, ExpectedPath: c.ExpectedPath,
		})
	}
	preds, err := compare.RunCandidate(ctx, splitCommand(candidate), modelCases)
	if err != nil {
		return nil, fmt.Errorf("candidate failed: %w", err)
	}
	byID := make(map[string]model.Prediction, len(preds))
	for i, p := range preds {
		id := p.CaseID
		if id == "" && i < len(modelCases) {
			id = modelCases[i].ID
		}
		byID[id] = p
	}
	if len(byID) != len(cases) {
		fmt.Fprintf(os.Stderr, "warning: candidate returned %d predictions for %d cases\n", len(byID), len(cases))
	}
	results := make([]compare.CaseResult, 0, len(cases))
	for _, c := range cases {
		p, ok := byID[c.CaseID]
		if !ok {
			p = model.Prediction{CaseID: c.CaseID, Error: &model.Error{Type: "MissingPrediction", Message: "candidate omitted case"}}
		}
		results = append(results, compare.Case(c, p, compare.Options{
			FuzzyThreshold: modeThreshold.FuzzyThreshold,
			TimeTolerance:  modeThreshold.TimeToleranceMinute,
		}))
	}
	return results, nil
}

func writeCompareReport(results []compare.CaseResult, summary compare.Summary, out, mode string, m model.CaptureManifest, elapsed time.Duration) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	md := report.CompareMarkdown(summary, model.Fields)
	md += fmt.Sprintf("\n- mode: %s\n- baseline: %s\n- elapsed: %.1fs\n", mode, m.Upstream.Version, elapsed.Seconds())
	if err := report.WriteMarkdown(filepath.Join(out, "report.md"), md); err != nil {
		return err
	}
	if err := report.WriteHTML(filepath.Join(out, "report.html"), "Parity report", md); err != nil {
		return err
	}
	if err := corpus.WriteJSON(filepath.Join(out, "metrics.json"), summary); err != nil {
		return err
	}
	if err := corpus.WriteJSON(filepath.Join(out, "cases.json"), results); err != nil {
		return err
	}
	return nil
}

func filterCases(cases []model.BaselineCase, site, status, manifestPath string) ([]model.BaselineCase, error) {
	if status == "" {
		status = "all"
	}
	switch status {
	case "all", "ported", "verified", "not_started", "in_progress", "excluded":
	default:
		return nil, fmt.Errorf("unknown --status %q", status)
	}
	hosts := map[string]bool{}
	filterStatus := status != "all"
	if filterStatus {
		m, err := manifest.Load(manifestPath)
		if err != nil {
			return nil, fmt.Errorf("read site manifest: %w", err)
		}
		for _, s := range m.Sites {
			if !statusMatches(s.Status, status) {
				continue
			}
			for _, h := range s.Hosts {
				hosts[h] = true
			}
		}
	}
	var out []model.BaselineCase
	for _, c := range cases {
		if site != "" && c.Host != site {
			continue
		}
		if filterStatus && !hosts[c.Host] {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func statusMatches(siteStatus, filter string) bool {
	if filter == "ported" {
		return siteStatus == "ported" || siteStatus == "verified"
	}
	return siteStatus == filter
}

func verifyCaptureFiles(dir string, m *model.CaptureManifest) error {
	for name, want := range map[string]string{
		"baseline.jsonl": m.BaselineSHA256,
		"cases.jsonl":    m.CasesSHA256,
	} {
		if want == "" {
			continue
		}
		got, err := corpus.SHA256File(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("hash %s: %w", name, err)
		}
		if got != want {
			return fmt.Errorf("%s hash mismatch: got %s, want %s", name, got, want)
		}
	}
	return nil
}

func splitCommand(s string) []string {
	// Flags are passed as separate arguments in normal use; this supports a
	// simple space-separated command for convenience.
	return strings.Fields(s)
}

func cmdDiff(args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	dir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	id := fs.String("case", "", "case id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cases, err := baseline.Load(filepath.Join(*dir, "baseline.jsonl"))
	if err != nil {
		return err
	}
	for _, c := range cases {
		if c.CaseID != *id {
			continue
		}
		data, _ := json.MarshalIndent(c, "", "  ")
		fmt.Println(string(data))
		return nil
	}
	return fmt.Errorf("case %q not found", *id)
}

func cmdPortcard(args []string) error {
	fs := flag.NewFlagSet("portcard", flag.ContinueOnError)
	dir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	manifestPath := fs.String("manifest", "manifest/sites.json", "site manifest")
	class := fs.String("class", "", "Python class name")
	out := fs.String("out", "", "optional output file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *class == "" {
		return fmt.Errorf("--class is required")
	}
	siteManifest, err := manifest.Load(*manifestPath)
	if err != nil {
		return err
	}
	cases, err := baseline.Load(filepath.Join(*dir, "baseline.jsonl"))
	if err != nil {
		return err
	}
	card, err := portcard.Build(*class, siteManifest, cases)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(card, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if *out != "" {
		if mkdirErr := os.MkdirAll(filepath.Dir(*out), 0o755); mkdirErr != nil {
			return mkdirErr
		}
		return os.WriteFile(*out, data, 0o600)
	}
	_, err = os.Stdout.Write(data)
	return err
}

func cmdValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	baselineDir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
	siteManifest := fs.String("manifest", "manifest/sites.json", "site manifest")
	bugsDir := fs.String("bugs", "bugs", "bug registry directory")
	fixturesLock := fs.String("fixtures-lock", "baseline/fixtures.lock", "fixtures lock")
	lockPath := fs.String("lock", "baseline/upstream.lock", "upstream lock")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var lock model.UpstreamLock
	if err := corpus.ReadJSON(*lockPath, &lock); err != nil {
		return err
	}
	var fl model.FixtureLock
	if err := corpus.ReadJSON(*fixturesLock, &fl); err != nil {
		return err
	}
	if fl.Commit != lock.FixtureRevision {
		return fmt.Errorf("fixture lock commit %s != upstream lock %s", fl.Commit, lock.FixtureRevision)
	}
	var cm model.CaptureManifest
	if err := corpus.ReadJSON(filepath.Join(*baselineDir, "manifest.json"), &cm); err != nil {
		return err
	}
	if cm.Upstream.Commit != lock.Commit {
		return fmt.Errorf("baseline commit %s != lock %s", cm.Upstream.Commit, lock.Commit)
	}
	if cm.Cases == 0 {
		return fmt.Errorf("baseline has zero cases")
	}
	if err := verifyCaptureFiles(*baselineDir, &cm); err != nil {
		return err
	}
	if len(fl.Files) == 0 {
		return fmt.Errorf("fixture lock has no files")
	}
	m, err := manifest.Load(*siteManifest)
	if err != nil {
		return err
	}
	if len(m.Sites) == 0 {
		return fmt.Errorf("site manifest has no sites")
	}
	bugs, err := manifest.LoadBugs(*bugsDir)
	if err != nil {
		return err
	}
	if len(bugs) == 0 {
		return fmt.Errorf("bug registry is empty")
	}
	problems := manifest.Validate(m, bugs, lock.Commit)
	if len(problems) > 0 {
		sort.Strings(problems)
		for _, p := range problems {
			fmt.Println("ERROR:", p)
		}
		return fmt.Errorf("%d manifest problems", len(problems))
	}
	fmt.Printf("ok: %d sites, %d bugs, %d fixtures, baseline %s\n", len(m.Sites), len(bugs), len(fl.Files), cm.BaselineSHA256)
	return nil
}

func cmdManifest(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("manifest requires init or validate")
	}
	switch args[0] {
	case "init":
		fs := flag.NewFlagSet("manifest init", flag.ContinueOnError)
		baselineDir := fs.String("baseline", "datasets/baseline-15.14.0", "baseline directory")
		out := fs.String("out", "manifest/sites.json", "output manifest")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		var cm model.CaptureManifest
		if err := corpus.ReadJSON(filepath.Join(*baselineDir, "manifest.json"), &cm); err != nil {
			return err
		}
		cases, err := baseline.Load(filepath.Join(*baselineDir, "baseline.jsonl"))
		if err != nil {
			return err
		}
		m := buildManifest(cases, &cm)
		if err := manifest.Write(*out, m); err != nil {
			return err
		}
		fmt.Printf("wrote %d sites to %s\n", len(m.Sites), *out)
		return nil
	case "validate":
		return cmdValidate(args[1:])
	default:
		return fmt.Errorf("unknown manifest command %q", args[0])
	}
}

func fixtureRelPath(htmlPath string) string {
	marker := string(filepath.Separator) + "tests" + string(filepath.Separator) + "test_data" + string(filepath.Separator)
	idx := strings.LastIndex(htmlPath, marker)
	if idx >= 0 {
		return filepath.ToSlash(filepath.Join("tests", "test_data", htmlPath[idx+len(marker):]))
	}
	return filepath.Base(htmlPath)
}

func buildManifest(cases []model.BaselineCase, cm *model.CaptureManifest) *model.SiteManifest {
	m := &model.SiteManifest{}
	m.Upstream.Repo = cm.Upstream.Repo
	m.Upstream.Commit = cm.Upstream.Commit
	m.Upstream.Version = cm.Upstream.Version
	byHost := map[string][]model.BaselineCase{}
	for _, c := range cases {
		byHost[c.Host] = append(byHost[c.Host], c)
	}
	hosts := make([]string, 0, len(byHost))
	for h := range byHost {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)
	for _, host := range hosts {
		group := byHost[host]
		first := group[0]
		class := first.PythonClass
		module := ""
		short := class
		if idx := strings.LastIndex(class, "."); idx >= 0 {
			module = class[:idx]
			short = class[idx+1:]
		}
		fields := map[string]bool{}
		fixtures := make([]string, 0, len(group))
		for _, c := range group {
			fixtures = append(fixtures, fixtureRelPath(c.HTMLPath))
			for name, f := range c.Fields {
				if f.Implemented {
					fields[name] = true
				}
			}
		}
		sort.Strings(fixtures)
		implemented := make([]string, 0, len(fields))
		for name := range fields {
			implemented = append(implemented, name)
		}
		sort.Strings(implemented)
		m.Sites = append(m.Sites, model.Site{
			Hosts:             []string{host},
			PythonClass:       short,
			PythonModule:      module,
			Fixtures:          fixtures,
			Status:            "not_started",
			ImplementedFields: implemented,
		})
	}
	return m
}
