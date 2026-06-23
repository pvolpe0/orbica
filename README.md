# Orbica

**A live, browser-rendered census of everything humanity has left in orbit.**

~15,800 active satellites and rocket bodies, each propagated with real **SGP4** orbital
mechanics **live in your browser** — off the main thread, on a 3D inertial-frame globe.
Drag to rotate, crank the time-warp to watch orbits sweep into rings, scrub the
launch-year slider to watch the Starlink era erupt out of an empty sky.

- **~15,800 objects** — the full active CelesTrak catalog, every working satellite and rocket body
- **Real SGP4 in a Web Worker** — true positions computed every tick, off the main thread (not a fetch)
- **"Real-time" for ~$0** — no database, no per-user backend; one immutable, CDN-cached artifact
- **Inspect anything** — filter by class / country / object type; read any object's live orbital elements
- **A time machine** — launch-year slider + time-warp up to 1800× (orbits resolve into rings)
- **Won't break in 2026** — built on OMM, not TLE, for the 6-digit NORAD-catalog-id rollover

---

Built as a portfolio case study in a specific kind of engineering: turning a small,
slow-changing open dataset into something that *feels* real-time, for essentially $0 in
running cost, with no database and no per-user backend.

> **Status:** v1 "Census" mode. Ingester + frontend + infra implemented; see
> [`docs/STATUS.md`](docs/STATUS.md). The validated UX reference is the one-file
> prototype in [`prototype/`](prototype/).

## The problem

Public space-situational-awareness data is open but awkward:

- **It's rate-limited at the source.** CelesTrak serves the catalog but caps usage at
  ~250 MB/day per IP with progressive blocking, and updates only every ~2 hours. You
  cannot let a browser fan out to it directly — a popular page would get the whole
  origin blocked.
- **"Live positions" aren't in the data.** The catalog gives you *orbital elements*,
  not coordinates. A satellite's position has to be **computed** from those elements
  for the current instant via SGP4. That's compute, not a fetch.
- **The identifier scheme is changing under everyone's feet.** Objects are keyed by a
  5-digit NORAD catalog number — and the 5-digit space runs out at 69999, projected
  around **2026-07-12**. New objects get 6-digit ids (100000+) that the legacy **TLE**
  text format physically cannot hold. Anything built on TLE has a hard expiry date.

So the interesting question isn't "can you draw dots on a globe" — it's: *how do you
serve a rate-limited, compute-derived, format-changing dataset to arbitrary visitors,
in real time, cheaply, without it breaking in mid-2026?*

---

## The open dataset

[**CelesTrak**](https://celestrak.org/) (Dr. T.S. Kelso), the long-standing public
source for orbital data, via two endpoints, pulled **once per run** by our ingester:

- **OMM** (Orbit Mean-Elements Message) JSON —
  `gp.php?GROUP=active&FORMAT=json`. The mean orbital elements SGP4 needs, in a
  modern JSON schema with **no 5-digit-id limit**.
- **SATCAT** (Satellite Catalog) CSV — object type, owner, ops status, RCS size,
  launch/decay dates. Joined onto OMM by NORAD id for enrichment.

Coastline vectors are from [**Natural Earth**](https://www.naturalearthdata.com/)
(public domain). Full credits in [`ATTRIBUTION.md`](ATTRIBUTION.md).

---

## Architecture

```
   CelesTrak  (rate-limited source of truth)
   OMM JSON + SATCAT CSV
        │   ONE polite pull per run, descriptive User-Agent
        ▼
 ┌──────────────────────────┐   GitHub Actions cron, every 2h
 │  Go ingester  (/ingest)  │   fetch → join → derive → emit
 └────────────┬─────────────┘
              │ writes
              ▼
   catalog.json (+ .gz)  ──────►  Cloudflare R2 / Pages (immutable, CDN-cached)
              │
              ▼ fetched once, same-origin / CDN — NEVER CelesTrak
 ┌──────────────────────────┐
 │ Browser (SvelteKit static)│
 │  Web Worker: OMM → TLE     │  ← SGP4 per object, per tick, off main thread
 │  (Alpha-5) → satellite.js  │
 │  Vanilla three.js renderer │  ← point shader, bloom, terminator, orbit rings
 └──────────────────────────┘
```

The full data contract — every artifact field, the derivation rules, the column-exact
TLE synthesis — lives in [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md). The two
decisions worth calling out:

### 1. Future-proofing for the 6-digit rollover (OMM, not TLE)

The ingester consumes **OMM JSON**, not TLE, and every NORAD id is treated as a
**string end-to-end** so 6-digit ids (100000+) round-trip losslessly. The browser still
uses `satellite.js`, whose only public satrec constructor is `twoline2satrec` — so the
worker synthesizes a TLE string on the fly using **Alpha-5** catalog-number encoding
(the leading two digits 10–33 collapse to a single letter, omitting `I`/`O`). This was
**tested in Node, not guessed**: a 6-digit object (Alpha-5 `"C3456"`) parses with
`error: 0` and propagates byte-identically to its 5-digit equivalent. Orbica does
not break in July 2026.

### 2. Client-side SGP4 + an immutable CDN artifact

Because the data is tiny and changes only every 2 hours, there is **no hot-path
database** and **no streaming**. A scheduled job recomputes one gzipped JSON artifact;
a CDN serves it immutably; the browser does the "real-time" part itself by running SGP4
in a Web Worker, advancing every animation tick. The consequences:

- **No per-user server cost.** Positions are computed on the client. The origin serves
  one cached file. Traffic scales like static hosting — ~$0.
- **The source's rate limit is never touched by users.** Only the cron job — exactly
  once per run, with a descriptive User-Agent — ever talks to CelesTrak.
- **"Real-time" with no infrastructure.** No websockets, no queue, no Postgres. The hard
  part is math in a worker, not ops.

### Stack

| layer | choice | why |
|-------|--------|-----|
| Ingest | Go, single binary | fast, dependency-light, trivial to run in CI |
| Propagation | `satellite.js` (SGP4) in a Vite-bundled Web Worker | battle-tested SGP4; off the main thread |
| Render | **vanilla three.js** in a Svelte component | full control of the point shader / bloom / orbit rings (not deck.gl, not Threlte) |
| App | SvelteKit + TypeScript, `adapter-static` | client-only static site, no SSR |
| Hosting | Cloudflare Pages (site) + R2 (artifact) | CDN, immutable cache, no servers |
| Refresh | GitHub Actions cron (2h) | the only thing that talks to CelesTrak |

---

## Repo layout

```
ingest/   Go ingester — pulls OMM + SATCAT, derives fields, emits dist/catalog.json(.gz)
web/      SvelteKit + TS static app — three.js globe + SGP4 worker
infra/    Cloudflare Pages notes + Fly.io phase-2 API stub
docs/     ARCHITECTURE.md (the contract) + STATUS.md
prototype/  read-only one-file UX reference (the validated product)
.github/workflows/ingest.yml   2-hourly cron: run ingester, publish to Cloudflare
```

---

## Run it locally

Prerequisites: Node 20+, Go 1.26 (on this machine, put Go on PATH with
`export PATH="$PATH:/home/pablo/.local/go/bin"`).

```bash
# 1) Ingest — one polite pull from CelesTrak, write the artifact
cd ingest
make run          # writes dist/catalog.json (+ .gz)
make sync         # copies it to web/static/data/catalog.json

# 2) Frontend — install, build the static site, preview it
cd ../web
npm install
npm run build     # @sveltejs/adapter-static -> web/build/
npm run preview   # serve the static build; open the printed URL
```

Nothing in the browser ever contacts CelesTrak — the page reads only the local
`/data/catalog.json`. Deployment details are in
[`infra/cloudflare-pages.md`](infra/cloudflare-pages.md).

---

## Features (v1, mirroring the prototype)

- 3D inertial-frame globe, ~15.8k objects, live SGP4 in a Web Worker
- Category coloring (Starlink / OneWeb / GNSS / GEO / HEO / LEO / MEO) with live,
  filter-aware counts
- Launch-year "time machine" slider — watch the catalog fill up
- Time-warp 1×…1800× — orbits become rings
- Day/night terminator from a real solar vector; vector coastlines
- Atmosphere bloom, hover tooltips, click/search to inspect (details + orbit ring)
- Dark, glowing HUD aesthetic

---

## Phase-2 roadmap

v1 is deliberately a static site. The things a static artifact can't do become the
phase-2 API ([`infra/fly.toml`](infra/fly.toml) is the stub):

- **History & time travel** — keep the immutable timestamped artifacts and let users
  scrub backward through real catalog snapshots (the immutable-CDN design already
  produces these for free).
- **Analytics & charts** — Observable Plot views (launches per year, altitude/inclination
  density, operator share). Deferred from v1 on purpose.
- **Conjunction / proximity queries** — "what's near this object," which needs server-side
  spatial compute over the full set.
- **Full debris catalog (~30k+)** — a much larger set may want 2–4 workers or a WASM SGP4
  core; the worker contract is designed to scale that way.
- **Go read API on Fly.io** — scale-to-zero service backing the above, reading the same
  immutable artifact the site does. Not on the v1 critical path.

---

## License & attribution

Code is [MIT](LICENSE). Data and libraries have their own terms — see
[`ATTRIBUTION.md`](ATTRIBUTION.md). In particular, respect
[CelesTrak's usage policy](https://celestrak.org/) and rate limits: the browser must
never call CelesTrak directly, and the ingester pulls once per run with a descriptive
User-Agent.
