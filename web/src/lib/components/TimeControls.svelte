<script lang="ts">
	import { census } from '$lib/census.svelte';

	const RATES = [
		{ rate: 0, label: '❙❙' },
		{ rate: 1, label: '1×' },
		{ rate: 60, label: '60×' },
		{ rate: 300, label: '300×' },
		{ rate: 1800, label: '1800×' }
	];
</script>

<div class="grp">
	<span class="lab">Time</span>
	{#each RATES as r (r.rate)}
		<button class:on={census.rate === r.rate} onclick={() => (census.rate = r.rate)}>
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
	.lab {
		color: var(--dim);
		font-size: 10px;
		letter-spacing: 0.12em;
		text-transform: uppercase;
	}
	#clock {
		font-variant-numeric: tabular-nums;
		color: var(--accent);
		letter-spacing: 0.04em;
	}
</style>
