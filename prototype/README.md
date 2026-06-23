# Orbital Atlas — prototype (Census mode)

A WebGL globe that propagates the **live CelesTrak active-satellite catalog** (~15,800 objects)
with real SGP4 orbital mechanics, in the browser, off the main thread.

This is a throwaway prototype to *feel* the product before committing to the production
stack. It is intentionally one file.

## Run it

WebGL textures, fetch(), and Web Workers want a real origin (not `file://`), so serve it:

```bash
cd prototype
python3 -m http.server 8000
# then open http://localhost:8000
```

(If you're on the Pi over SSH: `ssh -L 8000:localhost:8000 pi` and open it on your Mac.)

## Controls

- **drag** rotate · **scroll** zoom · **click a satellite** → details + its orbit ring
- **Time**: pause / 1× / 60× / 300× / 1800× — crank it up to watch orbits become rings
- **Catalog fills up →**: drag the year slider (or hit ▶) to reveal objects by launch year.
  Nearly empty until ~2019, then the Starlink era erupts.
- **Legend**: click a category to toggle it; counts are live and filter-aware.

## Data

- Snapshot: `active.tle` from `celestrak.org/NORAD/elements/gp.php?GROUP=active` (one polite pull).
- The browser reads our local snapshot, **never CelesTrak directly** (they rate-limit hard:
  250 MB/day per IP, 2-hour update cadence, progressive blocks). In production a Go job
  refreshes this every 2h.

### Production note: OMM, not TLE
This prototype feeds **TLE** into `satellite.js` because that's what the library consumes
directly. **Production must ingest OMM (JSON)**: CelesTrak runs out of 5-digit catalog
numbers at 69999 (~2026-07-12), after which new objects get 6-digit IDs (100000+) that the
legacy TLE format cannot represent. OMM has no such limit; feed its mean elements to SGP4.

## What this proves about the infra (product → infra, backwards)

- Data is tiny and changes every 2h → **no hot-path database needed**; serve one gzipped
  artifact off a CDN. Postgres/PostGIS demoted to "phase 2" (history & analytics) only.
- "Real-time" is **client-side compute, not streaming** → no websockets; responses are
  immutable-for-2h and fully CDN-cacheable → scales for ~$0.
- One Web Worker handled 15.8k SGP4 with 0 failures → approach validated; full debris
  catalog (~30k) may want 2–4 workers or a WASM SGP4 core.
- The product needed custom point shaders + orbit rings → favor **Three.js (Threlte)** over
  deck.gl for the production renderer. Still SvelteKit + TS + WebGL.
