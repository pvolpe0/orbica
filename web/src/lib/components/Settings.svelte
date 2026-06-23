<script lang="ts">
	import { display } from '$lib/display.svelte';
	let open = $state(false);
</script>

{#if open}
	<div class="panel" id="display">
		<button class="hd" onclick={() => (open = false)}>
			<span>⚙ DISPLAY</span><span class="x">✕</span>
		</button>
		<div class="body">
			<label>
				<span class="lab">Point size <b>{display.pointSize.toFixed(2)}</b></span>
				<input type="range" min="0.05" max="0.5" step="0.01" bind:value={display.pointSize} />
			</label>
		</div>
	</div>
{:else}
	<button class="gear" onclick={() => (open = true)} aria-label="Display settings" title="Display settings">
		⚙
	</button>
{/if}

<style>
	#display {
		right: 14px;
		bottom: 14px;
		width: 204px;
	}
	.gear {
		position: fixed;
		z-index: 2;
		right: 14px;
		bottom: 14px;
		width: 34px;
		height: 34px;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 15px;
		background: var(--panel);
		backdrop-filter: blur(9px);
		border: 1px solid var(--line);
		border-radius: 10px;
		color: var(--dim);
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.35);
		cursor: pointer;
	}
	.gear:hover {
		color: var(--accent);
		background: var(--panel);
	}
	.hd {
		display: flex;
		justify-content: space-between;
		width: 100%;
		background: none;
		border: none;
		padding: 0;
		color: var(--dim);
		font-size: 10px;
		letter-spacing: 0.18em;
		cursor: pointer;
	}
	.hd:hover {
		color: var(--ink);
		background: none;
	}
	.hd .x {
		letter-spacing: 0;
	}
	.body {
		margin-top: 9px;
	}
	label {
		display: block;
		font-size: 11px;
		color: var(--dim);
	}
	.lab {
		display: flex;
		justify-content: space-between;
		margin-bottom: 2px;
	}
	.lab b {
		color: var(--accent);
		font-weight: 500;
		font-variant-numeric: tabular-nums;
	}
	input[type='range'] {
		width: 100%;
		accent-color: var(--accent);
	}
</style>
