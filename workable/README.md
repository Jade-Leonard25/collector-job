# Workable service

Set `DATABASE_URL`, a private service `API_KEY`, and comma-separated `WORKABLE_ACCOUNT_SUBDOMAINS` (public careers account identifiers, not API keys). The service uses Workable's public careers-widget endpoint and preserves source listing URLs and the original job JSON.

The endpoint's public availability does not itself establish commercial redistribution rights. Confirm board authorization and applicable Workable/customer terms before distributing collected listings. Configure a separate PostgreSQL database for this service.

```sh
cp .env.example .env
# Set the required values in .env
go run .
```
