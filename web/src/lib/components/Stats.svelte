<script lang="ts">
	import { census } from '$lib/census.svelte';
</script>

<div class="panel" id="stats">
	<h2>IN ORBIT (VISIBLE)</h2>
	<div class="big">{census.visible.toLocaleString()}</div>
	<div class="shell"><span>LEO</span><b>{census.shellCounts[0].toLocaleString()}</b></div>
	<div class="shell"><span>MEO</span><b>{census.shellCounts[1].toLocaleString()}</b></div>
	<div class="shell"><span>GEO</span><b>{census.shellCounts[2].toLocaleString()}</b></div>
	<div class="shell"><span>HEO</span><b>{census.shellCounts[3].toLocaleString()}</b></div>
	<div class="shell fps"><span>FPS</span><b>{census.fps || '—'}</b></div>
</div>

<style>
	#stats {
		right: 14px;
		top: 14px;
		min-width: 178px;
	}
	h2 {
		margin: 0 0 6px;
		font-size: 9.5px;
		letter-spacing: 0.2em;
		color: var(--dim);
		font-weight: 600;
	}
	.big {
		font-size: 27px;
		font-weight: 600;
	}
	.shell {
		display: flex;
		justify-content: space-between;
		color: var(--dim);
		margin-top: 3px;
	}
	.shell b {
		color: var(--ink);
		font-weight: 500;
		font-variant-numeric: tabular-nums;
	}
	.fps {
		margin-top: 6px;
		padding-top: 5px;
		border-top: 1px solid var(--line);
	}
</style>
