<script lang="ts">
	import { census } from '$lib/census.svelte';
	import { CATEGORIES } from '$lib/categories';

	let collapsed = $state(false);

	function toggle(i: number) {
		const next = [...census.catOn];
		next[i] = !next[i];
		census.catOn = next;
	}
	function hex(c: number) {
		return '#' + c.toString(16).padStart(6, '0');
	}
</script>

<div class="panel" id="legend">
	<button
		class="lhd"
		onclick={() => (collapsed = !collapsed)}
		aria-expanded={!collapsed}
		title={collapsed ? 'Show categories' : 'Hide categories'}
	>
		<span class="eyebrow">Categories</span>
		<span class="chev" class:up={!collapsed}>›</span>
	</button>
	{#if !collapsed}
		<div class="rows">
			{#each CATEGORIES as c, i (c.id)}
				<div
					class="row"
					class:off={!census.catOn[i]}
					role="button"
					tabindex="0"
					onclick={() => toggle(i)}
					onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && toggle(i)}
				>
					<span class="dot" style="color:{hex(c.color)}"></span>
					<span class="nm">{c.name}</span>
					<span class="n">{census.catCounts[i].toLocaleString()}</span>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	#legend {
		position: static;
		width: 100%;
	}
	.lhd {
		display: flex;
		align-items: center;
		justify-content: space-between;
		width: 100%;
		background: none;
		border: none;
		padding: 0;
		cursor: pointer;
	}
	.lhd:hover {
		background: none;
	}
	.lhd:hover .chev,
	.lhd:hover :global(.eyebrow) {
		color: var(--accent);
	}
	.chev {
		color: var(--dim);
		font-size: 15px;
		line-height: 1;
		transform: rotate(90deg);
		transition: transform var(--t), color var(--t);
	}
	.chev.up {
		transform: rotate(-90deg);
	}
	.rows {
		margin-top: 8px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 3px 0;
		cursor: pointer;
		user-select: none;
	}
	.row.off {
		opacity: 0.3;
		text-decoration: line-through;
	}
	.dot {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		box-shadow: 0 0 7px currentColor;
		background: currentColor;
	}
	.n {
		margin-left: auto;
		color: var(--dim);
		font-variant-numeric: tabular-nums;
	}
</style>
