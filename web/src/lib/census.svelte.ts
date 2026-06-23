// Shared census state using Svelte 5 runes. The Globe component writes counts
// and selection; the HUD components read them. Keeps three.js out of the UI.

import type { SceneMeta } from './types';

export interface SelectedInfo {
	name: string;
	id: string;
	year: number | null;
	altKm: number;
	periodMin: number;
	inclination: number;
	category: string; // legend label
	country: string | null; // raw SATCAT owner code (InfoPanel maps to a name)
	objectType: string | null; // raw OBJECT_TYPE (e.g. PAYLOAD)
	operator: string | null; // GCAT resolved org name
	manufacturer: string | null; // GCAT resolved org name
	massKg: number | null; // GCAT mass (kg)
}

class CensusState {
	loaded = $state(false);
	loadingMsg = $state('starting…');
	error = $state<string | null>(null);

	total = $state(0); // total objects in catalog
	visible = $state(0); // visible after filters
	clock = $state('—'); // UTC clock string
	fps = $state(0); // live render framerate (perf readout)

	// Live per-category and per-shell counts (filter-aware).
	catCounts = $state<number[]>([0, 0, 0, 0, 0, 0, 0]);
	shellCounts = $state<number[]>([0, 0, 0, 0]); // LEO MEO GEO HEO

	// Filter UI state
	catOn = $state<boolean[]>([true, true, true, true, true, true, true]);
	filterYear = $state(2026);
	rate = $state(1);
	live = $state(0); // bumped by the "Live" button to snap the sim to real-time now
	liveMode = $state(false); // "live" engaged: real-time now, 1×, current year — any time/year change clears it
	follow = $state(false); // camera locks onto + travels with the selected satellite

	// Country filter (single-select; '' = all). Lists/counts set on load.
	countries = $state<string[]>([]); // distinct owner codes (data order)
	countryCounts = $state<number[]>([]); // total per country (for the dropdown)
	countrySel = $state(''); // selected owner code, '' = all

	// Object-type filter (toggles, aligned to objectTypes).
	objectTypes = $state<string[]>([]);
	typeOn = $state<boolean[]>([]);
	typeCounts = $state<number[]>([]); // filter-aware

	// Selection / search
	selected = $state<SelectedInfo | null>(null);
	searchResult = $state(''); // '✓' | 'no match' | ''

	// Year bounds (derived from data on load)
	yearMin = $state(1957);
	yearMax = $state(2026);

	meta: SceneMeta | null = null;
}

export const census = new CensusState();
