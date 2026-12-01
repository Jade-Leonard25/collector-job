# Ashby service

Set `DATABASE_URL`, a private service `API_KEY`, and comma-separated `ASHBY_BOARD_NAMES` (public job-board names, not API keys). The service fetches public postings, requests compensation fields, and retains each job's source listing URL and original JSON.

The public endpoint is designed to expose a company's job board; that does not itself establish commercial redistribution rights. Confirm board authorization and applicable Ashby/customer terms before distributing collected listings. Configure a separate PostgreSQL database for this service.

```sh
cp .env.example .env
# Set the required values in .env
go run .
```
