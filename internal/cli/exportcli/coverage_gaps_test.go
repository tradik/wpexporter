package exportcli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/config"
)

// overrideCases pairs each export flag with the value it is given and a check
// of the config field that value must land in.
var overrideCases = []struct {
	flag, value string
	check       func(t *testing.T, c *config.Config)
}{
	{"url", "https://example.com", func(t *testing.T, c *config.Config) { assert.Equal(t, "https://example.com", c.URL) }},
	{"output", "out-dir", func(t *testing.T, c *config.Config) { assert.Equal(t, "out-dir", c.Output) }},
	{"format", "markdown", func(t *testing.T, c *config.Config) { assert.Equal(t, "markdown", c.Format) }},
	{"brute-force", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.BruteForce) }},
	{"max-id", "77", func(t *testing.T, c *config.Config) { assert.Equal(t, 77, c.MaxID) }},
	{"download-media", "false", func(t *testing.T, c *config.Config) { assert.False(t, c.DownloadMedia) }},
	{"no-media", "true", func(t *testing.T, c *config.Config) { assert.False(t, c.DownloadMedia) }},
	{"relevant-media-only", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.RelevantMediaOnly) }},
	{"concurrent", "9", func(t *testing.T, c *config.Config) { assert.Equal(t, 9, c.Concurrent) }},
	{"zip", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.CreateZip) }},
	{"no-files", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoFiles) }},
	{"no-posts", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoPosts) }},
	{"no-pages", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoPages) }},
	{"no-products", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoProducts) }},
	{"skip-unaddressable-types", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.SkipUnaddressableTypes) }},
	{"no-custom-types", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoCustomTypes) }},
	{"custom-types", "cpt_a, cpt_b", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"cpt_a", "cpt_b"}, c.CustomTypes) }},
	{"no-users", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoUsers) }},
	{"auth-user", "alice", func(t *testing.T, c *config.Config) { assert.Equal(t, "alice", c.AuthUser) }},
	{"auth-pass", "secret", func(t *testing.T, c *config.Config) { assert.Equal(t, "secret", c.AuthPass) }},
	{"auth-token", "tok", func(t *testing.T, c *config.Config) { assert.Equal(t, "tok", c.AuthToken) }},
	{"path-filter", "/fr/", func(t *testing.T, c *config.Config) { assert.Equal(t, "/fr/", c.PathFilter) }},
	{"scan-range", "10-20", func(t *testing.T, c *config.Config) { assert.Equal(t, "10-20", c.ScanRange) }},
	{"max-media-mb", "3", func(t *testing.T, c *config.Config) { assert.Equal(t, int64(3<<20), c.MaxMediaBytes) }},
	{"assisted-crawl", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.AssistedCrawl) }},
	{"exclude-tags", "title, og:title", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"title", "og:title"}, c.ExcludeTags) }},
	{"exclude-media-types", "videos, audio", func(t *testing.T, c *config.Config) {
		assert.Equal(t, []string{"videos", "audio"}, c.ExcludeMediaTypes)
	}},
	{"preserve-styling", "all", func(t *testing.T, c *config.Config) { assert.Equal(t, "all", c.PreserveStyling) }},
	{"boilerplate-classes", "a, b", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"a", "b"}, c.BoilerplateClasses) }},
	{"builder-classes", "brxe-*", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"brxe-*"}, c.BuilderClasses) }},
	{"crawl-content-mode", "always", func(t *testing.T, c *config.Config) { assert.Equal(t, "always", c.CrawlContentMode) }},
	{"content-selector", "main, .entry", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"main", ".entry"}, c.ContentSelectors) }},
	{"max-sitemap-documents", "4", func(t *testing.T, c *config.Config) { assert.Equal(t, 4, c.MaxSitemapDocuments) }},
	{"post-loop-markers", "loop", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"loop"}, c.PostLoopMarkers) }},
	{"read-more-phrases", "More", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"More"}, c.ReadMorePhrases) }},
	{"preserve-classes", "x, y_*", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"x", "y_*"}, c.PreserveClasses) }},
	{"preserve-ids", "i1, i2", func(t *testing.T, c *config.Config) { assert.Equal(t, []string{"i1", "i2"}, c.PreserveIDs) }},
	{"rate-limit", "250", func(t *testing.T, c *config.Config) { assert.Equal(t, 250, c.RateLimit) }},
	{"retries", "6", func(t *testing.T, c *config.Config) { assert.Equal(t, 6, c.Retries) }},
	{"user-agent", "TestAgent/1", func(t *testing.T, c *config.Config) { assert.Equal(t, "TestAgent/1", c.UserAgent) }},
	{"limit", "12", func(t *testing.T, c *config.Config) { assert.Equal(t, 12, c.Limit) }},
	{"resume", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.Resume) }},
	{"timeout", "45", func(t *testing.T, c *config.Config) { assert.Equal(t, 45, c.Timeout) }},
	{"crawl-content", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.CrawlContent) }},
	{"skip-empty-content", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.SkipEmptyContent) }},
	{"flat-html", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.FlatHTML) }},
	{"basic-html", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.BasicHTML) }},
	{"ssg-sections", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.SSGSections) }},
	{"keep-original-urls", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.KeepOriginalURLs) }},
	{"media-path-style", "relative", func(t *testing.T, c *config.Config) { assert.Equal(t, "relative", c.MediaPathStyle) }},
	{"link-style", "root", func(t *testing.T, c *config.Config) { assert.Equal(t, "root", c.LinkStyle) }},
	{"frontmatter-style", "flat", func(t *testing.T, c *config.Config) { assert.Equal(t, "flat", c.FrontmatterStyle) }},
	{"report-a11y", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.ReportA11y) }},
	{"extract-meta", "none", func(t *testing.T, c *config.Config) { assert.Equal(t, "none", c.ExtractMeta) }},
	{"no-tags", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoTags) }},
	{"no-menus", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoMenus) }},
	{"no-comments", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoComments) }},
	{"anonymous-comments", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.AnonymousComments) }},
	{"no-inventory-check", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoInventoryCheck) }},
	{"from-sitemap", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.FromSitemap) }},
	{"no-ids", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.NoIDs) }},
	{"quiet", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.Quiet) }},
	{"cache", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.Cache) }},
	{"cache-ttl", "2h", func(t *testing.T, c *config.Config) { assert.Equal(t, "2h", c.CacheTTL) }},
	{"cache-dir", "cdir", func(t *testing.T, c *config.Config) { assert.Equal(t, "cdir", c.CacheDir) }},
	{"cache-clear", "true", func(t *testing.T, c *config.Config) { assert.True(t, c.CacheClear) }},
}

// Every export flag, once given, lands in its own config field and nowhere else is required.
func TestApplyFlagOverrides_EachFlagLandsInConfig(t *testing.T) {
	for _, tc := range overrideCases {
		t.Run(tc.flag, func(t *testing.T) {
			resetExportFlags(t)
			t.Cleanup(func() { resetExportFlags(t) })
			require.NoError(t, exportCmd.Flags().Set(tc.flag, tc.value))
			if tc.flag == "auth-user" { // a user with no secret would prompt on the terminal
				require.NoError(t, exportCmd.Flags().Set("auth-token", "tok"))
			}

			cfg := config.DefaultConfig()
			require.NoError(t, applyFlagOverrides(exportCmd, cfg))
			tc.check(t, cfg)
		})
	}
}

// A flag left alone keeps the value the config file gave it.
func TestApplyFlagOverrides_UntouchedFlagsKeepConfigValues(t *testing.T) {
	resetExportFlags(t)
	cfg := config.DefaultConfig()
	cfg.Format = "markdown"
	cfg.Retries = 11
	require.NoError(t, applyFlagOverrides(exportCmd, cfg))
	assert.Equal(t, "markdown", cfg.Format)
	assert.Equal(t, 11, cfg.Retries)
}
