# DataForStartups Go SDK

Official Go client for the [DataForStartups REST API](https://api.dataforstartups.io): list, describe, query and export 11 datasets for startups.

- Zero third-party runtime dependencies (Go 1.22+ standard library only)
- Idiomatic functional options (`WithBaseURL`, `WithHTTPClient`, `WithMaxRetries`, `WithMaxRetryDelay`, `WithSleep`, `WithToken`, `WithAPIKey`, `WithUserAgent`)
- Typed errors supporting `errors.As` (`*APIError`, `*AuthenticationError`, `*PaymentRequiredError`, `*RateLimitError`, `*NotFoundError`, `*InvalidRequestError`) that never leak tokens or `Authorization` headers
- Automatic cursor pagination (`QueryAll`, `QueryPages`) and `Retry-After`-aware retries on safe reads (never retrying `ExportDataset`)

## Installation

Go installs it from the GitHub repo:

```bash
go get github.com/dataforstartups/go-sdk@main
```

## Datasets

| Dataset | Schema family |
| --- | --- |
| `startup-directories`, `mcp-directories`, `design-directories`, `mac-app-directories` | `directory` |
| `x-launches` | `x_launch` |
| `startup-credits`, `oss-perks` | `perk` |
| `ambassador-programs` | `ambassador` |
| `founder-posts` | `post` |
| `ugc-posts` | `ugc` |
| `angel-investors` | `angel` |

The API can add more. A dataset, schema family, access value or error code that this SDK does not know arrives as its plain value.

## Rows a Month

| Plan | Rows a month |
| --- | --- |
| Free | 300 |
| Founder, Lifetime | 3,000 |
| Team | 10,000 |

- Every row you get counts, also one you got before. Filter first and set a limit.
- The Free plan gets 25 rows each of `founder-posts` and `ugc-posts` (`access` is `paid`). All other datasets are free within the 300 rows.
- Exports need a paid plan, and every row in the file counts. A link works for 15 minutes and 3 downloads.
- When the rows run out in the middle of a query, you get the ones that are left and a next cursor. The next call fails with `row_limit_reached`.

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
			// Code is "row_limit_reached" or "payment_required".
			log.Fatalf("%s: %s (upgrade: %s, new rows: %s)", payErr.Code, payErr.Message, payErr.CheckoutURL, payErr.ResetsAt)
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
- `QueryAmbassadors(ctx, dataset, req)` — typed `AmbassadorRow` query
- `QueryPosts(ctx, dataset, req)` — typed `PostRow` query
- `QueryUGC(ctx, dataset, req)` — typed `UGCRow` query
- `QueryAngels(ctx, dataset, req)` — typed `AngelRow` query
- `QueryAll(ctx, dataset, req)` — fetches all pages following `next_cursor`. On an error it returns the rows it already has too
- `QueryPages(ctx, dataset, req, fn)` — passes each page to a callback before it asks for the next one
- `ExportDataset(ctx, dataset, req)` — `POST /v1/datasets/{dataset}/export` (never retried automatically)
- `DownloadExport(ctx, exportID)` — `GET /v1/exports/{exportId}`
- `GetAuthProviders(ctx)` — `GET /v1/auth/providers`

## Paging and Errors

Rows count against your month, so `QueryAll` never throws away the ones it has. Use them before you look at the error:

```go
rows, err := client.QueryAll(ctx, dataforstartups.DatasetStartupCredits, nil)
save(rows) // also has the rows from before a failed page

var payErr *dataforstartups.PaymentRequiredError
if errors.As(err, &payErr) && payErr.Code == "row_limit_reached" {
	fmt.Println("New rows on", payErr.ResetsAt)
}
```

HTTP 402 has two codes:

- `payment_required`: the Free plan does not include this. The checkout URL is where to upgrade.
- `row_limit_reached`: the rows of this month are used up, or an export has more rows than you have left. The reset time says when you get new ones. There is a checkout URL only if a bigger plan helps.

Both are in `*PaymentRequiredError`, with `Code`, `Message`, `CheckoutURL` and `ResetsAt`. The last two are empty when the API did not send them.

## Retries & Rate Limits

The API allows 60 calls a minute. After that it answers `429` with `Retry-After: 60`.

Safe reads (`GET` endpoints and `POST /v1/datasets/{dataset}/query`) automatically retry up to `DefaultMaxRetries` (`2`) times on HTTP `429`, `502`, `503`, and `504`, honoring `Retry-After` (delta-seconds or HTTP-date). If `Retry-After` exceeds `maxRetryDelay` (default `10s`), the client fails fast with `*RateLimitError` instead of sleeping for a shorter capped duration.

`ExportDataset` (`POST /v1/datasets/{dataset}/export`) is never retried automatically.

## Development

```bash
(cd openapi && sha256sum -c contract.sha256)
go vet ./...
go test -race -v ./...
bash scripts/check-contract.sh # compares openapi/openapi.json with the live API
```

## License

MIT — see [LICENSE](LICENSE).
