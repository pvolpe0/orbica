<script lang="ts">
	import { onMount } from 'svelte';
	import { base } from '$app/paths';

	const repoUrl = 'https://github.com/pvolpe0/orbica';
	// The trailer lives on Vimeo — only the lightweight poster ships with the app.
	// The player iframe loads on click, so no third-party scripts run until then.
	const trailerEmbed =
		'https://player.vimeo.com/video/1203933507?autoplay=1&dnt=1&title=0&byline=0&portrait=0';
	let trailerPlaying = $state(false);

	// Live aggregates — fetched from meta.json (a few hundred bytes), with
	// fallbacks so the page renders even before/without it.
	const FB = { count: 15831, leoCount: 15021, starlinkCount: 10639, countryCount: 99 };

	type Meta = {
		count: number;
		leoCount: number;
		starlinkCount: number;
		countryCount: number;
		launchYears: Record<string, number>;
		starlinkYears: Record<string, number>;
	};
	let meta = $state<Meta | null>(null);

	const count = $derived(meta?.count ?? FB.count);
	const leoPct = $derived(
		meta ? Math.round((meta.leoCount / meta.count) * 100) : Math.round((FB.leoCount / FB.count) * 100)
	);
	const starlink = $derived(meta?.starlinkCount ?? FB.starlinkCount);
	const countries = $derived(meta?.countryCount ?? FB.countryCount);
	// Headline figures: survivors launched ≤2000, and the latest full year's launches.
	const preMillennium = $derived(
		meta?.launchYears
			? Object.entries(meta.launchYears).reduce((s, [y, n]) => (+y <= 2000 ? s + n : s), 0)
			: 87
	);
	const y2025 = $derived(meta?.launchYears?.['2025'] ?? 4307);
	type YearBar = { year: number; total: number; starlink: number };
	const years = $derived(buildYears(meta));
	const maxYearTotal = $derived(Math.max(1, ...years.map((y) => y.total)));
	// Stacked-area paths in a 1000x300 viewBox: the Starlink band sits on top of
	// the "everything else" area; together they trace the cumulative total.
	const W = 1000;
	const H = 300;
	const area = $derived(buildAreas(years, maxYearTotal));
	const grid = $derived(buildGrid(maxYearTotal));
	const xTicks = $derived(buildXTicks(years));

	// chart hover tooltip
	let plotEl: HTMLDivElement | undefined;
	let hover = $state<{ pct: number; year: number; total: number; starlink: number } | null>(null);
	function onPlotMove(e: PointerEvent) {
		if (!plotEl || years.length < 2) return;
		const rect = plotEl.getBoundingClientRect();
		const frac = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
		const i = Math.round(frac * (years.length - 1));
		const d = years[i];
		hover = {
			pct: (i / (years.length - 1)) * 100,
			year: d.year,
			total: d.total,
			starlink: d.starlink
		};
	}
	function onPlotLeave() {
		hover = null;
	}

	function buildGrid(maxT: number) {
		const out: { v: number; label: string; pct: number; y: number }[] = [];
		for (let v = 5000; v < maxT; v += 5000) {
			const frac = 1 - v / maxT;
			out.push({ v, label: `${v / 1000}k`, pct: frac * 100, y: frac * H });
		}
		return out;
	}

	function buildXTicks(ys: YearBar[]) {
		if (ys.length < 2) return [];
		const min = ys[0].year;
		const max = ys[ys.length - 1].year;
		return [1980, 2000, 2020]
			.filter((y) => y > min && y < max)
			.map((y) => ({ year: y, pct: ((y - min) / (max - min)) * 100 }));
	}

	function buildAreas(ys: YearBar[], maxT: number) {
		const n = ys.length;
		if (n < 2 || maxT <= 0) return { other: '', star: '', line: '' };
		const x = (i: number) => ((i / (n - 1)) * W).toFixed(1);
		const yv = (v: number) => (H - (v / maxT) * H).toFixed(1);
		let otherTop = '';
		let totalTop = '';
		ys.forEach((d, i) => {
			otherTop += `${i ? 'L' : 'M'}${x(i)},${yv(d.total - d.starlink)} `;
			totalTop += `${i ? 'L' : 'M'}${x(i)},${yv(d.total)} `;
		});
		let otherRev = '';
		for (let i = n - 1; i >= 0; i--) {
			otherRev += `L${x(i)},${yv(ys[i].total - ys[i].starlink)} `;
		}
		return {
			other: `${otherTop}L${W},${H} L0,${H} Z`,
			star: `${totalTop}${otherRev}Z`,
			line: totalTop.trim()
		};
	}

	// Cumulative running total (of today's active objects) by launch year, from
	// the earliest one onward. Cumulative means no empty flatline — the curve just
	// starts low and climbs — so we keep the full timeline (1960s → today).
	function buildYears(m: Meta | null): YearBar[] {
		if (!m?.launchYears) return [];
		const ly = m.launchYears;
		const sy = m.starlinkYears ?? {};
		const yrs = Object.keys(ly).map(Number);
		if (!yrs.length) return [];
		const min = Math.min(...yrs);
		const max = Math.max(...yrs);
		const out: YearBar[] = [];
		let cumTotal = 0;
		let cumStarlink = 0;
		for (let y = min; y <= max; y++) {
			cumTotal += ly[String(y)] ?? 0;
			cumStarlink += sy[String(y)] ?? 0;
			out.push({ year: y, total: cumTotal, starlink: cumStarlink });
		}
		return out;
	}

	// Lead number: animated live readout (re-counts if the value changes on load).
	let leadDisplay = $state(0);
	$effect(() => {
		const target = count;
		let raf = 0;
		const start = performance.now();
		const tick = (now: number) => {
			const t = Math.min(1, (now - start) / 1200);
			const e = 1 - Math.pow(1 - t, 3);
			leadDisplay = Math.round(target * e);
			if (t < 1) raf = requestAnimationFrame(tick);
			else leadDisplay = target;
		};
		raf = requestAnimationFrame(tick);
		return () => cancelAnimationFrame(raf);
	});

	const features = [
		{ c: '#3ec6ff', t: 'Live orbital globe', d: 'Every active object, moving in real time, calculated with SGP4.' },
		{ c: '#ffd166', t: 'Time machine', d: 'Scrub the launch-year slider and watch the catalog erupt after 2019.' },
		{ c: '#42e6a4', t: 'Follow cam', d: 'Lock the camera onto any satellite and ride along its orbit.' },
		{ c: '#c084fc', t: 'Inspect anything', d: 'Operator, manufacturer, mass, country, altitude, period — one click.' }
	];

	const decisions = [
		{
			k: '01',
			t: 'The “real-time” is computed, not streamed',
			d: '~15,800 orbits are propagated in the browser inside a Web Worker — nothing is streamed per frame. Each artifact is immutable for a day, so it caches hard at the CDN edge and the app scales for almost nothing.'
		},
		{
			k: '02',
			t: 'Future-proofed for the 2026 NORAD-ID rollover',
			d: 'CelesTrak runs out of 5-digit catalog numbers around July 12, 2026. The ingester reads OMM, not legacy TLE, so the 6-digit IDs that follow never break the pipeline.'
		},
		{
			k: '03',
			t: 'Polite, resilient ingestion',
			d: 'One request per source per run with a descriptive User-Agent. GCAT enrichment is non-fatal — if it is down, the app still builds. The browser never touches the upstream APIs.'
		},
		{
			k: '04',
			t: 'Selection that actually works',
			d: 'Screen-space nearest-point picking with Earth-occlusion, so clicking a moving dot is reliable at any zoom level.'
		}
	];

	const stack = [
		'Go', 'SvelteKit', 'TypeScript', 'three.js', 'satellite.js · SGP4',
		'Web Workers', 'Cloudflare Pages'
	];

	onMount(() => {
		fetch(`${base}/data/meta.json`)
			.then((r) => (r.ok ? r.json() : null))
			.then((j) => {
				if (j) meta = j;
			})
			.catch(() => {});

		const seen = new WeakSet<Element>();
		const fmt = (n: number) => Math.round(n).toLocaleString();
		const countUp = (el: HTMLElement) => {
			const target = Number(el.dataset.count);
			const suffix = el.dataset.suffix ?? '';
			const start = performance.now();
			const dur = 1200;
			const step = (now: number) => {
				const t = Math.min(1, (now - start) / dur);
				const e = 1 - Math.pow(1 - t, 3);
				el.textContent = fmt(target * e) + suffix;
				if (t < 1) requestAnimationFrame(step);
				else el.textContent = fmt(target) + suffix;
			};
			requestAnimationFrame(step);
		};

		const io = new IntersectionObserver(
			(entries) => {
				for (const en of entries) {
					if (!en.isIntersecting || seen.has(en.target)) continue;
					seen.add(en.target);
					en.target.classList.add('in');
					en.target.querySelectorAll<HTMLElement>('[data-count]').forEach(countUp);
				}
			},
			{ threshold: 0.18 }
		);
		document.querySelectorAll('[data-reveal]').forEach((el) => io.observe(el));
		return () => io.disconnect();
	});
</script>

<svelte:head>
	<title>Orbica — a live census of everything in Earth orbit</title>
</svelte:head>

<div class="lp">
	<div class="starfield"></div>

	<header class="nav">
		<a class="brand" href="/">
			<span class="mark">◍</span> OR<b>BICA</b>
		</a>
		<nav>
			<a href="#thesis">Census</a>
			<a href="#trailer">Trailer</a>
			<a href="#build">Build</a>
			<a href="#data">Data</a>
			<a
				class="gh"
				href={repoUrl}
				target="_blank"
				rel="noopener noreferrer"
				aria-label="View source on GitHub"
				title="View source on GitHub"
			>
				<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" fill="currentColor">
					<path
						d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0016 8c0-4.42-3.58-8-8-8z"
					/>
				</svg>
			</a>
			<a class="launch" href="/explore">Launch <span>↗</span></a>
		</nav>
	</header>

	<!-- HERO -->
	<section class="hero">
		<div class="orbits" aria-hidden="true">
			<svg viewBox="-260 -260 520 520">
				<defs>
					<radialGradient id="coreglow" cx="50%" cy="50%" r="50%">
						<stop offset="0%" stop-color="rgba(62,198,255,0.16)" />
						<stop offset="100%" stop-color="rgba(62,198,255,0)" />
					</radialGradient>
				</defs>

				<circle cx="0" cy="0" r="165" fill="url(#coreglow)" />

				<!-- Earth: a clean wireframe sphere -->
				<g class="globe">
					<circle class="sphere" r="44" />
					<ellipse class="lat" rx="44" ry="15" />
					<ellipse class="lat" rx="44" ry="31" />
					<ellipse class="lat" rx="16" ry="44" />
				</g>

				<!-- Orbits: fixed paths at different inclinations, one satellite tracing each -->
				<g transform="rotate(18)">
					<ellipse class="orbit" rx="116" ry="116" />
					<circle class="sat o1" r="3.2" />
				</g>
				<g transform="rotate(-30)">
					<ellipse class="orbit" rx="186" ry="72" />
					<circle class="sat o2" r="2.6" />
				</g>
				<g transform="rotate(72)">
					<ellipse class="orbit" rx="232" ry="148" />
					<circle class="sat o3" r="3" />
				</g>
			</svg>
		</div>

		<div class="hero-in">
			<p class="eyebrow" data-h style="--d:0s">▸ LIVE ORBITAL CENSUS — UPDATED DAILY</p>
			<h1 data-h style="--d:.08s">
				A live census of<br /><em>every</em> active satellite in orbit.
			</h1>
			<p class="lead" data-h style="--d:.16s">
				<span class="live"><span class="pulse"></span>{leadDisplay.toLocaleString()}</span> active
				satellites, moving in real time. Propagated in your browser with SGP4 — click any one for
				its operator, manufacturer, and mass.
			</p>
			<div class="cta" data-h style="--d:.24s">
				<a class="btn primary" href="/explore">Launch the globe <span>↗</span></a>
				<a class="btn ghost" href="#build">How it’s built ↓</a>
			</div>
			<p class="src" data-h style="--d:.32s">
				CELESTRAK · GCAT · NATURAL EARTH
			</p>
		</div>
	</section>

	<!-- STAT BAND -->
	<section class="stats" data-reveal>
		<div class="stat">
			<span class="num" data-count={count}>0</span>
			<span class="cap">active objects tracked</span>
		</div>
		<div class="stat">
			<span class="num" data-count={countries}>0</span>
			<span class="cap">flag states &amp; operators</span>
		</div>
		<div class="stat">
			<span class="num" data-count={leoPct} data-suffix="%">0</span>
			<span class="cap">in low Earth orbit</span>
		</div>
		<div class="stat">
			<span class="num" data-count={starlink}>0</span>
			<span class="cap">are Starlink</span>
		</div>
	</section>

	<!-- TRAILER -->
	<section id="trailer" class="trailer" data-reveal>
		<p class="kicker center">THE TWO-MINUTE TOUR</p>
		<h2 class="tr-h">Sixty years of the orbital era, in motion.</h2>
		<div class="player">
			{#if trailerPlaying}
				<iframe
					class="frame"
					src={trailerEmbed}
					title="Orbica trailer"
					allow="autoplay; fullscreen; picture-in-picture"
					referrerpolicy="strict-origin-when-cross-origin"
					allowfullscreen
				></iframe>
			{:else}
				<button
					class="poster"
					type="button"
					onclick={() => (trailerPlaying = true)}
					aria-label="Play the Orbica trailer"
				>
					<img src="{base}/trailer-poster.png" alt="Orbica trailer" loading="lazy" />
					<span class="scrim" aria-hidden="true"></span>
					<span class="play" aria-hidden="true">
						<svg viewBox="0 0 24 24" width="30" height="30" fill="currentColor"><path d="M8 5v14l11-7z" /></svg>
					</span>
					<span class="meta" aria-hidden="true"><b>▶ WATCH</b> · 2 MIN · VIMEO</span>
				</button>
			{/if}
		</div>
	</section>

	<!-- THESIS -->
	<section id="thesis" class="thesis" data-reveal>
		<div class="t-copy">
			<p class="kicker">THE SKY IS GETTING CROWDED</p>
			<h2>
				<span class="hl">
					It took four decades to launch the <em>{preMillennium}</em> oldest satellites still
					orbiting.
				</span>
				<span class="hl">2025 alone added <em>{y2025.toLocaleString()}</em>.</span>
			</h2>
			<p class="body">
				Two-thirds of everything up there is a single constellation — Starlink — and almost
				all of it launched since 2019. Scrub the live time-machine and watch it happen.
			</p>
		</div>
		<div class="chart">
			<div class="legend">
				<span><i class="sw sl"></i> Starlink</span>
				<span><i class="sw other"></i> everything else</span>
			</div>
			<div
				class="plot"
				bind:this={plotEl}
				role="img"
				onpointermove={onPlotMove}
				onpointerleave={onPlotLeave}
				aria-label="Cumulative active objects in orbit by launch year — Starlink vs everything else"
			>
				<svg class="area" viewBox="0 0 1000 300" preserveAspectRatio="none">
					<defs>
						<linearGradient id="slGrad" x1="0" y1="0" x2="0" y2="1">
							<stop offset="0%" stop-color="rgba(62,198,255,0.95)" />
							<stop offset="100%" stop-color="rgba(62,198,255,0.4)" />
						</linearGradient>
					</defs>
					{#each grid as g (g.v)}
						<line class="grid" x1="0" y1={g.y} x2="1000" y2={g.y} vector-effect="non-scaling-stroke" />
					{/each}
					<path class="a-other" d={area.other} />
					<path class="a-star" d={area.star} />
					<path class="a-line" d={area.line} vector-effect="non-scaling-stroke" />
				</svg>
				{#each grid as g (g.v)}
					<span class="ylab" style="top:{g.pct}%">{g.label}</span>
				{/each}
				{#if hover}
					<div class="guide" style="left:{hover.pct}%"></div>
					<div class="htip" style="left:{hover.pct}%">
						<b>{hover.total.toLocaleString()}</b> in orbit
						<span>{hover.year}{#if hover.starlink} · {hover.starlink.toLocaleString()} Starlink{/if}</span>
					</div>
				{/if}
			</div>
			<div class="axis">
				{#each xTicks as t (t.year)}
					<span class="xtick" style="left:{t.pct}%">{t.year}</span>
				{/each}
			</div>
		</div>
	</section>

	<!-- FEATURES -->
	<section class="features" data-reveal>
		<p class="kicker center">FOUR WAYS TO EXPLORE</p>
		<div class="grid">
			{#each features as f (f.t)}
				<div class="card">
					<span class="dot" style="--dc:{f.c}"></span>
					<h3>{f.t}</h3>
					<p>{f.d}</p>
				</div>
			{/each}
		</div>
	</section>

	<!-- BUILD -->
	<section id="build" class="build" data-reveal>
		<p class="kicker">HOW IT’S BUILT</p>
		<h2>A small, polite pipeline that scales for almost nothing.</h2>

		<div class="pipe">
			<div class="node"><span class="ni">SOURCES</span>CelesTrak OMM + SATCAT · GCAT</div>
			<span class="arr">→</span>
			<div class="node"><span class="ni">INGEST</span>Go service · daily</div>
			<span class="arr">→</span>
			<div class="node"><span class="ni">ARTIFACT</span>one gzipped JSON · CDN</div>
			<span class="arr">→</span>
			<div class="node accent"><span class="ni">BROWSER</span>SvelteKit · three.js · SGP4 worker</div>
		</div>

		<div class="decisions">
			{#each decisions as d (d.k)}
				<div class="d">
					<span class="dk">{d.k}</span>
					<div>
						<h4>{d.t}</h4>
						<p>{d.d}</p>
					</div>
				</div>
			{/each}
		</div>

		<div class="stack" data-reveal>
			{#each stack as s (s)}<span class="chip">{s}</span>{/each}
		</div>
	</section>

	<!-- DATA / CREDITS -->
	<section id="data" class="data" data-reveal>
		<p class="kicker">DATA &amp; CREDITS</p>
		<ul>
			<li>
				<a href="https://celestrak.org/" target="_blank" rel="noopener noreferrer">CelesTrak</a>
				— orbital elements (OMM) + satellite catalog (SATCAT).
			</li>
			<li>
				<a href="https://planet4589.org/space/gcat/" target="_blank" rel="noopener noreferrer">GCAT</a>
				— General Catalog of Artificial Space Objects, Jonathan C. McDowell
				<em>(<a href="https://creativecommons.org/licenses/by/4.0/" target="_blank" rel="noopener noreferrer">CC-BY&nbsp;4.0</a>)</em>:
				mass, manufacturer, operator.
			</li>
			<li>
				<a href="https://www.naturalearthdata.com/" target="_blank" rel="noopener noreferrer">Natural Earth</a> — coastline vectors.
				<a href="https://github.com/shashwatak/satellite-js" target="_blank" rel="noopener noreferrer">satellite.js</a> — SGP4.
				<a href="https://threejs.org/" target="_blank" rel="noopener noreferrer">three.js</a> — WebGL.
			</li>
			<li>
				Type set in
				<a href="https://fonts.google.com/specimen/Bricolage+Grotesque" target="_blank" rel="noopener noreferrer">Bricolage&nbsp;Grotesque</a>
				&amp;
				<a href="https://fonts.google.com/specimen/Space+Mono" target="_blank" rel="noopener noreferrer">Space&nbsp;Mono</a>
				<em>(OFL)</em>.
			</li>
		</ul>
		<p class="disclaimer">
			For visualization and education only. Positions are SGP4 estimates from periodically
			refreshed mean elements — not for collision avoidance, operations, or any safety-critical use.
		</p>
	</section>

	<!-- FOOTER CTA -->
	<footer class="foot" data-reveal>
		<h2>See it move.</h2>
		<a class="btn primary big" href="/explore">Launch the globe <span>↗</span></a>
		<p class="fmeta">ORBICA · {new Date().getFullYear()}</p>
	</footer>
</div>

<style>
	.lp {
		--font-display: 'Bricolage Grotesque', ui-sans-serif, system-ui, sans-serif;
		--font-mono: 'Space Mono', ui-monospace, monospace;
		position: fixed;
		inset: 0;
		height: 100vh;
		overflow-y: auto;
		overflow-x: hidden;
		scroll-behavior: smooth;
		background:
			radial-gradient(120% 80% at 50% -10%, rgba(62, 198, 255, 0.08), transparent 60%),
			radial-gradient(100% 100% at 50% 50%, #05080f 0%, #03050b 70%);
		color: var(--ink);
		font-family: var(--font-display);
	}
	/* faint starfield */
	.starfield {
		position: fixed;
		inset: 0;
		pointer-events: none;
		z-index: 0;
		background-image:
			radial-gradient(1px 1px at 20% 30%, rgba(212, 227, 247, 0.7), transparent),
			radial-gradient(1px 1px at 70% 18%, rgba(212, 227, 247, 0.5), transparent),
			radial-gradient(1px 1px at 85% 60%, rgba(212, 227, 247, 0.6), transparent),
			radial-gradient(1px 1px at 35% 75%, rgba(212, 227, 247, 0.45), transparent),
			radial-gradient(1px 1px at 55% 48%, rgba(212, 227, 247, 0.5), transparent),
			radial-gradient(1.5px 1.5px at 12% 82%, rgba(120, 200, 255, 0.5), transparent);
		opacity: 0.6;
	}
	.nav,
	section,
	.foot {
		position: relative;
		z-index: 1;
	}

	/* ---- nav ---- */
	.nav {
		position: sticky;
		top: 0;
		z-index: 5;
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 16px clamp(20px, 5vw, 64px);
		backdrop-filter: blur(8px);
		background: linear-gradient(rgba(3, 5, 11, 0.7), transparent);
	}
	.brand {
		font-size: 14px;
		letter-spacing: 0.22em;
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.brand b {
		color: var(--accent);
	}
	.brand .mark {
		color: var(--accent);
		margin-right: 4px;
	}
	.nav nav {
		display: flex;
		gap: clamp(14px, 3vw, 30px);
		align-items: center;
		font-family: var(--font-mono);
		font-size: 12px;
		letter-spacing: 0.06em;
	}
	.nav nav a {
		color: var(--dim);
		text-decoration: none;
		transition: color 0.15s;
	}
	.nav nav a:hover {
		color: var(--ink);
	}
	.nav .gh {
		display: flex;
		align-items: center;
	}
	.nav .gh svg {
		display: block;
	}
	.nav .launch {
		color: var(--accent);
		border: 1px solid rgba(62, 198, 255, 0.4);
		border-radius: 7px;
		padding: 6px 12px;
	}
	.nav .launch:hover {
		background: rgba(62, 198, 255, 0.12);
		color: var(--accent);
	}

	/* ---- hero ---- */
	.hero {
		position: relative;
		min-height: 88vh;
		display: flex;
		align-items: center;
		padding: 0 clamp(20px, 6vw, 80px);
		overflow: hidden;
	}
	.orbits {
		position: absolute;
		right: -2vw;
		top: 50%;
		transform: translateY(-50%);
		width: min(52vw, 660px);
		pointer-events: none;
		z-index: 0;
	}
	.orbits svg {
		width: 100%;
		height: auto;
		overflow: visible;
	}
	.orbits .orbit {
		fill: none;
		stroke: rgba(62, 198, 255, 0.16);
		stroke-width: 1;
	}
	.orbits .globe .sphere {
		fill: rgba(62, 198, 255, 0.05);
		stroke: rgba(62, 198, 255, 0.5);
		stroke-width: 1.2;
	}
	.orbits .globe .lat {
		fill: none;
		stroke: rgba(62, 198, 255, 0.22);
		stroke-width: 1;
	}
	.orbits .sat {
		fill: #d7f1ff;
		filter: drop-shadow(0 0 5px rgba(62, 198, 255, 0.9));
		offset-rotate: 0deg;
	}
	.orbits .o1 {
		offset-path: path('M-116,0 A116,116 0 1,1 116,0 A116,116 0 1,1 -116,0 Z');
		animation: orbit 13s linear infinite;
	}
	.orbits .o2 {
		offset-path: path('M-186,0 A186,72 0 1,1 186,0 A186,72 0 1,1 -186,0 Z');
		animation: orbit 21s linear infinite;
	}
	.orbits .o3 {
		offset-path: path('M-232,0 A232,148 0 1,1 232,0 A232,148 0 1,1 -232,0 Z');
		animation: orbit 31s linear infinite;
	}
	@keyframes orbit {
		to {
			offset-distance: 100%;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.orbits .o1,
		.orbits .o2,
		.orbits .o3 {
			animation: none;
		}
	}

	.hero-in {
		max-width: 760px;
	}
	.eyebrow {
		font-family: var(--font-mono);
		color: var(--accent);
		font-size: 12px;
		letter-spacing: 0.18em;
		margin: 0 0 22px;
	}
	.hero h1 {
		margin: 0;
		font-weight: 800;
		font-size: clamp(40px, 7vw, 92px);
		line-height: 0.98;
		letter-spacing: -0.02em;
	}
	.hero h1 em {
		font-style: italic;
		color: var(--accent);
		font-weight: 700;
	}
	.lead {
		max-width: 560px;
		margin: 26px 0 32px;
		font-size: clamp(15px, 1.6vw, 18px);
		line-height: 1.6;
		color: #aebbd4;
	}
	.lead .live {
		font-family: var(--font-mono);
		color: var(--accent);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.lead .pulse {
		display: inline-block;
		width: 7px;
		height: 7px;
		margin-right: 7px;
		border-radius: 50%;
		background: var(--accent);
		box-shadow: 0 0 8px var(--accent);
		vertical-align: middle;
		animation: livepulse 1.8s ease-in-out infinite;
	}
	@keyframes livepulse {
		0%,
		100% {
			opacity: 1;
			transform: scale(1);
		}
		50% {
			opacity: 0.35;
			transform: scale(0.7);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.lead .pulse {
			animation: none;
		}
	}
	.cta {
		display: flex;
		gap: 14px;
		flex-wrap: wrap;
	}
	.btn {
		font-family: var(--font-mono);
		font-size: 13px;
		letter-spacing: 0.04em;
		padding: 12px 20px;
		border-radius: 9px;
		text-decoration: none;
		transition: 0.16s;
		border: 1px solid transparent;
	}
	.btn span {
		display: inline-block;
		transition: transform 0.16s;
	}
	.btn.primary {
		background: var(--accent);
		color: #03050b;
		font-weight: 700;
		box-shadow: 0 8px 30px rgba(62, 198, 255, 0.25);
	}
	.btn.primary:hover {
		box-shadow: 0 10px 40px rgba(62, 198, 255, 0.45);
	}
	.btn.primary:hover span {
		transform: translate(2px, -2px);
	}
	.btn.ghost {
		color: var(--ink);
		border-color: var(--line);
	}
	.btn.ghost:hover {
		border-color: var(--accent);
		color: var(--accent);
	}
	.src {
		margin-top: 36px;
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.12em;
		color: var(--dim);
	}

	/* hero load reveal */
	[data-h] {
		opacity: 0;
		transform: translateY(20px);
		animation: rise 0.8s cubic-bezier(0.2, 0.7, 0.2, 1) forwards;
		animation-delay: var(--d);
	}
	@keyframes rise {
		to {
			opacity: 1;
			transform: none;
		}
	}

	/* scroll reveal — elevated: more travel + subtle scale, with staggered children */
	[data-reveal] {
		opacity: 0;
		transform: translateY(44px) scale(0.97);
		transition: opacity 0.85s ease, transform 0.85s cubic-bezier(0.16, 0.84, 0.3, 1);
	}
	[data-reveal]:global(.in) {
		opacity: 1;
		transform: none;
	}

	/* staggered children inside a revealed section */
	.stats .stat,
	.features .card,
	.decisions .d,
	.stack .chip {
		opacity: 0;
		transform: translateY(22px);
		transition: opacity 0.6s ease, transform 0.6s cubic-bezier(0.16, 0.84, 0.3, 1);
	}
	:global([data-reveal].in) .stat,
	:global([data-reveal].in) .card,
	:global([data-reveal].in) .d,
	:global([data-reveal].in) .chip {
		opacity: 1;
		transform: none;
	}
	.stats .stat:nth-child(2),
	.features .card:nth-child(2),
	.decisions .d:nth-child(2) {
		transition-delay: 0.09s;
	}
	.stats .stat:nth-child(3),
	.features .card:nth-child(3),
	.decisions .d:nth-child(3) {
		transition-delay: 0.18s;
	}
	.stats .stat:nth-child(4),
	.features .card:nth-child(4),
	.decisions .d:nth-child(4) {
		transition-delay: 0.27s;
	}

	/* chart area rises on reveal */
	:global([data-reveal].in) .chart .area {
		transform: scaleY(1);
	}

	@media (prefers-reduced-motion: reduce) {
		[data-reveal],
		.stats .stat,
		.features .card,
		.decisions .d,
		.stack .chip,
		.chart .area {
			opacity: 1 !important;
			transform: none !important;
			transition: none;
		}
	}

	/* ---- shared section bits ---- */
	.kicker {
		font-family: var(--font-mono);
		font-size: 12px;
		letter-spacing: 0.2em;
		color: var(--accent);
		margin: 0 0 18px;
	}
	.kicker.center {
		text-align: center;
	}
	section h2 {
		font-size: clamp(26px, 4vw, 46px);
		line-height: 1.05;
		letter-spacing: -0.015em;
		font-weight: 700;
		margin: 0;
	}
	section h2 em {
		font-style: normal;
		color: var(--accent);
	}
	.t-copy h2 .hl {
		display: block;
	}
	.t-copy h2 .hl + .hl {
		margin-top: 0.6em;
	}

	/* ---- stats ---- */
	.stats {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 14px;
		padding: 40px clamp(20px, 6vw, 80px);
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
	}
	.stat {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.stat .num {
		font-size: clamp(34px, 5vw, 60px);
		font-weight: 800;
		letter-spacing: -0.02em;
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.stat .cap {
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.06em;
		color: var(--dim);
		text-transform: uppercase;
	}

	/* ---- thesis ---- */
	.thesis {
		display: grid;
		grid-template-columns: 1.1fr 0.9fr;
		gap: clamp(30px, 6vw, 80px);
		align-items: center;
		padding: clamp(60px, 10vw, 120px) clamp(20px, 6vw, 80px);
	}
	.t-copy .body {
		margin-top: 18px;
		color: #aebbd4;
		line-height: 1.65;
		font-size: 16px;
		max-width: 46ch;
	}
	.chart {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.chart .legend {
		display: flex;
		gap: 18px;
		font-family: var(--font-mono);
		font-size: 11px;
		color: var(--dim);
	}
	.chart .legend .sw {
		display: inline-block;
		width: 9px;
		height: 9px;
		border-radius: 2px;
		margin-right: 5px;
		vertical-align: middle;
	}
	.chart .legend .sw.sl {
		background: var(--accent);
	}
	.chart .legend .sw.other {
		background: rgba(150, 155, 170, 0.5);
	}
	.chart .plot {
		position: relative;
		height: 210px;
	}
	.chart .area {
		display: block;
		width: 100%;
		height: 100%;
		transform: scaleY(0);
		transform-origin: bottom;
		transition: transform 1.1s cubic-bezier(0.16, 0.8, 0.3, 1) 0.1s;
	}
	.chart .grid {
		stroke: rgba(150, 155, 170, 0.13);
		stroke-width: 1;
	}
	.chart .a-other {
		fill: rgba(150, 155, 170, 0.2);
	}
	.chart .a-star {
		fill: url(#slGrad);
	}
	.chart .a-line {
		fill: none;
		stroke: rgba(214, 227, 247, 0.55);
		stroke-width: 1.5;
	}
	.chart .ylab {
		position: absolute;
		left: 4px;
		transform: translateY(-50%);
		font-family: var(--font-mono);
		font-size: 10px;
		color: var(--dim);
		text-shadow: 0 0 4px #03050b, 0 0 4px #03050b;
		pointer-events: none;
	}
	.chart .guide {
		position: absolute;
		top: 0;
		bottom: 0;
		width: 1px;
		background: rgba(214, 227, 247, 0.3);
		pointer-events: none;
	}
	.chart .htip {
		position: absolute;
		top: -8px;
		transform: translate(-50%, -100%);
		background: rgba(3, 8, 18, 0.92);
		border: 1px solid var(--line);
		border-radius: 6px;
		padding: 5px 9px;
		font-family: var(--font-mono);
		font-size: 11px;
		color: var(--ink);
		white-space: nowrap;
		pointer-events: none;
	}
	.chart .htip b {
		color: var(--accent);
	}
	.chart .htip span {
		display: block;
		margin-top: 1px;
		font-size: 10px;
		color: var(--dim);
	}
	.chart .axis {
		position: relative;
		height: 16px;
	}
	.chart .axis .xtick {
		position: absolute;
		transform: translateX(-50%);
		font-family: var(--font-mono);
		font-size: 11px;
		color: var(--dim);
	}

	/* ---- features ---- */
	.features {
		padding: clamp(40px, 7vw, 90px) clamp(20px, 6vw, 80px);
	}
	.features .grid {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 16px;
	}
	.card {
		background: rgba(9, 14, 26, 0.55);
		border: 1px solid var(--line);
		border-radius: 14px;
		padding: 22px;
		transition: border-color 0.2s, transform 0.2s;
	}
	.card:hover {
		border-color: rgba(62, 198, 255, 0.4);
		transform: translateY(-3px);
	}
	.card .dot {
		display: block;
		width: 11px;
		height: 11px;
		border-radius: 50%;
		background: var(--dc);
		box-shadow: 0 0 12px var(--dc);
		margin-bottom: 16px;
	}
	.card h3 {
		margin: 0 0 8px;
		font-size: 18px;
		font-weight: 700;
	}
	.card p {
		margin: 0;
		color: #9fb0cb;
		font-size: 13.5px;
		line-height: 1.55;
	}

	/* ---- trailer ---- */
	.trailer {
		padding: clamp(40px, 7vw, 96px) clamp(20px, 6vw, 80px);
		text-align: center;
		border-top: 1px solid var(--line);
	}
	.trailer .tr-h {
		max-width: 20ch;
		margin: 0 auto 38px;
	}
	.player {
		position: relative;
		width: min(100%, 880px);
		margin: 0 auto;
		aspect-ratio: 16 / 9;
		border-radius: 16px;
		overflow: hidden;
		border: 1px solid var(--line);
		background: #03050b;
		box-shadow: 0 30px 80px rgba(0, 0, 0, 0.5);
	}
	.player .frame,
	.player .poster {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		border: 0;
	}
	.player .poster {
		padding: 0;
		cursor: pointer;
		background: #03050b;
		display: block;
	}
	.player .poster img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		display: block;
		transition: transform 0.5s cubic-bezier(0.16, 0.84, 0.3, 1);
	}
	.player .poster:hover img {
		transform: scale(1.03);
	}
	.player .scrim {
		position: absolute;
		inset: 0;
		background: radial-gradient(58% 58% at 50% 46%, transparent, rgba(3, 5, 11, 0.5));
	}
	.player .play {
		position: absolute;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		width: 82px;
		height: 82px;
		display: grid;
		place-items: center;
		border-radius: 50%;
		color: #03050b;
		background: var(--accent);
		box-shadow: 0 10px 40px rgba(62, 198, 255, 0.4);
		transition: transform 0.18s, box-shadow 0.18s;
	}
	.player .play svg {
		margin-left: 4px; /* optically center the triangle */
	}
	.player .poster:hover .play {
		transform: translate(-50%, -50%) scale(1.08);
		box-shadow: 0 14px 52px rgba(62, 198, 255, 0.6);
	}
	.player .meta {
		position: absolute;
		left: 18px;
		bottom: 15px;
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.12em;
		color: var(--ink);
		text-shadow: 0 1px 6px rgba(0, 0, 0, 0.85);
	}
	.player .meta b {
		color: var(--accent);
		font-weight: 400;
	}
	@media (prefers-reduced-motion: reduce) {
		.player .poster img,
		.player .play {
			transition: none;
		}
	}

	/* ---- build ---- */
	.build {
		padding: clamp(50px, 8vw, 110px) clamp(20px, 6vw, 80px);
		border-top: 1px solid var(--line);
	}
	.build h2 {
		max-width: 16ch;
		margin-bottom: 40px;
	}
	.pipe {
		display: flex;
		align-items: stretch;
		gap: 10px;
		flex-wrap: wrap;
		margin-bottom: 48px;
	}
	.node {
		flex: 1;
		min-width: 150px;
		background: rgba(9, 14, 26, 0.5);
		border: 1px solid var(--line);
		border-radius: 11px;
		padding: 16px;
		font-size: 13px;
		color: #aebbd4;
		line-height: 1.4;
	}
	.node.accent {
		border-color: rgba(62, 198, 255, 0.45);
		background: rgba(62, 198, 255, 0.07);
		color: var(--ink);
	}
	.node .ni {
		display: block;
		font-family: var(--font-mono);
		font-size: 10px;
		letter-spacing: 0.16em;
		color: var(--accent);
		margin-bottom: 8px;
	}
	.pipe .arr {
		align-self: center;
		color: var(--dim);
		font-size: 18px;
	}
	.decisions {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 18px 40px;
	}
	.d {
		display: flex;
		gap: 16px;
	}
	.dk {
		font-family: var(--font-mono);
		font-size: 13px;
		color: var(--accent);
		opacity: 0.7;
		padding-top: 2px;
	}
	.d h4 {
		margin: 0 0 7px;
		font-size: 16.5px;
		font-weight: 700;
	}
	.d p {
		margin: 0;
		color: #9fb0cb;
		font-size: 13.5px;
		line-height: 1.6;
	}
	.stack {
		display: flex;
		flex-wrap: wrap;
		gap: 9px;
		margin-top: 48px;
	}
	.chip {
		font-family: var(--font-mono);
		font-size: 12px;
		letter-spacing: 0.04em;
		color: #aebbd4;
		border: 1px solid var(--line);
		border-radius: 7px;
		padding: 6px 11px;
	}

	/* ---- data ---- */
	.data {
		padding: clamp(50px, 8vw, 100px) clamp(20px, 6vw, 80px);
		border-top: 1px solid var(--line);
		max-width: 900px;
	}
	.data ul {
		list-style: none;
		padding: 0;
		margin: 0 0 28px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.data li {
		color: #9fb0cb;
		font-size: 15px;
		line-height: 1.6;
		padding-left: 18px;
		border-left: 2px solid rgba(62, 198, 255, 0.3);
	}
	.data li em {
		color: var(--accent);
		font-style: normal;
		font-family: var(--font-mono);
		font-size: 12px;
	}
	.data a {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
		border-bottom: 1px solid rgba(62, 198, 255, 0.35);
		transition: color 0.15s, border-color 0.15s;
	}
	.data a:hover {
		color: var(--accent);
		border-bottom-color: var(--accent);
	}
	/* license/OFL links inherit the mono accent chip, just add an underline */
	.data li em a {
		color: inherit;
		font-weight: inherit;
		border-bottom-color: currentColor;
	}
	.disclaimer {
		font-family: var(--font-mono);
		font-size: 11.5px;
		line-height: 1.7;
		color: var(--dim);
		letter-spacing: 0.02em;
		max-width: 70ch;
	}

	/* ---- footer ---- */
	.foot {
		text-align: center;
		padding: clamp(70px, 12vw, 150px) 20px clamp(50px, 8vw, 90px);
		border-top: 1px solid var(--line);
	}
	.foot h2 {
		font-size: clamp(40px, 8vw, 86px);
		margin-bottom: 30px;
		letter-spacing: -0.02em;
	}
	.btn.big {
		font-size: 15px;
		padding: 15px 28px;
	}
	.fmeta {
		margin-top: 34px;
		font-family: var(--font-mono);
		font-size: 11px;
		letter-spacing: 0.1em;
		color: var(--dim);
	}

	@media (max-width: 820px) {
		.stats,
		.features .grid {
			grid-template-columns: repeat(2, 1fr);
		}
		.thesis,
		.decisions {
			grid-template-columns: 1fr;
		}
		.nav nav a:not(.launch):not([href='#build']) {
			display: none;
		}
		.orbits {
			opacity: 0.4;
		}
	}
</style>
