// OrbitalScene — vanilla three.js scene, a faithful port of the prototype's
// renderer (Earth, graticule, coastlines, atmosphere, starfield, additive point
// shader, selection reticle, orbit ring, bloom, terminator). Framework-agnostic:
// the Svelte component owns lifecycle and the worker.

import * as THREE from 'three';
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js';
import { EffectComposer } from 'three/examples/jsm/postprocessing/EffectComposer.js';
import { RenderPass } from 'three/examples/jsm/postprocessing/RenderPass.js';
import { UnrealBloomPass } from 'three/examples/jsm/postprocessing/UnrealBloomPass.js';

export class OrbitalScene {
	readonly canvas: HTMLCanvasElement;
	readonly renderer: THREE.WebGLRenderer;
	readonly scene: THREE.Scene;
	readonly camera: THREE.PerspectiveCamera;
	readonly controls: OrbitControls;
	readonly earth: THREE.Mesh;
	private readonly sunLight: THREE.DirectionalLight;

	private composer: EffectComposer | null = null;
	private bloom: UnrealBloomPass | null = null;
	private useBloom = false;
	fps = 0; // EMA of render framerate (read by the perf HUD)

	private satMat: THREE.ShaderMaterial;
	private sat: THREE.Points | null = null;
	private satGeo: THREE.BufferGeometry | null = null;
	N = 0;

	private selSprite: THREE.Sprite;
	selIndex: number | null = null;
	private ring: THREE.LineLoop | null = null;
	private hoverSprite: THREE.Sprite;
	private hoverIndex: number | null = null;
	private follow = false;
	private lastFollowPos: THREE.Vector3 | null = null;
	private pickPx = 16; // screen-space pick radius (px)
	private pickVec = new THREE.Vector3();
	// scratch vectors reused per tick (avoid per-frame allocation / GC churn)
	private _sp = new THREE.Vector3();
	private _delta = new THREE.Vector3();

	private rafId = 0;
	private _focusTarget = 0; // selection-focus easing target (1 while a satellite is selected)
	private _focusAmt = 0; // current eased focus amount → uHasSel
	private disposed = false;

	constructor(canvas: HTMLCanvasElement, coastlinesUrl: string) {
		this.canvas = canvas;

		this.renderer = new THREE.WebGLRenderer({ canvas, antialias: true });
		this.scene = new THREE.Scene();
		this.camera = new THREE.PerspectiveCamera(42, 1, 0.01, 4000);
		this.camera.up.set(0, 0, 1);
		this.camera.position.set(3.8, -3.2, 2.4); // start zoomed out (~5.5 from center)

		this.controls = new OrbitControls(this.camera, canvas);
		this.controls.enableDamping = true;
		this.controls.dampingFactor = 0.5; // a touch of smoothing — snappy, no floaty trail
		this.controls.minDistance = 1.18;
		this.controls.maxDistance = 40;
		this.controls.rotateSpeed = 0.85; // near-1:1 with the cursor
		this.controls.autoRotate = true;
		this.controls.autoRotateSpeed = 0.18;

		this.scene.add(new THREE.AmbientLight(0x0c1830, 0.55));
		this.sunLight = new THREE.DirectionalLight(0xfff2dc, 1.5);
		this.scene.add(this.sunLight);

		// Earth
		this.earth = new THREE.Mesh(
			new THREE.SphereGeometry(1, 96, 96),
			new THREE.MeshPhongMaterial({
				color: 0x0c2a4a,
				emissive: 0x040c18,
				shininess: 14,
				specular: 0x18406a
			})
		);
		this.scene.add(this.earth);

		this.addGraticule();
		this.loadCoastlines(coastlinesUrl);
		this.addAtmosphere();
		this.addStarfield();

		// Satellite point shader (additive, per-point color + visibility)
		this.satMat = new THREE.ShaderMaterial({
			transparent: true,
			depthWrite: false,
			blending: THREE.NormalBlending, // default look is non-additive (Pinpoint); $effect flips it
			uniforms: {
				uSize: { value: 0.07 },
				uStyle: { value: 0 }, // 0 soft, 1 solid, 2 outline
				uOpacity: { value: 1 },
				uEdge: { value: 0.3 }, // soft-mode softness (higher = softer/feathered)
				uRing: { value: 0.18 }, // outline thickness
				uCore: { value: 0 }, // outline center fill alpha
				uHasSel: { value: 0 } // 0..1 selection-focus: dims + greyscales the non-selected field
			},
			vertexShader: `attribute vec3 aColor;attribute float aVis;attribute float aSel;uniform float uSize;varying vec3 vC;varying float vSel;
				void main(){vC=aColor;vSel=aSel;bool bad=!(position.x==position.x)||aVis<0.5;
					vec4 mv=modelViewMatrix*vec4(position,1.0);gl_Position=projectionMatrix*mv;
					gl_PointSize=bad?0.0:uSize*(220.0/-mv.z)*(1.0+0.3*aSel);if(bad)gl_Position=vec4(3.0,3.0,3.0,1.0);}`,
			fragmentShader: `varying vec3 vC;varying float vSel;uniform float uStyle;uniform float uOpacity;uniform float uEdge;uniform float uRing;uniform float uCore;uniform float uHasSel;
				void main(){vec2 d=gl_PointCoord-vec2(0.5);float r=length(d);if(r>0.5)discard;float a;
					if(uStyle<0.5){a=smoothstep(0.5,0.5-uEdge,r);}
					else if(uStyle<1.5){a=1.0-smoothstep(0.44,0.5,r);}
					else{float inner=smoothstep(0.5-uRing-0.02,0.5-uRing,r);float outer=1.0-smoothstep(0.48,0.5,r);float ring=inner*outer;a=max(ring,uCore*(1.0-inner));}
					float foc=uHasSel*(1.0-vSel);
					float lum=dot(vC,vec3(0.299,0.587,0.114));
					vec3 col=mix(vC,vec3(lum),foc*0.9);
					gl_FragColor=vec4(col,a*mix(uOpacity,1.0,vSel)*mix(1.0,0.16,foc));}`
		});

		// Selection reticle
		this.selSprite = new THREE.Sprite(
			new THREE.SpriteMaterial({
				map: ringTex(),
				color: 0xffffff,
				transparent: true,
				depthTest: false,
				blending: THREE.AdditiveBlending
			})
		);
		this.selSprite.scale.setScalar(0.07);
		this.selSprite.visible = false;
		this.scene.add(this.selSprite);

		// Hover highlight reticle (cyan), distinct from the white selection ring.
		this.hoverSprite = new THREE.Sprite(
			new THREE.SpriteMaterial({
				map: ringTex(),
				color: 0x3ec6ff,
				transparent: true,
				depthTest: false,
				blending: THREE.AdditiveBlending
			})
		);
		this.hoverSprite.scale.setScalar(0.05);
		this.hoverSprite.visible = false;
		this.scene.add(this.hoverSprite);

		this.initBloom();
		this.resize();
	}

	private addGraticule() {
		const gmat = new THREE.LineBasicMaterial({
			color: 0x1b3556,
			transparent: true,
			opacity: 0.32
		});
		for (let lat = -60; lat <= 60; lat += 30) {
			const r = Math.cos((lat * Math.PI) / 180);
			const z = Math.sin((lat * Math.PI) / 180);
			const p: THREE.Vector3[] = [];
			for (let a = 0; a <= 360; a += 4) {
				const t = (a * Math.PI) / 180;
				p.push(new THREE.Vector3(r * Math.cos(t), r * Math.sin(t), z));
			}
			this.earth.add(
				new THREE.Line(new THREE.BufferGeometry().setFromPoints(p), gmat)
			);
		}
		for (let lon = 0; lon < 180; lon += 30) {
			const p: THREE.Vector3[] = [];
			for (let a = 0; a <= 360; a += 4) {
				const t = (a * Math.PI) / 180;
				p.push(
					new THREE.Vector3(
						Math.cos(t) * Math.cos((lon * Math.PI) / 180),
						Math.cos(t) * Math.sin((lon * Math.PI) / 180),
						Math.sin(t)
					)
				);
			}
			this.earth.add(
				new THREE.Line(new THREE.BufferGeometry().setFromPoints(p), gmat)
			);
		}
	}

	private loadCoastlines(url: string) {
		const lonlat = (lon: number, lat: number, r: number) => {
			const a = (lon * Math.PI) / 180;
			const b = (lat * Math.PI) / 180;
			const c = Math.cos(b);
			return new THREE.Vector3(c * Math.cos(a) * r, c * Math.sin(a) * r, Math.sin(b) * r);
		};
		fetch(url)
			.then((r) => r.json())
			.then((gj: { features: Array<{ geometry: { type: string; coordinates: number[][] | number[][][] } }> }) => {
				if (this.disposed) return;
				const cmat = new THREE.LineBasicMaterial({
					color: 0x4fd6ff,
					transparent: true,
					opacity: 0.62
				});
				for (const f of gj.features) {
					const segs =
						f.geometry.type === 'LineString'
							? [f.geometry.coordinates as number[][]]
							: (f.geometry.coordinates as number[][][]);
					for (const line of segs) {
						const pts = line.map(([lo, la]) => lonlat(lo, la, 1.004));
						this.earth.add(
							new THREE.Line(new THREE.BufferGeometry().setFromPoints(pts), cmat)
						);
					}
				}
			})
			.catch((e) => console.warn('coastlines skipped', e));
	}

	private addAtmosphere() {
		const atmo = new THREE.Mesh(
			new THREE.SphereGeometry(1.04, 96, 96),
			new THREE.ShaderMaterial({
				transparent: true,
				side: THREE.BackSide,
				blending: THREE.AdditiveBlending,
				depthWrite: false,
				vertexShader: `varying vec3 vN;varying vec3 vP;void main(){vN=normalize(normalMatrix*normal);
					vec4 mv=modelViewMatrix*vec4(position,1.0);vP=mv.xyz;gl_Position=projectionMatrix*mv;}`,
				fragmentShader: `varying vec3 vN;varying vec3 vP;void main(){
					float f=pow(1.0-abs(dot(normalize(vN),normalize(-vP))),2.4);
					gl_FragColor=vec4(0.20,0.55,0.95,1.0)*f*1.1;}`
			})
		);
		this.scene.add(atmo);
	}

	private addStarfield() {
		const g = new THREE.BufferGeometry();
		const n = 2800;
		const p = new Float32Array(n * 3);
		for (let i = 0; i < n; i++) {
			const r = 400;
			const u = Math.random() * 2 - 1;
			const th = Math.random() * 6.283;
			const s = Math.sqrt(1 - u * u);
			p[3 * i] = r * s * Math.cos(th);
			p[3 * i + 1] = r * s * Math.sin(th);
			p[3 * i + 2] = r * u;
		}
		g.setAttribute('position', new THREE.BufferAttribute(p, 3));
		this.scene.add(
			new THREE.Points(
				g,
				new THREE.PointsMaterial({ color: 0x88a0c4, size: 1.1, sizeAttenuation: false })
			)
		);
	}

	private initBloom() {
		try {
			this.composer = new EffectComposer(this.renderer);
			this.composer.addPass(new RenderPass(this.scene, this.camera));
			// (resolution, strength, radius, threshold) — gentle glow; normal-blended
			// points mean dense shells no longer sum into a white ball.
			this.bloom = new UnrealBloomPass(new THREE.Vector2(1, 1), 0.3, 0, 0);
			this.composer.addPass(this.bloom);
			this.useBloom = false; // default look has glow off; $effect enables when display.glow
		} catch (e) {
			console.warn('bloom disabled:', e);
			this.useBloom = false;
		}
	}

	/** Build the satellite point cloud from worker SceneMeta colors. */
	setSatellites(N: number, colors: Float32Array) {
		this.N = N;
		this.satGeo = new THREE.BufferGeometry();
		this.satGeo.setAttribute('position', new THREE.BufferAttribute(new Float32Array(N * 3), 3));
		this.satGeo.setAttribute('aColor', new THREE.BufferAttribute(colors, 3));
		this.satGeo.setAttribute('aVis', new THREE.BufferAttribute(new Float32Array(N).fill(1), 1));
		this.satGeo.setAttribute('aSel', new THREE.BufferAttribute(new Float32Array(N), 1));
		this.sat = new THREE.Points(this.satGeo, this.satMat);
		this.sat.frustumCulled = false;
		this.scene.add(this.sat);
	}

	/** Apply ECI positions + GMST from a worker 'pos' message. */
	updatePositions(pos: Float32Array, gmst: number, sunVec: THREE.Vector3) {
		if (!this.satGeo) return;
		(this.satGeo.attributes.position.array as Float32Array).set(pos);
		this.satGeo.attributes.position.needsUpdate = true;
		this.earth.rotation.z = gmst;
		this.sunLight.position.copy(sunVec).multiplyScalar(50);
		if (this.selIndex != null) {
			const i = this.selIndex;
			if (pos[3 * i] === pos[3 * i]) {
				this.selSprite.position.set(pos[3 * i], pos[3 * i + 1], pos[3 * i + 2]);
				this.selSprite.visible = true;
			} else {
				this.selSprite.visible = false;
			}
		}

		// keep the hover highlight tracking its (moving) point
		if (this.hoverIndex != null) {
			const i = this.hoverIndex;
			if (pos[3 * i] === pos[3 * i]) {
				this.hoverSprite.position.set(pos[3 * i], pos[3 * i + 1], pos[3 * i + 2]);
				this.hoverSprite.visible = true;
			} else {
				this.hoverSprite.visible = false;
			}
		}

		// Camera follow: translate the rig by the satellite's per-tick motion so it
		// stays locked, while the user can still orbit/zoom around it.
		if (this.follow && this.selIndex != null) {
			const i = this.selIndex;
			if (pos[3 * i] === pos[3 * i]) {
				this._sp.set(pos[3 * i], pos[3 * i + 1], pos[3 * i + 2]);
				if (this.lastFollowPos) {
					this._delta.copy(this._sp).sub(this.lastFollowPos);
					this.camera.position.add(this._delta);
				} else {
					this.lastFollowPos = new THREE.Vector3();
				}
				this.controls.target.copy(this._sp);
				this.lastFollowPos.copy(this._sp);
			}
		}
	}

	/** Set per-point visibility (year + category filters). */
	setVisibility(vis: Float32Array) {
		if (!this.satGeo) return;
		(this.satGeo.attributes.aVis.array as Float32Array).set(vis);
		this.satGeo.attributes.aVis.needsUpdate = true;
	}

	getVisArray(): Float32Array | null {
		return this.satGeo ? (this.satGeo.attributes.aVis.array as Float32Array) : null;
	}

	showRing(pts: Float32Array) {
		if (this.ring) {
			this.scene.remove(this.ring);
			this.ring.geometry.dispose();
		}
		const g = new THREE.BufferGeometry();
		g.setAttribute('position', new THREE.BufferAttribute(pts, 3));
		this.ring = new THREE.LineLoop(
			g,
			new THREE.LineBasicMaterial({ color: 0x8fe3ff, transparent: true, opacity: 0.75 })
		);
		this.scene.add(this.ring);
	}

	clearSelection() {
		this.selIndex = null;
		this.selSprite.visible = false;
		this.setFocus(null);
		this._focusTarget = 0;
		if (this.ring) {
			this.scene.remove(this.ring);
			this.ring = null;
		}
	}

	/** Camera follow: lock onto the selected satellite and travel with it. */
	setFollow(on: boolean) {
		this.follow = on;
		this.lastFollowPos = null;
		if (on) {
			this.controls.autoRotate = false;
		} else {
			this.controls.target.set(0, 0, 0);
			this.controls.update();
		}
	}

	/** Highlight the satellite currently under the cursor (null clears it). */
	setHover(i: number | null) {
		this.hoverIndex = i;
		if (i == null || !this.satGeo) {
			this.hoverSprite.visible = false;
			return;
		}
		const a = this.satGeo.attributes.position.array as Float32Array;
		if (a[3 * i] === a[3 * i]) {
			this.hoverSprite.position.set(a[3 * i], a[3 * i + 1], a[3 * i + 2]);
			this.hoverSprite.visible = true;
		} else {
			this.hoverSprite.visible = false;
		}
	}

	// --- live display controls (Settings panel) ---
	setPointSize(v: number) {
		(this.satMat.uniforms.uSize as { value: number }).value = v;
	}
	setStyle(s: 'soft' | 'solid' | 'outline') {
		(this.satMat.uniforms.uStyle as { value: number }).value = s === 'soft' ? 0 : s === 'solid' ? 1 : 2;
	}
	setOpacity(v: number) {
		(this.satMat.uniforms.uOpacity as { value: number }).value = v;
	}

	/** Keep one satellite (or none) at full brightness while the field is dimmed (uOpacity < 1). */
	setFocus(i: number | null) {
		if (!this.satGeo) return;
		const a = this.satGeo.attributes.aSel.array as Float32Array;
		a.fill(0);
		if (i != null && i >= 0 && i < this.N) a[i] = 1;
		this.satGeo.attributes.aSel.needsUpdate = true;
	}

	/** Fade the rest of the field down to greyscale while one satellite is selected. */
	setSelectionActive(active: boolean) {
		this._focusTarget = active ? 1 : 0;
	}
	setEdge(v: number) {
		(this.satMat.uniforms.uEdge as { value: number }).value = v;
	}
	setRing(v: number) {
		(this.satMat.uniforms.uRing as { value: number }).value = v;
	}
	setCore(v: number) {
		(this.satMat.uniforms.uCore as { value: number }).value = v;
	}
	setAdditive(on: boolean) {
		this.satMat.blending = on ? THREE.AdditiveBlending : THREE.NormalBlending;
		this.satMat.needsUpdate = true;
	}
	setPickRadius(v: number) {
		this.pickPx = v;
	}
	setBloomEnabled(on: boolean) {
		this.useBloom = on && this.composer != null;
	}
	setBloomStrength(v: number) {
		if (this.bloom) this.bloom.strength = v;
	}
	setBloomRadius(v: number) {
		if (this.bloom) this.bloom.radius = v;
	}
	setBloomThreshold(v: number) {
		if (this.bloom) this.bloom.threshold = v;
	}

	/** Raycast for nearest VISIBLE satellite at screen coords. Returns index or -1. */
	pick(clientX: number, clientY: number): number {
		if (!this.sat || !this.satGeo) return -1;
		// Screen-space nearest-point pick: robust regardless of zoom, and skips
		// satellites hidden behind the Earth. The world-space raycaster threshold
		// was unreliable (it's a fixed world radius, so it shrinks on screen as you
		// zoom out — which is why clicks kept missing).
		this.camera.updateMatrixWorld();
		this.camera.matrixWorldInverse.copy(this.camera.matrixWorld).invert();
		const pos = this.satGeo.attributes.position.array as Float32Array;
		const vis = this.satGeo.attributes.aVis.array as Float32Array;
		const w = window.innerWidth;
		const h = window.innerHeight;
		const cx = this.camera.position.x;
		const cy = this.camera.position.y;
		const cz = this.camera.position.z;
		const v = this.pickVec;
		let best = -1;
		let bestD = this.pickPx * this.pickPx;
		for (let i = 0; i < this.N; i++) {
			if (vis[i] < 0.5) continue;
			const x = pos[3 * i];
			const y = pos[3 * i + 1];
			const z = pos[3 * i + 2];
			if (x !== x) continue; // NaN (decayed/failed prop)
			if (occludedByEarth(cx, cy, cz, x, y, z)) continue; // behind the globe
			v.set(x, y, z).project(this.camera);
			if (v.z > 1) continue; // beyond far plane / behind camera
			const sx = (v.x * 0.5 + 0.5) * w;
			const sy = (-v.y * 0.5 + 0.5) * h;
			const dx = sx - clientX;
			const dy = sy - clientY;
			const d = dx * dx + dy * dy;
			if (d < bestD) {
				bestD = d;
				best = i;
			}
		}
		return best;
	}

	/** Aim the camera at a satellite (search "frame"). */
	frameSat(i: number) {
		if (!this.satGeo) return;
		const a = this.satGeo.attributes.position.array as Float32Array;
		const p = new THREE.Vector3(a[3 * i], a[3 * i + 1], a[3 * i + 2]);
		if (p.x !== p.x) return;
		const d = Math.max(this.camera.position.length(), p.length() + 0.55);
		this.camera.position.copy(p.clone().normalize().multiplyScalar(d));
		this.controls.update();
	}

	resize() {
		const w = window.innerWidth;
		const h = window.innerHeight;
		// Adaptive resolution: cap backing-store fragments so large / hi-dpi monitors stay
		// smooth (the full-screen scene is fill-rate bound). Small windows still get 1.5x.
		this.renderer.setPixelRatio(Math.min(window.devicePixelRatio, 1.5, Math.sqrt(2_400_000 / (w * h))));
		this.renderer.setSize(w, h);
		if (this.useBloom && this.composer && this.bloom) {
			this.composer.setSize(w, h);
			this.bloom.setSize(w, h);
		}
		this.camera.aspect = w / h;
		this.camera.updateProjectionMatrix();
	}

	start() {
		let prev = 0;
		const render = (t: number) => {
			if (this.disposed) return;
			this.rafId = requestAnimationFrame(render);
			const dt = prev ? t - prev : 16;
			if (prev && dt > 0) this.fps += (1000 / dt - this.fps) * 0.1; // EMA
			prev = t;
			// ease the selection-focus (dim + greyscale of the rest of the field)
			if (Math.abs(this._focusAmt - this._focusTarget) > 0.001) {
				this._focusAmt += (this._focusTarget - this._focusAmt) * (1 - Math.exp(-(dt / 1000) * 9));
				(this.satMat.uniforms.uHasSel as { value: number }).value = this._focusAmt;
			}
			this.controls.update();
			if (this.useBloom && this.composer) this.composer.render();
			else this.renderer.render(this.scene, this.camera);
		};
		this.rafId = requestAnimationFrame(render);
	}

	dispose() {
		this.disposed = true;
		cancelAnimationFrame(this.rafId);
		this.controls.dispose();
		this.renderer.dispose();
	}
}

// Selection reticle texture (canvas ring).
function ringTex(): THREE.CanvasTexture {
	const s = 64;
	const cv = document.createElement('canvas');
	cv.width = cv.height = s;
	const x = cv.getContext('2d')!;
	x.strokeStyle = '#ffffff';
	x.lineWidth = 4;
	x.beginPath();
	x.arc(s / 2, s / 2, s / 2 - 7, 0, Math.PI * 2);
	x.stroke();
	return new THREE.CanvasTexture(cv);
}

// True if the unit-sphere Earth lies between the camera and the point (so the
// point is hidden behind the globe and shouldn't be selectable).
function occludedByEarth(
	cx: number,
	cy: number,
	cz: number,
	px: number,
	py: number,
	pz: number
): boolean {
	const dx = px - cx;
	const dy = py - cy;
	const dz = pz - cz;
	const a = dx * dx + dy * dy + dz * dz;
	const b = 2 * (cx * dx + cy * dy + cz * dz);
	const c = cx * cx + cy * cy + cz * cz - 0.997; // R^2 just under 1
	const disc = b * b - 4 * a * c;
	if (disc <= 0) return false;
	const s = Math.sqrt(disc);
	const t0 = (-b - s) / (2 * a);
	const t1 = (-b + s) / (2 * a);
	const eps = 1e-4;
	return (t0 > eps && t0 < 1 - eps) || (t1 > eps && t1 < 1 - eps);
}

/** Sun direction in ECI (terminator), identical to the prototype's sunEci(). */
export function sunEci(date: Date): THREE.Vector3 {
	const n = date.getTime() / 86400000 - 10957.5;
	const rad = Math.PI / 180;
	const L = (280.46 + 0.9856474 * n) * rad;
	const g = (357.528 + 0.9856003 * n) * rad;
	const lam = L + (1.915 * Math.sin(g) + 0.02 * Math.sin(2 * g)) * rad;
	const eps = 23.439 * rad;
	return new THREE.Vector3(
		Math.cos(lam),
		Math.cos(eps) * Math.sin(lam),
		Math.sin(eps) * Math.sin(lam)
	);
}
