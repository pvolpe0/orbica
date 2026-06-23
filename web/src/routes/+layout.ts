// Client-only static app: prerender the shell, disable SSR (three.js + WebGL +
// Web Workers are browser-only), and serve as a single-page app.
export const prerender = true;
export const ssr = false;
