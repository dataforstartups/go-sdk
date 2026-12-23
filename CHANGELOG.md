# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-12-23

### Added
- Initial release of the official DataForStartups Go SDK (`github.com/dataforstartups/go-sdk`).
- Zero-dependency Go 1.22+ HTTP client with functional options (`WithBaseURL`, `WithHTTPClient`, `WithMaxRetries`, `WithMaxRetryDelay`, `WithSleep`, `WithToken`, `WithAPIKey`, `WithUserAgent`).
- Full coverage of DataForStartups Public API v1.0.0 endpoints: `ListDatasets`, `DescribeDataset`, `QueryDataset`, `QueryDirectories`, `QueryXLaunches`, `QueryPerks`, `QueryAll`, `QueryPages`, `ExportDataset`, `DownloadExport`, and `GetAuthProviders`.
- Typed errors (`*APIError`, `*AuthenticationError`, `*PaymentRequiredError`, `*RateLimitError`, `*NotFoundError`, `*InvalidRequestError`) with `errors.As` support and secret redaction.
- Safe-read retry logic honoring `Retry-After` with fail-fast when `Retry-After > maxRetryDelay`, and non-retriable `ExportDataset`.
- Pinned OpenAPI 3.1.0 contract (`openapi/openapi.json` + `openapi/contract.sha256`) and GitHub Actions CI.
