<script lang="ts">
	import { display } from '$lib/display.svelte';
	let open = $state(false);
</script>

<div class="set">
	<button
		class="gear"
		class:on={open}
		onclick={() => (open = !open)}
		aria-label="Display settings"
		title="Display settings"
	>
		⚙
	</button>
	{#if open}
		<div class="pop panel">
			<label>
				<span class="lab"><span class="eyebrow">Point size</span><b class="metric">{display.pointSize.toFixed(2)}</b></span>
				<input type="range" min="0.05" max="0.5" step="0.01" bind:value={display.pointSize} />
			</label>
		</div>
	{/if}
</div>

<style>
	.set {
		position: relative;
		display: flex;
		align-items: center;
	}
	.gear {
		width: 30px;
		height: 28px;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 14px;
		color: var(--dim);
	}
	.gear:hover,
	.gear.on {
		color: var(--accent);
	}
	.pop {
		position: absolute;
		bottom: calc(100% + 8px);
		right: 0;
		width: 200px;
	}
	label {
		display: block;
	}
	.lab {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 5px;
	}
	.lab .metric {
		font-size: 12px;
	}
	input[type='range'] {
		width: 100%;
	}
</style>
