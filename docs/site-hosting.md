# Web hosting

The public site runs on Vercel, built from this repository.

- Live URL: https://verify-paylix.vercel.app
- `apps/web/vercel.json` sets the framework, the build and install commands and the APK download
  redirect.
- The mobile app's default API base is `https://verify-paylix.vercel.app/backend`, which the Next
  proxy forwards to the Go API.

## Change the site

1. Edit the app in `apps/web`.
2. Run the local server and check it: `cd apps/web && npm run dev`.
3. `npm run lint` and `npm run build` before publishing.
4. Deploy from the Vercel project so the new build is published.

## What works on the live site

- Landing page, policy, sign in, and register screens render.
- The Next proxy at `/backend/*` forwards to the Go API on Render, and the API is reachable and healthy.
  Checked on 2026-12-13: `https://verify-paylix.vercel.app/backend/health` returns the API's own
  `{"status":"ok"}`. The Render free instance sleeps when idle, so the first request can take about a
  minute.
- **The deployed API is an early build.** `/v1/transactions`, `/v1/devices`, `/v1/api-keys` and
  `/v1/webhook` exist (they answer 401 without a session), but `/v1/dashboard/summary` and every
  monitoring route (`/v1/providers`, `/v1/evidence`, `/v1/orders`, `/v1/fraud/events`, `/v1/audit-logs`)
  and every workspace route (`/v1/team`, `/v1/merchant/2fa`, `/v1/merchant/sessions`,
  `/v1/dashboard/metrics`) return a plain 404. `main` is still at the 0.2.0 release and the workspace work
  lives on `feat/app-lock-qr-auth-stage`, so the running build predates both: either the service tracks a
  branch without them, or it has not been redeployed since they landed. Redeploying from a branch that has
  them is what closes this.
- If the service keeps `PAYLIX_SKIP_MIGRATE=true`, schema is **not** applied at boot: apply
  `supabase/migrations/20261213000000_monitoring_core.sql` and
  `supabase/migrations/20261213120000_workspace.sql` in the Supabase SQL Editor first, or set the flag to
  `false` so the embedded migrations run on start. The API embeds `server/migrations` (`//go:embed *.sql`),
  so any binary built from a branch that has them can apply them itself.

## The APK download

`/download/paylix.apk` redirects to the APK attached to the latest GitHub release:

    https://github.com/explorefaith/Paylix/releases/latest/download/paylix.apk

The redirect is declared in both `apps/web/next.config.ts` and `apps/web/vercel.json`. The APK is
about 46 MB, so it is served from the release rather than bundled into the site.
`scripts/release-apk.sh` still copies the built APK to `apps/web/public/download/paylix.apk` for
local checks; that file is gitignored and is not what visitors download.

Publishing a release therefore means: `scripts/build-apk.sh`, then attach
`app/build/outputs/apk/release/app-release.apk` to a new GitHub release under the name `paylix.apk`.
The `latest` URL then serves the new APK with no website change.
