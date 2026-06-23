// SATCAT owner/country codes → friendly names, and OBJECT_TYPE labels.
// CelesTrak uses short owner codes (e.g. "US", "PRC", "CIS"); we show readable
// names where known and fall back to the raw code otherwise. Filtering always
// keys on the raw code, so an unmapped code still filters correctly.

export const COUNTRY_NAMES: Record<string, string> = {
	US: 'United States',
	PRC: 'China',
	CIS: 'Russia / CIS',
	UK: 'United Kingdom',
	JPN: 'Japan',
	IND: 'India',
	FR: 'France',
	GER: 'Germany',
	IT: 'Italy',
	ESA: 'ESA',
	CA: 'Canada',
	SPN: 'Spain',
	SKOR: 'South Korea',
	TURK: 'Türkiye',
	AUS: 'Australia',
	SES: 'SES',
	ITSO: 'Intelsat (ITSO)',
	GLOB: 'Globalstar',
	ORB: 'Orbcomm',
	NOR: 'Norway',
	LUXE: 'Luxembourg',
	NETH: 'Netherlands',
	BRAZ: 'Brazil',
	ARGN: 'Argentina',
	ISRA: 'Israel',
	IRAN: 'Iran',
	UAE: 'United Arab Emirates',
	SAFR: 'South Africa',
	THAI: 'Thailand',
	INDO: 'Indonesia',
	MALA: 'Malaysia',
	SING: 'Singapore',
	POL: 'Poland',
	SWED: 'Sweden',
	SWTZ: 'Switzerland',
	BEL: 'Belgium',
	DEN: 'Denmark',
	FIN: 'Finland',
	AUST: 'Austria',
	GREC: 'Greece',
	POR: 'Portugal',
	CZCH: 'Czechia',
	HUN: 'Hungary',
	UKR: 'Ukraine',
	KAZ: 'Kazakhstan',
	BELA: 'Belarus',
	VTNM: 'Vietnam',
	EGYP: 'Egypt',
	SAUD: 'Saudi Arabia',
	QAT: 'Qatar',
	MEX: 'Mexico',
	CHLE: 'Chile',
	COL: 'Colombia',
	PER: 'Peru',
	NIG: 'Nigeria',
	ALG: 'Algeria',
	MNG: 'Mongolia',
	BGD: 'Bangladesh',
	PAKI: 'Pakistan',
	RP: 'Philippines',
	NZ: 'New Zealand',
	EUME: 'EUMETSAT',
	EUTE: 'Eutelsat',
	IM: 'Inmarsat',
	NICO: 'New ICO',
	O3B: 'O3b Networks',
	RASC: 'RascomStar-QAF',
	AB: 'Arabsat',
	ABS: 'Asia Broadcast Satellite',
	AZER: 'Azerbaijan',
	LAOS: 'Laos',
	STCT: 'Singapore / Taiwan',
	USBZ: 'United States / Brazil',
	FRIT: 'France / Italy',
	TBD: 'To be determined',
	'(unknown)': 'Unknown'
};

export function countryName(code: string | null | undefined): string {
	if (!code) return 'Unknown';
	return COUNTRY_NAMES[code] ?? code;
}

const OBJECT_TYPE_LABELS: Record<string, string> = {
	PAYLOAD: 'Payload',
	'ROCKET BODY': 'Rocket body',
	DEBRIS: 'Debris',
	UNKNOWN: 'Unknown',
	'(unknown)': 'Unknown'
};

export function objectTypeLabel(t: string | null | undefined): string {
	if (!t) return 'Unknown';
	if (OBJECT_TYPE_LABELS[t]) return OBJECT_TYPE_LABELS[t];
	// Title-case any unmapped raw value.
	return t.charAt(0).toUpperCase() + t.slice(1).toLowerCase();
}
