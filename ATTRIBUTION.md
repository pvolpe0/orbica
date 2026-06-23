# Attribution

Orbital Atlas is built on open data and open-source software. This project would not
exist without the following sources and libraries. Please honor their terms — in
particular CelesTrak's usage policy and rate limits.

The Orbital Atlas source code itself is licensed under the [MIT License](LICENSE).
The attributions below cover the **data** and **third-party libraries** it uses; those
carry their own terms, which are not superseded by this project's license.

---

## Data

### CelesTrak — orbital data (OMM + SATCAT)

Orbital element sets (OMM JSON) and the satellite catalog (SATCAT) are sourced from
**CelesTrak** (Dr. T.S. Kelso), <https://celestrak.org/>.

- Endpoints used (by the `/ingest` Go service only — never the browser):
  - OMM: `https://celestrak.org/NORAD/elements/gp.php?GROUP=active&FORMAT=json`
  - SATCAT: `https://celestrak.org/pub/satcat.csv`
- **Usage policy & rate limits.** CelesTrak rate-limits per IP (~250 MB/day, with
  progressive blocking for abuse) and updates data every ~2 hours. We comply by:
  - pulling **once per run** (one request per endpoint), on a 2-hourly schedule;
  - sending a **descriptive `User-Agent`** that identifies this client and links to the
    repository, per CelesTrak's request;
  - **never** allowing the browser/frontend to contact CelesTrak — end users only ever
    read our cached, CDN-served artifact.
- Underlying orbital data is generated from observations made available through the
  U.S. Space Force / 18th Space Defense Squadron via Space-Track and redistributed by
  CelesTrak. Review CelesTrak's site for the current usage terms before redistributing
  the data or running your own ingester.

### GCAT — physical & operator data (mass, manufacturer, operator)

Per-object mass, manufacturer, and resolved operator names are sourced from the
**General Catalog of Artificial Space Objects (GCAT)** by **Jonathan C. McDowell**,
<https://planet4589.org/space/gcat/>.

- Tables used (by the `/ingest` Go service only): the object catalog
  (`tsv/cat/satcat.tsv`) joined on the NORAD/`Satcat` id, and the organizations
  table (`tsv/tables/orgs.tsv`) to resolve owner/manufacturer codes to names.
- GCAT enrichment is **non-fatal**: if it is unavailable, the artifact still builds
  with CelesTrak data.
- **License: Creative Commons CC-BY.** Required citation:

> Jonathan C. McDowell, "General Catalog of Artificial Space Objects,"
> https://planet4589.org/space/gcat

### Natural Earth — coastline vectors

Coastline geometry (`coastlines.json`) is derived from **Natural Earth**,
<https://www.naturalearthdata.com/>.

> Made with Natural Earth. Free vector and raster map data @ naturalearthdata.com.

Natural Earth is in the **public domain** (no permission needed, attribution
appreciated). See <https://www.naturalearthdata.com/about/terms-of-use/>.

---

## Software libraries

### satellite.js — SGP4 propagation

SGP4/SDP4 orbital propagation in the browser is provided by **satellite.js**
(npm package `satellite.js`, v5.x — see `web/package.json`),
<https://github.com/shashwatak/satellite-js>. Licensed under the **MIT License**.
(The linked repo is the upstream declared by the shipped package's `repository`/`homepage`.)

Used in the Web Worker to turn orbital elements into live ECI positions
(`twoline2satrec` + `propagate`).

### three.js — WebGL rendering

3D rendering uses **three.js**, <https://threejs.org/> /
<https://github.com/mrdoob/three.js>. Licensed under the **MIT License**.

Used (vanilla, wrapped in a Svelte component) for the globe, the additive point
shader, atmosphere bloom, terminator, and orbit rings.

---

## Toolchain / framework

For completeness, the app is built with **SvelteKit** (MIT), **Svelte** (MIT),
**Vite** (MIT), and **TypeScript** (Apache-2.0); the ingester is written in **Go**
(BSD-3-Clause). These are listed here for transparency; consult each project for its
exact terms.

---

## A note on accuracy

Orbital Atlas is for visualization and education. Propagated positions are SGP4
estimates from periodically refreshed mean elements and are **not** suitable for
collision avoidance, operations, or any safety-critical use.
