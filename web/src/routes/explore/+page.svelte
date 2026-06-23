<script lang="ts">
	import Globe from '$lib/components/Globe.svelte';
	import Legend from '$lib/components/Legend.svelte';
	import Stats from '$lib/components/Stats.svelte';
	import InfoPanel from '$lib/components/InfoPanel.svelte';
	import TimeControls from '$lib/components/TimeControls.svelte';
	import YearSlider from '$lib/components/YearSlider.svelte';
	import Loading from '$lib/components/Loading.svelte';
	import Settings from '$lib/components/Settings.svelte';

	let globe: Globe;

	function onCloseInfo() {
		globe?.clearSelection();
	}
</script>

<svelte:head>
	<title>Orbica — Census</title>
</svelte:head>

<Globe bind:this={globe} />
<div id="vig"></div>

<!-- Zone A: slim brand bar (top-left) -->
<header class="panel" id="title">
	<h1>OR<b>BICA</b></h1>
	<span class="vsep"></span>
	<a class="home" href="/">↩ case study</a>
</header>

<!-- Zone B: right rail — visible count over the categories -->
<div id="rail">
	<Stats />
	<Legend />
</div>

<!-- Zone C: inspector — slides in under the brand bar, never shares its corner -->
<InfoPanel onclose={onCloseInfo} />

<!-- Zone D: one bottom bar — time | year (flex) | settings -->
<div class="panel" id="bar">
	<div class="seg"><TimeControls /></div>
	<span class="vdiv"></span>
	<span class="spacer"></span>
	<div class="seg seg-year"><YearSlider /></div>
	<span class="spacer"></span>
	<span class="vdiv"></span>
	<div class="seg seg-set"><Settings /></div>
</div>

<Loading />

<style>
	#vig {
		position: fixed;
		inset: 0;
		pointer-events: none;
		z-index: var(--z-vig);
		background: radial-gradient(120% 120% at 50% 42%, transparent 52%, rgba(0, 0, 0, 0.55) 100%);
	}
	:global(.panel) {
		position: fixed;
		z-index: var(--z-panel);
		background: var(--panel);
		backdrop-filter: blur(9px);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		padding: 12px 14px;
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.35);
	}

	/* Zone A — brand bar */
	#title {
		top: var(--gutter);
		left: var(--gutter);
		height: var(--bar-h);
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 0 16px;
		z-index: var(--z-chrome);
	}
	#title h1 {
		margin: 0;
		font-size: 15px;
		letter-spacing: 0.16em;
		font-weight: 600;
	}
	#title h1 b {
		color: var(--accent);
	}
	#title .vsep {
		width: 1px;
		align-self: stretch;
		margin: 10px 0;
		background: var(--line);
	}
	#title .home {
		color: var(--dim);
		font-size: 10px;
		letter-spacing: 0.08em;
		text-decoration: none;
	}
	#title .home:hover {
		color: var(--accent);
	}

	/* Zone B — right rail */
	#rail {
		position: fixed;
		top: var(--gutter);
		right: var(--gutter);
		width: 200px;
		display: flex;
		flex-direction: column;
		gap: var(--gap);
		z-index: var(--z-chrome);
		pointer-events: none;
	}
	#rail > :global(*) {
		pointer-events: auto;
	}

	/* Zone D — bottom bar */
	#bar {
		left: var(--gutter);
		right: var(--gutter);
		bottom: var(--gutter);
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 7px 14px;
		z-index: var(--z-chrome);
	}
	#bar .seg {
		display: flex;
		align-items: center;
		min-width: 0;
	}
	#bar .seg-year {
		flex: none;
	}
	#bar .spacer {
		flex: 1;
		min-width: 12px;
	}
	#bar .seg-set {
		position: relative;
	}
	#bar .vdiv {
		width: 1px;
		align-self: stretch;
		margin: 4px 0;
		background: var(--line);
		flex: none;
	}
</style>
