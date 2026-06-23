// Types mirroring the catalog.json contract in /docs/ARCHITECTURE.md §2.
// NORAD ids are STRINGS everywhere (6-digit-safe). Unknown values are null.

export interface CatalogMeta {
	schemaVersion: string;
	generatedAt: string;
	source: string;
	ommGroup: string;
	ommEpochMin: string | null;
	ommEpochMax: string | null;
	count: number;
	satcatCount: number;
	/** Ordered category id list; index = render palette index (§3.1). */
	categories: string[];
	generator: string;
}

/** One object record. OMM mean elements + derived fields + SATCAT enrichment. */
export interface CatalogObject {
	// A. Identity
	noradId: string;
	name: string;
	intlDesignator: string | null;

	// B. OMM mean elements (required for SGP4)
	epoch: string;
	meanMotion: number;
	eccentricity: number;
	inclination: number;
	raOfAscNode: number;
	argOfPericenter: number;
	meanAnomaly: number;
	bstar: number;
	meanMotionDot: number;
	meanMotionDdot: number;
	ephemerisType: number;
	elementSetNo: number;
	revAtEpoch: number;
	classification: string;

	// C. Derived
	category: string;
	orbitShell: 'LEO' | 'MEO' | 'GEO' | 'HEO';
	launchYear: number | null;
	altitudeKm: number | null;
	periodMin: number | null;
	inclinationDeg: number;

	// D. SATCAT enrichment
	operator: string | null; // resolved org name (from GCAT)
	country: string | null;
	objectType: string | null;
	opsStatus: string | null;
	rcsSize: string | null;
	decayDate: string | null;

	// E. GCAT enrichment
	manufacturer: string | null;
	massKg: number | null;

	// Optional convenience (frontend MUST NOT depend on these)
	tleLine1?: string;
	tleLine2?: string;
}

export interface Catalog {
	meta: CatalogMeta;
	objects: CatalogObject[];
}

// ----- Worker message protocol -----

export interface WorkerInitMsg {
	type: 'init';
	objects: CatalogObject[];
}
export interface WorkerTickMsg {
	type: 'tick';
	time: number;
}
export interface WorkerOrbitMsg {
	type: 'orbit';
	index: number;
	time: number;
	period: number;
}
export type WorkerInbound = WorkerInitMsg | WorkerTickMsg | WorkerOrbitMsg;

/** Compact, transferable arrays the renderer consumes (mirrors prototype onReady). */
export interface SceneMeta {
	N: number;
	names: string[];
	ids: string[];
	years: Int16Array; // launch year (or sentinel; see hasYear)
	hasYear: Uint8Array; // 1 if launchYear known, else 0
	cats: Uint8Array; // category palette index
	shells: Uint8Array; // 0 LEO / 1 MEO / 2 GEO / 3 HEO
	alts: Int32Array; // altitudeKm (or 0 if null)
	pers: Float32Array; // periodMin
	incs: Float32Array; // inclinationDeg
	colors: Float32Array; // N*3 rgb in 0..1
	// SATCAT enrichment for filtering. *Idx arrays index into the distinct lists.
	countries: string[]; // distinct owner/country codes (first-seen order)
	countryIdx: Uint16Array; // per-object index into countries
	objectTypes: string[]; // distinct OBJECT_TYPE values (e.g. PAYLOAD, ROCKET BODY)
	objTypeIdx: Uint8Array; // per-object index into objectTypes
	// Per-object GCAT enrichment for the info panel (display only, not a filter axis).
	operators: string[]; // resolved org name ('' if unknown)
	manufacturers: string[]; // '' if unknown
	masses: Float32Array; // kg, NaN if unknown
}

export interface WorkerReadyMsg {
	type: 'ready';
	meta: SceneMeta;
}
export interface WorkerErrMsg {
	type: 'err';
	msg: string;
}
export interface WorkerPosMsg {
	type: 'pos';
	pos: Float32Array;
	gmst: number;
}
export interface WorkerOrbitLineMsg {
	type: 'orbitLine';
	pts: Float32Array;
}
export type WorkerOutbound =
	| WorkerReadyMsg
	| WorkerErrMsg
	| WorkerPosMsg
	| WorkerOrbitLineMsg;
