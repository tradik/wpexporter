package models

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"
)

// WordPressTime is a custom time type that can handle WordPress date formats
type WordPressTime struct {
	time.Time
}

// UnmarshalJSON implements json.Unmarshaler for WordPressTime
func (wt *WordPressTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	// Try different WordPress date formats
	formats := []string{
		"2006-01-02T15:04:05",       // WordPress format without timezone
		"2006-01-02T15:04:05Z",      // ISO format with Z
		"2006-01-02T15:04:05-07:00", // ISO format with timezone offset
		"2006-01-02T15:04:05+00:00", // ISO format with UTC offset
		time.RFC3339,                // Standard RFC3339
		time.RFC3339Nano,            // RFC3339 with nanoseconds
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			wt.Time = t
			return nil
		}
	}

	// Default to current time if parsing fails
	wt.Time = time.Now()
	return nil
}

// HreflangLink represents a single hreflang alternate link
type HreflangLink struct {
	Lang string `json:"lang"`
	Href string `json:"href"`
}

// SEOData holds extracted SEO metadata from page crawling.
//
// The named fields are the ones a static site generator reads directly. Meta
// carries everything else the page declared: plugins and themes put real
// information in tags nobody anticipated, and an export that drops them loses
// it silently.
type SEOData struct {
	Title            string         `json:"seo_title,omitempty"`
	MetaDescription  string         `json:"meta_description,omitempty"`
	MetaKeywords     string         `json:"meta_keywords,omitempty"`
	Robots           string         `json:"robots,omitempty"`
	OGTitle          string         `json:"og_title,omitempty"`
	OGDescription    string         `json:"og_description,omitempty"`
	OGImage          string         `json:"og_image,omitempty"`
	OGType           string         `json:"og_type,omitempty"`
	OGURL            string         `json:"og_url,omitempty"`
	OGSiteName       string         `json:"og_site_name,omitempty"`
	OGLocale         string         `json:"og_locale,omitempty"`
	TwitterCard      string         `json:"twitter_card,omitempty"`
	TwitterTitle     string         `json:"twitter_title,omitempty"`
	TwitterDesc      string         `json:"twitter_description,omitempty"`
	TwitterImage     string         `json:"twitter_image,omitempty"`
	TwitterSite      string         `json:"twitter_site,omitempty"`
	ArticlePublished string         `json:"article_published_time,omitempty"`
	ArticleModified  string         `json:"article_modified_time,omitempty"`
	ArticleAuthor    string         `json:"article_author,omitempty"`
	ArticleSection   string         `json:"article_section,omitempty"`
	CanonicalURL     string         `json:"canonical_url,omitempty"`
	Lang             string         `json:"lang,omitempty"`
	Hreflangs        []HreflangLink `json:"hreflangs,omitempty"`
	// Meta holds every other meta tag the page declared, keyed by its name or
	// property attribute.
	Meta map[string]string `json:"meta,omitempty"`
	// JSONLD holds the raw application/ld+json blocks. Rank Math and Yoast emit
	// structured data there that appears in no meta tag.
	JSONLD []string `json:"json_ld,omitempty"`
}

// Analytics holds tracking identifiers found in a site's pages. They are a
// property of the site rather than of any one post, and an operator rebuilding
// elsewhere needs them to carry the same measurement over.
// SiteMarketing carries the site-level SEO/marketing wiring a migration has to
// re-create: search-console ownership proofs, social identity and defaults, and
// the brand assets a target platform asks for. Everything is best-effort — a field
// absent from the home page is omitted rather than invented.
type SiteMarketing struct {
	// Verification holds ownership-proof tokens keyed by their meta name, e.g.
	// "google-site-verification", "facebook-domain-verification", "msvalidate.01",
	// "yandex-verification".
	Verification map[string]string `json:"verification,omitempty"`
	// SocialProfiles lists profile URLs found in the page's header/footer, keyed by
	// network ("facebook", "instagram", "linkedin", "youtube", "x", "tiktok").
	SocialProfiles map[string]string `json:"social_profiles,omitempty"`
	// OGSiteName, OGImage and TwitterSite are the site-wide social defaults.
	OGSiteName  string `json:"og_site_name,omitempty"`
	OGImage     string `json:"og_image,omitempty"`
	TwitterSite string `json:"twitter_site,omitempty"`
	// Favicon, AppleTouchIcon and Logo are brand assets declared in the document
	// head (<link rel="icon">, <link rel="apple-touch-icon">, JSON-LD/og logo).
	Favicon        string `json:"favicon,omitempty"`
	AppleTouchIcon string `json:"apple_touch_icon,omitempty"`
	Logo           string `json:"logo,omitempty"`
	// ThemeColor is the browser UI color declared by <meta name="theme-color">.
	ThemeColor string `json:"theme_color,omitempty"`
	// Colors is the theme's palette by role ("primary", "secondary", "accent",
	// "text", "background", "link"), read from the CSS custom properties the
	// page declares. A migration that carries the content and loses the colors
	// arrives in the target's defaults; these are what the site actually used
	// (#27).
	Colors map[string]string `json:"colors,omitempty"`
}

// IsEmpty reports whether nothing was detected, so the export can omit the object
// rather than emit one full of empty fields.
func (m SiteMarketing) IsEmpty() bool {
	return len(m.Verification) == 0 && len(m.SocialProfiles) == 0 && len(m.Colors) == 0 &&
		m.OGSiteName == "" && m.OGImage == "" && m.TwitterSite == "" &&
		m.Favicon == "" && m.AppleTouchIcon == "" && m.Logo == "" && m.ThemeColor == ""
}

type Analytics struct {
	GA4                 []string `json:"ga4,omitempty"`                   // G-XXXXXXXXXX
	UniversalAnalytics  []string `json:"universal_analytics,omitempty"`   // UA-XXXXXX-Y
	GoogleTagManager    []string `json:"google_tag_manager,omitempty"`    // GTM-XXXXXXX
	GoogleAdsConversion []string `json:"google_ads_conversion,omitempty"` // AW-XXXXXXXXX
	MetaPixel           []string `json:"meta_pixel,omitempty"`
	HotjarSiteID        []string `json:"hotjar_site_id,omitempty"`
	ClarityProjectID    []string `json:"clarity_project_id,omitempty"`
	LinkedInPartnerID   []string `json:"linkedin_partner_id,omitempty"`
	TikTokPixel         []string `json:"tiktok_pixel,omitempty"`
}

// WordPressMenu is a navigation menu and its items.
//
// Menu structure is the one part of a site that cannot be reconstructed from the
// content afterwards: nothing in a post records which menu it belonged to, in
// what order, or under what label.
type WordPressMenu struct {
	ID          int                 `json:"id"`
	Name        string              `json:"name"`
	Slug        string              `json:"slug"`
	Description string              `json:"description,omitempty"`
	Locations   []string            `json:"locations,omitempty"`
	Items       []WordPressMenuItem `json:"items"`
}

// WordPressMenuItem is one entry in a navigation menu.
type WordPressMenuItem struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Parent      int      `json:"parent"`
	Order       int      `json:"order"`
	Type        string   `json:"type"`             // taxonomy, post_type, custom
	Object      string   `json:"object,omitempty"` // category, page, …
	ObjectID    int      `json:"object_id,omitempty"`
	Target      string   `json:"target,omitempty"`
	Description string   `json:"description,omitempty"`
	Classes     []string `json:"classes,omitempty"`
}

// WordPressPost represents a WordPress post or page
type WordPressPost struct {
	ID          int           `json:"id"`
	Date        WordPressTime `json:"date"`
	DateGMT     WordPressTime `json:"date_gmt"`
	GUID        GUID          `json:"guid"`
	Modified    WordPressTime `json:"modified"`
	ModifiedGMT WordPressTime `json:"modified_gmt"`
	Slug        string        `json:"slug"`
	Status      string        `json:"status"`
	Type        string        `json:"type"`
	Link        string        `json:"link"`
	// Parent is the page this one hangs under, 0 for a top-level document.
	// WordPress page URLs are hierarchical, so a slug alone does not identify a
	// page: two branches of the tree may use the same one (#38).
	Parent        int                    `json:"parent"`
	Title         RenderedContent        `json:"title"`
	Content       RenderedContent        `json:"content"`
	Excerpt       RenderedContent        `json:"excerpt"`
	Author        int                    `json:"author"`
	FeaturedMedia int                    `json:"featured_media"`
	CommentStatus string                 `json:"comment_status"`
	PingStatus    string                 `json:"ping_status"`
	Sticky        bool                   `json:"sticky"`
	Template      string                 `json:"template"`
	Format        string                 `json:"format"`
	Meta          map[string]interface{} `json:"meta"`
	Categories    []int                  `json:"categories"`
	Tags          []int                  `json:"tags"`
	Links         Links                  `json:"_links"`
	SEO           SEOData                `json:"seo,omitempty"`
}

// QueryOnlyAddress reports whether a permalink's meaning lives entirely in its
// query string.
//
// WordPress publishes an entry of a post type registered without a rewrite rule
// at /?modula-gallery=1289, and every document on a site left on plain
// permalinks at /?p=123. The path of such an address is the site root, so every
// consumer that routes on paths reads the document as the front page (#78).
//
// The front page's own "/" is not one of these: it carries no query, and it is
// a real address rather than a missing one.
func QueryOnlyAddress(link string) bool {
	parsed, err := url.Parse(link)
	if err != nil {
		return false
	}

	return parsed.RawQuery != "" && strings.Trim(parsed.Path, "/") == ""
}

// WordPressMedia represents a WordPress media item
type WordPressMedia struct {
	ID            int             `json:"id"`
	Date          WordPressTime   `json:"date"`
	DateGMT       WordPressTime   `json:"date_gmt"`
	GUID          GUID            `json:"guid"`
	Modified      WordPressTime   `json:"modified"`
	ModifiedGMT   WordPressTime   `json:"modified_gmt"`
	Slug          string          `json:"slug"`
	Status        string          `json:"status"`
	Type          string          `json:"type"`
	Link          string          `json:"link"`
	Title         RenderedContent `json:"title"`
	Author        int             `json:"author"`
	CommentStatus string          `json:"comment_status"`
	PingStatus    string          `json:"ping_status"`
	Template      string          `json:"template"`
	Meta          interface{}     `json:"meta"`
	Description   RenderedContent `json:"description"`
	Caption       RenderedContent `json:"caption"`
	AltText       string          `json:"alt_text"`
	MediaType     string          `json:"media_type"`
	MimeType      string          `json:"mime_type"`
	MediaDetails  MediaDetails    `json:"media_details"`
	Post          int             `json:"post"`
	SourceURL     string          `json:"source_url"`
	Links         Links           `json:"_links"`
}

// WordPressCategory represents a WordPress category
type WordPressCategory struct {
	ID          int         `json:"id"`
	Count       int         `json:"count"`
	Description string      `json:"description"`
	Link        string      `json:"link"`
	Name        string      `json:"name"`
	Slug        string      `json:"slug"`
	Taxonomy    string      `json:"taxonomy"`
	Parent      int         `json:"parent"`
	Meta        interface{} `json:"meta"` // Can be array or object depending on WP config
	Links       Links       `json:"_links"`
}

// WordPressTag represents a WordPress tag
type WordPressTag struct {
	ID          int         `json:"id"`
	Count       int         `json:"count"`
	Description string      `json:"description"`
	Link        string      `json:"link"`
	Name        string      `json:"name"`
	Slug        string      `json:"slug"`
	Taxonomy    string      `json:"taxonomy"`
	Meta        interface{} `json:"meta"` // Can be array or object depending on WP config
	Links       Links       `json:"_links"`
}

// WordPressUser represents a WordPress user
type WordPressUser struct {
	ID          int               `json:"id"`
	Name        string            `json:"name"`
	URL         string            `json:"url"`
	Description string            `json:"description"`
	Link        string            `json:"link"`
	Slug        string            `json:"slug"`
	AvatarURLs  map[string]string `json:"avatar_urls"`
	Meta        interface{}       `json:"meta"` // Can be array or object depending on WP config
	Links       Links             `json:"_links"`
}

// WordPressComment is one reader comment on a post, a page or a custom type
// entry (#35).
//
// Comments are the part of a site nobody can rewrite: they are what readers
// said, dated, threaded and attributed. A migration that leaves them behind
// loses the only content the site owner did not author — so they ship like
// posts and pages, and PostURL carries the address of the page they belong to,
// which is what a target system keys them by (WordPress post IDs mean nothing
// after a migration).
type WordPressComment struct {
	ID     int `json:"id"`
	Post   int `json:"post"`
	Parent int `json:"parent"`
	// PostURL is the commented page's address, root-relativized with
	// --link-style root exactly like the post's own link.
	PostURL string `json:"post_url,omitempty"`
	// AuthorID is the commenter's WordPress user id, 0 for a guest. It is what
	// tells the site owner's replies from readers': a display name changes, and
	// a reader can type anybody's (#92).
	AuthorID     int           `json:"author_id"`
	Author       string        `json:"author"`
	AuthorURL    string        `json:"author_url,omitempty"`
	AuthorAvatar string        `json:"author_avatar,omitempty"`
	Date         WordPressTime `json:"date"`
	DateGMT      WordPressTime `json:"date_gmt"`
	// Content is the rendered comment body as WordPress serves it (HTML).
	Content string `json:"content"`
	Status  string `json:"status"`
	Type    string `json:"type,omitempty"`
	Link    string `json:"link,omitempty"`
}

// Anonymize removes what says who a commenter is — the name, the address and
// the avatar — and keeps the user id, which names an account rather than a
// person (--anonymous-comments, #92).
func (c *WordPressComment) Anonymize() {
	c.Author, c.AuthorURL, c.AuthorAvatar = "", "", ""
}

// RenderedContent represents rendered WordPress content
type RenderedContent struct {
	Rendered  string `json:"rendered"`
	Protected bool   `json:"protected,omitempty"`
}

// GUID represents a WordPress GUID
type GUID struct {
	Rendered string `json:"rendered"`
}

// MediaDetails represents WordPress media details
type MediaDetails struct {
	Width     interface{}            `json:"width,omitempty"`
	Height    interface{}            `json:"height,omitempty"`
	File      string                 `json:"file,omitempty"`
	Sizes     map[string]MediaSize   `json:"sizes,omitempty"`
	ImageMeta map[string]interface{} `json:"image_meta,omitempty"`
	Length    interface{}            `json:"length,omitempty"`
	Filesize  interface{}            `json:"filesize,omitempty"`
}

// MediaSize represents a WordPress media size
type MediaSize struct {
	File      string      `json:"file"`
	Width     interface{} `json:"width"`
	Height    interface{} `json:"height"`
	MimeType  string      `json:"mime_type"`
	SourceURL string      `json:"source_url"`
}

// Links represents WordPress API links
type Links struct {
	Self               []Link `json:"self,omitempty"`
	Collection         []Link `json:"collection,omitempty"`
	About              []Link `json:"about,omitempty"`
	Author             []Link `json:"author,omitempty"`
	Replies            []Link `json:"replies,omitempty"`
	VersionHistory     []Link `json:"version-history,omitempty"`
	PredecessorVersion []Link `json:"predecessor-version,omitempty"`
	WPFeaturedmedia    []Link `json:"wp:featuredmedia,omitempty"`
	WPAttachment       []Link `json:"wp:attachment,omitempty"`
	WPTerm             []Link `json:"wp:term,omitempty"`
	Curies             []Link `json:"curies,omitempty"`
}

// Link represents a WordPress API link
type Link struct {
	Href string `json:"href"`
}

// ExportData represents the complete export data structure
type ExportData struct {
	Site       SiteInfo             `json:"site"`
	Posts      []WordPressPost      `json:"posts"`
	Pages      []WordPressPost      `json:"pages"`
	Products   []WooCommerceProduct `json:"products,omitempty"`
	Media      []WordPressMedia     `json:"media"`
	Categories []WordPressCategory  `json:"categories"`
	Tags       []WordPressTag       `json:"tags"`
	Users      []WordPressUser      `json:"users"`
	Menus      []WordPressMenu      `json:"menus,omitempty"`
	// Comments carries every reader comment the site let us read, across all
	// post types (#35).
	Comments []WordPressComment `json:"comments,omitempty"`
	// CustomTypes carries the entries of every custom post type discovered on
	// the site, one set per type (#28).
	CustomTypes []CustomTypeSet `json:"custom_types,omitempty"`
	Analytics   *Analytics      `json:"analytics,omitempty"`
	Marketing   *SiteMarketing  `json:"marketing,omitempty"`
	ExportedAt  time.Time       `json:"exported_at"`
	Stats       ExportStats     `json:"stats"`
}

// CustomTypeSet is one custom post type and everything published under it. The
// slug is the WordPress type name ("cpt_services"), Name its human label
// ("Services") and RestBase the collection it was fetched from.
type CustomTypeSet struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	RestBase string `json:"rest_base"`
	// HasArchive reports whether the type publishes a listing of its own, and
	// ArchiveLink is the address it publishes it at. Two types with the same
	// shape in metadata.json can have opposite truths — one serving /realizacje/
	// and one 404ing — and nothing here used to tell them apart (#64).
	HasArchive  bool            `json:"has_archive,omitempty"`
	ArchiveLink string          `json:"archive_link,omitempty"`
	Posts       []WordPressPost `json:"posts"`
}

// SiteInfo represents WordPress site information
type SiteInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	HomeURL     string `json:"home_url"`
	AdminEmail  string `json:"admin_email"`
	Timezone    string `json:"timezone"`
	DateFormat  string `json:"date_format"`
	TimeFormat  string `json:"time_format"`
	StartOfWeek int    `json:"start_of_week"`
	Language    string `json:"language"`
	// ShowOnFront is "page" when the home is a static page and "posts" when it
	// is the blog archive. Absent when it could not be worked out, so a
	// consumer can tell "there is no posts page" from "nobody looked" (#75).
	ShowOnFront string `json:"show_on_front,omitempty"`
	// FrontPage is the page published at the site root, when there is one.
	FrontPage *SitePage `json:"front_page,omitempty"`
	// PostsPage is where the blog archive lives, when the front page is static.
	PostsPage *SitePage `json:"posts_page,omitempty"`
}

// SitePage names one of the two pages WordPress's own settings point at.
//
// Both are needed: a migration that knows only "the home is static" still has
// to find which document that is, and a theme built from the wrong one loses
// the blog's layout — which is what #75 was reported as.
type SitePage struct {
	ID   int    `json:"id,omitempty"`
	Slug string `json:"slug,omitempty"`
	Link string `json:"link,omitempty"`
}

// ExportStats represents export statistics
type ExportStats struct {
	TotalPosts int `json:"total_posts"`
	TotalPages int `json:"total_pages"`
	// TotalCustomPosts counts entries of custom post types — a theme's
	// Services, Portfolio or Team entries are content the site published, and
	// an export that reported only posts and pages made their absence
	// invisible (#28).
	TotalCustomPosts int `json:"total_custom_posts"`
	TotalProducts    int `json:"total_products"`
	TotalMedia       int `json:"total_media"`
	// TotalComments counts the reader comments the export carries (#35).
	TotalComments   int `json:"total_comments"`
	TotalCategories int `json:"total_categories"`
	TotalTags       int `json:"total_tags"`
	TotalUsers      int `json:"total_users"`
	MediaDownloaded int `json:"media_downloaded"`
	BruteForceFound int `json:"brute_force_found"`
	// PagesWritten counts the page documents that reached disk. It is stated
	// separately from TotalPages because the two differing is the bug it was
	// added for: pages used to be written under their slug alone, so two pages
	// in different branches of the tree overwrote each other silently (#38).
	PagesWritten int `json:"pages_written,omitempty"`
	// Incomplete names the collections that could not be read to the end, with
	// the page they stopped at and why. Absent from a whole export; present in
	// metadata.json so a gap outlives the console line reporting it (#37).
	Incomplete []string `json:"incomplete,omitempty"`
	// RecoveredPosts counts records rebuilt from the site's feed because the
	// REST API served none. They are thinner than a REST payload — no IDs, no
	// terms, no featured image — so a consumer that needs to know says so by
	// reading this rather than by guessing (#40).
	RecoveredPosts int `json:"recovered_posts,omitempty"`
	// RecoveredPages counts the pages rebuilt by reading what the site
	// publishes, because it has no content API to read them from — a WordPress
	// older than 4.7. They carry title, address, SEO metadata and the rendered
	// body, and no IDs, terms, authors or dates (#68).
	RecoveredPages int `json:"recovered_pages,omitempty"`
	// EmptyPages names the pages whose body the REST API did not serve — a
	// front page built from theme sections, whose content is assembled at
	// render time and stored where the API cannot see it. The export is correct
	// and useless at once, and saying so is the only remedy it has (#46).
	EmptyPages []string `json:"empty_pages,omitempty"`
	// RemovedShortcodes names the unexpanded plugin calls stripped from the
	// documents, with counts. Their plugins do not render over REST, so what
	// the API served was their source text rather than their output — a map, a
	// calendar or a gallery that has to be rebuilt on the other side (#47).
	RemovedShortcodes []string `json:"removed_shortcodes,omitempty"`
	// Uncovered is what the site's own sitemap and feed list that this export
	// does not carry, grouped by path. An export can otherwise only report what
	// it fetched, which is how a whole post type goes missing without a word
	// (#40).
	Uncovered []string `json:"uncovered,omitempty"`
	// PostLoopPages names the pages whose body renders an archive rather than
	// storing content — a /blog/ built from a page-builder element. They export
	// as nearly nothing through no fault of the exporter, and they collide with
	// the target's own listing, so they are stated rather than left to be found
	// by reading the built HTML (#41).
	PostLoopPages []string `json:"post_loop_pages,omitempty"`
	// Notices are the facts about the site itself that shaped this export
	// rather than any one collection: a WordPress older than the content API,
	// a REST API reachable only at ?rest_route=. They are not gaps — nothing
	// was skipped — but they explain a thin export, and a console line
	// scrolls away (#66, #68).
	Notices []string `json:"notices,omitempty"`
}

// WooCommerceProduct represents a WooCommerce product
type WooCommerceProduct struct {
	ID                int                `json:"id"`
	Name              string             `json:"name"`
	Slug              string             `json:"slug"`
	Permalink         string             `json:"permalink"`
	DateCreated       WordPressTime      `json:"date_created"`
	DateModified      WordPressTime      `json:"date_modified"`
	Type              string             `json:"type"`
	Status            string             `json:"status"`
	Featured          bool               `json:"featured"`
	CatalogVisibility string             `json:"catalog_visibility"`
	Description       string             `json:"description"`
	ShortDescription  string             `json:"short_description"`
	SKU               string             `json:"sku"`
	Price             string             `json:"price"`
	RegularPrice      string             `json:"regular_price"`
	SalePrice         string             `json:"sale_price"`
	OnSale            bool               `json:"on_sale"`
	Purchasable       bool               `json:"purchasable"`
	TotalSales        int                `json:"total_sales"`
	Virtual           bool               `json:"virtual"`
	Downloadable      bool               `json:"downloadable"`
	TaxStatus         string             `json:"tax_status"`
	TaxClass          string             `json:"tax_class"`
	ManageStock       bool               `json:"manage_stock"`
	StockQuantity     interface{}        `json:"stock_quantity"`
	StockStatus       string             `json:"stock_status"`
	Backorders        string             `json:"backorders"`
	BackordersAllowed bool               `json:"backorders_allowed"`
	BackOrdered       bool               `json:"backordered"`
	SoldIndividually  bool               `json:"sold_individually"`
	Weight            string             `json:"weight"`
	Dimensions        ProductDimensions  `json:"dimensions"`
	ShippingRequired  bool               `json:"shipping_required"`
	ShippingTaxable   bool               `json:"shipping_taxable"`
	ShippingClass     string             `json:"shipping_class"`
	ShippingClassID   int                `json:"shipping_class_id"`
	ReviewsAllowed    bool               `json:"reviews_allowed"`
	AverageRating     string             `json:"average_rating"`
	RatingCount       int                `json:"rating_count"`
	ParentID          int                `json:"parent_id"`
	PurchaseNote      string             `json:"purchase_note"`
	Categories        []ProductCategory  `json:"categories"`
	Tags              []ProductTag       `json:"tags"`
	Images            []ProductImage     `json:"images"`
	Attributes        []ProductAttribute `json:"attributes"`
	DefaultAttributes []ProductAttribute `json:"default_attributes"`
	Variations        []int              `json:"variations"`
	MetaData          []ProductMeta      `json:"meta_data"`
}

// ProductDimensions represents product dimensions
type ProductDimensions struct {
	Length string `json:"length"`
	Width  string `json:"width"`
	Height string `json:"height"`
}

// ProductCategory represents a product category
type ProductCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ProductTag represents a product tag
type ProductTag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ProductImage represents a product image
type ProductImage struct {
	ID           int           `json:"id"`
	Src          string        `json:"src"`
	Name         string        `json:"name"`
	Alt          string        `json:"alt"`
	DateCreated  WordPressTime `json:"date_created"`
	DateModified WordPressTime `json:"date_modified"`
}

// ProductAttribute represents a product attribute
type ProductAttribute struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Position  int      `json:"position"`
	Visible   bool     `json:"visible"`
	Variation bool     `json:"variation"`
	Options   []string `json:"options"`
}

// ProductMeta represents product metadata
type ProductMeta struct {
	ID    int         `json:"id"`
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}
