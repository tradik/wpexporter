package models

import "testing"

// SiteMarketing.IsEmpty is true only when no field carries anything, whichever one it is.
func TestSiteMarketingIsEmpty(t *testing.T) {
	if !(SiteMarketing{}).IsEmpty() {
		t.Error("zero value should be empty")
	}

	filled := map[string]SiteMarketing{
		"verification": {Verification: map[string]string{"google": "x"}},
		"social":       {SocialProfiles: map[string]string{"x": "https://x.com/a"}},
		"colors":       {Colors: map[string]string{"primary": "#112233"}},
		"og site name": {OGSiteName: "Site"},
		"og image":     {OGImage: "https://example.com/i.png"},
		"twitter":      {TwitterSite: "@site"},
		"favicon":      {Favicon: "/f.ico"},
		"apple icon":   {AppleTouchIcon: "/a.png"},
		"logo":         {Logo: "/l.svg"},
		"theme color":  {ThemeColor: "#fff"},
	}
	for name, m := range filled {
		if m.IsEmpty() {
			t.Errorf("%s: a filled field must make the value non-empty", name)
		}
	}
}
