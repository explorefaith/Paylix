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
- The dashboard, sign in and register need the Go API and PostgreSQL. Those are not deployed for the
  public site, so those screens cannot complete a real sign in there. They work when the API runs
  locally.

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
