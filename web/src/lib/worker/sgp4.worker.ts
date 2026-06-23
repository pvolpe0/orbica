// SGP4 worker — Vite-bundled ES module worker. Imports satellite.js directly.
// Mirrors the prototype worker (parse / tick / orbit), but consumes OMM records
// from catalog.json and builds satrecs via OMM->TLE(Alpha-5) (ARCHITECTURE §4).

import * as satellite from 'satellite.js';
import { ommToTle } from '../omm2tle';
import { categoryIndex, shellIndex, PALETTE } from '../categories';
import type {
	CatalogObject,
	SceneMeta,
	WorkerInbound,
	WorkerOutbound
} from '../types';

const RE = 6371; // earth radius (km), matches prototype

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type SatRec = any;

let recs: SatRec[] = [];
let N = 0;

function post(msg: WorkerOutbound, transfer?: Transferable[]) {
	// @ts-expect-error worker scope postMessage
	self.postMessage(msg, transfer ?? []);
}

/**
 * Build satrecs + the compact SceneMeta the renderer consumes. The derived
 * fields (category/shell/altitude/period/year) come straight from the artifact
 * — the ingester already computed them per ARCHITECTURE §3, so we trust them.
 */
function buildMeta(objects: CatalogObject[]): SceneMeta {
	recs = [];
	const names: string[] = [];
	const ids: string[] = [];
	const years: number[] = [];
	const hasYearArr: number[] = [];
	const cats: number[] = [];
	const shells: number[] = [];
	const alts: number[] = [];
	const pers: number[] = [];
	const incs: number[] = [];
	const colors: number[] = [];
	// SATCAT enrichment → distinct lists + per-object indices (filter axes).
	const countries: string[] = [];
	const countryMap = new Map<string, number>();
	const countryIdxArr: number[] = [];
	const objectTypes: string[] = [];
	const objTypeMap = new Map<string, number>();
	const objTypeIdxArr: number[] = [];
	const operatorsArr: string[] = [];
	const manufacturersArr: string[] = [];
	const massesArr: number[] = [];

	for (const o of objects) {
		let r: SatRec;
		try {
			const [l1, l2] = ommToTle(o);
			r = satellite.twoline2satrec(l1, l2);
		} catch {
			continue;
		}
		// Skip records satellite.js could not initialize.
		if (!r || r.error) continue;

		const cat = categoryIndex(o.category);
		const shell = shellIndex(o.orbitShell);

		recs.push(r);
		names.push(o.name);
		ids.push(o.noradId);
		years.push(o.launchYear ?? 0);
		hasYearArr.push(o.launchYear == null ? 0 : 1);
		cats.push(cat);
		shells.push(shell);
		alts.push(o.altitudeKm ?? 0);
		pers.push(o.periodMin ?? 0);
		incs.push(o.inclinationDeg);
		const c = PALETTE[cat];
		colors.push(((c >> 16) & 255) / 255, ((c >> 8) & 255) / 255, (c & 255) / 255);

		const ck = o.country ?? '(unknown)';
		let ci = countryMap.get(ck);
		if (ci === undefined) {
			ci = countries.length;
			countries.push(ck);
			countryMap.set(ck, ci);
		}
		countryIdxArr.push(ci);

		const tk = o.objectType ?? '(unknown)';
		let ti = objTypeMap.get(tk);
		if (ti === undefined) {
			ti = objectTypes.length;
			objectTypes.push(tk);
			objTypeMap.set(tk, ti);
		}
		objTypeIdxArr.push(ti);

		operatorsArr.push(o.operator ?? '');
		manufacturersArr.push(o.manufacturer ?? '');
		massesArr.push(o.massKg ?? NaN);
	}

	N = recs.length;
	return {
		N,
		names,
		ids,
		years: Int16Array.from(years),
		hasYear: Uint8Array.from(hasYearArr),
		cats: Uint8Array.from(cats),
		shells: Uint8Array.from(shells),
		alts: Int32Array.from(alts),
		pers: Float32Array.from(pers),
		incs: Float32Array.from(incs),
		colors: Float32Array.from(colors),
		countries,
		countryIdx: Uint16Array.from(countryIdxArr),
		objectTypes,
		objTypeIdx: Uint8Array.from(objTypeIdxArr),
		operators: operatorsArr,
		manufacturers: manufacturersArr,
		masses: Float32Array.from(massesArr)
	};
}

self.onmessage = (e: MessageEvent<WorkerInbound>) => {
	const m = e.data;
	if (m.type === 'init') {
		try {
			const meta = buildMeta(m.objects);
			post({ type: 'ready', meta });
		} catch (err) {
			post({ type: 'err', msg: String((err as Error)?.message ?? err) });
		}
	} else if (m.type === 'tick') {
		const d = new Date(m.time);
		const pos = new Float32Array(N * 3);
		for (let i = 0; i < N; i++) {
			let p: { x: number; y: number; z: number } | false | undefined;
			try {
				p = satellite.propagate(recs[i], d).position as
					| { x: number; y: number; z: number }
					| false;
			} catch {
				p = undefined;
			}
			if (p) {
				pos[3 * i] = p.x / RE;
				pos[3 * i + 1] = p.y / RE;
				pos[3 * i + 2] = p.z / RE;
			} else {
				pos[3 * i] = pos[3 * i + 1] = pos[3 * i + 2] = NaN;
			}
		}
		post({ type: 'pos', pos, gmst: satellite.gstime(d) }, [pos.buffer]);
	} else if (m.type === 'orbit') {
		const d0 = new Date(m.time);
		const T = m.period * 60000;
		const K = 160;
		const pts = new Float32Array(K * 3);
		for (let k = 0; k < K; k++) {
			const d = new Date(d0.getTime() + (T * k) / K);
			let p: { x: number; y: number; z: number } | false | undefined;
			try {
				p = satellite.propagate(recs[m.index], d).position as
					| { x: number; y: number; z: number }
					| false;
			} catch {
				p = undefined;
			}
			if (p) {
				pts[3 * k] = p.x / RE;
				pts[3 * k + 1] = p.y / RE;
				pts[3 * k + 2] = p.z / RE;
			}
		}
		post({ type: 'orbitLine', pts }, [pts.buffer]);
	}
};
