<script lang="ts">
	import { census } from '$lib/census.svelte';
	import { countryName, objectTypeLabel } from '$lib/countries';

	let { onclose }: { onclose: () => void } = $props();
</script>

{#if census.selected}
	{@const s = census.selected}
	<div class="panel" id="info">
		<button class="x" aria-label="Close" onclick={onclose}>✕</button>
		<h3>{s.name}</h3>
		<div class="kv"><span>NORAD ID</span><b>{s.id}</b></div>
		<div class="kv"><span>Launched</span><b>{s.year ?? '—'}</b></div>
		<div class="kv"><span>Altitude</span><b>{s.altKm.toLocaleString()} km</b></div>
		<div class="kv"><span>Period</span><b>{s.periodMin.toFixed(1)} min</b></div>
		<div class="kv"><span>Inclination</span><b>{s.inclination.toFixed(1)}°</b></div>
		<div class="kv"><span>Category</span><b>{s.category}</b></div>
		{#if s.country}
			<div class="kv"><span>Country</span><b>{countryName(s.country)}</b></div>
		{/if}
		{#if s.objectType}
			<div class="kv"><span>Type</span><b>{objectTypeLabel(s.objectType)}</b></div>
		{/if}
		{#if s.operator}
			<div class="kv"><span>Operator</span><b>{s.operator}</b></div>
		{/if}
		{#if s.manufacturer}
			<div class="kv"><span>Manufacturer</span><b>{s.manufacturer}</b></div>
		{/if}
		{#if s.massKg != null}
			<div class="kv"><span>Mass</span><b>{s.massKg.toLocaleString()} kg</b></div>
		{/if}
		<button
			class="follow"
			class:on={census.follow}
			onclick={() => (census.follow = !census.follow)}
		>
			{census.follow ? '◉ Following' : '◎ Follow'}
		</button>
	</div>
{/if}

<style>
	#info {
		left: 14px;
		top: 100px;
		max-width: 252px;
	}
	h3 {
		margin: 0 6px 7px 0;
		font-size: 13px;
		color: var(--accent);
		max-width: 210px;
	}
	.kv {
		display: flex;
		justify-content: space-between;
		gap: 14px;
		color: var(--dim);
		margin: 1px 0;
	}
	.kv b {
		color: var(--ink);
		font-weight: 500;
		font-variant-numeric: tabular-nums;
	}
	.x {
		position: absolute;
		top: 9px;
		right: 11px;
		cursor: pointer;
		color: var(--dim);
		background: none;
		border: none;
		padding: 0;
		font: inherit;
	}
	.x:hover {
		color: var(--ink);
		background: none;
	}
	.follow {
		margin-top: 10px;
		width: 100%;
	}
</style>
