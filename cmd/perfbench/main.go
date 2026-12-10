// Command perfbench measures end-to-end extraction speed and allocations on
// the pinned recipe-scrapers fixture corpus.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/patonus-labs/recipe"
)

type options struct {
	baseline string
	htmlRoot string
	rounds   int
	warmup   int
	limit    int
	host     string
	asJSON   bool
}

type inputCase struct {
	ID       string `json:"case_id"`
	Host     string `json:"host"`
	URL      string `json:"url"`
	HTMLPath string `json:"html_path"`
}

type corpusCase struct {
	ID   string
	URL  string
	HTML []byte
}

type result struct {
	Cases                 int       `json:"cases"`
	Rounds                int       `json:"rounds"`
	Warmup                int       `json:"warmup"`
	CorpusBytes           int64     `json:"corpus_bytes"`
	GoVersion             string    `json:"go_version"`
	GOOS                  string    `json:"goos"`
	GOARCH                string    `json:"goarch"`
	GOMAXPROCS            int       `json:"gomaxprocs"`
	StartedAt             string    `json:"started_at"`
	TotalSeconds          float64   `json:"total_seconds"`
	SecondsPerRound       []float64 `json:"seconds_per_round"`
	MeanMS                float64   `json:"mean_ms"`
	MedianMS              float64   `json:"median_ms"`
	P95MS                 float64   `json:"p95_ms"`
	P99MS                 float64   `json:"p99_ms"`
	CasesPerSecond        float64   `json:"cases_per_second"`
	MegabytesPerSecond    float64   `json:"megabytes_per_second"`
	AllocatedBytesPerCase float64   `json:"allocated_bytes_per_case"`
	AllocationsPerCase    float64   `json:"allocations_per_case"`
}

func main() {
	opts, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "perfbench:", err)
		os.Exit(2)
	}
	res, err := run(opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "perfbench:", err)
		os.Exit(1)
	}
	if opts.asJSON {
		out, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "perfbench:", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
		return
	}
	fmt.Printf("cases=%d rounds=%d warmup=%d corpus=%.1f MB\n", res.Cases, res.Rounds, res.Warmup, float64(res.CorpusBytes)/1e6)
	for i, seconds := range res.SecondsPerRound {
		fmt.Printf("round %d: %.3fs (%.3f ms/case)\n", i+1, seconds, seconds*1000/float64(res.Cases))
	}
	fmt.Printf("mean=%.3fms median=%.3fms p95=%.3fms p99=%.3fms\n", res.MeanMS, res.MedianMS, res.P95MS, res.P99MS)
	fmt.Printf("throughput=%.1f cases/s (%.1f MB/s)\n", res.CasesPerSecond, res.MegabytesPerSecond)
	fmt.Printf("allocated=%.2f MB/case allocations=%.0f/case\n", res.AllocatedBytesPerCase/1e6, res.AllocationsPerCase)
}

func parseFlags(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("perfbench", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&opts.baseline, "baseline", filepath.Join("eval", "datasets", "baseline-15.14.0", "baseline.jsonl"), "baseline JSONL path")
	fs.StringVar(&opts.htmlRoot, "html-root", "eval", "directory containing baseline html_path entries")
	fs.IntVar(&opts.rounds, "rounds", 10, "measured rounds")
	fs.IntVar(&opts.warmup, "warmup", 1, "warmup rounds")
	fs.IntVar(&opts.limit, "limit", 0, "maximum cases to run (0 means all)")
	fs.StringVar(&opts.host, "host", "", "only benchmark one host")
	fs.BoolVar(&opts.asJSON, "json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if opts.rounds < 1 {
		return options{}, fmt.Errorf("rounds must be at least 1")
	}
	if opts.warmup < 0 {
		return options{}, fmt.Errorf("warmup must not be negative")
	}
	if opts.limit < 0 {
		return options{}, fmt.Errorf("limit must not be negative")
	}
	return opts, nil
}

func run(opts options) (result, error) {
	cases, corpusBytes, err := loadCorpus(opts)
	if err != nil {
		return result{}, err
	}
	if len(cases) == 0 {
		return result{}, fmt.Errorf("no cases matched")
	}

	for round := 0; round < opts.warmup; round++ {
		for _, c := range cases {
			if _, err := scrape(c); err != nil {
				return result{}, fmt.Errorf("%s: %w", c.ID, err)
			}
		}
	}

	out := result{
		Cases: len(cases), Rounds: opts.rounds, Warmup: opts.warmup, CorpusBytes: corpusBytes,
		GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		GOMAXPROCS: runtime.GOMAXPROCS(0), StartedAt: time.Now().UTC().Format(time.RFC3339),
	}
	allTimes := make([]float64, 0, len(cases)*opts.rounds)
	var allocated, allocations uint64
	for round := 0; round < opts.rounds; round++ {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		started := time.Now()
		for _, c := range cases {
			caseStart := time.Now()
			if _, err := scrape(c); err != nil {
				return result{}, fmt.Errorf("%s: %w", c.ID, err)
			}
			allTimes = append(allTimes, float64(time.Since(caseStart).Microseconds())/1000)
		}
		elapsed := time.Since(started)
		runtime.ReadMemStats(&after)
		out.SecondsPerRound = append(out.SecondsPerRound, elapsed.Seconds())
		out.TotalSeconds += elapsed.Seconds()
		allocated += after.TotalAlloc - before.TotalAlloc
		allocations += after.Mallocs - before.Mallocs
	}

	sort.Float64s(allTimes)
	out.MeanMS = mean(allTimes)
	out.MedianMS = quantile(allTimes, 0.50)
	out.P95MS = quantile(allTimes, 0.95)
	out.P99MS = quantile(allTimes, 0.99)
	out.CasesPerSecond = float64(len(cases)*opts.rounds) / out.TotalSeconds
	out.MegabytesPerSecond = float64(corpusBytes*int64(opts.rounds)) / 1e6 / out.TotalSeconds
	out.AllocatedBytesPerCase = float64(allocated) / float64(len(cases)*opts.rounds)
	out.AllocationsPerCase = float64(allocations) / float64(len(cases)*opts.rounds)
	return out, nil
}

func scrape(c corpusCase) (*recipe.Recipe, error) {
	return recipe.Scrape(c.HTML, c.URL, recipe.WithSupportedOnly(false), recipe.WithBestImage(true))
}

func loadCorpus(opts options) ([]corpusCase, int64, error) {
	file, err := os.Open(opts.baseline)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	var cases []corpusCase
	var total int64
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	for scanner.Scan() {
		var input inputCase
		if err := json.Unmarshal(scanner.Bytes(), &input); err != nil {
			return nil, 0, fmt.Errorf("decode baseline: %w", err)
		}
		if opts.host != "" && input.Host != opts.host {
			continue
		}
		data, err := os.ReadFile(filepath.Join(opts.htmlRoot, input.HTMLPath))
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", input.ID, err)
		}
		cases = append(cases, corpusCase{ID: input.ID, URL: input.URL, HTML: data})
		total += int64(len(data))
		if opts.limit > 0 && len(cases) >= opts.limit {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, 0, err
	}
	return cases, total, nil
}

func mean(values []float64) float64 {
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func quantile(sorted []float64, q float64) float64 {
	return sorted[int(float64(len(sorted)-1)*q)]
}
