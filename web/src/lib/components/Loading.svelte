<script lang="ts">
	import { census } from '$lib/census.svelte';
</script>

{#if !census.loaded || census.error}
	<div id="loading">
		<div>ORBICA</div>
		<div class="bar"><i></i></div>
		{#if census.error}
			<div class="hint err">⚠ {census.error}</div>
		{:else}
			<div class="hint">{census.loadingMsg}</div>
		{/if}
	</div>
{/if}

<style>
	#loading {
		position: fixed;
		inset: 0;
		z-index: var(--z-load);
		display: flex;
		align-items: center;
		justify-content: center;
		flex-direction: column;
		gap: 11px;
		background: var(--bg);
		letter-spacing: 0.12em;
		color: var(--dim);
		text-align: center;
		padding: 24px;
	}
	.bar {
		width: 230px;
		height: 3px;
		background: rgba(120, 160, 220, 0.14);
		border-radius: 2px;
		overflow: hidden;
	}
	.bar i {
		display: block;
		height: 100%;
		width: 30%;
		background: var(--accent);
		border-radius: 2px;
		animation: slide 1.1s ease-in-out infinite;
	}
	@keyframes slide {
		0% {
			margin-left: -30%;
		}
		100% {
			margin-left: 100%;
		}
	}
	.hint {
		color: var(--dim);
		font-size: 10px;
		letter-spacing: 0.04em;
	}
	.err {
		color: var(--warn);
	}
</style>
