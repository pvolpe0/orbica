// OMM mean elements -> synthetic TLE string (Alpha-5 catalog encoding).
// This is the LOCKED browser-SGP4 path (ARCHITECTURE §4): the result feeds
// satellite.js twoline2satrec(). 6-digit-safe and lossless.

import type { CatalogObject } from './types';

// Alpha-5 alphabet: no I, no O. index 0 -> high digits 10, ... index 23 -> 33.
const ALPHA5 = 'ABCDEFGHJKLMNPQRSTUVWXYZ';

/** Encode a decimal NORAD id string into a 5-char Alpha-5 catalog field. */
export function encodeAlpha5(noradId: string): string {
	const n = parseInt(noradId, 10);
	if (!Number.isFinite(n)) return '00000';
	if (n < 100000) return n.toString().padStart(5, '0');
	const high = Math.floor(n / 10000); // 10..33
	const low = n % 10000;
	const letter = ALPHA5[high - 10] ?? 'Z';
	return letter + low.toString().padStart(4, '0');
}

/** Decode an Alpha-5 catalog field back to a decimal NORAD id (display only). */
export function decodeAlpha5(field: string): number {
	const c = field[0];
	if (c >= '0' && c <= '9') return parseInt(field, 10);
	const idx = ALPHA5.indexOf(c);
	if (idx < 0) return NaN;
	return (idx + 10) * 10000 + parseInt(field.slice(1), 10);
}

// ----- formatting helpers -----

/** Fixed-width float "NNN.NNNN": `width` total chars, `dec` decimals, right-justified. */
function fixed(value: number, width: number, dec: number): string {
	return value.toFixed(dec).padStart(width, ' ');
}

/**
 * Sign + leading-dot fractional (no integer part): " .00008359" / "-.00008359".
 * Used for ndot (first derivative of mean motion) in cols 34-43. The OMM value
 * is the full ndot, but TLE line 1 stores ndot/2 per the TLE standard, so we
 * halve here (matches the Go ingester's formatMMDot).
 */
function leadingDot(value: number): string {
	const half = value / 2;
	const sign = half < 0 ? '-' : ' ';
	// 8 fractional digits, drop the "0." prefix.
	const frac = Math.abs(half).toFixed(8).slice(2);
	return sign + '.' + frac;
}

/**
 * Assumed-decimal exponential field (8 chars), e.g. bstar / meanMotionDdot.
 * Mantissa = 5 implied-decimal digits, sign in front, then exp sign + 1 digit.
 * 0 -> " 00000+0".
 */
function expField(value: number): string {
	if (value === 0 || !Number.isFinite(value)) return ' 00000+0';
	const sign = value < 0 ? '-' : ' ';
	let mant = Math.abs(value);
	let exp = 0;
	// Normalize to mantissa in [0.1, 1): value = mant(0.xxxxx) * 10^exp.
	while (mant >= 1) {
		mant /= 10;
		exp += 1;
	}
	while (mant < 0.1 && mant !== 0) {
		mant *= 10;
		exp -= 1;
	}
	const digits = Math.round(mant * 1e5)
		.toString()
		.padStart(5, '0')
		.slice(0, 5);
	const es = exp < 0 ? '-' : '+';
	return sign + digits + es + Math.abs(exp).toString();
}

/** TLE epoch field "YYDDD.DDDDDDDD" from an ISO epoch treated as UTC. */
function epochField(iso: string): string {
	// CelesTrak emits e.g. "2026-06-19T13:36:09.123456" with no Z; treat as UTC.
	const d = new Date(iso.endsWith('Z') ? iso : iso + 'Z');
	const yy = (d.getUTCFullYear() % 100).toString().padStart(2, '0');
	const startOfYear = Date.UTC(d.getUTCFullYear(), 0, 1, 0, 0, 0, 0);
	// Jan 1 00:00 UTC == day 1.0
	const doy = (d.getTime() - startOfYear) / 86400000 + 1;
	// DDD.DDDDDDDD -> 12 chars total (3 int + dot + 8 dec)
	const s = doy.toFixed(8).padStart(12, '0');
	return yy + s;
}

/** Intl designator -> TLE cols 10-17 "YYNNNP   " (8 chars, left-justified). */
function intlDesigField(intl: string | null): string {
	if (!intl) return '        '.slice(0, 8);
	// "1998-067A" -> "98067A"
	const m = /^(\d{4})-(\d{2,3})([A-Z]{0,3})$/.exec(intl.trim());
	let s: string;
	if (m) {
		const yy = m[1].slice(2);
		const launchNo = m[2].padStart(3, '0').slice(0, 3);
		const piece = m[3];
		s = (yy + launchNo + piece).slice(0, 8);
	} else {
		s = intl.replace(/-/g, '').slice(0, 8);
	}
	return s.padEnd(8, ' ').slice(0, 8);
}

/** TLE mod-10 checksum over the first 68 chars (digits sum; '-' counts as 1). */
function checksum(line68: string): number {
	let sum = 0;
	for (let i = 0; i < 68 && i < line68.length; i++) {
		const ch = line68[i];
		if (ch >= '0' && ch <= '9') sum += ch.charCodeAt(0) - 48;
		else if (ch === '-') sum += 1;
	}
	return sum % 10;
}

/**
 * Build the two 69-char TLE lines for an OMM record (exact column layout, §4.3).
 * Returns [line1, line2]; both include a valid checksum.
 */
export function ommToTle(o: CatalogObject): [string, string] {
	const cat = encodeAlpha5(o.noradId); // 5 chars, cols 3-7
	const cls = (o.classification || 'U').slice(0, 1);

	// ----- Line 1 -----
	// 1-indexed columns; build as a 68-char body then append checksum.
	let l1 = '1 ';
	l1 += cat; // 3-7
	l1 += cls; // 8
	l1 += ' '; // 9
	l1 += intlDesigField(o.intlDesignator); // 10-17
	l1 += ' '; // 18
	l1 += epochField(o.epoch); // 19-32 (14 chars)
	l1 += ' '; // 33
	l1 += leadingDot(o.meanMotionDot); // 34-43 (10 chars)
	l1 += ' '; // 44
	l1 += expField(o.meanMotionDdot); // 45-52 (8 chars)
	l1 += ' '; // 53
	l1 += expField(o.bstar); // 54-61 (8 chars)
	l1 += ' '; // 62
	l1 += (o.ephemerisType ?? 0).toString().slice(0, 1); // 63
	l1 += ' '; // 64
	l1 += (o.elementSetNo ?? 0).toString().slice(-4).padStart(4, ' '); // 65-68
	l1 = l1.slice(0, 68).padEnd(68, ' ');
	l1 += checksum(l1).toString();

	// ----- Line 2 -----
	let l2 = '2 ';
	l2 += cat; // 3-7
	l2 += ' '; // 8
	l2 += fixed(o.inclination, 8, 4); // 9-16
	l2 += ' '; // 17
	l2 += fixed(o.raOfAscNode, 8, 4); // 18-25
	l2 += ' '; // 26
	// eccentricity: 7 digits, assumed leading "0."
	l2 += Math.round(Math.abs(o.eccentricity) * 1e7)
		.toString()
		.padStart(7, '0')
		.slice(0, 7); // 27-33
	l2 += ' '; // 34
	l2 += fixed(o.argOfPericenter, 8, 4); // 35-42
	l2 += ' '; // 43
	l2 += fixed(o.meanAnomaly, 8, 4); // 44-51
	l2 += ' '; // 52
	l2 += fixed(o.meanMotion, 11, 8); // 53-63
	l2 += (o.revAtEpoch ?? 0).toString().slice(-5).padStart(5, ' '); // 64-68
	l2 = l2.slice(0, 68).padEnd(68, ' ');
	l2 += checksum(l2).toString();

	return [l1, l2];
}
