<div align="center">

# Orbica

**Every satellite in orbit, live.**

~15,800 active satellites and rocket bodies, propagated in real time with **SGP4** —
in your browser, on a 3D globe.

### ▶ [Try it live](https://orbica-app.pages.dev/explore)

[![Live demo](https://img.shields.io/badge/demo-live-3ec6ff?logo=cloudflare&logoColor=white)](https://orbica-app.pages.dev/explore)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Svelte 5](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)
![three.js r169](https://img.shields.io/badge/three.js-r169-000000?logo=three.js&logoColor=white)
![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Backend: none](https://img.shields.io/badge/backend-none-success)

![Orbica — ~15,800 satellites and rocket bodies on the live 3D globe](docs/hero.png)

</div>

---

Orbica renders the **entire active CelesTrak catalog** — every working satellite and tracked
rocket body, **15,831 objects** as of this snapshot — as a live 3D globe. Each one is
propagated from its real orbital elements with **SGP4**, off the main thread, every animation
frame. There's no database, no per-user backend, and the browser never calls an upstream API:
the whole thing runs off one CDN-cached JSON file and math in a Web Worker.

Drag to rotate. Crank time-warp until orbits resolve into rings. Scrub the launch-year slider
to watch the Starlink era erupt out of an empty sky. Click any object to read its live orbital
elements.

## Highlights

- **15,831 objects, live** — the full active catalog, SGP4-propagated every tick in an
  ES-module Web Worker (zero-copy position transfer), not a position feed.
- **"Real-time" for ~$0** — no database, no server, no websockets; one immutable, gzipped JSON
  artifact behind a CDN. Traffic scales like static hosting.
- **Won't break in July 2026** — ingests **OMM**, not TLE, and encodes NORAD IDs with
  **Alpha-5**, so the imminent 6-digit catalog-number rollover is a non-event.
- **Inspect anything** — click a satellite for its live altitude, period, inclination, operator,
  manufacturer, mass, and a drawn orbit ring.
- **A time machine** — launch-year slider (animated "fill-up") + time-warp to 1800×.
- **Zero-dependency ingester** — a single Go binary, standard library only (no `go.sum`).

## Demo

Filter to a single constellation, inspect a satellite, scrub through time — **[try the live app](https://orbica-app.pages.dev/explore)**:

<div align="center">
<img width="760" alt="Orbica demo — isolate a constellation, inspect a satellite, warp time" src="https://github.com/user-attachments/assets/43ed234c-4ec0-482b-90b7-9a491dbb58f3" />
</div>

## Watch the trailer

A ~2-minute cinematic tour of the whole arc — sixty years of the orbital era:

<div align="center">
<a href="https://vimeo.com/1203933507"><img width="760" alt="▶ Watch the Orbica trailer (on Vimeo)" src="docs/trailer-poster.png" /></a>
</div>

## Why it's interesting

Public space-situational-awareness data is open but awkward:

- **It's rate-limited at the source.** CelesTrak caps usage (~250 MB/day per IP, progressive
  blocking) and refreshes every ~2h.
- **"Live positions" aren't in the data.** The catalog gives *orbital elements*, not coordinates.
  A position has to be **computed** from those elements for the current instant via SGP4. That's
  compute, not a fetch.
- **The identifier scheme is changing.** The 5-digit NORAD space runs out around **2026-07-12**;
  new 6-digit IDs can't fit the legacy TLE text format. Anything built on TLE has an expiry date.

So the real question isn't "can you draw dots on a globe" — it's *how do you serve a
rate-limited, compute-derived, format-changing dataset to arbitrary visitors, in real time,
cheaply, without it breaking in mid-2026?* Orbica is the answer to that.

## How it works

```
   CelesTrak  (rate-limited source of truth)          GCAT (mass / operator)
   OMM JSON + SATCAT CSV                               Natural Earth (coastlines, pre-baked)
        │   one polite pull per run, descriptive UA
        ▼
 ┌──────────────────────────┐   GitHub Actions cron, daily
 │  Go ingester  (/ingest)  │   fetch → join → derive → emit
 └────────────┬─────────────┘
              │ writes catalog.json (+ .gz)
              ▼
   Cloudflare Pages / R2  ──────►  immutable, CDN-cached artifact
              │
              ▼ fetched once, same-origin / CDN — NEVER CelesTrak
 ┌───────────────────────────┐
 │ Browser (SvelteKit static) │
 │  Web Worker: OMM → Alpha-5 │  ← SGP4 per object, per tick, off the main thread
 │  TLE → satellite.js (SGP4) │
 │  Vanilla three.js renderer │  ← point shader, terminator, orbit rings, coastlines
 └───────────────────────────┘
```

<details>
<summary><b>The two decisions worth calling out</b></summary>

**1. Client-side SGP4 + an immutable CDN artifact.** Because the data is tiny and refreshes just
once a day, there's no hot-path database and no streaming. A scheduled Go job recomputes one
gzipped JSON artifact; a CDN serves it immutably; the browser does the "real-time" part itself
by running SGP4 in a Web Worker every frame. Positions are computed on the client, so there's
**no per-user server cost**, and only the cron job — once per run, with a descriptive
`User-Agent` — ever talks to CelesTrak.

**2. OMM, not TLE (the 2026-safe path).** The ingester consumes **OMM JSON** and treats every
NORAD ID as a **string** end-to-end, so 6-digit IDs round-trip losslessly. The browser still
uses `satellite.js`, whose only public constructor is `twoline2satrec` — so the worker
synthesizes a TLE on the fly using **Alpha-5** catalog-number encoding, with the exact 69-column
layout and valid mod-10 checksums. Verified in Node: a synthetic 6-digit object parses with
`error: 0` and propagates byte-identically to its 5-digit equivalent.

</details>

## Features

- 3D inertial-frame globe, ~15.8k objects, **live SGP4 in a Web Worker**
- **Category coloring** (Starlink / OneWeb / GNSS / GEO / HEO / LEO / MEO) with live,
  filter-aware counts and per-category toggles
- **Launch-year "time machine"** — drag or play the slider to watch the catalog fill up
- **Time-warp** — pause · 1× · 60× · 300× · 1800×, a **Live** button to snap back to the
  real-time present, and a live UTC clock; orbits become rings
- **Hover to inspect** (name + altitude) and **click to select** — full panel with live orbital
  elements + operator / manufacturer / mass, and a drawn orbit ring
- **Follow-cam** — ride along with a selected satellite
- **Day/night terminator** from a real solar vector, vector coastlines, atmosphere glow
- Robust **screen-space picking** with Earth-occlusion culling (click tiny moving dots at any zoom)

## Tech stack

| Layer | Choice | Notes |
|-------|--------|-------|
| Ingest | **Go 1.26**, single binary | standard library only — no external deps, no `go.sum` |
| Propagation | **satellite.js 5** (SGP4) in a Web Worker | OMM → Alpha-5 TLE → `twoline2satrec`, off-thread |
| Render | **vanilla three.js r169** | custom point shader, bloom, terminator, orbit rings (not deck.gl / Threlte) |
| App | **Svelte 5 + SvelteKit 2**, `adapter-static`, TypeScript | client-only static site, no SSR |
| Hosting (design) | Cloudflare Pages + R2 | CDN, immutable cache, no servers |
| Refresh | GitHub Actions cron (daily) | the only thing that talks to CelesTrak |

## Data & attribution

- **[CelesTrak](https://celestrak.org/)** (Dr. T.S. Kelso) — OMM element sets + SATCAT, the
  source of truth. Pulled **once per run** with a descriptive `User-Agent`; the browser never
  contacts it. Respect [CelesTrak's usage policy](https://celestrak.org/).
- **[GCAT](https://planet4589.org/space/gcat/)** (Jonathan C. McDowell, CC-BY) — mass,
  manufacturer, and resolved operator names. Non-fatal enrichment.
- **[Natural Earth](https://www.naturalearthdata.com/)** (public domain) — coastline vectors.

Full terms in [`ATTRIBUTION.md`](ATTRIBUTION.md). Code is [MIT](LICENSE).

> Orbica is for visualization and education. SGP4 positions are estimates from periodically
> refreshed mean elements — **not** suitable for collision avoidance or any safety-critical use.

## Status & roadmap

**v1 "Census" mode** — the globe and ingester are built and **live at
[orbica-app.pages.dev](https://orbica-app.pages.dev/explore)** (Cloudflare Pages). The daily
data-refresh (the ingest cron → Cloudflare publish) is wired but its secrets aren't set yet, so
the live catalog is a recent snapshot. The architecture contract lives in
[`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

Phase-2, designed for but not built: history / time-travel over immutable snapshots, analytics
charts, conjunction queries, the full debris catalog, and a scale-to-zero Go read API.
