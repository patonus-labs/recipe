package recipe

// config holds behavior selected by functional options.
type config struct {
	bestImage       bool
	supportedOnly   bool
	simpleOpenGraph bool
	requireComplete bool
}

// Option configures Scrape and ScrapeReader.
type Option func(*config)

// WithBestImage enables or disables best-image selection. It is enabled by
// default, matching the upstream BEST_IMAGE_SELECTION setting.
func WithBestImage(enabled bool) Option {
	return func(c *config) { c.bestImage = enabled }
}

// WithSupportedOnly enables or disables supported-site-only routing. It is
// enabled by default, matching scrape_html's supported_only default.
func WithSupportedOnly(enabled bool) Option {
	return func(c *config) { c.supportedOnly = enabled }
}

// WithSimpleOpenGraph enables the simple OpenGraph fallback used when schema
// data is absent. It is disabled by default.
func WithSimpleOpenGraph() Option {
	return func(c *config) { c.simpleOpenGraph = true }
}

// WithRequireComplete enables ErrIncomplete when ingredients or instructions
// are missing. Partial results are the default.
func WithRequireComplete() Option {
	return func(c *config) { c.requireComplete = true }
}

func defaultConfig() config {
	return config{
		bestImage:     true,
		supportedOnly: true,
	}
}

func newConfig(opts []Option) config {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}
