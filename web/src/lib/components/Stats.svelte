<script lang="ts">
	import { census } from '$lib/census.svelte';
</script>

<div class="panel" id="stats">
	<div class="eyebrow">In orbit (visible)</div>
	<div class="metric big">{census.visible.toLocaleString()}</div>
</div>

<style>
	#stats {
		position: static;
		width: 100%;
	}
	.eyebrow {
		margin-bottom: 6px;
	}
</style>
