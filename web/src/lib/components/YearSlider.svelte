<script lang="ts">
	import { census } from '$lib/census.svelte';

	// Animated "time machine": ramp the launch-year filter forward to reveal the
	// catalog filling up. This is a DATA reveal (which objects exist), separate
	// from the satellite-speed control (how fast they move).
	let playing = $state(false);
	let raf = 0;
	// float accumulator so the ramp is smooth (the store year stays integer)
	let acc = census.filterYear;

	function step() {
		acc += 0.15; // slow ramp so the catalog fills in gradually
		if (acc >= census.yearMax) {
			acc = census.yearMax;
			playing = false;
		}
		census.filterYear = Math.round(acc);
		if (playing) raf = requestAnimationFrame(step);
	}

	function togglePlay() {
		census.liveMode = false;
		playing = !playing;
		if (playing) {
			// replaying from the end restarts at the beginning
			if (census.filterYear >= census.yearMax) {
				acc = census.yearMin;
				census.filterYear = census.yearMin;
			} else {
				acc = census.filterYear;
			}
			step();
		} else {
			cancelAnimationFrame(raf);
		}
	}

	function showAll() {
		census.liveMode = false;
		playing = false;
		cancelAnimationFrame(raf);
		acc = census.yearMax;
		census.filterYear = census.yearMax;
	}

	function oninput(e: Event) {
		const v = +(e.currentTarget as HTMLInputElement).value;
		acc = v;
		census.filterYear = v;
		census.liveMode = false;
	}
</script>

<div class="year">
	<span class="eyebrow">Launch year</span>
	<span class="metric val">{census.filterYear}</span>
	<button class="pp" onclick={togglePlay} aria-label={playing ? 'Pause' : 'Play'} title={playing ? 'Pause' : 'Play catalog growth'}>
		{playing ? '❙❙' : '▶'}
	</button>
	<input
		type="range"
		min={census.yearMin}
		max={census.yearMax}
		step="1"
		value={census.filterYear}
		{oninput}
	/>
	<button
		class="reset"
		onclick={showAll}
		disabled={census.filterYear >= census.yearMax}
		aria-label="Show all years"
		title="Show all years"
	>
		↺
	</button>
</div>

<style>
	.year {
		display: flex;
		align-items: center;
		gap: 9px;
	}
	.val {
		margin-right: 2px;
	}
	input[type='range'] {
		width: clamp(180px, 28vw, 340px);
		flex: none;
	}
	.pp,
	.reset {
		flex: none;
		min-width: 26px;
	}
	.reset:disabled {
		opacity: 0.35;
		cursor: default;
	}
</style>
