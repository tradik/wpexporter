package api

// The failure paths of the walks behind --resume: each collection carries its
// own copy of the loop, so each is held to the same contract.

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/internal/checkpoint"
)

// checkpointWalk describes one resumable collection.
type checkpointWalk struct {
	name string
	// run walks the collection and returns how many records it read.
	run func(*Client, *checkpoint.State, ProgressCallback) (int, error)
	// completed reports whether the state marks the collection finished.
	completed func(*checkpoint.State) bool
	// recordsError is false for products, whose failures are not stored.
	recordsError bool
}

func checkpointWalks() []checkpointWalk {
	return []checkpointWalk{
		{"posts", func(c *Client, s *checkpoint.State, p ProgressCallback) (int, error) {
			r, err := c.GetPostsWithCheckpoint(s, p)
			return len(r), err
		}, (*checkpoint.State).IsPostsCompleted, true},
		{"pages", func(c *Client, s *checkpoint.State, p ProgressCallback) (int, error) {
			r, err := c.GetPagesWithCheckpoint(s, p)
			return len(r), err
		}, (*checkpoint.State).IsPagesCompleted, true},
		{"products", func(c *Client, s *checkpoint.State, p ProgressCallback) (int, error) {
			r, err := c.GetProductsWithCheckpoint(s, p)
			return len(r), err
		}, (*checkpoint.State).IsProductsCompleted, false},
		{"media", func(c *Client, s *checkpoint.State, p ProgressCallback) (int, error) {
			r, err := c.GetMediaWithCheckpoint(s, p)
			return len(r), err
		}, (*checkpoint.State).IsMediaCompleted, true},
	}
}

// answering serves one fixed status and body on every route.
func answering(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// TestCheckpointWalksReportTransportErrors: an unreachable site fails the walk
// and, where the walk keeps one, is written to the state.
func TestCheckpointWalksReportTransportErrors(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			state := freshState(t)

			_, err := w.run(deadClient(t), state, nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "failed to")
			assert.Equal(t, w.recordsError, state.LastError != "")
			assert.False(t, w.completed(state))
		})
	}
}

// TestCheckpointWalksEndOnA400: WordPress answers 400 for a page past the end,
// which finishes the collection rather than failing it.
func TestCheckpointWalksEndOnA400(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			client := newRetryingClient(t, 0, answering(http.StatusBadRequest, `{}`))
			state := freshState(t)

			count, err := w.run(client, state, nil)

			require.NoError(t, err)
			assert.Zero(t, count)
			assert.True(t, w.completed(state))
		})
	}
}

// TestCheckpointWalksFailOnServerErrors: a 500 stops the walk with the status
// in the error and the collection unfinished.
func TestCheckpointWalksFailOnServerErrors(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			client := newRetryingClient(t, 0, answering(http.StatusInternalServerError, `{}`))
			state := freshState(t)

			_, err := w.run(client, state, nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "500")
			assert.Equal(t, w.recordsError, state.LastError != "")
			assert.False(t, w.completed(state))
		})
	}
}

// TestCheckpointWalksFailOnUnreadableBodies: a 200 that is not a list ends the
// walk with an error, and media says how far it got.
func TestCheckpointWalksFailOnUnreadableBodies(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			client := newRetryingClient(t, 0, answering(http.StatusOK, `{"not":"a list"}`))
			state := freshState(t)

			_, err := w.run(client, state, nil)

			require.Error(t, err)
			assert.False(t, w.completed(state))

			var partial *PartialError
			assert.Equal(t, w.name == "media", errors.As(err, &partial))
		})
	}
}

// TestCheckpointWalksStopWhenProgressCannotBeSaved: a failing save after a page
// stops the walk, for every collection.
func TestCheckpointWalksStopWhenProgressCannotBeSaved(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			client, _ := pagedSite(t, w.name, 5)

			_, err := w.run(client, freshState(t), func() error { return errors.New("disk full") })

			require.Error(t, err)
			assert.Contains(t, err.Error(), "failed to save checkpoint")
		})
	}
}

// TestCheckpointWalksSaveAfterEveryPageAndAtTheEnd: one callback per page read
// plus one when the collection is marked finished.
func TestCheckpointWalksSaveAfterEveryPageAndAtTheEnd(t *testing.T) {
	for _, w := range checkpointWalks() {
		t.Run(w.name, func(t *testing.T) {
			client, _ := pagedSite(t, w.name, 5)
			state := freshState(t)
			saves := 0

			count, err := w.run(client, state, func() error { saves++; return nil })

			require.NoError(t, err)
			assert.Equal(t, 5, count)
			assert.Equal(t, 2, saves)
			assert.True(t, w.completed(state))
		})
	}
}
