# Web hosting

The public site runs on Freebuff Sites (Cloudflare Workers).

- Live URL: https://paylix-cy7kq8-preview.freebuff.site
- Site ID: 39e0fbcf-6406-4997-beaf-bc734bc404a8
- Environment: preview (published)
- Next.js version: 16.4.6. Next 16.5.x crashes on Workers with the current
  OpenNext adapter, so keep Next at 16.4.6 until the adapter supports 16.5.

## Change the site

1. Edit the app in `apps/web`.
2. Run the local server and check it: `cd apps/web && npm run dev`.
3. Build and publish: prepare the Next build for Sites, then deploy to the
   preview environment and publish it again.

The build output stays in `apps/web/freebuff-sites-build/` and is ignored by Git.

## What works on the live site

- Landing page, policy, sign in, and register screens render.
- The dashboard needs the Go API at `localhost:8080` and PostgreSQL. Neither
  runs on the deployed Worker, so the dashboard shows an error there.
- Sign in and register need the same API, so their forms cannot sign anyone in
  on the live site.
