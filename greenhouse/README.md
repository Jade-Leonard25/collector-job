# Greenhouse service

Set `DATABASE_URL`, a private service `API_KEY`, and comma-separated `GREENHOUSE_BOARD_TOKENS` (the board URL token, not an API key). The service fetches the public Greenhouse job-board feed and retains each provider listing URL and original JSON.

The public endpoint is intended for job-board access; that does not by itself establish commercial redistribution rights. Confirm the board's authorization and applicable Greenhouse/customer terms before distributing collected listings. Configure a separate PostgreSQL database for this service.

```sh
cp .env.example .env
# Set the required values in .env
go run .
```
