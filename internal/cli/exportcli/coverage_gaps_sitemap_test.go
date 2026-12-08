package exportcli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/api"
	"github.com/tradik/wpexporter/internal/config"
)

// sitemapClient serves a three-child sitemap index and returns a client bounded to maxDocs children.
func sitemapClient(t *testing.T, maxDocs int) (*api.Client, string) {
	t.Helper()
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		switch {
		case r.URL.Path == "/wp-sitemap.xml":
			var b strings.Builder
			b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
			for _, name := range []string{"a", "b", "c"} {
				b.WriteString("<sitemap><loc>" + base + "/child-" + name + ".xml</loc></sitemap>")
			}
			b.WriteString(`</sitemapindex>`)
			_, _ = w.Write([]byte(b.String()))
		case strings.HasPrefix(r.URL.Path, "/child-"):
			_, _ = w.Write([]byte(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://x.test/p/</loc></url></urlset>`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	base = server.URL

	client, err := api.NewClient(&config.Config{URL: server.URL, Timeout: 5, MaxSitemapDocuments: maxDocs})
	require.NoError(t, err)
	return client, base
}

// With --max-sitemap-documents 1 the two unread children are named in a notice, in the run output too.
func TestNoteUnreadSitemaps_NamesWhatTheBoundSkipped(t *testing.T) {
	client, base := sitemapClient(t, 1)
	client.FetchInventory()

	var notices []string
	out := captureStdout(t, func() { noteUnreadSitemaps(client, &notices) })

	require.Len(t, notices, 1)
	assert.Contains(t, notices[0], "stopped this run from reading 2 sitemap document(s)")
	assert.Contains(t, notices[0], base+"/child-b.xml, "+base+"/child-c.xml")
	assert.NotContains(t, notices[0], "child-a.xml")
	assert.Contains(t, out, notices[0])
}

// Without a bound every child is read and nothing is noted.
func TestNoteUnreadSitemaps_SilentWhenAllRead(t *testing.T) {
	client, _ := sitemapClient(t, 0)
	client.FetchInventory()

	var notices []string
	noteUnreadSitemaps(client, &notices)
	assert.Empty(t, notices)
}
