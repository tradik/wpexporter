package api

// Pages the site hid records from (#93). WordPress cuts a page first and drops
// what the requester may not read afterwards, so a short page — or an empty
// one — arrives with more pages behind it. Every walk reads on to the page
// count the site states.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/config"
)

// hidingServer serves the given pages of record ids and states their count, as
// a site does that filtered each page after cutting it.
func hidingServer(t *testing.T, pages [][]int) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 || page > len(pages) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"rest_post_invalid_page_number"}`))
			return
		}

		records := make([]string, 0, len(pages[page-1]))
		for _, id := range pages[page-1] {
			records = append(records, fmt.Sprintf(`{"id":%d}`, id))
		}

		w.Header().Set(totalPagesHeader, strconv.Itoa(len(pages)))
		_, _ = w.Write([]byte("[" + strings.Join(records, ",") + "]"))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(&config.Config{URL: server.URL, Timeout: 5})
	require.NoError(t, err)

	return client
}

// A short page, then two empty ones, then the rest: nothing is lost and nothing
// is reported, for every walk that reads a WordPress collection.
func TestWalksReadPastShortAndEmptyPages(t *testing.T) {
	for name, w := range walks {
		if name == "store" {
			continue
		}

		t.Run(name, func(t *testing.T) {
			client := hidingServer(t, [][]int{{1, 2}, {3}, {}, {}, {4}})

			got, err := w.run(client)

			require.NoError(t, err)
			assert.Equal(t, 4, got, "the walk must not end before the stated page count")
		})
	}
}

// The storefront API states its page count too, so a short page does not end
// its walk either. An empty page still does: that route reports "not a page of
// products" for one, which is how a shop without the API is recognized.
func TestStoreWalkReadsPastAShortPage(t *testing.T) {
	client := hidingServer(t, [][]int{{1, 2}, {3}, {4}})

	products, _, ok := client.GetStoreProducts()

	require.True(t, ok)
	assert.Len(t, products, 4)
}

// Two empty pages in a row are two hidden pages, not a site repeating itself.
func TestPagerDoesNotCallEmptyPagesARepeat(t *testing.T) {
	pg := pager{endpoint: "comments"}

	require.NoError(t, pg.check(1, []int{1}, 0))
	require.NoError(t, pg.check(2, []int{}, 1))
	require.NoError(t, pg.check(3, []int{}, 1))
	require.Error(t, pg.check(4, []int{1}, 1), "the page before the empty ones is still remembered")
}

func TestEmptyEnds(t *testing.T) {
	assert.True(t, emptyEnds(0, 0), "no records and no stated count is the end")
	assert.False(t, emptyEnds(0, 9), "a stated count ends the walk, an empty page does not")
	assert.False(t, emptyEnds(3, 0))
}

// The comment walk asks in id order and keeps the commenter's user id.
func TestCommentsAreReadInIDOrderWithTheUserID(t *testing.T) {
	client := newCommentsClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "id", r.URL.Query().Get("orderby"))
		assert.Contains(t, r.URL.Query().Get("_fields"), "author_name")
		_, _ = w.Write([]byte(`[{"id":5,"author":3,"author_name":"Owner"},{"id":6,"author":0,"author_name":"Guest"}]`))
	})

	comments, err := client.GetComments()

	require.NoError(t, err)
	require.Len(t, comments, 2)
	assert.Equal(t, 3, comments[0].AuthorID)
	assert.Equal(t, 0, comments[1].AuthorID)
}

// --anonymous-comments does not ask for the names, and drops them when a
// WordPress too old for `_fields` sends them anyway. The cache is kept apart.
func TestAnonymousCommentsNeverCarryIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := "," + r.URL.Query().Get("_fields") + ","
		for _, identity := range commenterIdentity {
			assert.NotContains(t, fields, ","+identity+",")
		}
		assert.Contains(t, fields, ",author,")
		_, _ = w.Write([]byte(`[{"id":5,"author":3,"author_name":"Jan","author_url":"https://jan.test",` +
			`"author_avatar_urls":{"96":"https://g.test/96"}}]`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(&config.Config{URL: server.URL, Timeout: 5, AnonymousComments: true})
	require.NoError(t, err)

	comments, err := client.GetComments()

	require.NoError(t, err)
	require.Len(t, comments, 1)
	assert.Equal(t, 3, comments[0].AuthorID)
	assert.Empty(t, comments[0].Author)
	assert.Empty(t, comments[0].AuthorURL)
	assert.Empty(t, comments[0].AuthorAvatar)

	attributed, err := NewClient(&config.Config{URL: server.URL})
	require.NoError(t, err)
	assert.NotEqual(t, attributed.commentsCacheKey(), client.commentsCacheKey())
}
