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
		acc += 0.15; // ~2x slower sweep than before (finishes in ~twice the time)
		if (acc >= census.yearMax) {
			acc = census.yearMax;
			playing = false;
		}
		census.filterYear = Math.round(acc);
		if (playing) raf = requestAnimationFrame(step);
	}

	function togglePlay() {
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
		playing = false;
		cancelAnimationFrame(raf);
		acc = census.yearMax;
		census.filterYear = census.yearMax;
	}

	function oninput(e: Event) {
		const v = +(e.currentTarget as HTMLInputElement).value;
		acc = v;
		census.filterYear = v;
	}
</script>

<div class="year">
	<div class="top">
		<span class="lab">LAUNCH YEAR</span>
		<span class="val">{census.filterYear}</span>
	</div>
	<div class="ctl">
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
</div>

<style>
	.year {
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.top {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
	}
	.lab {
		color: var(--dim);
		font-size: 9.5px;
		letter-spacing: 0.2em;
		text-transform: uppercase;
	}
	.val {
		font-variant-numeric: tabular-nums;
		color: var(--accent);
		font-size: 17px;
		font-weight: 600;
	}
	.ctl {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.ctl input[type='range'] {
		flex: 1;
		min-width: 0;
		accent-color: var(--accent);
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
