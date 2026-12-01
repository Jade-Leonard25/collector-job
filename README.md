# Source services

Each folder is an independently runnable service built on the shared implementation in `internal/backend`. Every service loads its own `.env`, connects to its own PostgreSQL/Neon database, has a distinct server `API_KEY`, and collects only its configured provider. ZipRecruiter remains excluded as requested.

Copy each `.env.example` to `.env`, set that source's Neon `DATABASE_URL`, private service `API_KEY`, and source-specific board/account identifier(s). USAJOBS also needs its provider-issued `USAJOBS_API_KEY` and `USAJOBS_USER_AGENT`; the Greenhouse, Lever, Ashby, Workable, and public SmartRecruiters endpoints do not require provider credentials for public postings. The checked-in examples contain placeholders only; actual `.env` files are ignored by Git.

Run each service from its own directory after replacing its `DATABASE_URL` placeholder and setting its board/account identifier:

```sh
cd services/jobicy && go run .
cd services/usajobs && go run .
cd services/greenhouse && go run .
cd services/lever && go run .
cd services/ashby && go run .
cd services/workable && go run .
cd services/smartrecruiters && go run .
```

Ports default to `8081` for Jobicy, `8082` for USAJOBS, `8083` for Greenhouse, `8084` for Lever, `8085` for Ashby, `8086` for Workable, and `8087` for SmartRecruiters. The source endpoints require their own `X-API-Key`; this service key is not a provider API key. `GET /health` is public/read-only. `POST /v1/collection-runs` enqueues one source-specific scrape; `GET /v1/collection-runs/{id}` reports its state. Each service runs one collection worker and allows only one active collection at a time.

Each scraper keeps its own database and exposes a paginated authenticated `/v1/jobs` API. The separate [`main_function/`](../main_function/README.md) service triggers configured scraper collection webhooks, then imports those job pages in batches into the central database. Source service URLs and each source service's private `API_KEY` must be configured in the main function service.

Pinpoint is not included because its documented External API requires a provider-issued `X-API-KEY`; do not use the generated service key as a substitute. Recruitee and Gem are also not included because a supported public no-key job feed and its terms have not been verified. Public endpoint access for the included ATSs does not automatically grant commercial redistribution rights. Source databases retain raw provider data internally, while public job API responses expose structured requirements and provider listing URLs rather than verbatim descriptions or raw payloads. Operators must still verify board authorization, applicable terms, and required displayed attribution before redistributing listings.
# collector-job
