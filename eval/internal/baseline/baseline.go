// Package baseline loads and summarizes the pinned Python baseline.
package baseline

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/patonus-labs/recipe/eval/internal/corpus"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

type CaptureOptions struct {
	EvalRoot       string
	LockPath       string
	CorpusDir      string
	OutDir         string
	FixturesLock   string
	Python         string
	Script         string
	Limit          int
	ProgressEvery  int
	VerifyFixtures bool
}

type captureMeta struct {
	Cases    int            `json:"cases"`
	Seconds  float64        `json:"seconds"`
	Python   string         `json:"python"`
	Library  string         `json:"library"`
	Settings model.Settings `json:"settings"`
}

func Capture(ctx context.Context, opts CaptureOptions) (*model.CaptureManifest, error) {
	if opts.EvalRoot == "" {
		opts.EvalRoot = "."
	}
	if opts.LockPath == "" {
		opts.LockPath = "baseline/upstream.lock"
	}
	if opts.CorpusDir == "" {
		opts.CorpusDir = "datasets/recipe-scrapers-15.14.0"
	}
	if opts.OutDir == "" {
		opts.OutDir = "datasets/baseline"
	}
	if opts.FixturesLock == "" {
		opts.FixturesLock = "baseline/fixtures.lock"
	}
	if opts.Python == "" {
		opts.Python = ".venv/bin/python"
	}
	if opts.Script == "" {
		opts.Script = "baseline/capture.py"
	}
	if opts.ProgressEvery == 0 {
		opts.ProgressEvery = 100
	}

	lockPath := resolve(opts.EvalRoot, opts.LockPath)
	corpusDir := resolve(opts.EvalRoot, opts.CorpusDir)
	outDir := resolve(opts.EvalRoot, opts.OutDir)
	script := resolve(opts.EvalRoot, opts.Script)
	fixturesLockPath := resolve(opts.EvalRoot, opts.FixturesLock)

	var upstream model.UpstreamLock
	if err := corpus.ReadJSON(lockPath, &upstream); err != nil {
		return nil, fmt.Errorf("read upstream lock: %w", err)
	}

	cases, err := corpus.Discover(corpusDir)
	if err != nil {
		return nil, err
	}
	if opts.Limit > 0 && opts.Limit < len(cases) {
		cases = cases[:opts.Limit]
	}

	fixtures, err := corpus.BuildLock(corpusDir, upstream, cases)
	if err != nil {
		return nil, fmt.Errorf("hash fixtures: %w", err)
	}
	if opts.VerifyFixtures {
		var existing model.FixtureLock
		if readErr := corpus.ReadJSON(fixturesLockPath, &existing); readErr != nil {
			return nil, fmt.Errorf("read fixtures lock: %w", readErr)
		}
		if existing.Combined != fixtures.Combined {
			return nil, fmt.Errorf("fixture hashes changed: lock %s, corpus %s", existing.Combined, fixtures.Combined)
		}
	} else {
		if writeErr := corpus.WriteJSON(fixturesLockPath, fixtures); writeErr != nil {
			return nil, fmt.Errorf("write fixtures lock: %w", writeErr)
		}
	}

	if mkdirErr := os.MkdirAll(outDir, 0o755); mkdirErr != nil {
		return nil, mkdirErr
	}
	casesPath := filepath.Join(outDir, "cases.jsonl")
	baselinePath := filepath.Join(outDir, "baseline.jsonl")
	metaPath := filepath.Join(outDir, "capture-meta.json")
	if writeErr := corpus.WriteCases(casesPath, cases); writeErr != nil {
		return nil, fmt.Errorf("write cases: %w", writeErr)
	}

	started := time.Now()
	args := []string{
		script,
		"--cases", casesPath,
		"--out", baselinePath,
		"--meta", metaPath,
		"--progress-every", fmt.Sprint(opts.ProgressEvery),
	}
	if opts.Limit > 0 {
		args = append(args, "--limit", fmt.Sprint(opts.Limit))
	}
	cmd := exec.CommandContext(ctx, opts.Python, args...) //nolint:gosec // interpreter and script are pinned by the eval lock.
	cmd.Dir = opts.EvalRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if runErr := cmd.Run(); runErr != nil {
		return nil, fmt.Errorf("python capture failed: %w", runErr)
	}

	var meta captureMeta
	if readErr := corpus.ReadJSON(metaPath, &meta); readErr != nil {
		return nil, fmt.Errorf("read capture metadata: %w", readErr)
	}
	if meta.Cases != len(cases) {
		return nil, fmt.Errorf("captured %d cases, expected %d", meta.Cases, len(cases))
	}

	baselineHash, err := corpus.SHA256File(baselinePath)
	if err != nil {
		return nil, err
	}
	casesHash, err := corpus.SHA256File(casesPath)
	if err != nil {
		return nil, err
	}
	pythonLock := resolve(opts.EvalRoot, upstream.Python.Environment)
	manifest := &model.CaptureManifest{
		CapturedAt:      time.Now().UTC(),
		Upstream:        upstream,
		PythonVersion:   meta.Python,
		LibraryVersion:  meta.Library,
		Cases:           meta.Cases,
		Fields:          len(model.Fields),
		BaselineSHA256:  baselineHash,
		CasesSHA256:     casesHash,
		FixturesSHA256:  fixtures.Combined,
		DurationSeconds: time.Since(started).Seconds(),
		BaselineFile:    baselinePath,
		PythonLock:      pythonLock,
		Settings:        meta.Settings,
	}
	if err := corpus.WriteJSON(filepath.Join(outDir, "manifest.json"), manifest); err != nil {
		return nil, fmt.Errorf("write capture manifest: %w", err)
	}
	return manifest, nil
}

func resolve(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

// LockFixtures hashes the pinned corpus without running Python. This is used
// to commit the fixture pin before the baseline capture run.
func LockFixtures(lockPath, corpusDir, outPath string) (model.FixtureLock, error) {
	var upstream model.UpstreamLock
	if err := corpus.ReadJSON(lockPath, &upstream); err != nil {
		return model.FixtureLock{}, fmt.Errorf("read upstream lock: %w", err)
	}
	cases, err := corpus.Discover(corpusDir)
	if err != nil {
		return model.FixtureLock{}, err
	}
	lock, err := corpus.BuildLock(corpusDir, upstream, cases)
	if err != nil {
		return model.FixtureLock{}, err
	}
	if err := corpus.WriteJSON(outPath, lock); err != nil {
		return model.FixtureLock{}, err
	}
	return lock, nil
}

func Load(path string) ([]model.BaselineCase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := bufio.NewReaderSize(file, 1<<20)
	dec := json.NewDecoder(reader)
	var cases []model.BaselineCase
	for {
		var c model.BaselineCase
		err := dec.Decode(&c)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode baseline near case %d: %w", len(cases)+1, err)
		}
		cases = append(cases, c)
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("baseline %s is empty", path)
	}
	return cases, nil
}

func ByID(cases []model.BaselineCase) map[string]model.BaselineCase {
	out := make(map[string]model.BaselineCase, len(cases))
	for _, c := range cases {
		out[c.CaseID] = c
	}
	return out
}

type FieldStat struct {
	Field            string  `json:"field"`
	Cases            int     `json:"cases"`
	Present          int     `json:"present"`
	Missing          int     `json:"missing"`
	Errors           int     `json:"errors"`
	Implemented      int     `json:"implemented"`
	Inherited        int     `json:"inherited"`
	ExpectedChecked  int     `json:"expected_checked"`
	ExpectedMismatch int     `json:"expected_mismatch"`
	P50MS            float64 `json:"p50_ms"`
	P95MS            float64 `json:"p95_ms"`
	P99MS            float64 `json:"p99_ms"`
}

type ErrorStat struct {
	Field string `json:"field"`
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type Mismatch struct {
	CaseID   string `json:"case_id"`
	Host     string `json:"host"`
	Field    string `json:"field"`
	Expected any    `json:"expected"`
	Actual   any    `json:"actual"`
	Error    string `json:"error,omitempty"`
}

type Summary struct {
	Cases             int            `json:"cases"`
	Sites             int            `json:"sites"`
	Fields            int            `json:"fields"`
	Supported         int            `json:"supported"`
	SchemaPresent     int            `json:"schema_present"`
	OpenGraphPresent  int            `json:"opengraph_present"`
	TopLevelErrors    int            `json:"top_level_errors"`
	TotalDurationMS   float64        `json:"total_duration_ms"`
	AvgCaseDurationMS float64        `json:"avg_case_duration_ms"`
	Settings          model.Settings `json:"settings"`
	FieldStats        []FieldStat    `json:"field_stats"`
	FieldErrors       []ErrorStat    `json:"field_errors"`
	Mismatches        []Mismatch     `json:"expected_mismatches"`
	MismatchCount     int            `json:"expected_mismatch_count"`
}

func Summarize(cases []model.BaselineCase, mismatchLimit int) Summary {
	s := Summary{Cases: len(cases), Fields: len(model.Fields)}
	if len(cases) > 0 {
		s.Settings = cases[0].Settings
	}
	sites := map[string]bool{}
	durations := map[string][]float64{}
	errors := map[string]map[string]int{}
	stats := map[string]*FieldStat{}
	for _, field := range model.Fields {
		stats[field] = &FieldStat{Field: field}
	}
	for _, c := range cases {
		sites[c.Host] = true
		if c.SupportedOnly {
			s.Supported++
		}
		if c.SchemaPresent {
			s.SchemaPresent++
		}
		if c.OpenGraphPresent {
			s.OpenGraphPresent++
		}
		if c.Error != nil {
			s.TopLevelErrors++
		}
		var caseDuration float64
		for name, field := range c.Fields {
			stat := stats[name]
			if stat == nil {
				stat = &FieldStat{Field: name}
				stats[name] = stat
			}
			stat.Cases++
			caseDuration += field.DurationMS
			if field.Implemented {
				stat.Implemented++
			} else {
				stat.Inherited++
			}
			switch {
			case field.Error != nil:
				stat.Errors++
				if errors[name] == nil {
					errors[name] = map[string]int{}
				}
				errors[name][field.Error.Type]++
			case field.Value != nil:
				stat.Present++
			default:
				stat.Missing++
			}
			if field.ExpectedMatch != nil {
				stat.ExpectedChecked++
				if !*field.ExpectedMatch {
					stat.ExpectedMismatch++
					s.MismatchCount++
					if len(s.Mismatches) < mismatchLimit {
						m := Mismatch{
							CaseID:   c.CaseID,
							Host:     c.Host,
							Field:    name,
							Expected: c.Expected[name],
							Actual:   field.Value,
						}
						if field.Error != nil {
							m.Error = field.Error.Type + ": " + field.Error.Message
						}
						s.Mismatches = append(s.Mismatches, m)
					}
				}
			}
			durations[name] = append(durations[name], field.DurationMS)
		}
		s.TotalDurationMS += caseDuration
	}
	s.Sites = len(sites)
	if len(cases) > 0 {
		s.AvgCaseDurationMS = s.TotalDurationMS / float64(len(cases))
	}
	for _, stat := range stats {
		vals := durations[stat.Field]
		sort.Float64s(vals)
		stat.P50MS = quantile(vals, 0.50)
		stat.P95MS = quantile(vals, 0.95)
		stat.P99MS = quantile(vals, 0.99)
		s.FieldStats = append(s.FieldStats, *stat)
	}
	sort.Slice(s.FieldStats, func(i, j int) bool { return s.FieldStats[i].Field < s.FieldStats[j].Field })
	for field, byType := range errors {
		for typ, count := range byType {
			s.FieldErrors = append(s.FieldErrors, ErrorStat{Field: field, Type: typ, Count: count})
		}
	}
	sort.Slice(s.FieldErrors, func(i, j int) bool {
		if s.FieldErrors[i].Count != s.FieldErrors[j].Count {
			return s.FieldErrors[i].Count > s.FieldErrors[j].Count
		}
		return s.FieldErrors[i].Field < s.FieldErrors[j].Field
	})
	return s
}

func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if q <= 0 {
		return sorted[0]
	}
	if q >= 1 {
		return sorted[len(sorted)-1]
	}
	pos := q * float64(len(sorted)-1)
	lower := int(pos)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[lower]
	}
	frac := pos - float64(lower)
	return sorted[lower] + (sorted[upper]-sorted[lower])*frac
}

func WriteSummary(path string, summary Summary) error {
	return corpus.WriteJSON(path, summary)
}

func EmptyError(err error) *model.Error {
	if err == nil {
		return nil
	}
	return &model.Error{Type: fmt.Sprintf("%T", err), Message: err.Error()}
}

func TrimSpace(s string) string { return strings.TrimSpace(s) }
