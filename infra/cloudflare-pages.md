# Deploy — Cloudflare Pages (frontend) + artifact publishing

How the static `/web` app and the catalog artifact reach production. The design
goal is **$0-ish, no servers, no per-user cost**: a static site on a CDN plus one
immutable data file refreshed daily. See `../docs/ARCHITECTURE.md` for the
data contract this deployment serves.

---

## 1. What gets deployed

| piece | what | where | how |
|-------|------|-------|-----|
| Frontend | `web/build/` (SvelteKit `adapter-static` output) | Cloudflare Pages | Pages build, or `wrangler pages deploy` |
| Data artifact | `ingest/dist/catalog.json(.gz)` | Cloudflare R2 **or** Pages `static/data/` | GitHub Actions cron (`.github/workflows/ingest.yml`) |

The browser fetches the artifact from **its own origin / CDN** — never from
CelesTrak. Two supported wirings (pick one):

- **A. Same-origin Pages asset** — the artifact lives at
  `https://<site>/data/catalog.json`. Simplest; data redeploys with (or alongside)
  the site.
- **B. R2 + custom domain** — the artifact lives at e.g.
  `https://data.<domain>/catalog/latest.json.gz`; the frontend fetches that URL.
  Cleaner separation: the site is immutable, the data updates on its own cadence.

---

## 2. Frontend on Cloudflare Pages

### Option 1 — Git integration (recommended)

In the Cloudflare dashboard → **Workers & Pages → Create → Pages → Connect to Git**:

| setting | value |
|---------|-------|
| Production branch | `main` |
| Framework preset | SvelteKit (or None) |
| Build command | `npm install && npm run build` |
| Build output directory | `web/build` |
| Root directory | `web` |
| Node version | `20` (set `NODE_VERSION=20` env var) |

`@sveltejs/adapter-static` emits a fully static site into `web/build/`, so Pages
just serves files — no Functions, no SSR.

### Option 2 — Direct upload with Wrangler

```bash
cd web
npm install
npm run build           # -> web/build/
npx wrangler@3 pages deploy build --project-name orbica
```

### SPA fallback / 404s

`adapter-static` prerenders routes. If you add client-routed paths later, set a
`fallback` in `svelte.config.js` (e.g. `index.html` or `404.html`) so deep links
resolve. For the v1 single-view app this isn't required.

---

## 3. Data artifact — two publishing paths

The cron workflow (`.github/workflows/ingest.yml`) runs the Go ingester daily
and publishes the result. It picks a path automatically from which secrets exist.

### Path A — Cloudflare R2 (immutable object store)

Recommended for the **immutable-CDN** design. The workflow writes two keys:

- `catalog/<UTC-timestamp>.json.gz` — `Cache-Control: public, max-age=31536000, immutable`
  (never overwritten; perfect for a permanent CDN cache / historical snapshots).
- `catalog/latest.json.gz` — `Cache-Control: public, max-age=3600, must-revalidate`
  (the stable pointer the frontend reads; refreshes daily).

Both objects are stored already-gzipped with `Content-Encoding: gzip` and
`Content-Type: application/json`, so a browser `fetch()` transparently
decompresses them.

**One-time setup**

1. Create an R2 bucket, e.g. `orbica-data`.
2. Attach a custom domain / public bucket URL (e.g. `data.<domain>`), or front it
   with a Worker, so the frontend can `fetch` it over HTTPS with CORS allowed.
3. Create an **R2 API token** (S3-compatible) with object read/write on that bucket.
4. Add the repo secrets below.

**CORS** (so the Pages origin can fetch cross-origin from R2) — bucket settings:

```json
[
  {
    "AllowedOrigins": ["https://<your-pages-domain>"],
    "AllowedMethods": ["GET", "HEAD"],
    "AllowedHeaders": ["*"],
    "MaxAgeSeconds": 3600
  }
]
```

The frontend then fetches `https://data.<domain>/catalog/latest.json.gz`.

### Path B — Cloudflare Pages asset (same origin)

If you'd rather ship the data with the site, the workflow runs `make sync` to copy
the fresh `catalog.json` + `meta.json` into `web/static/data/`, **rebuilds the static
site** (`npm ci && npm run build`), and runs `wrangler pages deploy web/build` so the
whole site redeploys with the new data baked in. The frontend reads the same-origin
`/data/catalog.json`. Simpler than R2, but every refresh is a full Pages deploy and
there's no immutable historical copy.

> The deploy must target `web/build` (the full static site), **not** `web/static/data`
> — deploying just the data directory would replace the site with bare JSON files.

---

## 4. Required repo secrets

Set these in **GitHub → Settings → Secrets and variables → Actions**. Never commit
tokens; the workflow reads them only from `secrets.*`.

| secret | path | purpose |
|--------|------|---------|
| `CLOUDFLARE_ACCOUNT_ID` | A + B | Cloudflare account id (R2 endpoint host + Pages) |
| `R2_BUCKET` | A | Target R2 bucket name |
| `R2_ACCESS_KEY_ID` | A | R2 S3 API access key id |
| `R2_SECRET_ACCESS_KEY` | A | R2 S3 API secret access key |
| `CLOUDFLARE_API_TOKEN` | B | Token with `Pages:Edit` |
| `CLOUDFLARE_PAGES_PROJECT` | B | Pages project name |

The workflow auto-selects: if the R2 secrets are present it publishes to R2; if the
Pages secrets are present it deploys the data via Pages; if neither, it still builds
and uploads the artifact to the workflow run and emits a warning.

---

## 5. Caching & immutability summary

- **Site (Pages):** Cloudflare fingerprints hashed assets; HTML is revalidated. Default
  behavior is fine — no extra config needed.
- **`latest.json.gz`:** short cache + `must-revalidate` → a fresh ingest is visible
  within roughly the cache window (≤1h), comfortably inside CelesTrak's 2h cadence.
- **`<timestamp>.json.gz`:** `immutable`, 1-year cache → free, permanent, content-stable
  snapshots; the basis for a future history/time-travel feature with zero extra storage logic.

This is the whole point of the architecture: real-time-feeling data with **no hot
database and no per-user compute** — just a static file on a CDN, recomputed in the
browser via client-side SGP4.

---

## 6. Local verification (no deploy)

```bash
export PATH="$PATH:/home/pablo/.local/go/bin"
cd ingest && make run && make sync      # build artifact, hand to web/static/data
cd ../web && npm install && npm run build && npm run preview
```

Open the preview URL and confirm the globe loads `/data/catalog.json`. Nothing in
this flow contacts CelesTrak from the browser.
