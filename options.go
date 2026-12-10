package recipe

// defaultMaxInputBytes is the default HTML size bound for Scrape/ScrapeReader.
const defaultMaxInputBytes int64 = 10 << 20

// config holds behavior selected by functional options.
type config struct {
	bestImage       bool
	supportedOnly   bool
	simpleOpenGraph bool
	requireComplete bool
	maxInputBytes   int64
}

// Option configures Scrape and ScrapeReader.
//
// Options are a closed set: packages outside recipe cannot implement new
// options. Nil options are ignored, and options are applied in order; a later
// option overwrites the same setting from an earlier one.
type Option func(*config)

// WithMaxInputBytes sets the maximum HTML size accepted by Scrape and
// ScrapeReader. The default is 10 MiB. A limit <= 0 disables the check; callers
// handling untrusted input should keep a finite limit.
func WithMaxInputBytes(limit int64) Option {
	return func(c *config) { c.maxInputBytes = limit }
}

// WithBestImage enables or disables best-image selection. It is enabled by
// default, matching the upstream BEST_IMAGE_SELECTION setting.
func WithBestImage(enabled bool) Option {
	return func(c *config) { c.bestImage = enabled }
}

// WithSupportedOnly controls whether Scrape rejects unregistered hosts. It is
// enabled by default, matching scrape_html's supported_only default. A
// registered host is accepted even when it has no site-specific scraper; such
// hosts use generic schema extraction. Passing false also allows unregistered
// hosts and does not disable site-specific scrapers for registered hosts.
func WithSupportedOnly(enabled bool) Option {
	return func(c *config) { c.supportedOnly = enabled }
}

// WithSimpleOpenGraph enables the simple OpenGraph fallback for pages with no
// schema recipe data and no site-specific scraper result. It is disabled by
// default. It is not a general "fill missing fields from OpenGraph" switch.
func WithSimpleOpenGraph() Option {
	return func(c *config) { c.simpleOpenGraph = true }
}

// WithRequireComplete makes Scrape return the partial *Recipe together with an
// *IncompleteError when ingredients or instructions are missing. Partial
// results without an error are the default.
func WithRequireComplete() Option {
	return func(c *config) { c.requireComplete = true }
}

func defaultConfig() config {
	return config{
		bestImage:     true,
		supportedOnly: true,
		maxInputBytes: defaultMaxInputBytes,
	}
}

func newConfig(opts []Option) config {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}
