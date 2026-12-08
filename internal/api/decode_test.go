package api

// Output printed before the document (#92): read past, said once, and never
// mistaken for a page of HTML.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/config"
)

// breadcrumb is what a theme echoes while WordPress prepares a post.
const breadcrumb = `<script type="application/ld+json">{"@context":"http:\/\/schema.org","itemListElement":[{"position":1}]}</script>`

// bodyClient answers every request with one body.
func bodyClient(t *testing.T, body string) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(totalPagesHeader, "1")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(&config.Config{URL: server.URL, Timeout: 5})
	require.NoError(t, err)

	return client
}

func TestAPrefixBeforeTheDocumentIsSkipped(t *testing.T) {
	client := bodyClient(t, breadcrumb+`[{"id":7},{"id":8}]`)
	assert.Empty(t, client.PrefixNotice(), "nothing was read yet")

	posts, err := client.GetPosts()
	require.NoError(t, err)
	assert.Len(t, posts, 2)

	categories, err := client.GetCategories()
	require.NoError(t, err)
	assert.Len(t, categories, 2)

	notice := client.PrefixNotice()
	assert.Contains(t, notice, "/wp-json/wp/v2/posts", "the first address is the one named")
	assert.Contains(t, notice, "skipped")
}

func TestACleanSiteEarnsNoPrefixNotice(t *testing.T) {
	client := bodyClient(t, `[{"id":7}]`)

	_, err := client.GetPosts()

	require.NoError(t, err)
	assert.Empty(t, client.PrefixNotice())
}

// A body that still does not parse names where it came from and how it starts.
func TestAnUnreadableBodyNamesItsAddressAndOpening(t *testing.T) {
	client := bodyClient(t, `Warning: something broke [{"id":7}`)

	_, err := client.GetTags()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "/wp-json/wp/v2/tags")
	assert.Contains(t, err.Error(), `the body starts "Warning: something broke`)
	assert.Empty(t, client.PrefixNotice())
}

// A truncated answer is not repaired from one of its inner objects: those are
// whole documents too, but none of them follows a tag.
func TestATruncatedDocumentIsNotReadFromItsInside(t *testing.T) {
	client := bodyClient(t, `{"id":5,"title":{"rendered":"x"}`)

	post, err := client.GetPostByID(5)

	require.Error(t, err)
	assert.Nil(t, post)
	assert.Empty(t, client.PrefixNotice())
}

// A page of HTML is still a page of HTML (#73), however many braces it holds.
func TestAPageIsNotADocumentWithAPrefix(t *testing.T) {
	client := bodyClient(t, `<!doctype html><html><script>var a = {"b":[1]};</script><body>[]</body></html>`)

	_, err := client.GetPosts()

	require.ErrorIs(t, err, ErrNotJSON)
}

func TestDecodeJSON(t *testing.T) {
	client := bodyClient(t, "")
	respond := func(body string) *resty.Response {
		resp := &resty.Response{Request: &resty.Request{URL: "https://x.test/wp-json/wp/v2/posts"}}
		resp.RawResponse = &http.Response{}
		resp.SetBody([]byte(body))

		return resp
	}

	t.Run("a valid document of the wrong shape is not searched for a prefix", func(t *testing.T) {
		var records []map[string]any
		err := client.decodeJSON(respond(`{"code":"rest_no_route"}`), &records)

		require.Error(t, err)
		assert.Empty(t, client.PrefixNotice())
	})

	t.Run("a prefixed document of the wrong shape is an error", func(t *testing.T) {
		var records []map[string]any
		err := client.decodeJSON(respond(`<b>Notice</b>{"code":"rest_no_route"}`), &records)

		require.Error(t, err)
		assert.Empty(t, client.PrefixNotice())
	})

	t.Run("a notice before an object", func(t *testing.T) {
		var record map[string]any
		require.NoError(t, client.decodeJSON(respond("<br />\n<b>Notice</b>: x<br />\n"+`{"id":1}`), &record))
		assert.Contains(t, client.PrefixNotice(), "x.test")
	})
}

func TestDocumentStartIsBounded(t *testing.T) {
	_, found := documentStart([]byte(strings.Repeat(">{", prefixAttempts+1) + `>[1]`))
	assert.False(t, found, "more openings than the bound are not tried")

	_, found = documentStart([]byte(strings.Repeat("x", prefixScanLimit) + `>[1]`))
	assert.False(t, found, "a document that starts past the scan limit is not looked for")

	start, found := documentStart([]byte(`<p>[1]`))
	assert.True(t, found)
	assert.Equal(t, 3, start)
}

func TestRequestURLAndPeek(t *testing.T) {
	assert.Equal(t, "an unknown address", requestURL(nil))
	assert.Equal(t, "an unknown address", requestURL(&resty.Response{}))
	assert.Len(t, peekBody([]byte(strings.Repeat("a", bodyPeekBytes*2))), bodyPeekBytes)
}
