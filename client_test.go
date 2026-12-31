package dataforstartups

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAuthHeaderAndEnvResolution(t *testing.T) {
	t.Run("explicit token sets Bearer header", func(t *testing.T) {
		var gotAuth string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"datasets":[]}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_secret_explicit", WithBaseURL(srv.URL))
		if _, err := c.ListDatasets(context.Background()); err != nil {
			t.Fatalf("ListDatasets failed: %v", err)
		}
		if gotAuth != "Bearer dfs_secret_explicit" {
			t.Fatalf("Authorization = %q, want %q", gotAuth, "Bearer dfs_secret_explicit")
		}
	})

	t.Run("env var priority DATAFORSTARTUPS_API_KEY > DFS_TOKEN > DATAFORSTARTUPS_TOKEN", func(t *testing.T) {
		t.Setenv("DATAFORSTARTUPS_API_KEY", "tok_primary")
		t.Setenv("DFS_TOKEN", "tok_secondary")
		t.Setenv("DATAFORSTARTUPS_TOKEN", "tok_tertiary")
		c := NewClientFromEnv()
		if c.token != "tok_primary" {
			t.Fatalf("token = %q, want %q", c.token, "tok_primary")
		}

		t.Setenv("DATAFORSTARTUPS_API_KEY", "")
		c = NewClientFromEnv()
		if c.token != "tok_secondary" {
			t.Fatalf("token = %q, want %q", c.token, "tok_secondary")
		}

		t.Setenv("DFS_TOKEN", "")
		c = NewClientFromEnv()
		if c.token != "tok_tertiary" {
			t.Fatalf("token = %q, want %q", c.token, "tok_tertiary")
		}
	})

	t.Run("WithAPIKey option overrides env", func(t *testing.T) {
		t.Setenv("DATAFORSTARTUPS_API_KEY", "tok_env")
		c := NewClient("", WithAPIKey("tok_opt"))
		if c.token != "tok_opt" {
			t.Fatalf("token = %q, want %q", c.token, "tok_opt")
		}
	})

	t.Run("unauthenticated endpoints do not send Authorization header", func(t *testing.T) {
		var sawAuth []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sawAuth = append(sawAuth, r.Header.Get("Authorization"))
			switch r.URL.Path {
			case "/v1/auth/providers":
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"email_otp":true,"google":true,"github":false}`))
			case "/v1/exports/exp-123":
				w.Header().Set("Content-Type", "text/csv")
				_, _ = w.Write([]byte("id,name\n1,Alpha\n"))
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		c := NewClient("dfs_do_not_send", WithBaseURL(srv.URL))
		providers, err := c.GetAuthProviders(context.Background())
		if err != nil {
			t.Fatalf("GetAuthProviders failed: %v", err)
		}
		if !providers.EmailOTP || !providers.Google || providers.GitHub {
			t.Fatalf("unexpected providers: %+v", providers)
		}

		data, err := c.DownloadExport(context.Background(), "exp-123")
		if err != nil {
			t.Fatalf("DownloadExport failed: %v", err)
		}
		if string(data) != "id,name\n1,Alpha\n" {
			t.Fatalf("unexpected export data: %q", string(data))
		}

		for i, auth := range sawAuth {
			if auth != "" {
				t.Fatalf("request %d unexpectedly sent Authorization header: %q", i, auth)
			}
		}
	})
}

func TestEndpointsHappyPaths(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/datasets":
			_, _ = w.Write([]byte(`{
				"datasets": [
					{
						"id": "startup-directories",
						"title": "Startup Directories",
						"description": "Verified startup launch directories",
						"schema_family": "directory",
						"access": "free",
						"fields": ["id", "name", "url"],
						"updated_at": "2026-12-21"
					},
					{
						"id": "x-launches",
						"title": "X Launches",
						"description": "Startup launch posts on X",
						"schema_family": "x_launch",
						"access": "free",
						"fields": ["id", "handle", "likes"],
						"updated_at": "2026-12-21"
					}
				]
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/datasets/startup-directories":
			_, _ = w.Write([]byte(`{
				"dataset": "startup-directories",
				"title": "Startup Directories",
				"description": "Verified startup launch directories",
				"schema_family": "directory",
				"access": "free",
				"updated_at": "2026-12-21",
				"fields": [
					{"name": "cost", "type": "enum", "values": ["free", "paid", "free_and_paid"], "description": "Listing cost"}
				]
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/datasets/mac-app-directories/query":
			var req QueryRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Limit != 10 || req.Sort != "last_verified" {
				t.Errorf("unexpected query req: %+v", req)
			}
			_, _ = w.Write([]byte(`{
				"rows": [{
					"id": "awesome-mac",
					"name": "awesome-mac",
					"url": "https://github.com/jaywcjlove/awesome-mac",
					"submit_url": "https://github.com/jaywcjlove/awesome-mac/pulls",
					"dataset": "mac-app-directories",
					"kind": "github_list",
					"submit_via": "pull_request",
					"cost": "free",
					"price_usd": null,
					"link_rel": "unknown",
					"requires_account": true,
					"requires_backlink": false,
					"requirements": "Mac apps only",
					"status": "live",
					"last_verified": "2026-12-21",
					"notes": null,
					"domain_rating": 96,
					"monthly_visits": null
				}],
				"next_cursor": null
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/datasets/startup-directories/export":
			var req ExportRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Format != ExportFormatCSV {
				t.Errorf("format = %q, want csv", req.Format)
			}
			_, _ = w.Write([]byte(`{
				"url": "https://api.dataforstartups.io/v1/exports/9e5f1a20-7c4d-4c8b-9f12-1a2b3c4d5e6f",
				"expires_at": "2026-12-23T02:00:00.000Z"
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient("dfs_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	datasets, err := c.ListDatasets(ctx)
	if err != nil {
		t.Fatalf("ListDatasets failed: %v", err)
	}
	if len(datasets) != 2 || datasets[0].ID != DatasetStartupDirectories || datasets[1].SchemaFamily != SchemaFamilyXLaunch {
		t.Fatalf("unexpected datasets: %+v", datasets)
	}

	desc, err := c.DescribeDataset(ctx, DatasetStartupDirectories)
	if err != nil {
		t.Fatalf("DescribeDataset failed: %v", err)
	}
	if desc.Dataset != DatasetStartupDirectories || len(desc.Fields) != 1 || len(desc.Fields[0].Values) != 3 {
		t.Fatalf("unexpected description: %+v", desc)
	}

	dirs, err := c.QueryDirectories(ctx, DatasetMacAppDirectories, &QueryRequest{
		Filters: map[string]any{"cost": "free", "status": "live"},
		Sort:    "last_verified",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("QueryDirectories failed: %v", err)
	}
	if len(dirs.Rows) != 1 || dirs.Rows[0].ID != "awesome-mac" || dirs.Rows[0].DomainRating == nil || *dirs.Rows[0].DomainRating != 96 {
		t.Fatalf("unexpected directories response: %+v", dirs)
	}

	exp, err := c.ExportDataset(ctx, DatasetStartupDirectories, ExportRequest{Format: ExportFormatCSV})
	if err != nil {
		t.Fatalf("ExportDataset failed: %v", err)
	}
	if !strings.HasSuffix(exp.URL, "/v1/exports/9e5f1a20-7c4d-4c8b-9f12-1a2b3c4d5e6f") {
		t.Fatalf("unexpected export URL: %q", exp.URL)
	}
}

func TestQueryAllEmptyPageAndMultiPageCursor(t *testing.T) {
	t.Run("single empty page stops immediately", func(t *testing.T) {
		var calls int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"rows":[],"next_cursor":null}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_test", WithBaseURL(srv.URL))
		rows, err := c.QueryAll(context.Background(), DatasetStartupDirectories, nil)
		if err != nil {
			t.Fatalf("QueryAll failed: %v", err)
		}
		if len(rows) != 0 {
			t.Fatalf("got %d rows, want 0", len(rows))
		}
		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Fatalf("calls = %d, want 1", got)
		}
	})

	t.Run("continues paging across empty intermediate page when next_cursor is non-empty", func(t *testing.T) {
		var cursors []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req QueryRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			cursors = append(cursors, req.Cursor)

			w.Header().Set("Content-Type", "application/json")
			switch req.Cursor {
			case "":
				_, _ = w.Write([]byte(`{"rows":[{"id":"r1"},{"id":"r2"}],"next_cursor":"cur_2"}`))
			case "cur_2":
				// Empty rows, but next_cursor is non-empty and different from cur_2.
				_, _ = w.Write([]byte(`{"rows":[],"next_cursor":"cur_3"}`))
			case "cur_3":
				_, _ = w.Write([]byte(`{"rows":[{"id":"r3"}],"next_cursor":null}`))
			default:
				http.Error(w, "unexpected cursor", http.StatusBadRequest)
			}
		}))
		defer srv.Close()

		c := NewClient("dfs_test", WithBaseURL(srv.URL))
		rows, err := c.QueryAll(context.Background(), DatasetStartupDirectories, &QueryRequest{Limit: 2})
		if err != nil {
			t.Fatalf("QueryAll failed: %v", err)
		}
		if len(rows) != 3 {
			t.Fatalf("got %d rows, want 3: %+v", len(rows), rows)
		}
		wantCursors := []string{"", "cur_2", "cur_3"}
		if fmt.Sprint(cursors) != fmt.Sprint(wantCursors) {
			t.Fatalf("cursors = %v, want %v", cursors, wantCursors)
		}
	})

	t.Run("stops if server repeats the exact same next_cursor", func(t *testing.T) {
		var calls int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"rows":[{"id":"r1"}],"next_cursor":"stuck_cursor"}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_test", WithBaseURL(srv.URL))
		rows, err := c.QueryAll(context.Background(), DatasetStartupDirectories, nil)
		if err != nil {
			t.Fatalf("QueryAll failed: %v", err)
		}
		if len(rows) != 2 {
			t.Fatalf("got %d rows, want 2", len(rows))
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Fatalf("calls = %d, want 2", got)
		}
	})
}

func TestTypedErrorsAndSecretNonLeakage(t *testing.T) {
	secretToken := "dfs_live_super_secret_token_987654321"

	t.Run("401 and 403 return AuthenticationError and never leak token or Authorization header", func(t *testing.T) {
		for _, tc := range []struct {
			status int
			code   string
		}{
			{http.StatusUnauthorized, "unauthorized"},
			{http.StatusForbidden, "insufficient_scope"},
		} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				// Hostile server echoes both Authorization header and token in body.
				payload := map[string]string{
					"error":   tc.code,
					"message": fmt.Sprintf("Rejected Authorization: Bearer %s (token %s)", secretToken, secretToken),
				}
				_ = json.NewEncoder(w).Encode(payload)
			}))

			c := NewClient(secretToken, WithBaseURL(srv.URL))
			_, err := c.ListDatasets(context.Background())
			srv.Close()

			if err == nil {
				t.Fatalf("status %d: expected error, got nil", tc.status)
			}

			var authErr *AuthenticationError
			if !errors.As(err, &authErr) {
				t.Fatalf("status %d: expected *AuthenticationError, got %T", tc.status, err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("status %d: expected *APIError via errors.As", tc.status)
			}
			if authErr.StatusCode != tc.status || authErr.Code != tc.code {
				t.Fatalf("unexpected authErr: %+v", authErr)
			}

			jsonBytes, _ := json.Marshal(authErr)
			for _, surface := range []string{err.Error(), authErr.Message, authErr.Code, string(jsonBytes)} {
				if strings.Contains(surface, secretToken) {
					t.Fatalf("status %d: secret token leaked in %q", tc.status, surface)
				}
				if strings.Contains(strings.ToLower(surface), "bearer "+strings.ToLower(secretToken)) {
					t.Fatalf("status %d: bearer header leaked in %q", tc.status, surface)
				}
			}
		}
	})

	t.Run("402 PaymentRequiredError includes checkout_url", func(t *testing.T) {
		checkout := "https://checkout.dodopayments.com/session/abc123"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusPaymentRequired)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":        "payment_required",
				"message":      "Free plan 25-row limit reached.",
				"checkout_url": checkout,
			})
		}))
		defer srv.Close()

		c := NewClient(secretToken, WithBaseURL(srv.URL))
		_, err := c.QueryDataset(context.Background(), DatasetStartupDirectories, nil)

		var payErr *PaymentRequiredError
		if !errors.As(err, &payErr) {
			t.Fatalf("expected *PaymentRequiredError, got %T (%v)", err, err)
		}
		if payErr.CheckoutURL != checkout {
			t.Fatalf("CheckoutURL = %q, want %q", payErr.CheckoutURL, checkout)
		}
		if payErr.StatusCode != http.StatusPaymentRequired || payErr.Code != "payment_required" {
			t.Fatalf("unexpected payErr: %+v", payErr)
		}
	})

	t.Run("400 InvalidRequestError and 404 NotFoundError", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(r.URL.Path, "missing") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":"not_found","message":"Dataset not found"}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_filter","message":"Unknown filter field foo"}`))
		}))
		defer srv.Close()

		c := NewClient(secretToken, WithBaseURL(srv.URL))

		_, err := c.DescribeDataset(context.Background(), "missing")
		var notFoundErr *NotFoundError
		if !errors.As(err, &notFoundErr) || notFoundErr.Code != "not_found" {
			t.Fatalf("expected *NotFoundError, got %T (%v)", err, err)
		}

		_, err = c.QueryDataset(context.Background(), DatasetStartupDirectories, &QueryRequest{
			Filters: map[string]any{"foo": "bar"},
		})
		var invalidErr *InvalidRequestError
		if !errors.As(err, &invalidErr) || invalidErr.Code != "invalid_filter" {
			t.Fatalf("expected *InvalidRequestError, got %T (%v)", err, err)
		}
	})
}

func TestRetriesAndRateLimitHandling(t *testing.T) {
	t.Run("retries GET and query on 429 honoring Retry-After delta-seconds", func(t *testing.T) {
		var attempts int32
		var slept []time.Duration

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&attempts, 1)
			w.Header().Set("Content-Type", "application/json")
			if n <= 2 {
				w.Header().Set("Retry-After", "2")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate_limited","message":"Slow down"}`))
				return
			}
			_, _ = w.Write([]byte(`{"rows":[{"id":"ok"}],"next_cursor":null}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_test",
			WithBaseURL(srv.URL),
			WithMaxRetries(2),
			WithMaxRetryDelay(10*time.Second),
			WithSleep(func(_ context.Context, d time.Duration) error {
				slept = append(slept, d)
				return nil
			}),
		)

		resp, err := c.QueryDataset(context.Background(), DatasetStartupDirectories, nil)
		if err != nil {
			t.Fatalf("QueryDataset failed: %v", err)
		}
		if len(resp.Rows) != 1 {
			t.Fatalf("unexpected rows: %+v", resp.Rows)
		}
		if got := atomic.LoadInt32(&attempts); got != 3 {
			t.Fatalf("attempts = %d, want 3", got)
		}
		if len(slept) != 2 || slept[0] != 2*time.Second || slept[1] != 2*time.Second {
			t.Fatalf("slept = %v, want [2s 2s]", slept)
		}
	})

	t.Run("parses Retry-After HTTP-date header and retries when within maxRetryDelay", func(t *testing.T) {
		fixedNow := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
		retryDate := fixedNow.Add(4 * time.Second).Format(http.TimeFormat)

		var attempts int32
		var slept []time.Duration
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&attempts, 1)
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				w.Header().Set("Retry-After", retryDate)
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate_limited","message":"Try again soon"}`))
				return
			}
			_, _ = w.Write([]byte(`{"datasets":[]}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_test",
			WithBaseURL(srv.URL),
			WithMaxRetryDelay(10*time.Second),
			WithSleep(func(_ context.Context, d time.Duration) error {
				slept = append(slept, d)
				return nil
			}),
		)
		c.now = func() time.Time { return fixedNow }

		if _, err := c.ListDatasets(context.Background()); err != nil {
			t.Fatalf("ListDatasets failed: %v", err)
		}
		if len(slept) != 1 || slept[0] != 4*time.Second {
			t.Fatalf("slept = %v, want [4s]", slept)
		}
	})

	t.Run("fails fast without sleeping when Retry-After exceeds maxRetryDelay", func(t *testing.T) {
		var attempts int32
		var sleepCalls int32

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&attempts, 1)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited","message":"Retry in 30s"}`))
		}))
		defer srv.Close()

		c := NewClient("dfs_test",
			WithBaseURL(srv.URL),
			WithMaxRetries(2),
			WithMaxRetryDelay(10*time.Second),
			WithSleep(func(_ context.Context, _ time.Duration) error {
				atomic.AddInt32(&sleepCalls, 1)
				return nil
			}),
		)

		_, err := c.ListDatasets(context.Background())
		var rateErr *RateLimitError
		if !errors.As(err, &rateErr) {
			t.Fatalf("expected *RateLimitError, got %T (%v)", err, err)
		}
		if rateErr.RetryAfterSeconds == nil || *rateErr.RetryAfterSeconds != 30 {
			t.Fatalf("RetryAfterSeconds = %v, want 30", rateErr.RetryAfterSeconds)
		}
		if got := atomic.LoadInt32(&attempts); got != 1 {
			t.Fatalf("attempts = %d, want 1 (fail fast)", got)
		}
		if got := atomic.LoadInt32(&sleepCalls); got != 0 {
			t.Fatalf("sleepCalls = %d, want 0 (fail fast)", got)
		}
	})

	t.Run("retries 502 503 504 on safe reads", func(t *testing.T) {
		for _, status := range []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout} {
			var attempts int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if atomic.AddInt32(&attempts, 1) == 1 {
					w.WriteHeader(status)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"datasets":[]}`))
			}))

			c := NewClient("dfs_test",
				WithBaseURL(srv.URL),
				WithSleep(func(_ context.Context, _ time.Duration) error { return nil }),
			)
			_, err := c.ListDatasets(context.Background())
			srv.Close()
			if err != nil {
				t.Fatalf("status %d: expected retry success, got %v", status, err)
			}
			if got := atomic.LoadInt32(&attempts); got != 2 {
				t.Fatalf("status %d: attempts = %d, want 2", status, got)
			}
		}
	})

	t.Run("ExportDataset NEVER retries automatically on 429 or 503", func(t *testing.T) {
		for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
			var attempts int32
			var sleepCalls int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"error":"temporary_error","message":"Try again"}`))
			}))

			c := NewClient("dfs_test",
				WithBaseURL(srv.URL),
				WithMaxRetries(3),
				WithMaxRetryDelay(10*time.Second),
				WithSleep(func(_ context.Context, _ time.Duration) error {
					atomic.AddInt32(&sleepCalls, 1)
					return nil
				}),
			)

			_, err := c.ExportDataset(context.Background(), DatasetStartupDirectories, ExportRequest{Format: ExportFormatJSON})
			srv.Close()

			if err == nil {
				t.Fatalf("status %d: expected error, got nil", status)
			}
			if got := atomic.LoadInt32(&attempts); got != 1 {
				t.Fatalf("status %d: ExportDataset retried! attempts = %d, want 1", status, got)
			}
			if got := atomic.LoadInt32(&sleepCalls); got != 0 {
				t.Fatalf("status %d: ExportDataset slept! sleepCalls = %d, want 0", status, got)
			}
		}
	})

	t.Run("context cancellation during retry sleep aborts immediately", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()

		c := NewClient("dfs_test",
			WithBaseURL(srv.URL),
			WithSleep(func(c context.Context, _ time.Duration) error {
				cancel()
				return c.Err()
			}),
		)

		_, err := c.ListDatasets(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestQueryXLaunchesPerksAndPagesEarlyStop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/datasets/x-launches/query":
			_, _ = w.Write([]byte(`{
				"rows": [{"id":"xl1","handle":"@acme","post_url":"https://x.com/acme/status/1","text":"Launching!","category":"devtools","posted_on":"2026-12-01","language":"en","likes":420,"views":12000,"bookmarks":55,"replies":12,"reposts":30,"quotes":4,"has_video":true,"last_verified":"2026-12-21"}],
				"next_cursor": null
			}`))
		case "/v1/datasets/startup-credits/query":
			_, _ = w.Write([]byte(`{
				"rows": [{"id":"aws-activate","provider":"AWS","program":"AWS Activate","url":"https://aws.amazon.com/activate","category":"cloud","perk_type":"credits","value_usd":100000,"value_text":"Up to $100,000","requires_partner":true,"source":"aws","last_verified":"2026-12-21"}],
				"next_cursor": null
			}`))
		case "/v1/datasets/startup-directories/query":
			_, _ = w.Write([]byte(`{"rows":[{"id":"d1"}],"next_cursor":"next_2"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient("dfs_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	xl, err := c.QueryXLaunches(ctx, DatasetXLaunches, nil)
	if err != nil || len(xl.Rows) != 1 || xl.Rows[0].Likes != 420 || !xl.Rows[0].HasVideo {
		t.Fatalf("QueryXLaunches = (%+v, %v)", xl, err)
	}

	perks, err := c.QueryPerks(ctx, DatasetStartupCredits, nil)
	if err != nil || len(perks.Rows) != 1 || perks.Rows[0].ValueUSD == nil || *perks.Rows[0].ValueUSD != 100000 {
		t.Fatalf("QueryPerks = (%+v, %v)", perks, err)
	}

	stopErr := errors.New("stop early")
	pages := 0
	err = c.QueryPages(ctx, DatasetStartupDirectories, nil, func(page *QueryResponse) error {
		pages++
		return stopErr
	})
	if !errors.Is(err, stopErr) || pages != 1 {
		t.Fatalf("QueryPages = (%v, pages=%d), want (stopErr, 1)", err, pages)
	}
}

func TestUnknownDatasetFamilyAndAccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/datasets":
			_, _ = w.Write([]byte(`{"datasets":[{"id":"moon-bases","title":"Moon bases","description":"","schema_family":"moon_base","access":"invite_only","fields":["id"],"updated_at":"2026-12-31"}]}`))
		case "/v1/datasets/moon-bases":
			_, _ = w.Write([]byte(`{"dataset":"moon-bases","title":"Moon bases","description":"","schema_family":"moon_base","access":"invite_only","updated_at":"2026-12-31","fields":[]}`))
		case "/v1/datasets/moon-bases/query":
			_, _ = w.Write([]byte(`{"rows":[{"id":"base-1","crew":4}],"next_cursor":null}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient("dfs_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	list, err := c.ListDatasets(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListDatasets = (%+v, %v)", list, err)
	}
	if list[0].ID != "moon-bases" || list[0].SchemaFamily != "moon_base" || list[0].Access != "invite_only" {
		t.Fatalf("unknown values were lost: %+v", list[0])
	}

	desc, err := c.DescribeDataset(ctx, "moon-bases")
	if err != nil || desc.SchemaFamily != "moon_base" || desc.Access != "invite_only" {
		t.Fatalf("DescribeDataset = (%+v, %v)", desc, err)
	}

	page, err := c.QueryDataset(ctx, "moon-bases", nil)
	if err != nil || len(page.Rows) != 1 || page.Rows[0]["crew"] != float64(4) {
		t.Fatalf("QueryDataset = (%+v, %v)", page, err)
	}
}

func TestQueryAllKeepsRowsWhenMonthRunsOut(t *testing.T) {
	for _, tc := range []struct {
		name, body, code, checkoutURL string
	}{
		{
			name:        "with checkout_url",
			body:        `{"error":"row_limit_reached","message":"You used the 300 rows of this month.","checkout_url":"https://app.example/upgrade","resets_at":"2027-01-01T00:00:00.000Z"}`,
			code:        "row_limit_reached",
			checkoutURL: "https://app.example/upgrade",
		},
		{
			name: "without checkout_url",
			body: `{"error":"row_limit_reached","message":"You used the 300 rows of this month.","resets_at":"2027-01-01T00:00:00.000Z"}`,
			code: "row_limit_reached",
		},
		{
			name: "with a code this SDK does not know",
			body: `{"error":"seat_limit_reached","message":"You used the 300 rows of this month.","resets_at":"2027-01-01T00:00:00.000Z"}`,
			code: "seat_limit_reached",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req QueryRequest
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				if req.Cursor == "" {
					_, _ = w.Write([]byte(`{"rows":[{"id":"r1"},{"id":"r2"}],"next_cursor":"cur_2"}`))
					return
				}
				w.WriteHeader(http.StatusPaymentRequired)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := NewClient("dfs_test", WithBaseURL(srv.URL))
			rows, err := c.QueryAll(context.Background(), DatasetStartupDirectories, nil)
			if len(rows) != 2 || rows[0]["id"] != "r1" || rows[1]["id"] != "r2" {
				t.Fatalf("rows = %+v, want r1 and r2", rows)
			}

			var payErr *PaymentRequiredError
			if !errors.As(err, &payErr) {
				t.Fatalf("expected *PaymentRequiredError, got %T (%v)", err, err)
			}
			if payErr.Code != tc.code || payErr.CheckoutURL != tc.checkoutURL ||
				payErr.Message != "You used the 300 rows of this month." ||
				payErr.ResetsAt != "2027-01-01T00:00:00.000Z" {
				t.Fatalf("unexpected payErr: %+v", payErr)
			}
		})
	}
}

func TestTypedRowsOfNewFamilies(t *testing.T) {
	bodies := map[string]string{
		"/v1/datasets/ambassador-programs/query": `{"rows":[{"id":"a1","company":"Acme","program_type":"student","apply_url":null}],"next_cursor":null}`,
		"/v1/datasets/founder-posts/query":       `{"rows":[{"id":"p1","platform":"linkedin","followers":null,"likes":7,"vs_usual":2.5}],"next_cursor":"cur_25","preview_limited":true}`,
		"/v1/datasets/ugc-posts/query":           `{"rows":[{"id":"u1","platform":"TikTok","views":12000,"has_transcript":true}],"next_cursor":null}`,
		"/v1/datasets/angel-investors/query":     `{"rows":[{"id":"i1","name":"Ada","check_max_usd":100000,"pitch_route":"direct"}],"next_cursor":null}`,
		"/v1/datasets/startup-directories/query": `{"rows":[{"id":"d1","requires_account":null,"requires_backlink":false,"traffic_trend_pct":-3.5}],"next_cursor":null}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(bodies[r.URL.Path]))
	}))
	defer srv.Close()

	c := NewClient("dfs_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	amb, err := c.QueryAmbassadors(ctx, DatasetAmbassadorPrograms, nil)
	if err != nil || amb.Rows[0].ProgramType != "student" || amb.Rows[0].ApplyURL != nil || amb.PreviewLimited {
		t.Fatalf("QueryAmbassadors = (%+v, %v)", amb, err)
	}
	posts, err := c.QueryPosts(ctx, DatasetFounderPosts, nil)
	if err != nil || posts.Rows[0].VSUsual != 2.5 || posts.Rows[0].Followers != nil || !posts.PreviewLimited {
		t.Fatalf("QueryPosts = (%+v, %v)", posts, err)
	}
	ugc, err := c.QueryUGC(ctx, DatasetUGCPosts, nil)
	if err != nil || *ugc.Rows[0].Views != 12000 || !ugc.Rows[0].HasTranscript {
		t.Fatalf("QueryUGC = (%+v, %v)", ugc, err)
	}
	angels, err := c.QueryAngels(ctx, DatasetAngelInvestors, nil)
	if err != nil || *angels.Rows[0].CheckMaxUSD != 100000 || angels.Rows[0].PitchRoute != "direct" {
		t.Fatalf("QueryAngels = (%+v, %v)", angels, err)
	}
	dirs, err := c.QueryDirectories(ctx, DatasetStartupDirectories, nil)
	if err != nil || dirs.Rows[0].RequiresAccount != nil || dirs.Rows[0].RequiresBacklink == nil || *dirs.Rows[0].TrafficTrendPct != -3.5 {
		t.Fatalf("QueryDirectories = (%+v, %v)", dirs, err)
	}
}
