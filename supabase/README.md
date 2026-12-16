# SwipPay on Supabase

SwipPay uses Supabase only as hosted PostgreSQL. The Go API connects directly
with pgx (no PostgREST, no anon key, no Supabase Auth) and enforces tenant
isolation in its own queries, so Row Level Security stays disabled.

## One-time setup (your Supabase account, ~3 minutes)

1. Create a project at supabase.com (any region near BD, e.g. Singapore).
2. Dashboard → SQL Editor → paste `supabase/migrations/20261210000000_swippay_init.sql` → Run.
   (Or with the CLI: `supabase link --project-ref <ref> && supabase db push`.)
3. Dashboard → Project Settings → Database → copy the **Session pooler** URI.
   It looks like `postgresql://postgres.<ref>:<password>@aws-0-<region>.pooler.supabase.com:5432/postgres`.
4. Put it in the API's `DATABASE_URL` with `sslmode=require` (see `.env.production.example`).
   Generate `swippay_MASTER_KEY` with `openssl rand -base64 32` and store it safely —
   losing/rotating it permanently breaks stored device & webhook secrets.

## Notes

- Migrations also run automatically at API startup (golang-migrate), so the
  SQL Editor step is only required if you start the API before creating tables.
- Pooler in transaction mode + `prepare_statement` queries can conflict; the
  session pooler (or direct connection) avoids that. SwipPay uses the session pooler.
- Backups: Supabase dashboard → Database → Backups (enable PITR on paid plans).
