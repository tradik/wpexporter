package exportcli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/api"
	"github.com/tradik/wpexporter/internal/bruteforce"
	"github.com/tradik/wpexporter/internal/cache"
	"github.com/tradik/wpexporter/internal/config"
	"github.com/tradik/wpexporter/pkg/models"
)

// A user with neither password nor token is prompted; with no terminal on stdin the export stops.
func TestApplyFlagOverrides_PasswordPromptNeedsTerminal(t *testing.T) {
	resetExportFlags(t)
	t.Cleanup(func() { resetExportFlags(t) })
	require.NoError(t, exportCmd.Flags().Set("auth-user", "alice"))

	var err error
	captureStdout(t, func() { err = applyFlagOverrides(exportCmd, config.DefaultConfig()) })
	assert.ErrorContains(t, err, "failed to read password")
}

// A --path-filter that looks like a flag (a swallowed argument) is refused.
func TestApplyFlagOverrides_PathFilterLikeFlagRefused(t *testing.T) {
	resetExportFlags(t)
	t.Cleanup(func() { resetExportFlags(t) })
	require.NoError(t, exportCmd.Flags().Set("path-filter", "--zip"))
	assert.ErrorContains(t, applyFlagOverrides(exportCmd, config.DefaultConfig()), "looks like a flag")
}

// A styling or crawl mode outside the accepted set, even from a config file, is refused.
func TestApplyFlagOverrides_UnknownModesRefused(t *testing.T) {
	resetExportFlags(t)
	cfg := config.DefaultConfig()
	cfg.PreserveStyling = "bogus"
	assert.ErrorContains(t, applyFlagOverrides(exportCmd, cfg), "preserve-styling")

	cfg = config.DefaultConfig()
	cfg.CrawlContentMode = "bogus"
	assert.ErrorContains(t, applyFlagOverrides(exportCmd, cfg), "crawl-content-mode")
}

// A dedicated --limit-posts that disagrees with --limit-per-type posts=N wins, and the run says so.
func TestApplyFlagOverrides_PerTypeLimitConflictIsReported(t *testing.T) {
	resetExportFlags(t)
	t.Cleanup(func() { resetExportFlags(t) })
	require.NoError(t, exportCmd.Flags().Set("limit-per-type", "posts=5"))
	require.NoError(t, exportCmd.Flags().Set("limit-posts", "3"))

	cfg := config.DefaultConfig()
	var err error
	out := captureStdout(t, func() { err = applyFlagOverrides(exportCmd, cfg) })
	require.NoError(t, err)
	assert.Contains(t, out, "Note: --limit-posts 3 overrides --limit-per-type posts=5")
	assert.Equal(t, 3, cfg.LimitByType["posts"])
}

// With no cache directory configured the cache lives under the user's home.
func TestInitializeCache_DefaultsToHomeAndClears(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := config.DefaultConfig()
	cfg.Cache, cfg.CacheTTL, cfg.CacheClear, cfg.URL = true, "1h", true, "https://example.com"

	var fc interface{ GetCacheDir() string }
	var err error
	out := captureStdout(t, func() {
		c, e := initializeCache(cfg, nil)
		fc, err = c, e
	})
	require.NoError(t, err)
	assert.Contains(t, out, "Cache cleared")
	assert.Equal(t, home, filepath.Dir(filepath.Dir(filepath.Dir(fc.GetCacheDir()))))
}

// A cache directory that cannot be created is reported, not ignored.
func TestInitializeCache_UnusableDirectory(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))
	cfg := config.DefaultConfig()
	cfg.Cache, cfg.CacheTTL, cfg.CacheDir, cfg.URL = true, "1h", filepath.Join(blocker, "sub"), "https://example.com"

	_, err := initializeCache(cfg, nil)
	assert.ErrorContains(t, err, "failed to create cache")
}

// fakeScanner answers a range rescan from canned results, one per content type.
type fakeScanner struct {
	results map[string]interface{}
}

func (fakeScanner) ScanForContent([]models.WordPressPost, []models.WordPressPost,
	[]models.WordPressMedia) (*bruteforce.ScanResult, error) {
	return nil, nil
}

func (f fakeScanner) ScanSpecificRange(kind string, _, _ int) (interface{}, error) {
	if r, ok := f.results[kind]; ok {
		return r, nil
	}
	return nil, assert.AnError
}

// A rescan that fails for a kind adds nothing for it; pages and already-seen media are deduplicated.
func TestAppendScanRange_PagesAndFailures(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ScanRange = "1-9"
	sc := fakeScanner{results: map[string]interface{}{
		"pages": []models.WordPressPost{{ID: 4}, {ID: 5}},
		"media": []models.WordPressMedia{{ID: 8}, {ID: 9}},
	}} // "posts" fails

	posts := []models.WordPressPost{}
	pages := []models.WordPressPost{{ID: 4}}
	media := []models.WordPressMedia{{ID: 8}}
	n, err := appendScanRange(sc, cfg, &posts, &pages, &media)
	require.NoError(t, err)
	assert.Equal(t, 2, n, "page 5 and media 9 are new")
	assert.Empty(t, posts)
	assert.Len(t, pages, 2)
	assert.Len(t, media, 2)
}

// The home address is the declared home URL, else the site URL, else the configured one.
func TestHomePageURL_FallbackOrder(t *testing.T) {
	cfg := &config.Config{URL: "https://configured.test"}
	assert.Equal(t, "https://home.test", homePageURL(&models.SiteInfo{HomeURL: "https://home.test", URL: "https://site.test"}, cfg))
	assert.Equal(t, "https://site.test", homePageURL(&models.SiteInfo{URL: "https://site.test"}, cfg))
	assert.Equal(t, "https://configured.test", homePageURL(&models.SiteInfo{}, cfg))
	assert.Equal(t, "https://configured.test", homePageURL(nil, cfg))
}

// A working directory that has been removed leaves relative paths unresolvable; the snap check lets that pass.
func TestSnapPrivateTmpError_UnresolvablePath(t *testing.T) {
	t.Setenv("SNAP_NAME", "wpexporter")
	gone := filepath.Join(t.TempDir(), "gone")
	require.NoError(t, os.Mkdir(gone, 0o750))
	t.Chdir(gone)
	require.NoError(t, os.Remove(gone))
	assert.NoError(t, snapPrivateTmpError("relative/out"))
}

// A leftover entry where the permission probe file goes makes the directory count as unwritable.
func TestCheckOutputPermissions_ProbeFileBlocked(t *testing.T) {
	parent := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(parent, ".wpexporter_permission_test"), 0o750))
	assert.ErrorContains(t, checkOutputPermissions(filepath.Join(parent, "out")), "no write permission")
}

// Relative paths that cannot be resolved stop the zip before anything is written.
func TestCreateZipArchive_UnresolvablePaths(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	require.NoError(t, os.Mkdir(gone, 0o750))
	t.Chdir(gone)
	require.NoError(t, os.Remove(gone))
	assert.ErrorContains(t, createZipArchive("src", "t.zip"), "absolute source path")
	assert.ErrorContains(t, createZipArchive(t.TempDir(), "t.zip"), "absolute target path")
}

// A symlink whose target is gone cannot be read into the archive, and the walk reports it.
func TestCreateZipArchive_DanglingSymlink(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.Symlink(filepath.Join(src, "missing"), filepath.Join(src, "link")))
	target := filepath.Join(t.TempDir(), "out.zip")
	assert.Error(t, createZipArchive(src, target))
}

// Featured images of pages are fetched too; a failed fetch is skipped, and a 404 adds nothing.
func TestFetchMissingFeaturedMedia_PagesAndErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wp-json/wp/v2/media/7":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":7}`))
		case "/wp-json/wp/v2/media/8":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client, err := api.NewClient(&config.Config{URL: server.URL, Timeout: 5})
	require.NoError(t, err)

	pages := []models.WordPressPost{{FeaturedMedia: 7}, {FeaturedMedia: 8}, {FeaturedMedia: 9}, {FeaturedMedia: 1}}
	existing := []models.WordPressMedia{{ID: 1}}
	var got []models.WordPressMedia
	out := captureStdout(t, func() { got = fetchMissingFeaturedMedia(client, nil, pages, existing, true) })
	require.Len(t, got, 1)
	assert.Equal(t, 7, got[0].ID)
	assert.Contains(t, out, "could not fetch featured image 8")
}

// The exported accessors hand out the tool's own command tree and flag sets.
func TestCommandAccessors(t *testing.T) {
	assert.Same(t, rootCmd, RootCommand())
	assert.Same(t, exportCmd, ExportCommand())
	assert.Same(t, rootCmd.PersistentFlags(), PersistentFlags())
}

// A cache that cannot be emptied is an error, and the run does not go on with a stale one.
func TestInitializeCache_ClearFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	base := t.TempDir()
	const site = "https://example.com"
	require.NoError(t, os.MkdirAll(filepath.Join(base, cache.GenerateSiteHash(site), "api"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(base, cache.GenerateSiteHash(site), "seo"), 0o750))
	require.NoError(t, os.Chmod(base, 0o500))
	t.Cleanup(func() { _ = os.Chmod(base, 0o700) })

	cfg := config.DefaultConfig()
	cfg.Cache, cfg.CacheTTL, cfg.CacheDir, cfg.CacheClear, cfg.URL = true, "1h", base, true, site
	_, err := initializeCache(cfg, nil)
	assert.ErrorContains(t, err, "failed to clear cache")
}

// Execute runs the tool's own command tree; --help is answered without exporting anything.
func TestExecute_Help(t *testing.T) {
	rootCmd.SetArgs([]string{"--help"})
	t.Cleanup(func() { rootCmd.SetArgs(nil) })
	out := captureStdout(t, func() { assert.NoError(t, Execute()) })
	assert.Contains(t, out, "export")
}
