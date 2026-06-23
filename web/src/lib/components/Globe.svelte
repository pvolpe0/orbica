<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { base } from '$app/paths';
	import { OrbitalScene, sunEci } from '$lib/three/scene';
	import { census } from '$lib/census.svelte';
	import { display } from '$lib/display.svelte';
	import { CATEGORIES } from '$lib/categories';
	import SGP4Worker from '$lib/worker/sgp4.worker?worker';
	import type { Catalog, SceneMeta, WorkerOutbound } from '$lib/types';

	let canvas: HTMLCanvasElement;
	let tip: HTMLDivElement;

	let scene: OrbitalScene | null = null;
	let worker: Worker | null = null;
	let meta: SceneMeta | null = null;
	let N = 0;

	let simTime = Date.now();
	let busy = false;
	let last = performance.now();
	let tickTimer: ReturnType<typeof setInterval> | null = null;

	// hover state (read in pointermove handler)
	let hoverXY: [number, number] = [0, 0];
	let hoverPending = false;
	let downXY: [number, number] | null = null;
	let dragging = false; // true while the pointer is down — skip hover picks
	let hoverRaf = 0; // cancellable handle for the hover loop
	let lastHoverT = 0; // throttle timestamp
	const HOVER_MS = 60; // min ms between hover picks (~15Hz is plenty)

	// ---- tick driver ----
	function tick() {
		if (!busy && meta && worker) {
			busy = true;
			worker.postMessage({ type: 'tick', time: simTime });
		}
	}

	// "Live" button: census.live bumps → snap the sim to the real-time present.
	let lastLive = census.live;
	$effect(() => {
		if (census.live === lastLive) return;
		lastLive = census.live;
		simTime = Date.now();
		last = performance.now();
		tick();
	});

	// ---- filters (year + category + country + object-type) -> visibility + counts ----
	export function applyFilters() {
		if (!meta || !scene) return;
		const vis = scene.getVisArray();
		if (!vis) return;
		const y = census.filterYear;
		const counts = [0, 0, 0, 0, 0, 0, 0];
		const shellC = [0, 0, 0, 0];
		const typeC = new Array(census.objectTypes.length).fill(0);
		// Resolve the selected country to an index once ('' = all countries).
		const selCountry =
			census.countrySel === '' ? -1 : meta.countries.indexOf(census.countrySel);
		let total = 0;
		for (let i = 0; i < N; i++) {
			// hasYear===0 (unknown launch year) treated as always-eligible by year.
			const yearOk = meta.hasYear[i] === 0 || meta.years[i] <= y;
			const catOk = census.catOn[meta.cats[i]];
			const typeOk = census.typeOn[meta.objTypeIdx[i]] !== false;
			const countryOk = selCountry === -1 || meta.countryIdx[i] === selCountry;
			const on = yearOk && catOk && typeOk && countryOk;
			vis[i] = on ? 1 : 0;
			if (on) {
				counts[meta.cats[i]]++;
				shellC[meta.shells[i]]++;
				typeC[meta.objTypeIdx[i]]++;
				total++;
			}
		}
		scene.setVisibility(vis);
		census.catCounts = counts;
		census.shellCounts = shellC;
		census.typeCounts = typeC;
		census.visible = total;
	}

	function onReady(m: SceneMeta) {
		meta = m;
		census.meta = m;
		N = m.N;
		census.total = N;
		scene!.setSatellites(N, m.colors);

		// Derive year slider bounds from real launch years (min 1957 floor).
		let lo = 9999;
		let hi = 1957;
		for (let i = 0; i < N; i++) {
			if (m.hasYear[i]) {
				if (m.years[i] < lo) lo = m.years[i];
				if (m.years[i] > hi) hi = m.years[i];
			}
		}
		if (lo === 9999) lo = 1957;
		census.yearMin = Math.min(1957, lo);
		census.yearMax = Math.max(hi, 1957);
		census.filterYear = census.yearMax;

		// Populate filter axes from the SATCAT enrichment in the SceneMeta.
		census.countries = m.countries;
		census.objectTypes = m.objectTypes;
		census.typeOn = m.objectTypes.map(() => true);
		census.countrySel = '';
		const cc = new Array(m.countries.length).fill(0);
		for (let i = 0; i < N; i++) cc[m.countryIdx[i]]++;
		census.countryCounts = cc;

		applyFilters();
		census.loaded = true;

		// start ticking
		tickTimer = setInterval(() => {
			const now = performance.now();
			const dt = (now - last) / 1000;
			last = now;
			if (census.rate > 0) simTime += dt * 1000 * census.rate;
			tick();
		}, 55);
		tick();
	}

	function onWorkerMessage(e: MessageEvent<WorkerOutbound>) {
		const m = e.data;
		if (m.type === 'ready') {
			onReady(m.meta);
		} else if (m.type === 'err') {
			census.error = 'worker: ' + m.msg;
		} else if (m.type === 'pos') {
			busy = false;
			if (!scene) return;
			scene.updatePositions(m.pos, m.gmst, sunEci(new Date(simTime)));
			census.clock =
				new Date(simTime).toISOString().replace('T', ' ').slice(0, 19) + ' UTC';
		} else if (m.type === 'orbitLine') {
			scene?.showRing(m.pts);
		}
	}

	// ---- selection ----
	export function selectIndex(i: number) {
		if (!meta || !scene || !worker) return;
		scene.selIndex = i;
		scene.setFocus(i); // isolate the pick: keep it bright while the rest dims
		scene.setSelectionActive(true); // fade the rest of the field down + to greyscale
		census.selected = {
			name: meta.names[i] || '(unnamed)',
			id: meta.ids[i],
			year: meta.hasYear[i] ? meta.years[i] : null,
			altKm: meta.alts[i],
			periodMin: meta.pers[i],
			inclination: meta.incs[i],
			category: CATEGORIES[meta.cats[i]].name,
			country: meta.countries[meta.countryIdx[i]] ?? null,
			objectType: meta.objectTypes[meta.objTypeIdx[i]] ?? null,
			operator: meta.operators[i] || null,
			manufacturer: meta.manufacturers[i] || null,
			massKg: Number.isFinite(meta.masses[i]) ? meta.masses[i] : null
		};
		worker.postMessage({
			type: 'orbit',
			index: i,
			time: simTime,
			period: meta.pers[i]
		});
	}

	export function clearSelection() {
		census.selected = null;
		census.follow = false;
		scene?.clearSelection();
	}

	// ---- search ----
	export function search(query: string) {
		if (!meta || !scene) return;
		const q = query.trim().toLowerCase();
		if (!q) {
			census.searchResult = '';
			return;
		}
		let found = -1;
		for (let i = 0; i < N; i++) {
			if ((meta.names[i] || '').toLowerCase().includes(q)) {
				found = i;
				break;
			}
		}
		if (found < 0) {
			census.searchResult = 'no match';
			return;
		}
		census.searchResult = '✓';
		scene.controls.autoRotate = false;
		// Un-hide the match if any active filter would hide it.
		if (meta.hasYear[found] && meta.years[found] > census.filterYear) {
			census.filterYear = census.yearMax;
		}
		if (!census.catOn[meta.cats[found]]) {
			const next = [...census.catOn];
			next[meta.cats[found]] = true;
			census.catOn = next;
		}
		if (census.typeOn[meta.objTypeIdx[found]] === false) {
			const next = [...census.typeOn];
			next[meta.objTypeIdx[found]] = true;
			census.typeOn = next;
		}
		const fc = meta.countries[meta.countryIdx[found]];
		if (census.countrySel !== '' && census.countrySel !== fc) {
			census.countrySel = '';
		}
		applyFilters();
		selectIndex(found);
		scene.frameSat(found);
	}

	// react to legend category toggles and year slider from the store
	$effect(() => {
		// touch dependencies
		const _on = census.catOn;
		const _y = census.filterYear;
		const _t = census.typeOn;
		const _c = census.countrySel;
		void _on;
		void _y;
		void _t;
		void _c;
		if (census.loaded) applyFilters();
	});

	// Camera follow toggle (re-anchors when the selection changes).
	$effect(() => {
		const f = census.follow;
		const sel = census.selected;
		void sel;
		if (scene) scene.setFollow(f);
	});

	// Live display settings -> scene.
	$effect(() => {
		const d = {
			style: display.style,
			pointSize: display.pointSize,
			opacity: display.opacity,
			edge: display.edge,
			ring: display.ring,
			core: display.core,
			glow: display.glow,
			bloomStrength: display.bloomStrength,
			bloomRadius: display.bloomRadius,
			bloomThreshold: display.bloomThreshold,
			additive: display.additive,
			pickRadius: display.pickRadius
		};
		if (!scene) return;
		scene.setStyle(d.style);
		scene.setPointSize(d.pointSize);
		scene.setOpacity(d.opacity);
		scene.setEdge(d.edge);
		scene.setRing(d.ring);
		scene.setCore(d.core);
		scene.setBloomEnabled(d.glow);
		scene.setBloomStrength(d.bloomStrength);
		scene.setBloomRadius(d.bloomRadius);
		scene.setBloomThreshold(d.bloomThreshold);
		scene.setAdditive(d.additive);
		scene.setPickRadius(d.pickRadius);
	});

	// ---- hover (rAF-throttled via pointer handlers) ----
	function doHover() {
		hoverPending = false;
		if (!meta || !scene) return;
		const i = scene.pick(hoverXY[0], hoverXY[1]);
		scene.setHover(i >= 0 ? i : null);
		if (i >= 0) {
			// keep the tip on-screen and flip it left when near the right rail / panels
			const flipX = hoverXY[0] > window.innerWidth - 240;
			const y = Math.max(16, Math.min(window.innerHeight - 40, hoverXY[1]));
			tip.style.display = 'block';
			tip.style.left = hoverXY[0] + 'px';
			tip.style.top = y + 'px';
			tip.style.transform = flipX ? 'translate(calc(-100% - 14px), -50%)' : 'translate(14px, -50%)';
			tip.textContent =
				(meta.names[i] || '(unnamed)') +
				'  ·  ' +
				meta.alts[i].toLocaleString() +
				' km';
			canvas.style.cursor = 'pointer';
		} else {
			tip.style.display = 'none';
			canvas.style.cursor = 'grab';
		}
	}

	function onPointerMove(e: PointerEvent) {
		hoverXY = [e.clientX, e.clientY];
		hoverPending = true;
	}
	function onPointerDown(e: PointerEvent) {
		downXY = [e.clientX, e.clientY];
		dragging = true;
		hoverPending = false;
		scene?.setHover(null);
		if (tip) tip.style.display = 'none';
		if (scene) {
			scene.controls.autoRotate = false;
			canvas.style.cursor = 'grabbing';
		}
	}
	function onPointerUp(e: PointerEvent) {
		dragging = false;
		if (canvas) canvas.style.cursor = 'grab';
		if (!downXY || !meta || !scene) return;
		const moved = Math.hypot(e.clientX - downXY[0], e.clientY - downXY[1]);
		downXY = null;
		if (moved > 5) return; // was a drag (rotate), not a click
		const i = scene.pick(e.clientX, e.clientY);
		if (i >= 0) selectIndex(i);
		else if (census.selected) clearSelection(); // click on empty space → deselect
	}

	function onKeyDown(e: KeyboardEvent) {
		if (e.key === 'Escape' && census.selected) clearSelection();
	}

	function onResize() {
		scene?.resize();
	}

	onMount(() => {
		try {
			scene = new OrbitalScene(canvas, `${base}/coastlines.json`);
			// Hover loop: throttled, and skipped entirely while dragging (rotating the
			// globe must not pay for an O(N) pick). Cancellable so it never stacks.
			const renderHover = (t: number) => {
				hoverRaf = requestAnimationFrame(renderHover);
				if (dragging || !hoverPending || t - lastHoverT < HOVER_MS) return;
				lastHoverT = t;
				doHover();
			};
			hoverRaf = requestAnimationFrame(renderHover);
			scene.start();

			worker = new SGP4Worker();
			worker.onmessage = onWorkerMessage;
			worker.onerror = (ev) =>
				(census.error = 'worker: ' + (ev.message || 'error'));

			census.loadingMsg = 'loading catalog…';
			fetch(`${base}/data/catalog.json`)
				.then((r) => {
					if (!r.ok) throw new Error('catalog.json HTTP ' + r.status);
					return r.json() as Promise<Catalog>;
				})
				.then((cat) => {
					census.loadingMsg = 'building SGP4 records…';
					worker!.postMessage({ type: 'init', objects: cat.objects });
				})
				.catch((e) => (census.error = String(e?.message ?? e)));

			window.addEventListener('resize', onResize);
			canvas.addEventListener('pointermove', onPointerMove);
			canvas.addEventListener('pointerdown', onPointerDown);
			canvas.addEventListener('pointerup', onPointerUp);
			window.addEventListener('keydown', onKeyDown);
		} catch (e) {
			census.error = String((e as Error)?.message ?? e);
		}
	});

	onDestroy(() => {
		if (tickTimer) clearInterval(tickTimer);
		if (hoverRaf) cancelAnimationFrame(hoverRaf);
		window.removeEventListener('resize', onResize);
		window.removeEventListener('keydown', onKeyDown);
		if (canvas) {
			canvas.removeEventListener('pointermove', onPointerMove);
			canvas.removeEventListener('pointerdown', onPointerDown);
			canvas.removeEventListener('pointerup', onPointerUp);
		}
		worker?.terminate();
		scene?.dispose();
	});
</script>

<canvas id="c" bind:this={canvas}></canvas>
<div id="tip" bind:this={tip}></div>

<style>
	#c {
		position: fixed;
		inset: 0;
		display: block;
	}
	#tip {
		position: fixed;
		z-index: var(--z-tip);
		pointer-events: none;
		display: none;
		padding: 3px 8px;
		font-size: 11px;
		background: var(--bg-tip);
		backdrop-filter: blur(6px);
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		color: var(--ink);
		transform: translate(14px, -50%);
		white-space: nowrap;
	}
</style>
