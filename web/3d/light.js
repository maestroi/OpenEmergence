// Light and material: one material for the whole world, and the day cycle that
// drives it. Lamps are a texture over the map, not lights, so a town of lit
// windows costs the same as one.
import * as THREE from 'three';

const blank = new THREE.DataTexture(new Uint8Array(4), 1, 1); blank.needsUpdate = true;
export const U = {
  uTime: { value: 0 }, uLamp: { value: 0 }, uSnow: { value: 0 }, uSize: { value: 64 }, uWet: { value: 0 },
  uDetail: { value: blank },  // per quarter tile: r contact shade, g lamplight, b trodden ground
  uSky: { value: new THREE.Color() }, uSunColor: { value: new THREE.Color() },
};
export const NOISE = /* glsl */`
float h21(vec2 p){ p = fract(p * vec2(123.34, 345.45)); p += dot(p, p + 34.345); return fract(p.x * p.y); }
float vnoise(vec2 p){ vec2 i = floor(p), f = fract(p); f = f * f * (3. - 2. * f);
  return mix(mix(h21(i), h21(i + vec2(1, 0)), f.x), mix(h21(i + vec2(0, 1)), h21(i + 1.), f.x), f.y); }`;

// Colour tags baked into vertex colours. Leaves take the instance colour while
// the trunk keeps its own; windows glow when the building is lit.
export const LEAF = c => [-c, 0, 0], PANE = [0, 0, -1];

// Hook the shared world effects into a built-in material. `sway` bends by
// height, `clip` hides what is not built yet, `vertex`/`diffuse`/`light` are extra GLSL.
export function patch(mat, { sway = 0, clip = false, snow = 1, pars = '', vpars = '', vertex = '', normal = '', diffuse = '', light = '', uniforms = {} } = {}) {
  mat.onBeforeCompile = sh => {
    Object.assign(sh.uniforms, U, uniforms);
    sh.vertexShader = sh.vertexShader
      .replace('#include <common>', `#include <common>
uniform float uTime; varying vec3 vW; varying float vPane; varying float vUp;
${clip ? 'attribute vec2 iState; varying vec2 vState; varying float vY;' : ''}${vpars}`)
      .replace('#include <color_vertex>', `#include <color_vertex>
vPane = 0.;
#ifdef USE_COLOR
  if (color.r < 0.) { vColor = vec3(-color.r);
  #ifdef USE_INSTANCING_COLOR
    vColor *= instanceColor;
  #endif
  } else { vColor = color;
  #if defined(USE_INSTANCING_COLOR) && ${clip ? 1 : 0}
    vColor *= instanceColor;
  #endif
  }
  if (color.b < 0.) { vPane = 1.; vColor = vec3(.2, .3, .36); }
#endif`)
      .replace('#include <beginnormal_vertex>', `#include <beginnormal_vertex>\n${normal}`)
      .replace('#include <begin_vertex>', `#include <begin_vertex>\n${vertex}
${clip ? 'vState = iState; vY = position.y;' : ''}
#ifdef USE_INSTANCING
  ${sway ? `vec2 at = vec2(instanceMatrix[3][0], instanceMatrix[3][2]);
  float bend = ${sway.toFixed(3)} * transformed.y * transformed.y;
  transformed.x += bend * (sin(uTime * 1.3 + at.x * .7 + at.y * .4) + .4 * sin(uTime * 3.1 + at.y * 2.3));
  transformed.z += bend * .6 * sin(uTime * 1.1 + at.y * .8);` : ''}
  vW = (modelMatrix * instanceMatrix * vec4(transformed, 1.)).xyz;
  vUp = normalize(mat3(instanceMatrix) * objectNormal).y;
#else
  vW = (modelMatrix * vec4(transformed, 1.)).xyz; vUp = objectNormal.y;
#endif`);
    sh.fragmentShader = sh.fragmentShader
      .replace('#include <common>', `#include <common>
uniform float uTime, uLamp, uSnow, uSize, uWet; uniform sampler2D uDetail; uniform vec3 uSky, uSunColor;
varying vec3 vW; varying float vPane; varying float vUp;
${clip ? 'varying vec2 vState; varying float vY;' : ''}
${NOISE}${pars}`)
      .replace('#include <color_fragment>', `${clip ? 'if (vY > vState.y) discard;' : ''}
#include <color_fragment>
vec2 off = abs(vW.xz - uSize * .5) - uSize * .5; // beyond the map there is none of it
vec4 detail = texture2D(uDetail, vW.xz / uSize) * (1. - smoothstep(0., 2., max(off.x, off.y))); float snowy = ${snow.toFixed(2)};
${diffuse}
diffuseColor.rgb = mix(diffuseColor.rgb, vec3(.74, .81, .9), uSnow * snowy * (1. - vPane) * smoothstep(.22, .7, vUp));
diffuseColor.rgb *= 1. - .18 * uWet;`)
      .replace('#include <opaque_fragment>', `
outgoingLight += diffuseColor.rgb * vec3(1.9, 1.02, .42) * detail.g * uLamp * (1. - .35 * smoothstep(0., 2.5, vW.y));
${clip ? 'outgoingLight = mix(outgoingLight, vec3(1.5, .86, .34), vPane * uLamp * vState.x);' : ''}${light}
#include <opaque_fragment>`);
  };
  mat.customProgramCacheKey = () => JSON.stringify([sway, clip, snow, vpars, vertex, normal, diffuse, light, pars]);
  return mat;
}
export const worldMaterial = opts => patch(new THREE.MeshLambertMaterial({ vertexColors: true }), opts);

// Khronos "neutral" tone mapping, less the offset for gloss that nothing here has: keeps the palette's hues, rolls off only the
// highlights (ACES turned the meadow olive and the roofs brown).
THREE.ShaderChunk.tonemapping_pars_fragment = THREE.ShaderChunk.tonemapping_pars_fragment.replace(
  'vec3 CustomToneMapping( vec3 color ) { return color; }', /* glsl */`
vec3 CustomToneMapping(vec3 color) {
  color *= toneMappingExposure;
  float p = max(color.r, max(color.g, color.b)); if (p < .76) return color;
  float d = .24, q = 1. - d * d / (p + d - .76); color *= q / p;
  return mix(color, vec3(q), 1. - 1. / (.15 * (p - q) + 1.));
}`);

// hour, sun/moon colour and strength, sky and ground bounce and strength, haze, lamps
const DAY = [
  [0, 0x8ea6ff, 1.0, 0x6f86d6, 0x2c3458, 1.25, 0x1f2b4d, 1],
  [4.8, 0x8ea6ff, .9, 0x6f86d6, 0x2c3458, 1.25, 0x26335a, 1],
  [5.7, 0xffa27a, .3, 0x9c95cf, 0x54486a, 1.35, 0x8b83ab, .8],
  [6.8, 0xffb884, 3.6, 0xb9bce8, 0x8a7a70, 1.5, 0xf0c3a2, .25],
  [8.5, 0xffe2b8, 3.3, 0xcfe0ff, 0x9a9478, 1.5, 0xcfe4ea, 0],
  [12.5, 0xfff2dc, 3.3, 0xd2e4ff, 0xa39f80, 1.5, 0xbfe0ec, 0],
  [16, 0xffe0b0, 3.6, 0xcfdef8, 0xa3977a, 1.45, 0xd6e4de, 0],
  [17.8, 0xffb46a, 5.2, 0xc4bdea, 0x92806c, 1.85, 0xf3c795, .2],
  [18.9, 0xff8f5c, 4.0, 0xa79ade, 0x6a5a78, 1.8, 0xd99a8f, .75],
  [19.8, 0xa59ae8, .35, 0x7c84cf, 0x3c3c62, 1.35, 0x565f93, 1],
  [21, 0x8ea6ff, .9, 0x6f86d6, 0x2c3458, 1.25, 0x26335a, 1],
  [24, 0x8ea6ff, 1.0, 0x6f86d6, 0x2c3458, 1.25, 0x1f2b4d, 1],
];
const A = new THREE.Color(), B = new THREE.Color();
export class Daylight {
  constructor(scene) {
    this.sun = new THREE.DirectionalLight(0xffffff, 1); this.sun.castShadow = true;
    this.sun.shadow.mapSize.set(4096, 4096); this.sun.shadow.bias = -0.0004; this.sun.shadow.normalBias = 0.035;
    this.hemi = new THREE.HemisphereLight(0xffffff, 0xffffff, 1);
    this.scene = scene; scene.fog = new THREE.Fog(0xffffff, 50, 200); scene.background = scene.fog.color;
    scene.add(this.sun, this.sun.target, this.hemi);
    this.dir = new THREE.Vector3(); this.hour = null;
  }
  set(hour, rain) {
    let i = 1; while (DAY[i][0] < hour) i++;
    const p = DAY[i - 1], q = DAY[i], k = (hour - p[0]) / (q[0] - p[0]);
    const mix = (out, a) => out.copy(A.set(p[a])).lerp(B.set(q[a]), k), num = a => p[a] + (q[a] - p[a]) * k;
    const grey = rain ? .45 : 1;
    mix(this.sun.color, 1); this.sun.intensity = num(2) * grey;
    mix(this.hemi.color, 3); mix(this.hemi.groundColor, 4); this.hemi.intensity = num(5) * (rain ? 1.15 : 1);
    mix(this.scene.fog.color, 6); if (rain) this.scene.fog.color.lerp(A.set(num(7) > .5 ? 0x2b3550 : 0x9fb0b8), .6);
    U.uLamp.value = Math.max(num(7), rain ? .15 : 0);
    // An artist's sun: it always shines from the left of the default view, so
    // that one wall of a house is lit and its shadow falls beside it. It climbs
    // to noon and sets behind the village; the moon stands still.
    const day = hour > 5.6 && hour < 19.4, a = day ? (hour - 5.6) / 13.8 : .6, up = day ? .14 + .78 * Math.sin(a * Math.PI) : .95, round = (100 + 85 * a) * Math.PI / 180;
    this.dir.set(Math.cos(round) * Math.cos(up), Math.sin(up), Math.sin(round) * Math.cos(up));
    U.uSky.value.copy(this.scene.fog.color); U.uSunColor.value.copy(this.sun.color).multiplyScalar(this.sun.intensity / 3.7);
  }
  // Fit the shadow map to what the camera sees, in whole shadow texels so that
  // edges do not crawl while the camera moves.
  aim(target, radius) {
    const c = this.sun.shadow.camera;
    if (Math.abs(c.right - radius) > radius * .04) { Object.assign(c, { left: -radius, right: radius, top: radius, bottom: -radius, near: 1, far: 400 }); c.updateProjectionMatrix(); }
    const texel = 2 * c.right / 4096, z = this.dir, x = new THREE.Vector3(0, 1, 0).cross(z).normalize(), y = z.clone().cross(x);
    const snap = v => Math.round(target.dot(v) / texel) * texel;
    this.sun.target.position.set(0, 0, 0).addScaledVector(x, snap(x)).addScaledVector(y, snap(y)).addScaledVector(z, target.dot(z));
    this.sun.position.copy(this.sun.target.position).addScaledVector(z, 180);
  }
}
