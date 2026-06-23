# Orbital Atlas — Ingester (`/ingest`)

The Go service that is the **only** component allowed to talk to CelesTrak. It
pulls the live catalog once per run, derives the fields the frontend needs, and
emits a single static artifact. The browser never calls CelesTrak — it only ever
reads `catalog.json`.

This service implements the data contract in
[`../docs/ARCHITECTURE.md`](../docs/ARCHITECTURE.md). **If code and that document
disagree, the document wins.**

## What it does

1. **Fetch (one polite request per endpoint per run):**
   - OMM JSON — `https://celestrak.org/NORAD/elements/gp.php?GROUP=active&FORMAT=json`
   - SATCAT CSV — `https://celestrak.org/pub/satcat.csv`

   Both use a descriptive `User-Agent`
   (`orbital-atlas-ingest/1.0.0 (+https://github.com/pvolpe0/orbital-atlas)`),
   bounded retries with exponential backoff + jitter, and a 256 MiB read ceiling.
   429 / 5xx are retried; other 4xx are fatal.

2. **Join** OMM ⟵ SATCAT on the **NORAD id treated as a string** (normalized so
   `"00123"` and `"123"` match). 6-digit ids (100000+) round-trip losslessly.

3. **Derive** (identical constants/thresholds to the prototype worker):
   - `altitudeKm = (μ/n²)^⅓ − Rₑ`, `n = MEAN_MOTION·2π/86400`, `μ=398600.4418`, `Rₑ=6371`
   - `periodMin = 1440 / MEAN_MOTION`
   - `orbitShell`: ecc > 0.25 → HEO; else alt < 2000 → LEO; < 31000 → MEO; < 40000 → GEO; else HEO
   - `category` (fixed palette order): STARLINK, ONEWEB, GNSS (name-based), then GEO/HEO/LEO_OTHER/MEO_OTHER (shell-based)
   - `launchYear`: COSPAR designator year, else SATCAT `LAUNCH_DATE` year, else `null`

4. **Emit** `dist/catalog.json` and a gzipped twin `dist/catalog.json.gz`. Each
   object also carries an optional convenience **Alpha-5 TLE pair**
   (`tleLine1`/`tleLine2`, valid checksums); the frontend builds its own TLEs and
   does not depend on these.

The artifact `meta` records schema version, generation time, source, OMM group,
the element-set epoch range (data freshness), counts, and the ordered category
list (= render palette index).

## Run

```bash
export PATH="$PATH:/home/pablo/.local/go/bin"   # Go on PATH (per environment)

make build      # compile (no network)
make test       # offline unit tests: Alpha-5, TLE column layout/checksum, derivation
make run        # ONE pull per endpoint; writes dist/catalog.json(.gz)
make sync       # copy dist/catalog.json -> ../web/static/data/catalog.json
```

`make run` is `go run . -dist dist`. Override the output dir with `-dist <path>`.

On success the final stdout line is machine-parseable:

```
OK  records=<n> satcat=<n>  <path> (<size>)  <path>.gz (<size>)  epoch=<min>..<max>  elapsed=<d>
```

Progress/retry logs go to **stderr**; only the summary goes to **stdout**.

## CelesTrak etiquette

- Descriptive `User-Agent` with a repo URL.
- **One** request per endpoint per run (no polling, no browser-side calls).
- Production refresh is the GitHub Actions cron (every 2h) in
  `../.github/workflows/ingest.yml` — not a local loop. CelesTrak rate-limits per
  IP (250 MB/day, progressive blocks); respect it.

## Files

| file            | role |
|-----------------|------|
| `main.go`       | orchestration: fetch → join → derive → emit + summary |
| `celestrak.go`  | HTTP client, retries/backoff, OMM/SATCAT fetch |
| `omm.go`        | OMM JSON types; string-safe NORAD id decode |
| `satcat.go`     | SATCAT CSV parse (header-keyed) + id normalization |
| `derive.go`     | category / shell / altitude / period / launch year |
| `tle.go`        | Alpha-5 encoding + TLE synthesis (§4.2–4.3) |
| `artifact.go`   | artifact types + JSON/gzip writer |
| `version.go`    | schema version, generator name, User-Agent |
| `ingest_test.go`| offline unit tests |

## Output (git-ignored)

`dist/` is a build output and is ignored by the repo `.gitignore`. The canonical
artifact is `dist/catalog.json`; `make sync` hands it to the web app.
