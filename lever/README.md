# Lever service

Set `DATABASE_URL`, a private service `API_KEY`, and comma-separated `LEVER_SITE_NAMES` (company career site identifiers, not API keys). The service retrieves public published postings from Lever's JSON endpoint and preserves the hosted listing URL and original JSON.

The public endpoint does not itself establish commercial redistribution rights. Confirm the board's authorization and applicable Lever/customer terms before distributing collected listings. Configure a separate PostgreSQL database for this service.

```sh
cp .env.example .env
# Set the required values in .env
go run .
```
