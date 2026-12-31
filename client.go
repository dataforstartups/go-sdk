package dataforstartups

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production DataForStartups REST API origin.
	DefaultBaseURL = "https://api.dataforstartups.io"
	// DefaultMaxRetries is the default retry budget for safe read operations.
	DefaultMaxRetries = 2
	// DefaultMaxRetryDelay is the maximum Retry-After delay the client will wait before failing fast.
	DefaultMaxRetryDelay = 10 * time.Second
	// DefaultHTTPTimeout is the default timeout for the internal *http.Client.
	DefaultHTTPTimeout = 30 * time.Second
	// DefaultUserAgent is the default User-Agent sent by this SDK.
	DefaultUserAgent = "dataforstartups-go-sdk/0.2.0"

	initialBackoff = 250 * time.Millisecond
)

// Client is an HTTP client for the DataForStartups REST API.
type Client struct {
	baseURL       string
	token         string
	httpClient    *http.Client
	maxRetries    int
	maxRetryDelay time.Duration
	sleep         func(context.Context, time.Duration) error
	now           func() time.Time
	userAgent     string
}

// NewClient creates a new DataForStartups API client.
// If token is empty, it falls back to environment variables in order:
// DATAFORSTARTUPS_API_KEY, DFS_TOKEN, DATAFORSTARTUPS_TOKEN.
func NewClient(token string, opts ...Option) *Client {
	resolvedToken := strings.TrimSpace(token)
	if resolvedToken == "" {
		resolvedToken = resolveTokenFromEnv()
	}

	c := &Client{
		baseURL:       DefaultBaseURL,
		token:         resolvedToken,
		httpClient:    &http.Client{Timeout: DefaultHTTPTimeout},
		maxRetries:    DefaultMaxRetries,
		maxRetryDelay: DefaultMaxRetryDelay,
		sleep:         defaultSleep,
		now:           time.Now,
		userAgent:     DefaultUserAgent,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c
}

// NewClientFromEnv creates a Client using the first non-empty token from
// DATAFORSTARTUPS_API_KEY, DFS_TOKEN, or DATAFORSTARTUPS_TOKEN.
func NewClientFromEnv(opts ...Option) *Client {
	return NewClient("", opts...)
}

func resolveTokenFromEnv() string {
	for _, key := range []string{
		"DATAFORSTARTUPS_API_KEY",
		"DFS_TOKEN",
		"DATAFORSTARTUPS_TOKEN",
	} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

func defaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ListDatasets returns all datasets available in the DataForStartups catalog.
func (c *Client) ListDatasets(ctx context.Context) ([]DatasetSummary, error) {
	var resp listDatasetsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v1/datasets", nil, &resp, true, true); err != nil {
		return nil, err
	}
	return resp.Datasets, nil
}

// DescribeDataset returns the full field schema and allowed enum values for one dataset.
func (c *Client) DescribeDataset(ctx context.Context, dataset string) (*DatasetDescription, error) {
	if strings.TrimSpace(dataset) == "" {
		return nil, &InvalidRequestError{APIError: &APIError{
			StatusCode: http.StatusBadRequest,
			Code:       "invalid_request",
			Message:    "dataset must not be empty",
		}}
	}
	var resp DatasetDescription
	path := "/v1/datasets/" + url.PathEscape(dataset)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp, true, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// QueryDataset queries a single page of rows from a dataset.
func (c *Client) QueryDataset(ctx context.Context, dataset string, req *QueryRequest) (*QueryResponse, error) {
	return queryTyped[Row](ctx, c, dataset, req)
}

// QueryDirectories queries a single page of typed DirectoryRow entries from a directory dataset.
func (c *Client) QueryDirectories(ctx context.Context, dataset string, req *QueryRequest) (*DirectoriesQueryResponse, error) {
	return queryTyped[DirectoryRow](ctx, c, dataset, req)
}

// QueryXLaunches queries a single page of typed XLaunchRow entries from the x-launches dataset.
func (c *Client) QueryXLaunches(ctx context.Context, dataset string, req *QueryRequest) (*XLaunchesQueryResponse, error) {
	return queryTyped[XLaunchRow](ctx, c, dataset, req)
}

// QueryPerks queries a single page of typed PerkRow entries from a perk dataset.
func (c *Client) QueryPerks(ctx context.Context, dataset string, req *QueryRequest) (*PerksQueryResponse, error) {
	return queryTyped[PerkRow](ctx, c, dataset, req)
}

// QueryAmbassadors queries a single page of typed AmbassadorRow entries from the ambassador-programs dataset.
func (c *Client) QueryAmbassadors(ctx context.Context, dataset string, req *QueryRequest) (*AmbassadorsQueryResponse, error) {
	return queryTyped[AmbassadorRow](ctx, c, dataset, req)
}

// QueryPosts queries a single page of typed PostRow entries from the founder-posts dataset.
func (c *Client) QueryPosts(ctx context.Context, dataset string, req *QueryRequest) (*PostsQueryResponse, error) {
	return queryTyped[PostRow](ctx, c, dataset, req)
}

// QueryUGC queries a single page of typed UGCRow entries from the ugc-posts dataset.
func (c *Client) QueryUGC(ctx context.Context, dataset string, req *QueryRequest) (*UGCQueryResponse, error) {
	return queryTyped[UGCRow](ctx, c, dataset, req)
}

// QueryAngels queries a single page of typed AngelRow entries from the angel-investors dataset.
func (c *Client) QueryAngels(ctx context.Context, dataset string, req *QueryRequest) (*AngelsQueryResponse, error) {
	return queryTyped[AngelRow](ctx, c, dataset, req)
}

func queryTyped[T any](ctx context.Context, c *Client, dataset string, req *QueryRequest) (*TypedQueryResponse[T], error) {
	if strings.TrimSpace(dataset) == "" {
		return nil, &InvalidRequestError{APIError: &APIError{
			StatusCode: http.StatusBadRequest,
			Code:       "invalid_request",
			Message:    "dataset must not be empty",
		}}
	}
	payload := QueryRequest{}
	if req != nil {
		payload = *req
	}
	var resp TypedQueryResponse[T]
	path := "/v1/datasets/" + url.PathEscape(dataset) + "/query"
	if err := c.doJSON(ctx, http.MethodPost, path, payload, &resp, true, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// QueryPages iterates through all pages of a dataset query, invoking fn for each page.
// Paging continues whenever next_cursor is non-empty and different from the previous cursor,
// even when a page returns zero rows.
//
// fn gets each page before the next one is requested, so a later error never costs the
// rows of earlier pages.
func (c *Client) QueryPages(ctx context.Context, dataset string, req *QueryRequest, fn func(*QueryResponse) error) error {
	var currentCursor string
	if req != nil {
		currentCursor = req.Cursor
	}

	for {
		pageReq := QueryRequest{}
		if req != nil {
			pageReq = *req
		}
		pageReq.Cursor = currentCursor

		page, err := c.QueryDataset(ctx, dataset, &pageReq)
		if err != nil {
			return err
		}
		if fn != nil {
			if err := fn(page); err != nil {
				return err
			}
		}

		if page.NextCursor == nil || *page.NextCursor == "" || *page.NextCursor == currentCursor {
			return nil
		}
		currentCursor = *page.NextCursor
	}
}

// QueryAll fetches every page of a dataset query and returns all rows combined.
// Paging continues whenever next_cursor is non-empty and different from the previous cursor,
// even when an intermediate page returns zero rows.
//
// When a page fails, QueryAll returns the rows it already has together with the error.
// Those rows count against the monthly quota, so use them before you handle the error.
// This is also how a query ends when the rows of the month run out (*PaymentRequiredError
// with code "row_limit_reached").
func (c *Client) QueryAll(ctx context.Context, dataset string, req *QueryRequest) ([]Row, error) {
	var all []Row
	err := c.QueryPages(ctx, dataset, req, func(page *QueryResponse) error {
		all = append(all, page.Rows...)
		return nil
	})
	return all, err
}

// ExportDataset creates a CSV or JSON file of a dataset. The link works for 15 minutes
// and 3 downloads. Exports need a paid plan, and every row in the file counts.
// ExportDataset is NEVER retried automatically to avoid creating duplicate exports.
func (c *Client) ExportDataset(ctx context.Context, dataset string, req ExportRequest) (*ExportResponse, error) {
	if strings.TrimSpace(dataset) == "" {
		return nil, &InvalidRequestError{APIError: &APIError{
			StatusCode: http.StatusBadRequest,
			Code:       "invalid_request",
			Message:    "dataset must not be empty",
		}}
	}
	var resp ExportResponse
	path := "/v1/datasets/" + url.PathEscape(dataset) + "/export"
	if err := c.doJSON(ctx, http.MethodPost, path, req, &resp, true, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DownloadExport downloads the raw CSV or JSON payload of a previously created export.
// Each export can be downloaded 3 times within 15 minutes.
func (c *Client) DownloadExport(ctx context.Context, exportID string) ([]byte, error) {
	if strings.TrimSpace(exportID) == "" {
		return nil, &InvalidRequestError{APIError: &APIError{
			StatusCode: http.StatusBadRequest,
			Code:       "invalid_request",
			Message:    "exportID must not be empty",
		}}
	}
	path := "/v1/exports/" + url.PathEscape(exportID)
	return c.doRaw(ctx, http.MethodGet, path, nil, false, true)
}

// GetAuthProviders returns which authentication providers are enabled on the API instance.
func (c *Client) GetAuthProviders(ctx context.Context) (*AuthProvidersResponse, error) {
	var resp AuthProvidersResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v1/auth/providers", nil, &resp, false, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	body any,
	out any,
	requiresAuth bool,
	allowRetry bool,
) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("dataforstartups: marshal request body: %w", err)
		}
	}

	respBytes, err := c.doRaw(ctx, method, path, bodyBytes, requiresAuth, allowRetry)
	if err != nil {
		return err
	}

	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("dataforstartups: decode response body: %w", err)
		}
	}
	return nil
}

func (c *Client) doRaw(
	ctx context.Context,
	method string,
	path string,
	bodyBytes []byte,
	requiresAuth bool,
	allowRetry bool,
) ([]byte, error) {
	endpoint := c.baseURL + path

	maxAttempts := 1
	if allowRetry {
		maxAttempts += c.maxRetries
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("dataforstartups: build request: %s", redactSecrets(err.Error(), c.token))
		}

		req.Header.Set("User-Agent", c.userAgent)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if requiresAuth && c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("dataforstartups: request failed: %s", redactSecrets(err.Error(), c.token))
		}

		respBody, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("dataforstartups: read response body: %s", redactSecrets(readErr.Error(), c.token))
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return respBody, nil
		}

		now := c.now()
		retryAfterHeader := resp.Header.Get("Retry-After")
		apiErr := buildAPIError(resp.StatusCode, respBody, retryAfterHeader, now, c.token)

		if !allowRetry || !isRetriableStatus(resp.StatusCode) || attempt == maxAttempts-1 {
			return nil, apiErr
		}

		delay, ok := parseRetryAfter(retryAfterHeader, now)
		if ok {
			if delay > c.maxRetryDelay {
				return nil, apiErr
			}
		} else {
			delay = backoffDuration(attempt, c.maxRetryDelay)
		}

		if err := c.sleep(ctx, delay); err != nil {
			return nil, err
		}
	}

	return nil, &APIError{
		StatusCode: http.StatusInternalServerError,
		Code:       "unexpected_error",
		Message:    "request failed after retries",
	}
}

func isRetriableStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func backoffDuration(attempt int, maxDelay time.Duration) time.Duration {
	delay := initialBackoff << attempt
	if delay > maxDelay {
		return maxDelay
	}
	return delay
}
