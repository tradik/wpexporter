package api

// Behaviors of client.go, posttypes.go and frontpage.go that no other test
// pinned down: the read cache, the shared budget, and the failure paths of the
// walks behind --resume.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/cache"
	"github.com/tradik/wpexporter/internal/config"
	"github.com/tradik/wpexporter/pkg/models"
)

// deadClient is a client whose server has already gone: every request fails in
// the transport, before any status exists.
func deadClient(t *testing.T) *Client {
	t.Helper()

	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()

	client, err := NewClient(&config.Config{URL: url, Timeout: 2, Retries: 0})
	require.NoError(t, err)

	return client
}

// cachedClient is a client with a file cache; any request reaching the server
// fails the test, so an answer can only have come from the cache.
func cachedClient(t *testing.T) (*Client, *cache.FileCache) {
	t.Helper()

	client := newCommentsClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL.Path)
	})

	store, err := cache.NewFileCache(t.TempDir(), time.Hour, "https://x.test")
	require.NoError(t, err)
	client.SetCache(store)

	return client, store
}

// TestReadsAreServedFromTheCache: every collection read answers from a stored
// copy without touching the site.
func TestReadsAreServedFromTheCache(t *testing.T) {
	list := func(marker string) string { return `[{"id":7,"slug":"` + marker + `"}]` }

	cases := []struct {
		key, stored, marker string
		read                func(*Client) (any, error)
	}{
		{"site_info", `{"name":"Cached"}`, "Cached", func(c *Client) (any, error) { return c.GetSiteInfo() }},
		{"posts", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetPosts() }},
		{"pages", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetPages() }},
		{"products", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetProducts() }},
		{"media", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetMedia() }},
		{"categories", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetCategories() }},
		{"tags", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetTags() }},
		{"users", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetUsers() }},
		{"types", `[{"slug":"event"}]`, `"slug":"event"`, func(c *Client) (any, error) { return c.GetPostTypes() }},
		{"cpt:events", list("p"), `"id":7`, func(c *Client) (any, error) { return c.GetCustomPosts("events") }},
	}

	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			client, store := cachedClient(t)
			require.NoError(t, store.Set(cache.GenerateAPIKey(tc.key, 0), []byte(tc.stored)))

			got, err := tc.read(client)
			require.NoError(t, err)

			out, err := json.Marshal(got)
			require.NoError(t, err)
			assert.Contains(t, string(out), tc.marker)
		})
	}
}

// TestUnreadableCacheEntryIsIgnored: a stored copy of the wrong shape counts as a
// miss, never as an answer.
func TestUnreadableCacheEntryIsIgnored(t *testing.T) {
	client, store := cachedClient(t)
	require.NoError(t, store.Set("broken", []byte(`{"a":1}`)))

	var target []int
	assert.False(t, client.getFromCache("broken", &target))
}

// TestUnstorableValueIsNotCached: a value that cannot be encoded leaves the
// cache untouched instead of failing the read that produced it.
func TestUnstorableValueIsNotCached(t *testing.T) {
	client, store := cachedClient(t)

	client.saveToCache("chan", make(chan int))

	_, found, err := store.Get("chan")
	require.NoError(t, err)
	assert.False(t, found)
}

// TestRateLimitPausesBetweenPages: a configured rate limit does not stop a
// multi-page walk from reading every page.
func TestRateLimitPausesBetweenPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-WP-TotalPages", "2")
		_, _ = w.Write([]byte(`[{"id":` + strconv.Itoa(page) + `}]`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(&config.Config{URL: server.URL, Timeout: 5, Retries: 0, RateLimit: 1})
	require.NoError(t, err)

	posts, err := client.GetPosts()
	require.NoError(t, err)
	assert.Len(t, posts, 2)
}

// TestBudgetCapsProductsAndMedia: a total limit stops the walk at the budget
// and asks the site for no more than that per page.
func TestBudgetCapsProductsAndMedia(t *testing.T) {
	reads := map[string]func(*Client) (int, error){
		"products": func(c *Client) (int, error) { r, err := c.GetProducts(); return len(r), err },
		"media":    func(c *Client) (int, error) { r, err := c.GetMedia(); return len(r), err },
	}

	for collection, read := range reads {
		t.Run(collection, func(t *testing.T) {
			client, asked := pagedSite(t, collection, 150)
			client.ShareLimits(NewLimits(2, 0, nil))

			count, err := read(client)
			require.NoError(t, err)
			assert.Equal(t, 2, count)
			assert.Equal(t, []int{1}, *asked)
		})
	}
}

// TestSpentBudgetSkipsProductsAndMedia: once the total is used up, a walk
// returns nothing and does not ask the site at all.
func TestSpentBudgetSkipsProductsAndMedia(t *testing.T) {
	for _, collection := range []string{"products", "media"} {
		t.Run(collection, func(t *testing.T) {
			client, asked := pagedSite(t, collection, 10)
			limits := NewLimits(3, 0, nil)
			limits.Spend(3)
			client.ShareLimits(limits)

			var count int
			var err error
			if collection == "products" {
				var r []models.WooCommerceProduct
				r, err = client.GetProducts()
				count = len(r)
			} else {
				var r []models.WordPressMedia
				r, err = client.GetMedia()
				count = len(r)
			}

			require.NoError(t, err)
			assert.Zero(t, count)
			assert.Empty(t, *asked)
		})
	}
}

// TestPostTypesTransportError: an unreachable site fails the type listing with
// the cause attached.
func TestPostTypesTransportError(t *testing.T) {
	_, err := deadClient(t).GetPostTypes()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to list post types")
}

// TestContentTypesDropsUnwalkableRestBase: a type whose rest_base is a path or
// a pattern is not one address to walk, so it is left out without being listed
// as bookkeeping.
func TestContentTypesDropsUnwalkableRestBase(t *testing.T) {
	kept, setAside := ContentTypes([]PostType{
		{Slug: "event", RestBase: "events"},
		{Slug: "font-face", RestBase: "font-families/(?P<id>[\\d]+)/font-faces"},
	}, nil)

	require.Len(t, kept, 1)
	assert.Equal(t, "event", kept[0].Slug)
	assert.Empty(t, setAside)
}

// TestNamePageKeepsTheIdWhenTheBodyIsUnreadable: a page the API answers with
// something other than a page is still recorded by its id.
func TestNamePageKeepsTheIdWhenTheBodyIsUnreadable(t *testing.T) {
	client := newCommentsClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[1,2]`))
	})

	var page *models.SitePage
	client.namePage(&page, 42)

	require.NotNil(t, page)
	assert.Equal(t, 42, page.ID)
	assert.Empty(t, page.Slug)
}
