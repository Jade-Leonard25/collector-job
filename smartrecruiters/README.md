# SmartRecruiters service

Set `DATABASE_URL`, a private service `API_KEY`, and comma-separated `SMARTRECRUITERS_COMPANY_IDENTIFIERS`. Public postings are fetched without provider credentials; the service requests each posting detail to include its full description and source URL.

SmartRecruiters documents its Posting API for career-site use. Public visibility does not itself establish commercial redistribution rights, so verify board authorization and applicable SmartRecruiters/customer terms before distribution. Configure a separate PostgreSQL database for this service.

```sh
cp .env.example .env
# Set the required values in .env
go run .
```
