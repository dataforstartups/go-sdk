package dataforstartups

// Known dataset slugs served by the DataForStartups API.
const (
	DatasetStartupDirectories = "startup-directories"
	DatasetMCPDirectories     = "mcp-directories"
	DatasetDesignDirectories  = "design-directories"
	DatasetMacAppDirectories  = "mac-app-directories"
	DatasetXLaunches          = "x-launches"
	DatasetStartupCredits     = "startup-credits"
	DatasetOSSPerks           = "oss-perks"
	DatasetAmbassadorPrograms = "ambassador-programs"
	DatasetFounderPosts       = "founder-posts"
	DatasetUGCPosts           = "ugc-posts"
	DatasetAngelInvestors     = "angel-investors"
)

// SchemaFamily identifies the row shape of a dataset. The API can add new ones, which
// arrive as their plain value.
type SchemaFamily string

const (
	SchemaFamilyDirectory  SchemaFamily = "directory"
	SchemaFamilyXLaunch    SchemaFamily = "x_launch"
	SchemaFamilyPerk       SchemaFamily = "perk"
	SchemaFamilyAmbassador SchemaFamily = "ambassador"
	SchemaFamilyPost       SchemaFamily = "post"
	SchemaFamilyUGC        SchemaFamily = "ugc"
	SchemaFamilyAngel      SchemaFamily = "angel"
)

// Access says which plans can read all of a dataset. The API can add new values, which
// arrive as they are.
type Access string

const (
	// AccessFree datasets are open to every plan, within its rows of the month.
	AccessFree Access = "free"
	// AccessPaid datasets give the Free plan 25 rows.
	AccessPaid Access = "paid"
)

// ExportFormat specifies the output format for a dataset export.
type ExportFormat string

const (
	ExportFormatCSV  ExportFormat = "csv"
	ExportFormatJSON ExportFormat = "json"
)

// DatasetSummary represents a single entry from GET /v1/datasets.
type DatasetSummary struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	SchemaFamily SchemaFamily `json:"schema_family"`
	Access       Access       `json:"access"`
	Fields       []string     `json:"fields"`
	UpdatedAt    string       `json:"updated_at"`
}

type listDatasetsResponse struct {
	Datasets []DatasetSummary `json:"datasets"`
}

// FieldDescriptor describes one queryable/filterable field on a dataset.
type FieldDescriptor struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Values      []string `json:"values,omitempty"`
	Description string   `json:"description"`
}

// DatasetDescription is returned by GET /v1/datasets/{dataset}.
type DatasetDescription struct {
	Dataset      string            `json:"dataset"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	SchemaFamily SchemaFamily      `json:"schema_family"`
	Access       Access            `json:"access"`
	UpdatedAt    string            `json:"updated_at"`
	Fields       []FieldDescriptor `json:"fields"`
}

// QueryRequest is the request payload for POST /v1/datasets/{dataset}/query.
type QueryRequest struct {
	Filters map[string]any `json:"filters,omitempty"`
	Sort    string         `json:"sort,omitempty"`
	Limit   int            `json:"limit,omitempty"`
	Cursor  string         `json:"cursor,omitempty"`
}

// Row is a generic dataset row returned by QueryDataset and QueryAll.
type Row map[string]any

// TypedQueryResponse is one page of POST /v1/datasets/{dataset}/query with rows of type T.
//
// A page can have fewer rows than the limit and still have a NextCursor. That happens when
// the rows of the month run out: the next call then fails with "row_limit_reached".
type TypedQueryResponse[T any] struct {
	Rows       []T     `json:"rows"`
	NextCursor *string `json:"next_cursor"`
	// PreviewLimited is true when the Free plan sees only 25 rows of this dataset.
	PreviewLimited bool `json:"preview_limited,omitempty"`
}

// Query responses, by the kind of row they hold.
type (
	QueryResponse            = TypedQueryResponse[Row]
	DirectoriesQueryResponse = TypedQueryResponse[DirectoryRow]
	XLaunchesQueryResponse   = TypedQueryResponse[XLaunchRow]
	PerksQueryResponse       = TypedQueryResponse[PerkRow]
	AmbassadorsQueryResponse = TypedQueryResponse[AmbassadorRow]
	PostsQueryResponse       = TypedQueryResponse[PostRow]
	UGCQueryResponse         = TypedQueryResponse[UGCRow]
	AngelsQueryResponse      = TypedQueryResponse[AngelRow]
)

// DirectoryRow represents a row in a directory-family dataset
// (startup-directories, mcp-directories, design-directories, mac-app-directories).
type DirectoryRow struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	URL                 string   `json:"url"`
	SubmitURL           *string  `json:"submit_url"`
	Dataset             string   `json:"dataset"`
	Kind                string   `json:"kind"`
	SubmitVia           string   `json:"submit_via"`
	Cost                string   `json:"cost"`
	PriceUSD            *float64 `json:"price_usd"`
	LinkRel             string   `json:"link_rel"`
	RequiresAccount     *bool    `json:"requires_account"`
	RequiresBacklink    *bool    `json:"requires_backlink"`
	Requirements        *string  `json:"requirements"`
	Status              string   `json:"status"`
	LastVerified        string   `json:"last_verified"`
	Notes               *string  `json:"notes"`
	DomainRating        *int     `json:"domain_rating"`
	MonthlyVisits       *int     `json:"monthly_visits"`
	Category            *string  `json:"category"`
	CostText            *string  `json:"cost_text"`
	PreviousMonthVisits *int     `json:"previous_month_visits"`
	TwoMonthsAgoVisits  *int     `json:"two_months_ago_visits"`
	TrafficMonth        *string  `json:"traffic_month"`
	TrafficTrendPct     *float64 `json:"traffic_trend_pct"`
	AITrafficPct        *float64 `json:"ai_traffic_pct"`
	TopCountry          *string  `json:"top_country"`
	GlobalRank          *int     `json:"global_rank"`
	MetricsFor          *string  `json:"metrics_for"`
}

// XLaunchRow represents a row in the x-launches dataset.
type XLaunchRow struct {
	ID              string   `json:"id"`
	Dataset         string   `json:"dataset,omitempty"`
	Product         *string  `json:"product"`
	Company         *string  `json:"company"`
	Handle          string   `json:"handle"`
	PostURL         string   `json:"post_url"`
	Text            string   `json:"text"`
	FirstLine       *string  `json:"first_line"`
	Category        string   `json:"category"`
	LaunchType      *string  `json:"launch_type"`
	HookType        *string  `json:"hook_type"`
	PostedBy        *string  `json:"posted_by"`
	PostedOn        string   `json:"posted_on"`
	Language        *string  `json:"language"`
	Likes           int      `json:"likes"`
	Views           int      `json:"views"`
	Bookmarks       int      `json:"bookmarks"`
	Replies         int      `json:"replies"`
	Reposts         int      `json:"reposts"`
	Quotes          int      `json:"quotes"`
	Followers       *int     `json:"followers"`
	VSUsual         *float64 `json:"vs_usual"`
	HasVideo        bool     `json:"has_video"`
	MediaType       *string  `json:"media_type"`
	VideoURL        *string  `json:"video_url"`
	VideoSeconds    *int     `json:"video_seconds"`
	VideoStyle      *string  `json:"video_style"`
	VideoShows      *string  `json:"video_shows"`
	HasSpeech       *bool    `json:"has_speech"`
	ShowsProduct    *bool    `json:"shows_product"`
	Transcript      *string  `json:"transcript"`
	OnScreenText    *string  `json:"on_screen_text"`
	LikelyPaidViews *bool    `json:"likely_paid_views"`
	LastVerified    string   `json:"last_verified"`
}

// PerkRow represents a row in a perk-family dataset (startup-credits, oss-perks).
type PerkRow struct {
	ID              string  `json:"id"`
	Dataset         string  `json:"dataset,omitempty"`
	Provider        string  `json:"provider"`
	Program         string  `json:"program"`
	URL             string  `json:"url"`
	ApplyURL        *string `json:"apply_url"`
	Category        string  `json:"category"`
	PerkType        string  `json:"perk_type"`
	ValueUSD        *int    `json:"value_usd"`
	ValueText       string  `json:"value_text"`
	Description     *string `json:"description"`
	RequiresPartner bool    `json:"requires_partner"`
	Eligibility     *string `json:"eligibility"`
	Requirements    *string `json:"requirements"`
	Duration        *string `json:"duration"`
	Tags            *string `json:"tags"`
	Source          string  `json:"source"`
	LastVerified    string  `json:"last_verified"`
}

// AmbassadorRow represents a row in the ambassador-programs dataset.
type AmbassadorRow struct {
	ID           string  `json:"id"`
	Dataset      string  `json:"dataset"`
	Company      string  `json:"company"`
	Product      string  `json:"product"`
	Program      string  `json:"program"`
	ProgramType  string  `json:"program_type"`
	URL          string  `json:"url"`
	ApplyURL     *string `json:"apply_url"`
	Status       string  `json:"status"`
	Description  string  `json:"description"`
	Benefits     *string `json:"benefits"`
	Commitment   *string `json:"commitment"`
	Eligibility  *string `json:"eligibility"`
	Source       string  `json:"source"`
	LastVerified string  `json:"last_verified"`
}

// PostRow represents a row in the founder-posts dataset.
type PostRow struct {
	ID           string  `json:"id"`
	Dataset      string  `json:"dataset"`
	Platform     string  `json:"platform"`
	Author       string  `json:"author"`
	Handle       string  `json:"handle"`
	AuthorURL    string  `json:"author_url"`
	Followers    *int    `json:"followers"`
	AudienceSize *string `json:"audience_size"`
	PostURL      string  `json:"post_url"`
	PostedOn     string  `json:"posted_on"`
	Hook         string  `json:"hook"`
	Excerpt      string  `json:"excerpt"`
	HookType     string  `json:"hook_type"`
	Format       string  `json:"format"`
	Topic        string  `json:"topic"`
	Goal         string  `json:"goal"`
	Likes        int     `json:"likes"`
	Comments     int     `json:"comments"`
	Reposts      int     `json:"reposts"`
	Bookmarks    *int    `json:"bookmarks"`
	Views        *int    `json:"views"`
	VSUsual      float64 `json:"vs_usual"`
	WhyItWorked  string  `json:"why_it_worked"`
	LastVerified string  `json:"last_verified"`
}

// UGCRow represents a row in the ugc-posts dataset.
type UGCRow struct {
	ID              string  `json:"id"`
	Platform        string  `json:"platform"`
	Brand           string  `json:"brand"`
	Industry        string  `json:"industry"`
	Style           string  `json:"style"`
	HookType        string  `json:"hook_type"`
	PostedOn        string  `json:"posted_on"`
	Language        *string `json:"language"`
	DurationSec     *int    `json:"duration_sec"`
	Views           *int    `json:"views"`
	Likes           int     `json:"likes"`
	Comments        *int    `json:"comments"`
	Saves           *int    `json:"saves"`
	Shares          *int    `json:"shares"`
	OpeningLine     *string `json:"opening_line"`
	Summary         *string `json:"summary"`
	Caption         *string `json:"caption"`
	Transcript      *string `json:"transcript"`
	OnScreenText    *string `json:"on_screen_text"`
	SlideText       *string `json:"slide_text"`
	HasTranscript   bool    `json:"has_transcript"`
	HasOnScreenText bool    `json:"has_on_screen_text"`
}

// AngelRow represents a row in the angel-investors dataset.
type AngelRow struct {
	ID           string  `json:"id"`
	Dataset      string  `json:"dataset"`
	Name         string  `json:"name"`
	URL          string  `json:"url"`
	Location     *string `json:"location"`
	Countries    *string `json:"countries"`
	BasedIn      *string `json:"based_in"`
	InvestsIn    *string `json:"invests_in"`
	Sectors      *string `json:"sectors"`
	Stages       *string `json:"stages"`
	CheckSize    *string `json:"check_size"`
	CheckMaxUSD  *int    `json:"check_max_usd"`
	PitchRoute   string  `json:"pitch_route"`
	Network      *string `json:"network"`
	Portfolio    *string `json:"portfolio"`
	Source       string  `json:"source"`
	LastVerified string  `json:"last_verified"`
}

// ExportRequest is the request payload for POST /v1/datasets/{dataset}/export.
type ExportRequest struct {
	Format  ExportFormat   `json:"format"`
	Filters map[string]any `json:"filters,omitempty"`
}

// ExportResponse is returned by POST /v1/datasets/{dataset}/export.
type ExportResponse struct {
	URL string `json:"url"`
	// ExpiresAt is 15 minutes after the export was made. The link also stops after 3 downloads.
	ExpiresAt string `json:"expires_at"`
}

// AuthProvidersResponse is returned by GET /v1/auth/providers.
type AuthProvidersResponse struct {
	EmailOTP bool `json:"email_otp"`
	Google   bool `json:"google"`
	GitHub   bool `json:"github"`
}
