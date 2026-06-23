import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [sveltekit()],
	worker: {
		// Vite bundles the SGP4 worker as an ES module so it can `import`
		// satellite.js directly (no importScripts hack).
		format: 'es'
	}
});
