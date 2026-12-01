# Jobicy service

This independently deployable service collects only from Jobicy and writes to the PostgreSQL database configured by this folder's `.env`.

1. Replace the `DATABASE_URL` placeholder in `.env` with the Jobicy Neon database URL.
2. Keep the generated `API_KEY` secret; send it in `X-API-Key`.
3. Run from this directory with `go run .`.

The service defaults to port `8081`. It provides `GET /health`, `GET /v1/sources`, `GET /v1/metrics`, `GET /v1/jobs`, `GET /v1/jobs/{id}`, `POST /v1/collection-runs`, and `GET /v1/collection-runs/{id}`. All `/v1` endpoints require this service's API key. The scrape hook queues one Jobicy collection run; it does not fetch jobs synchronously in the HTTP request.

See the shared endpoint contracts in `../../docs/endpoints/`.
