# USAJOBS service

This independently deployable service collects only from USAJOBS and writes to the PostgreSQL database configured by this folder's `.env`.

1. Replace the `DATABASE_URL` placeholder in `.env` with the USAJOBS Neon database URL.
2. The USAJOBS provider key and contact User-Agent are copied from the root `.env`; keep both secret/configured locally.
3. Keep the generated service `API_KEY` secret; send it in `X-API-Key`.
4. Run from this directory with `go run .`.

The service defaults to port `8082`. It provides `GET /health`, `GET /v1/sources`, `GET /v1/metrics`, `GET /v1/jobs`, `GET /v1/jobs/{id}`, `POST /v1/collection-runs`, and `GET /v1/collection-runs/{id}`. All `/v1` endpoints require this service's API key. The scrape hook queues one USAJOBS collection run; it does not fetch jobs synchronously in the HTTP request.

See the shared endpoint contracts in `../../docs/endpoints/`.
