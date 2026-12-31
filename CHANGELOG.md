# Changelog

All notable changes to this project will be documented in this file.

## [0.2.0] - 2026-12-31

Follows version 1.1.0 of the REST API.

### Added
- Constants for the datasets `ambassador-programs`, `founder-posts`, `ugc-posts` and `angel-investors`, and for their schema families.
- `QueryAmbassadors`, `QueryPosts`, `QueryUGC` and `QueryAngels` with typed rows.
- `Access` on `DatasetSummary` and `DatasetDescription`, and `PreviewLimited` on query responses.
- `ResetsAt` on `*PaymentRequiredError`. `Code` tells `row_limit_reached` from `payment_required`.
- The newer fields of `DirectoryRow` (category, cost text and traffic) and `Transcript` on `XLaunchRow`.
- `scripts/check-contract.sh` and a daily workflow that compare the pinned contract with the live API.

### Changed
- `QueryAll` returns the rows it already has together with the error, because those rows count against the month.
- `DirectoryRow.RequiresAccount`, `DirectoryRow.RequiresBacklink` and `XLaunchRow.Language` are pointers, because the API can send null.
- The typed query responses are aliases of `TypedQueryResponse[T]`.
- Export links work for 15 minutes and 3 downloads.
- The README installs from GitHub.

## [0.1.0] - 2026-12-23

### Added
- Initial release of the official DataForStartups Go SDK (`github.com/dataforstartups/go-sdk`).
- Zero-dependency Go 1.22+ HTTP client with functional options (`WithBaseURL`, `WithHTTPClient`, `WithMaxRetries`, `WithMaxRetryDelay`, `WithSleep`, `WithToken`, `WithAPIKey`, `WithUserAgent`).
- Full coverage of DataForStartups Public API v1.0.0 endpoints: `ListDatasets`, `DescribeDataset`, `QueryDataset`, `QueryDirectories`, `QueryXLaunches`, `QueryPerks`, `QueryAll`, `QueryPages`, `ExportDataset`, `DownloadExport`, and `GetAuthProviders`.
- Typed errors (`*APIError`, `*AuthenticationError`, `*PaymentRequiredError`, `*RateLimitError`, `*NotFoundError`, `*InvalidRequestError`) with `errors.As` support and secret redaction.
- Safe-read retry logic honoring `Retry-After` with fail-fast when `Retry-After > maxRetryDelay`, and non-retriable `ExportDataset`.
- Pinned OpenAPI 3.1.0 contract (`openapi/openapi.json` + `openapi/contract.sha256`) and GitHub Actions CI.
