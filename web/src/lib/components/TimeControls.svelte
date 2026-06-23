<script lang="ts">
	import { census } from '$lib/census.svelte';

	const RATES = [
		{ rate: 0, label: '❙❙' },
		{ rate: 1, label: '1×' },
		{ rate: 60, label: '60×' },
		{ rate: 300, label: '300×' },
		{ rate: 1800, label: '1800×' }
	];

	function goLive() {
		census.rate = 1; // real-time speed
		census.filterYear = census.yearMax; // show the full current catalog
		census.live++; // snap every satellite to its current position
		census.liveMode = true;
	}
	function setRate(r: number) {
		census.rate = r;
		census.liveMode = false; // a manual time change leaves live mode
	}
</script>

<div class="grp">
	<span class="eyebrow">Time</span>
	<button
		class="live"
		class:engaged={census.liveMode}
		onclick={goLive}
		title="Live: real-time positions, 1× speed, current year"
	>
		<span class="dot">●</span> Live
	</button>
	{#each RATES as r (r.rate)}
		<button class:on={census.rate === r.rate} onclick={() => setRate(r.rate)}>
			{r.label}
		</button>
	{/each}
	<span id="clock">{census.clock}</span>
</div>

<style>
	.grp {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.live .dot {
		font-size: 9px;
		color: var(--dim); /* not live */
	}
	.live.engaged .dot {
		color: #42e6a4; /* live */
		animation: livepulse 1.6s ease-in-out infinite;
	}
	@keyframes livepulse {
		50% {
			opacity: 0.3;
		}
	}
	#clock {
		font-variant-numeric: tabular-nums;
		color: var(--accent);
		letter-spacing: 0.04em;
	}
</style>
