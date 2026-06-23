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
	<title>Orbital Atlas — Census</title>
</svelte:head>

<Globe bind:this={globe} />
<div id="vig"></div>

<div class="panel" id="title">
	<h1>ORBITAL <b>ATLAS</b></h1>
	<a class="home" href="/">↩ case study</a>
</div>

<Legend />
<Stats />
<Settings />
<InfoPanel onclose={onCloseInfo} />

<div class="panel" id="speed"><TimeControls /></div>
<div class="panel" id="year"><YearSlider /></div>

<Loading />

<style>
	#vig {
		position: fixed;
		inset: 0;
		pointer-events: none;
		z-index: 1;
		background: radial-gradient(
			120% 120% at 50% 42%,
			transparent 52%,
			rgba(0, 0, 0, 0.55) 100%
		);
	}
	:global(.panel) {
		position: fixed;
		z-index: 2;
		background: var(--panel);
		backdrop-filter: blur(9px);
		border: 1px solid var(--line);
		border-radius: 11px;
		padding: 12px 14px;
		box-shadow: 0 8px 30px rgba(0, 0, 0, 0.35);
	}
	#title {
		top: 14px;
		left: 14px;
		padding: 11px 16px;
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
	#title .home {
		display: inline-block;
		margin-top: 7px;
		color: var(--dim);
		font-size: 10px;
		letter-spacing: 0.08em;
		text-decoration: none;
		border-bottom: 1px solid transparent;
	}
	#title .home:hover {
		color: var(--accent);
		border-bottom-color: var(--accent);
	}
	#speed {
		left: 14px;
		bottom: 14px;
	}
	#year {
		left: 50%;
		transform: translateX(-50%);
		bottom: 14px;
		width: min(380px, calc(100vw - 28px));
	}
</style>
