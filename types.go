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
)

// SchemaFamily identifies the row shape of a dataset.
type SchemaFamily string

const (
	SchemaFamilyDirectory SchemaFamily = "directory"
	SchemaFamilyXLaunch   SchemaFamily = "x_launch"
	SchemaFamilyPerk      SchemaFamily = "perk"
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

// QueryResponse is returned by POST /v1/datasets/{dataset}/query.
type QueryResponse struct {
	Rows       []Row   `json:"rows"`
	NextCursor *string `json:"next_cursor"`
}

// DirectoryRow represents a row in a directory-family dataset
// (startup-directories, mcp-directories, design-directories, mac-app-directories).
type DirectoryRow struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	URL              string   `json:"url"`
	SubmitURL        *string  `json:"submit_url"`
	Dataset          string   `json:"dataset"`
	Kind             string   `json:"kind"`
	SubmitVia        string   `json:"submit_via"`
	Cost             string   `json:"cost"`
	PriceUSD         *float64 `json:"price_usd"`
	LinkRel          string   `json:"link_rel"`
	RequiresAccount  bool     `json:"requires_account"`
	RequiresBacklink bool     `json:"requires_backlink"`
	Requirements     *string  `json:"requirements"`
	Status           string   `json:"status"`
	LastVerified     string   `json:"last_verified"`
	Notes            *string  `json:"notes"`
	DomainRating     *int     `json:"domain_rating"`
	MonthlyVisits    *int     `json:"monthly_visits"`
}

// DirectoriesQueryResponse is a typed query response for directory datasets.
type DirectoriesQueryResponse struct {
	Rows       []DirectoryRow `json:"rows"`
	NextCursor *string        `json:"next_cursor"`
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
	Language        string   `json:"language"`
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
	OnScreenText    *string  `json:"on_screen_text"`
	LikelyPaidViews *bool    `json:"likely_paid_views"`
	LastVerified    string   `json:"last_verified"`
}

// XLaunchesQueryResponse is a typed query response for the x-launches dataset.
type XLaunchesQueryResponse struct {
	Rows       []XLaunchRow `json:"rows"`
	NextCursor *string      `json:"next_cursor"`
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

// PerksQueryResponse is a typed query response for perk datasets.
type PerksQueryResponse struct {
	Rows       []PerkRow `json:"rows"`
	NextCursor *string   `json:"next_cursor"`
}

// ExportRequest is the request payload for POST /v1/datasets/{dataset}/export.
type ExportRequest struct {
	Format  ExportFormat   `json:"format"`
	Filters map[string]any `json:"filters,omitempty"`
}

// ExportResponse is returned by POST /v1/datasets/{dataset}/export.
type ExportResponse struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
}

// AuthProvidersResponse is returned by GET /v1/auth/providers.
type AuthProvidersResponse struct {
	EmailOTP bool `json:"email_otp"`
	Google   bool `json:"google"`
	GitHub   bool `json:"github"`
}
