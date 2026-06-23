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

{#if collapsed}
	<button
		class="reveal"
		onclick={() => (collapsed = false)}
		aria-label="Show constellations"
		title="Show constellations"
	>
		‹
	</button>
{:else}
	<div class="panel" id="legend">
		<div class="lhd">
			<span class="ltitle">CONSTELLATIONS</span>
			<button class="hide" onclick={() => (collapsed = true)} aria-label="Hide constellations" title="Hide">
				›
			</button>
		</div>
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
				<span>{c.name}</span>
				<span class="n">{census.catCounts[i].toLocaleString()}</span>
			</div>
		{/each}
	</div>
{/if}

<style>
	#legend {
		top: 210px;
		right: 14px;
		min-width: 178px;
	}
	.lhd {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 7px;
	}
	.ltitle {
		font-size: 9.5px;
		letter-spacing: 0.2em;
		color: var(--dim);
		font-weight: 600;
	}
	.hide {
		background: none;
		border: none;
		padding: 0 2px;
		margin: -2px -2px -2px 0;
		color: var(--dim);
		font-size: 16px;
		line-height: 1;
		cursor: pointer;
	}
	.hide:hover {
		color: var(--accent);
		background: none;
	}
	.reveal {
		position: fixed;
		z-index: 2;
		top: 210px;
		right: 14px;
		width: 30px;
		height: 30px;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 16px;
		background: var(--panel);
		backdrop-filter: blur(9px);
		border: 1px solid var(--line);
		border-radius: 10px;
		color: var(--dim);
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.35);
		cursor: pointer;
	}
	.reveal:hover {
		color: var(--accent);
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
		/* prototype glows via box-shadow; filled dot reads better on hi-dpi */
	}
	.n {
		margin-left: auto;
		color: var(--dim);
		font-variant-numeric: tabular-nums;
	}
</style>
