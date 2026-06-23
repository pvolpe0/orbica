// Live display settings. The satellite look is now fixed (the chosen "Pinpoint"
// style: small soft points, no glow/additive); only point size is user-adjustable
// in the Display panel. The other fields remain here as the single source the
// scene reads via Globe's $effect, and must match the scene's initial values.

export type SatStyle = 'soft' | 'solid' | 'outline';

class DisplaySettings {
	// satellite look — fixed except pointSize
	style = $state<SatStyle>('soft');
	pointSize = $state(0.15);
	opacity = $state(1); // overall point alpha
	edge = $state(0.45); // soft-mode softness (higher = softer/feathered)
	ring = $state(0.18); // outline thickness (unused while style = soft)
	core = $state(0); // outline center fill (unused while style = soft)
	// glow (post bloom) — off
	glow = $state(false);
	bloomStrength = $state(0.3);
	bloomRadius = $state(0);
	bloomThreshold = $state(0);
	additive = $state(false); // additive (neon) vs normal blending
	// interaction
	pickRadius = $state(16); // screen-space pick radius (px)
}

export const display = new DisplaySettings();
