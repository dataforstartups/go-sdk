# DataForStartups Go SDK

Official Go client for the [DataForStartups REST API](https://api.dataforstartups.io) — discover, describe, query, and export verified startup growth datasets (`startup-directories`, `mcp-directories`, `design-directories`, `mac-app-directories`, `x-launches`, `startup-credits`, and `oss-perks`).

- Zero third-party runtime dependencies (Go 1.22+ standard library only)
- Idiomatic functional options (`WithBaseURL`, `WithHTTPClient`, `WithMaxRetries`, `WithMaxRetryDelay`, `WithSleep`, `WithToken`, `WithAPIKey`, `WithUserAgent`)
- Typed errors supporting `errors.As` (`*APIError`, `*AuthenticationError`, `*PaymentRequiredError`, `*RateLimitError`, `*NotFoundError`, `*InvalidRequestError`) that never leak tokens or `Authorization` headers
- Automatic cursor pagination (`QueryAll`, `QueryPages`) and `Retry-After`-aware retries on safe reads (never retrying `ExportDataset`)

## Installation

```bash
go get github.com/dataforstartups/go-sdk
```

## Quick Start

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	dataforstartups "github.com/dataforstartups/go-sdk"
)

func main() {
	ctx := context.Background()

	// Reads DATAFORSTARTUPS_API_KEY, DFS_TOKEN, or DATAFORSTARTUPS_TOKEN when token is empty.
	client := dataforstartups.NewClient("")

	datasets, err := client.ListDatasets(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Available datasets: %d\n", len(datasets))

	dirs, err := client.QueryDirectories(ctx, dataforstartups.DatasetStartupDirectories, &dataforstartups.QueryRequest{
		Filters: map[string]any{
			"cost":              "free",
			"status":            "live",
			"requires_backlink": false,
		},
		Sort:  "last_verified",
		Limit: 25,
	})
	if err != nil {
		var payErr *dataforstartups.PaymentRequiredError
		if errors.As(err, &payErr) {
			log.Fatalf("Upgrade required: %s", payErr.CheckoutURL)
		}
		log.Fatal(err)
	}
	for _, row := range dirs.Rows {
		fmt.Printf("- %s (%s)\n", row.Name, row.URL)
	}
}
```

## Authentication

Pass a Bearer token directly to `NewClient(token, opts...)`, use `WithToken` / `WithAPIKey`, or set one of the following environment variables (checked in order):

1. `DATAFORSTARTUPS_API_KEY`
2. `DFS_TOKEN`
3. `DATAFORSTARTUPS_TOKEN`

## Methods

- `ListDatasets(ctx)` — `GET /v1/datasets`
- `DescribeDataset(ctx, dataset)` — `GET /v1/datasets/{dataset}`
- `QueryDataset(ctx, dataset, req)` — `POST /v1/datasets/{dataset}/query`
- `QueryDirectories(ctx, dataset, req)` — typed `DirectoryRow` query
- `QueryXLaunches(ctx, dataset, req)` — typed `XLaunchRow` query
- `QueryPerks(ctx, dataset, req)` — typed `PerkRow` query
- `QueryAll(ctx, dataset, req)` — fetches all pages following `next_cursor`
- `QueryPages(ctx, dataset, req, fn)` — streams pages to a callback
- `ExportDataset(ctx, dataset, req)` — `POST /v1/datasets/{dataset}/export` (never retried automatically)
- `DownloadExport(ctx, exportID)` — `GET /v1/exports/{exportId}`
- `GetAuthProviders(ctx)` — `GET /v1/auth/providers`

## Retries & Rate Limits

Safe reads (`GET` endpoints and `POST /v1/datasets/{dataset}/query`) automatically retry up to `DefaultMaxRetries` (`2`) times on HTTP `429`, `502`, `503`, and `504`, honoring `Retry-After` (delta-seconds or HTTP-date). If `Retry-After` exceeds `maxRetryDelay` (default `10s`), the client fails fast with `*RateLimitError` instead of sleeping for a shorter capped duration.

`ExportDataset` (`POST /v1/datasets/{dataset}/export`) is never retried automatically.

## Development

```bash
(cd openapi && sha256sum -c contract.sha256)
go vet ./...
go test -race -v ./...
```

## License

MIT — see [LICENSE](LICENSE).
