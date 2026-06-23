# Orbital Atlas — Architecture & Data Contract

**Status:** canonical. This document is the contract every implementer (ingester, frontend, infra) follows.
If code and this document disagree, this document wins until it is explicitly changed.

**Scope of v1:** "Census" mode — a 3D inertial-frame globe rendering the live CelesTrak active-object
catalog (~15.8k objects), each propagated live with SGP4 in a Web Worker. This mirrors the validated
prototype at `/prototype/index.html`. No hot database. One gzipped static JSON artifact, refreshed every
2 hours by a scheduled job and served from a CDN. The browser NEVER calls CelesTrak.

---

## 0. TL;DR for implementers

- **Ingester (Go):** pull OMM JSON (`gp.php?GROUP=active&FORMAT=json`) + SATCAT CSV once per run, join on
  NORAD id, derive fields, write `catalog.json` and `catalog.json.gz` to `/ingest/dist/`.
- **Browser SGP4 path:** OMM mean elements → **TLE string with Alpha-5 catalog-number encoding** →
  `satellite.js` `twoline2satrec()` → `propagate()`. This is **tested and locked** (see §4). `json2satrec` /
  `sgp4init` are **NOT** part of satellite.js@5's public API, so they cannot be used in v1.
- **Frontend (SvelteKit + TS, static adapter):** load `/data/catalog.json`, build TLEs in the worker, render
  with vanilla three.js. Reuse the prototype's shaders, palette, categories, and HUD exactly.
- **6-digit safety:** every NORAD id is a **string** end to end. Alpha-5 encoding makes ids ≥ 100000 round-trip
  losslessly through `twoline2satrec`.

---

## 1. System overview & data flow

```
                CelesTrak (source of truth, rate-limited)
                 │   OMM JSON  gp.php?GROUP=active&FORMAT=json
                 │   SATCAT CSV satcat.php?FORMAT=csv
                 ▼
   ┌─────────────────────────────┐   runs once per invocation
   │  Go ingester  (/ingest)     │   GitHub Actions cron, every 2h
   │  • fetch OMM + SATCAT        │   descriptive User-Agent
   │  • join on NORAD id          │
   │  • derive category/shell/... │
   │  • emit ONE artifact         │
   └─────────────┬───────────────┘
                 │ writes
                 ▼
       /ingest/dist/catalog.json   (+ catalog.json.gz)   ← canonical output
                 │ integration copy (CI step or `make sync`)
                 ▼
       /web/static/data/catalog.json   ← frontend asset (served at /data/catalog.json)
                 │ published by adapter-static build
                 ▼
   ┌─────────────────────────────┐
   │  Browser (SvelteKit static) │
   │  • fetch /data/catalog.json │
   │  • Web Worker:              │
   │      OMM→TLE(Alpha-5)→satrec│
   │      propagate() per tick   │
   │  • vanilla three.js render  │
   └─────────────────────────────┘
```

Key properties this design relies on:

- Data is small and changes only every 2h ⇒ **no hot-path database**; the artifact is immutable-for-2h and
  fully CDN-cacheable.
- "Real-time" is **client-side compute**, not streaming ⇒ no websockets, no per-user server cost.
- The browser reads only our artifact ⇒ CelesTrak's rate limits (250 MB/day per IP, progressive blocks) are
  never touched by end users.

---

## 2. The static artifact: `catalog.json`

A single JSON document. Top-level is an object with `meta` and `objects`. Numbers use SI-ish units stated per
field. **NORAD ids are strings everywhere.** Unknown/absent values are `null` (never `""`, never `0` as a
sentinel) so the frontend can distinguish "unknown" from a real zero.

### 2.1 Top-level shape

```jsonc
{
  "meta": { /* see 2.2 */ },
  "objects": [ /* array of per-object records, see 2.3 */ ]
}
```

### 2.2 `meta` (artifact metadata)

| field             | type            | unit / format        | description |
|-------------------|-----------------|----------------------|-------------|
| `schemaVersion`   | string          | semver               | Contract version. v1 = `"1.0.0"`. Bump on any breaking field change. |
| `generatedAt`     | string          | ISO-8601 UTC         | When the ingester produced this artifact. |
| `source`          | string          | —                    | Always `"CelesTrak"`. |
| `ommGroup`        | string          | —                    | The GROUP queried, e.g. `"active"`. |
| `ommEpochMin`     | string\|null    | ISO-8601 UTC         | Oldest element-set epoch present (data freshness floor). |
| `ommEpochMax`     | string\|null    | ISO-8601 UTC         | Newest element-set epoch present. |
| `count`           | number          | integer              | `objects.length`. Cross-check on load. |
| `satcatCount`     | number          | integer              | How many objects were enriched from SATCAT (≤ `count`). |
| `categories`      | string[]        | —                    | Ordered category id list (see §3.1); index = render palette index. |
| `generator`       | string          | —                    | e.g. `"orbital-atlas-ingest/1.0.0"`; mirrors the User-Agent. |

### 2.3 Per-object record (`objects[]`)

Each record is the union of **OMM mean elements** (needed for SGP4), **derived** fields (computed by the
ingester so the browser never re-derives them), and **SATCAT enrichment**. The browser builds the TLE from the
OMM fields; the derived fields drive coloring, filtering, stats, and the inspector.

#### A. Identity

| field            | type         | unit / format          | source | notes |
|------------------|--------------|------------------------|--------|-------|
| `noradId`        | string       | 1–6 digit decimal      | OMM `NORAD_CAT_ID` | **string, 6-digit-safe.** e.g. `"25544"`, `"123456"`. |
| `name`           | string       | —                      | OMM `OBJECT_NAME` | Display name. May be `"TBA - TO BE ASSIGNED"`. |
| `intlDesignator` | string\|null | `YYYY-NNNP` (COSPAR)   | OMM `OBJECT_ID` | e.g. `"1998-067A"`. `null` if absent. |

#### B. OMM mean elements (required for browser SGP4 — do not omit any)

All carried verbatim from the CelesTrak OMM JSON. Units exactly as CelesTrak publishes them.

| field             | type    | unit                 | OMM field            | notes |
|-------------------|---------|----------------------|----------------------|-------|
| `epoch`           | string  | ISO-8601 UTC         | `EPOCH`              | Element-set epoch. CelesTrak emits e.g. `"2026-06-19T13:36:09.123456"` (no `Z`); treat as UTC. |
| `meanMotion`      | number  | rev/day              | `MEAN_MOTION`        | Raw TLE-style mean motion. **Do not** substitute satellite.js's Kozai-recovered `no`. |
| `eccentricity`    | number  | dimensionless (0–1)  | `ECCENTRICITY`       | e.g. `0.0006703`. |
| `inclination`     | number  | degrees              | `INCLINATION`        | 0–180. |
| `raOfAscNode`     | number  | degrees              | `RA_OF_ASC_NODE`     | RAAN, 0–360. |
| `argOfPericenter` | number  | degrees              | `ARG_OF_PERICENTER`  | 0–360. |
| `meanAnomaly`     | number  | degrees              | `MEAN_ANOMALY`       | 0–360. |
| `bstar`           | number  | 1/earth-radii        | `BSTAR`              | Drag term. Often `0`. |
| `meanMotionDot`   | number  | rev/day²             | `MEAN_MOTION_DOT`    | First derivative (already the "ndot" value, not ndot/2). |
| `meanMotionDdot`  | number  | rev/day³             | `MEAN_MOTION_DDOT`   | Second derivative. Usually `0`. |
| `ephemerisType`   | number  | integer              | `EPHEMERIS_TYPE`     | Usually `0` (SGP4). |
| `elementSetNo`    | number  | integer              | `ELEMENT_SET_NO`     | Element set number. |
| `revAtEpoch`      | number  | integer              | `REV_AT_EPOCH`       | Revolution number at epoch. |
| `classification`  | string  | single char          | `CLASSIFICATION_TYPE`| `"U"`/`"C"`/`"S"`. Almost always `"U"`. |

> **Why carry raw OMM and not a precomputed satrec or a precomputed TLE?** satellite.js@5 has no public satrec
> serializer, and a precomputed TLE would hide the Alpha-5 step the frontend must own. Carrying raw OMM keeps the
> artifact engine-agnostic and lets the worker build the satrec deterministically (§4). The ingester MAY also
> emit a convenience `tleLine1`/`tleLine2` pair (see §2.4), but the OMM fields are the source of truth.

#### C. Derived fields (computed by the ingester)

| field           | type          | unit            | how derived |
|-----------------|---------------|-----------------|-------------|
| `category`      | string        | enum id         | §3.1 algorithm. One of the §3.1 ids. |
| `orbitShell`    | string        | enum id         | One of `"LEO"`, `"MEO"`, `"GEO"`, `"HEO"` (§3.2). |
| `launchYear`    | number\|null  | integer year    | From `intlDesignator` (`YYYY` prefix); fallback SATCAT `LAUNCH_DATE` year; else `null`. |
| `altitudeKm`    | number\|null  | km              | Mean altitude `a − Rₑ`, `a = (μ/n²)^(1/3)`, `n = meanMotion·2π/86400`, `μ=398600.4418`, `Rₑ=6371`. Rounded to integer. |
| `periodMin`     | number\|null  | minutes         | `1440 / meanMotion`. |
| `inclinationDeg`| number        | degrees         | Copy of `inclination` (denormalized for the inspector/filters). |

> `orbitShell`/`altitudeKm`/`periodMin` use the same constants and thresholds as the prototype worker so derived
> stats match the validated product exactly. The shell uses the mean semi-major axis, not perigee/apogee.

#### D. SATCAT enrichment (joined on `noradId`)

Joined from the SATCAT CSV. All `null` when the object is not in SATCAT or the field is blank.

| field        | type          | unit / format     | SATCAT column   | notes |
|--------------|---------------|-------------------|-----------------|-------|
| `operator`   | string\|null  | —                 | `OWNER`         | Owner/operator code, e.g. `"US"`, `"SpaceX"` (SATCAT uses owner codes; keep as published). |
| `country`    | string\|null  | —                 | `OWNER`         | v1: same as `operator` (SATCAT has no separate country col). Reserved for a future code→name map. |
| `objectType` | string\|null  | enum              | `OBJECT_TYPE`   | `"PAYLOAD"` \| `"ROCKET BODY"` \| `"DEBRIS"` \| `"TBA"` \| `"UNKNOWN"`. |
| `opsStatus`  | string\|null  | code              | `OPS_STATUS_CODE`| e.g. `"+"` (operational), `"-"`, `"P"`, `"B"`, `"S"`, `"X"`, `"D"`, `"?"`. Keep the raw code. |
| `rcsSize`    | string\|null  | enum              | `RCS_SIZE`      | `"SMALL"` \| `"MEDIUM"` \| `"LARGE"` \| `null`. |
| `decayDate`  | string\|null  | ISO-8601 date     | `DECAY_DATE`    | `null` for on-orbit objects. Present ⇒ object has decayed. |

> v1 `GROUP=active` should contain no decayed objects, but `decayDate` is in the schema for forward
> compatibility (e.g. future "all" or historical groups).

### 2.4 Optional convenience fields

The ingester MAY include, per object, a precomputed Alpha-5 TLE so non-JS consumers can use it directly:

| field      | type   | notes |
|------------|--------|-------|
| `tleLine1` | string | 69-char line 1, Alpha-5 encoded `noradId`, valid checksum. |
| `tleLine2` | string | 69-char line 2, Alpha-5 encoded `noradId`, valid checksum. |

The frontend MUST NOT depend on these being present; it builds TLEs itself (§4) so the contract holds even if
this convenience pair is dropped to shrink the artifact.

### 2.5 Example record

```jsonc
{
  "noradId": "25544",
  "name": "ISS (ZARYA)",
  "intlDesignator": "1998-067A",

  "epoch": "2026-06-19T13:36:09.123456",
  "meanMotion": 15.50103472,
  "eccentricity": 0.0006703,
  "inclination": 51.6400,
  "raOfAscNode": 208.0000,
  "argOfPericenter": 130.0000,
  "meanAnomaly": 325.0000,
  "bstar": 0.00010270,
  "meanMotionDot": 0.00016717,
  "meanMotionDdot": 0,
  "ephemerisType": 0,
  "elementSetNo": 999,
  "revAtEpoch": 12345,
  "classification": "U",

  "category": "LEO",
  "orbitShell": "LEO",
  "launchYear": 1998,
  "altitudeKm": 421,
  "periodMin": 92.9,
  "inclinationDeg": 51.64,

  "operator": "ISS",
  "country": "ISS",
  "objectType": "PAYLOAD",
  "opsStatus": "+",
  "rcsSize": "LARGE",
  "decayDate": null
}
```

---

## 3. Derivation rules (single source of truth)

These mirror the prototype worker (`/prototype/index.html`, `parse()`), kept here so ingester and frontend stay
in lockstep. **Compute orbit shell first, then category** (category depends on shell).

Constants: `μ = 398600.4418`, `Rₑ = 6371`, `TWO_PI = 2π`.
`n_rad_s = meanMotion · 2π / 86400`; `a = (μ / n_rad_s²)^(1/3)`; `altitudeKm = a − Rₑ`.

### 3.1 Category (`category`) — palette order is fixed

Index = palette index = order in `meta.categories`. Colors are the prototype palette (hex):

| idx | id          | color (hex) | rule |
|-----|-------------|-------------|------|
| 0 | `STARLINK`    | `#3ec6ff`   | name contains `STARLINK` |
| 1 | `ONEWEB`      | `#c084fc`   | name contains `ONEWEB` |
| 2 | `GNSS`        | `#ffd166`   | name matches `/GPS\|NAVSTAR\|GALILEO\|GLONASS\|BEIDOU\|QZS\|IRNSS\|NVS/` |
| 3 | `GEO`         | `#ff7a90`   | `orbitShell === "GEO"` |
| 4 | `HEO`         | `#ff5d6b`   | `orbitShell === "HEO"` |
| 5 | `LEO_OTHER`   | `#e6eefb`   | `orbitShell === "LEO"` (and none above) |
| 6 | `MEO_OTHER`   | `#42e6a4`   | `orbitShell === "MEO"` (and none above) |

Evaluation order is top-to-bottom: STARLINK, then ONEWEB, then GNSS (all name-based), then the shell-based
buckets GEO, HEO, LEO_OTHER, MEO_OTHER. Name matching is case-insensitive on the uppercased name.

> `meta.categories` for v1 = `["STARLINK","ONEWEB","GNSS","GEO","HEO","LEO_OTHER","MEO_OTHER"]`. The frontend
> legend labels (`Starlink`, `OneWeb`, `GNSS`, `GEO belt`, `HEO`, `LEO other`, `MEO other`) map to these ids by
> index, exactly as the prototype.

### 3.2 Orbit shell (`orbitShell`) — uses eccentricity then mean altitude

```
if eccentricity > 0.25            -> "HEO"
else if altitudeKm < 2000         -> "LEO"
else if altitudeKm < 31000        -> "MEO"
else if altitudeKm < 40000        -> "GEO"
else                              -> "HEO"
```

(Identical to the prototype's `shell` 0/1/2/3 → LEO/MEO/GEO/HEO. The eccentricity gate captures Molniya-type
HEO regardless of mean altitude.)

### 3.3 Launch year (`launchYear`)

Prefer `intlDesignator`'s 4-digit year prefix (`"1998-067A"` → 1998). If absent/unparseable, use the SATCAT
`LAUNCH_DATE` year. If still unknown, `null`. (The prototype derived this from the TLE 2-digit epoch year as a
proxy; with OMM + SATCAT we use the true launch year, which is strictly better and powers the launch-year "time
machine" slider correctly.)

---

## 4. Browser propagation — the LOCKED decision

**Decision: OMM mean elements → synthesize a TLE string (Alpha-5 encoded NORAD id) → `satellite.js`
`twoline2satrec()` → `propagate()`.**

### 4.1 Why (rationale, tested not guessed)

satellite.js@5.0.0 was installed and inspected in Node. Findings:

- Public exports are: `twoline2satrec`, `propagate`, `sgp4`, `gstime`, `jday`, `invjday`, the coordinate
  converters (`eciToGeodetic`, `eciToEcf`, `ecfToEci`, …), `dopplerFactor`, `constants`, and the
  degree/radian helpers. **`json2satrec` and `sgp4init` are NOT exported** — they exist only as internal
  symbols inside the bundle and are unreachable from the package's public API (verified: `typeof
  s.sgp4init === "undefined"`, `typeof s.json2satrec === "undefined"`, including via the dist entry).
- Therefore the OMM-mean-elements-direct path (`json2satrec`/`sgp4init`) is **not available** in v1 with this
  library. The only public satrec constructor is `twoline2satrec`.
- `twoline2satrec` returns a satrec whose `satnum` is a **string** and natively accepts **Alpha-5** catalog
  fields. A synthetic TLE for catalog `123456` (Alpha-5 `"C3456"`) parsed to `satnum: "C3456"` with
  `error: 0`, decoded back to `123456`, and `propagate()` produced a valid ECI position — **byte-identical** to
  the same elements encoded as a 5-digit object. So the 6-digit path is correct and lossless.
- Forward direction (OMM fields → TLE → propagate) is exact. (Reading elements back *out* of a satrec yields the
  Kozai-recovered `no`, which differs from the raw `MEAN_MOTION`; this is why the artifact carries raw OMM and
  the worker never round-trips through the satrec to recover elements.)

This makes the chosen path both **6-digit-safe** and **dependency-minimal** (no forked/patched satellite.js, no
WASM, standard Vite worker import). If a future satellite.js exposes `sgp4init`/`json2satrec` publicly, we can
switch to feeding mean elements directly and delete the TLE-string layer — but that is out of scope for v1.

### 4.2 Alpha-5 catalog-number encoding (the part the frontend must own)

5-digit field, columns 3–7 of each TLE line. For ids ≥ 100000, the leading two digits (10–33) are replaced by a
single letter, **omitting `I` and `O`** (24 letters → values 10–33), followed by the low 4 digits.

```
alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ"     // no I, no O ; index 0 -> 10, ... index 23 -> 33

encode(n):
  n = int(n)
  if n < 100000: return zeroPad(n, 5)               // "25544"
  high = floor(n / 10000)                            // 10..33
  low  = n % 10000
  return alphabet[high - 10] + zeroPad(low, 4)       // 123456 -> "C3456"

decode(s):                                            // for display only
  c = s[0]
  if c is digit: return int(s)
  return (alphabet.indexOf(c) + 10) * 10000 + int(s[1:])
```

Range: catalog ids 100000–339999 are representable (CelesTrak's published Alpha-5 ceiling). The artifact's
`noradId` is always the **decimal string**; Alpha-5 exists only inside the synthesized TLE lines.

### 4.3 TLE synthesis (exact column layout)

Build two 69-char lines (68 content + 1 checksum). Fixed columns (1-indexed):

```
Line 1:
  col 1      "1"
  col 3-7    catalog (Alpha-5)        e.g. "C3456" / "25544"
  col 8      classification           "U"
  col 10-17  intl designator          "98067A  " (YY+launch#+piece, left-justified, blank-padded)
  col 19-32  epoch                    "YYDDD.DDDDDDDD"
  col 34-43  meanMotionDot/2          " .00008359"  (sign + leading-dot, no integer part; ndot/2 per TLE std)
  col 45-52  meanMotionDdot           " 00000+0"    (assumed-decimal exponential)
  col 54-61  bstar                    " 10270-3"    (assumed-decimal exponential)
  col 63     ephemeris type           "0"
  col 65-68  element set number       right-justified
  col 69     checksum (mod-10; digits summed, '-' counts as 1)

Line 2:
  col 1      "2"
  col 3-7    catalog (Alpha-5)        same as line 1
  col 9-16   inclination              "NNN.NNNN"  (deg)
  col 18-25  RAAN                     "NNN.NNNN"  (deg)
  col 27-33  eccentricity             "NNNNNNN"   (assumed leading "0."; 7 digits)
  col 35-42  arg of pericenter        "NNN.NNNN"  (deg)
  col 44-51  mean anomaly             "NNN.NNNN"  (deg)
  col 53-63  mean motion              "NN.NNNNNNNN" (rev/day)
  col 64-68  rev number at epoch      right-justified
  col 69     checksum
```

Notes:
- **epoch** `YYDDD.DDDDDDDD`: `YY` = last two digits of `epoch` year; `DDD.DDDDDDDD` = fractional day-of-year
  (Jan 1 00:00 UTC = day 1.0). Compute from the OMM `EPOCH` treated as UTC.
- **meanMotionDot** (cols 34-43): the artifact carries the full `ndot` (rev/day²; see §2.3), but TLE line 1
  stores **`ndot/2`** per the standard, so the synthesizer halves the artifact value when formatting this field.
  Both the Go ingester (`formatMMDot`) and the browser worker (`omm2tle.ts` `leadingDot`) apply the `/2` so their
  lines are byte-identical. (satellite.js's SGP4 ignores this term — drag comes from `bstar` — so it has no effect
  on propagation; halving is purely for TLE-standard conformance.)
- The assumed-decimal exponential format (`meanMotionDdot`, `bstar`): mantissa is 5 digits with an implied
  leading decimal point, sign char in front, then exponent sign and one digit. `0` → ` 00000+0`.
- **Checksum** is required and validated by `twoline2satrec`; compute it (sum of digits in cols 1–68, each `-`
  counts as 1, mod 10).

This synthesis was implemented and verified in Node against both a 5-digit (ISS) and a 6-digit (Alpha-5) object;
both produced `error: 0` satrecs and identical, valid propagation.

### 4.4 Worker responsibilities (mirrors the prototype)

The worker is a Vite-bundled module worker; `import satellite from "satellite.js"` directly (no `importScripts`).

- On `init`: receive the parsed `catalog.json` `objects`. For each, build `[l1, l2]` (§4.2–4.3) and
  `twoline2satrec(l1, l2)`; keep the satrec array. Skip records whose satrec has a non-zero `error`. Post back a
  compact `meta` payload of typed arrays the renderer needs (colors per `category` index, `launchYear` as
  Int16, `category`/`orbitShell` as Uint8, `altitudeKm` Int32, `periodMin`/`inclinationDeg` Float32, plus
  `name`/`noradId` string arrays) — exactly the shape the prototype's `onReady` consumes.
- On `tick` (sim time): `propagate(satrec, date)` for every object, fill a `Float32Array(N*3)` of ECI positions
  in earth-radius units (`pos.{x,y,z} / Rₑ`), `NaN` on failure; also post `gstime(date)` for `earth.rotation.z`
  (the day/night terminator and earth-fixed coastlines depend on this). Transfer the buffer.
- On `orbit` (selected index, period): sample ~160 points over one period for the orbit ring.

Render side is unchanged from the prototype: additive point shader with per-point `aColor`/`aVis`, bloom,
atmosphere, terminator from the solar vector, hover/click raycast, year filter, time-warp, search.

---

## 5. Directory layout & artifact handoff

```
/                          repo root
├─ ingest/                 Go service (the only thing that talks to CelesTrak)
│  ├─ go.mod
│  ├─ main.go              fetch → join → derive → emit
│  ├─ Makefile             `make run`, `make sync`
│  ├─ README.md
│  └─ dist/
│     ├─ catalog.json      ← CANONICAL OUTPUT (ingester writes here)
│     └─ catalog.json.gz   ← gzipped twin for CDN upload
├─ web/                    SvelteKit + TS, @sveltejs/adapter-static (client-only)
│  ├─ src/
│  │  ├─ lib/              three.js component, worker, OMM→TLE+Alpha-5, types
│  │  └─ routes/
│  └─ static/
│     ├─ data/
│     │  └─ catalog.json   ← FRONTEND ASSET (served at /data/catalog.json)
│     └─ coastlines.json   (from Natural Earth, via prototype)
├─ infra/
│  └─ (Cloudflare Pages notes, Fly.io stub)
├─ .github/workflows/
│  └─ ingest.yml           cron every 2h: run ingester, publish artifact to Cloudflare
├─ docs/
│  ├─ ARCHITECTURE.md      (this file — the contract)
│  └─ STATUS.md
├─ prototype/              READ-ONLY reference implementation (do not modify)
├─ README.md  LICENSE(MIT)  ATTRIBUTION.md  .gitignore
```

### Artifact handoff (the one rule that prevents drift)

1. Ingester always writes to **`/ingest/dist/catalog.json`** (+ `.gz`). It does not know about `/web`.
2. Integration copies `/ingest/dist/catalog.json` → **`/web/static/data/catalog.json`** so the frontend can
   serve it at `/data/catalog.json`. This copy is a `make sync` target and a CI step — never a manual edit.
3. The frontend fetches **`/data/catalog.json`** (relative to its own origin/CDN). It MUST NEVER fetch
   CelesTrak.
4. In production, CI uploads `/ingest/dist/catalog.json.gz` to Cloudflare (Pages asset or R2) and the Pages site
   references it from its own origin.

`dist/` and `web/static/data/catalog.json` are build outputs; `.gitignore` ignores both `dist/` and the live
`web/static/data/catalog.json` (regenerated by CI). A trimmed `web/static/data/catalog.sample.json` is committed
so a fresh clone builds/runs without the ingester (see STATUS.md). The contract above is fixed.

---

## 6. Local run commands (exact)

```bash
# 0) Go on PATH (per environment)
export PATH="$PATH:/home/pablo/.local/go/bin"

# 1) Ingest: pull OMM + SATCAT once, write the artifact
cd ingest
make run          # ≈ go run . ; writes dist/catalog.json (+ .gz). ONE polite pull per run.

# 2) Hand the artifact to the web app
make sync         # copies ingest/dist/catalog.json -> web/static/data/catalog.json
                  # (or from repo root: cp ingest/dist/catalog.json web/static/data/catalog.json)

# 3) Frontend: install, build (static), preview
cd ../web
npm install
npm run build     # @sveltejs/adapter-static -> web/build/
npm run preview   # serve the static build locally to verify

# (worker uses satellite.js bundled by Vite; nothing fetches CelesTrak from the browser)
```

CelesTrak etiquette enforced by the ingester: descriptive `User-Agent`
(e.g. `orbital-atlas-ingest/1.0.0 (+https://github.com/<owner>/<repo>)`), **one** request per endpoint per run,
no browser-side calls. Production refresh = the GitHub Actions cron (`/.github/workflows/ingest.yml`) every 2h.

---

## 7. Versioning & change control

- `meta.schemaVersion` is the contract version. Any change that removes/renames a field or changes a unit is a
  **breaking** change → bump major, update this doc and both consumers in the same change.
- Adding a nullable field is non-breaking → bump minor.
- The category list, palette, and shell thresholds are part of the contract (the prototype is the validated
  product); changing them requires updating §3 here and the frontend legend together.

---

## 8. Attribution (required, see /ATTRIBUTION.md)

- **CelesTrak** — orbital data (OMM + SATCAT); follow CelesTrak's usage policy and rate limits.
- **Natural Earth** — coastline vectors.
- **satellite.js** — SGP4 propagation (MIT).
- **three.js** — WebGL rendering (MIT).
