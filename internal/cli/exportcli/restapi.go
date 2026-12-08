package exportcli

// What the site's API turned out to be (#66, #68).
//
// Two facts about a site change the shape of everything that follows and belong
// in the report rather than in the reader's guesswork: a REST API that answers
// only at `?rest_route=`, and a WordPress old enough to have no content API at
// all. Neither is a gap — nothing was skipped for them — but an export that
// came back thin because of one of them looks identical to an empty site, and
// that silence is what #68 was reported as.
//
// Both are learned lazily, while fetching: the first is a spelling the run
// switched to and carried on with, the second is the reason it could not. So
// the notice is collected after the collections have been asked for, said once
// on the console, and written to metadata.json where a scrolled console cannot
// lose it.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tradik/wpexporter/internal/api"
	"github.com/tradik/wpexporter/internal/config"
)

// restRouteNotice is what the run says about a site serving its API at
// ?rest_route= — the address in the report is not the one a reader would try by
// hand.
//
// It states the spelling and stops. Its first draft ended "the export used it
// and is complete", which the whole rest of the report is entitled to
// contradict: the collections below it say what was read and what was not, and
// a note has no business summarizing them (#66).
const restRouteNotice = "This site serves its REST API at /?rest_route= rather than /wp-json/ — " +
	"the fallback spelling WordPress uses when permalinks are plain or a plugin hides the " +
	"pretty route. The addresses this export was read from are not the ones /wp-json/ would show."

// noteSiteAPI records, at most once, what the client learned about this site's
// REST API. It is called after the collections rather than before them because
// nothing is probed until a request actually fails.
func noteSiteAPI(client *api.Client, notices *[]string) {
	noteOnce(notices, siteAPINotice(client))
	// A site that prints output before its REST documents is read all the
	// same, and told so once (#92).
	noteOnce(notices, client.PrefixNotice())
}

// noteOnce records and prints a notice the run has not given yet. An empty
// notice is none.
func noteOnce(notices *[]string, notice string) {
	if notice == "" || slices.Contains(*notices, notice) {
		return
	}

	*notices = append(*notices, notice)
	logf("\n%s\n", notice)
}

// siteAPINotice is the sentence this site earned, or none at all — which is the
// answer for nearly every site, and the one that costs nothing.
func siteAPINotice(client *api.Client) string {
	switch {
	case client.RestAPIAbsent():
		return api.RestAPINotice()
	case client.UsesRestRouteFallback():
		return restRouteNotice
	default:
		return ""
	}
}

// fallBackToFeed turns on feed recovery for a site that has no content API.
//
// --from-sitemap is normally the operator saying they already know the API is
// not answering (#40). On a WordPress older than the content API there is
// nothing for them to have known in advance, and the alternative is an export
// of nothing at all, so the run turns it on for itself (#68). Every other site
// is left exactly as the operator asked for it.
func fallBackToFeed(client *api.Client, cfg *config.Config) {
	if !client.RestAPIAbsent() || cfg.FromSitemap || cfg.NoInventoryCheck {
		return
	}

	cfg.FromSitemap = true
	logln("Reading the site's feed instead — there is no content API to read (--from-sitemap).")
}

// noteUnreadSitemaps records the sitemap-index children a bound kept this run
// from reading.
//
// The inventory decides what the export is reported as missing (#40) and, on a
// site with no content API, what it fetches at all (#68). A bound that silently
// halved it would make every count downstream wrong while looking exactly like
// a count that was right — so the run names the documents it did not open.
func noteUnreadSitemaps(client *api.Client, notices *[]string) {
	unread := client.UnreadSitemaps()
	if len(unread) == 0 {
		return
	}

	notice := fmt.Sprintf("--max-sitemap-documents stopped this run from reading %d sitemap "+
		"document(s); the addresses they list are not counted here: %s",
		len(unread), strings.Join(unread, ", "))

	*notices = append(*notices, notice)
	logf("\n%s\n", notice)
}
