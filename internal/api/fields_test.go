package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tradik/wpexporter/pkg/models"
)

// fieldsFixture has every kind of field the list must handle.
type fieldsFixture struct {
	ID      int    `json:"id"`
	Title   string `json:"title,omitempty"`
	Skipped string `json:"-"`
	Plain   string
}

func TestFieldNamesFollowTheDecodingType(t *testing.T) {
	assert.Equal(t, []string{"id", "title"}, fieldNames[fieldsFixture]())
	assert.Equal(t, "_fields=id,title", fieldsOf[fieldsFixture]())
	assert.Equal(t, "_fields=id", fieldsParam([]string{"id", "title"}, "title"))
	assert.Contains(t, fieldNames[models.WordPressPost](), "_links")
}

// Every walk of a WordPress collection names the fields it reads.
func TestWalksAskForTheirFields(t *testing.T) {
	for _, name := range []string{"posts", "pages", "custom", "media", "cats", "tags", "users", "comments",
		"posts checkpoint", "pages checkpoint", "media checkpoint"} {
		t.Run(name, func(t *testing.T) {
			asked := ""
			client := newCommentsClient(t, func(w http.ResponseWriter, r *http.Request) {
				asked = r.URL.Query().Get("_fields")
				_, _ = w.Write([]byte(`[]`))
			})

			_, err := walks[name].run(client)

			require.NoError(t, err)
			assert.Contains(t, asked, "id")
		})
	}
}
