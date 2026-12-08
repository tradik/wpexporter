package api

// Reader comments (#35). WordPress serves them from /wp/v2/comments without
// authentication, but only the approved ones — which is exactly what a
// migration wants: pending and spam rows are moderation state, not content.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/tradik/wpexporter/internal/cache"
	"github.com/tradik/wpexporter/pkg/models"
)

// ErrCommentsNotAccessible reports that the site does not serve its comments
// over REST — the route is disabled or gated. Like menus, this is a normal
// outcome for some installations rather than a failure: the caller warns and
// carries on with the rest of the export.
var ErrCommentsNotAccessible = fmt.Errorf("comments are not readable over the REST API")

// ErrCommentsDisabled reports that the site has commenting switched off
// entirely — WordPress answers 403 rest_comment_disabled. It is told apart from
// ErrCommentsNotAccessible because the remedies differ: credentials open a
// gated route, and nothing opens a route to comments that do not exist.
var ErrCommentsDisabled = fmt.Errorf("the site has comments disabled")

// restCommentDisabledCode is WordPress's own name for "commenting is off".
const restCommentDisabledCode = "rest_comment_disabled"

// commentsPerPage is the maximum WordPress allows for one page of comments.
const commentsPerPage = 100

// restComment is the /wp/v2/comments payload. `status` is an edit-context
// field, so a public read leaves it empty — the collection lists approved
// comments only, which is what defaultCommentStatus records.
type restComment struct {
	ID     int `json:"id"`
	Post   int `json:"post"`
	Parent int `json:"parent"`
	// Author is the commenter's WordPress user id, 0 for a guest.
	Author     int                  `json:"author"`
	AuthorName string               `json:"author_name"`
	AuthorURL  string               `json:"author_url"`
	Date       models.WordPressTime `json:"date"`
	DateGMT    models.WordPressTime `json:"date_gmt"`
	Content    rendered             `json:"content"`
	Link       string               `json:"link"`
	Status     string               `json:"status"`
	Type       string               `json:"type"`
	AvatarURLs map[string]string    `json:"author_avatar_urls"`
}

// defaultCommentStatus is what an unauthenticated read implies: WordPress only
// lists approved comments to the public.
const defaultCommentStatus = "approved"

// commenterIdentity are the REST fields that say who a commenter is. With
// --anonymous-comments they are not requested at all, so the names never leave
// the site, let alone reach the cache or the export (#92).
var commenterIdentity = []string{"author_name", "author_url", "author_avatar_urls"}

// commentFields is the `_fields=` parameter for the comment walk.
func (c *Client) commentFields() string {
	if c.config.AnonymousComments {
		return fieldsParam(fieldNames[restComment](), commenterIdentity...)
	}

	return fieldsOf[restComment]()
}

// commentsCacheKey keeps anonymous and attributed walks apart, so a cache
// filled by one is never served to the other.
func (c *Client) commentsCacheKey() string {
	if c.config.AnonymousComments {
		return cache.GenerateAPIKey("comments_anonymous", 0)
	}

	return cache.GenerateAPIKey("comments", 0)
}

// GetComments retrieves every comment the site publishes, oldest first so a
// reply never precedes the comment it answers when the export is replayed.
//
// The walk ends on the page count the site states. WordPress drops the comments
// a visitor may not read — those on private, protected or trashed posts — after
// it has cut the page, so short and empty pages occur long before the end, and
// a walk that stopped at the first one lost every comment after it (#93). Only
// a site that states no page count is still read until a short page.
//
// It returns ErrCommentsNotAccessible when the route is switched off or gated,
// which some installations do; the export then continues without comments.
func (c *Client) GetComments() ([]models.WordPressComment, error) {
	cacheKey := c.commentsCacheKey()

	var cachedComments []models.WordPressComment
	if c.getFromCache(cacheKey, &cachedComments) {
		return cachedComments, nil
	}

	var all []models.WordPressComment
	pg := pager{endpoint: "comments"}

	for page := 1; ; page++ {
		if page > 1 {
			c.applyRateLimit()
		}

		batch, pages, err := c.fetchCommentsPage(page)
		if err != nil {
			return nil, err
		}
		if emptyEnds(len(batch), pages) {
			break
		}

		last, err := take(&pg, &all, batch, commentID, page, pages)
		if err != nil {
			return all, err
		}
		if last || (pages == 0 && len(batch) < commentsPerPage) {
			break
		}
	}

	// Threads only reconstruct in creation order: a reply carries its parent's
	// id, and a consumer inserting rows one by one needs the parent first.
	sort.SliceStable(all, func(i, j int) bool { return all[i].ID < all[j].ID })

	c.saveToCache(cacheKey, all)

	return all, nil
}

// fetchCommentsPage reads one page of the comment collection, and the page
// count the site states.
//
// The order is by id, not by date: comments imported in bulk share a date, and
// equal sort keys leave the database free to order them differently on each
// request, so pages could repeat some comments and skip others (#93). The id is
// unique, and it is creation order — the order a thread is rebuilt in.
func (c *Client) fetchCommentsPage(page int) ([]models.WordPressComment, int, error) {
	url := fmt.Sprintf("%s/comments?page=%d&per_page=%d&order=asc&orderby=id&%s",
		c.baseURL, page, commentsPerPage, c.commentFields())

	resp, err := c.httpClient.R().Get(url)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get comments page %d: %w", page, err)
	}

	switch resp.StatusCode() {
	case http.StatusOK:
	case http.StatusBadRequest:
		// Past the last page — WordPress answers rest_post_invalid_page_number.
		return nil, 0, nil
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return nil, 0, refusalReason(resp.Body())
	default:
		return nil, 0, fmt.Errorf("API returned status %d for comments page %d", resp.StatusCode(), page)
	}

	var restComments []restComment
	if err := c.decodeJSON(resp, &restComments); err != nil {
		return nil, 0, fmt.Errorf("failed to parse comments response: %w", err)
	}

	comments := make([]models.WordPressComment, 0, len(restComments))
	for _, rc := range restComments {
		comment := rc.toModel()
		if c.config.AnonymousComments {
			// A WordPress older than `_fields` answers in full all the same.
			comment.Anonymize()
		}
		comments = append(comments, comment)
	}

	return comments, pageCount(resp.Header()), nil
}

// refusalReason tells a switched-off comment system apart from a gated one, so
// the operator is not advised to authenticate against comments that do not
// exist. An unreadable body falls back to the general refusal.
func refusalReason(body []byte) error {
	var wpError struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &wpError); err == nil && wpError.Code == restCommentDisabledCode {
		return ErrCommentsDisabled
	}

	return ErrCommentsNotAccessible
}

// toModel converts one REST comment into the exported shape.
func (rc restComment) toModel() models.WordPressComment {
	status := rc.Status
	if status == "" {
		status = defaultCommentStatus
	}

	return models.WordPressComment{
		ID:           rc.ID,
		Post:         rc.Post,
		Parent:       rc.Parent,
		AuthorID:     rc.Author,
		Author:       rc.AuthorName,
		AuthorURL:    rc.AuthorURL,
		AuthorAvatar: largestAvatar(rc.AvatarURLs),
		Date:         rc.Date,
		DateGMT:      rc.DateGMT,
		Content:      rc.Content.Rendered,
		Status:       status,
		Type:         rc.Type,
		Link:         rc.Link,
	}
}

// largestAvatar picks the biggest gravatar rendition WordPress offers, keyed by
// pixel size ("24", "48", "96"). A target site scales it down; it cannot invent
// pixels the export did not carry.
func largestAvatar(urls map[string]string) string {
	best, bestSize := "", -1
	for size, u := range urls {
		if u == "" {
			continue
		}
		n := 0
		if _, err := fmt.Sscanf(size, "%d", &n); err != nil {
			continue
		}
		if n > bestSize {
			best, bestSize = u, n
		}
	}

	return best
}
