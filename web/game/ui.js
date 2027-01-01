// The small parts that every panel is made of.
import { html, useState, useEffect, useLayoutEffect, useRef } from '/vendor/preact/standalone.module.js';
import { ICONS } from './icons.js';
import { portrait, keyOf } from './portrait.js';
export { html, useState, useEffect, useLayoutEffect, useRef };

export const Icon = ({ name, label }) => html`<svg class="i" viewBox="0 0 256 256" fill="currentColor" role=${label ? 'img' : undefined} aria-label=${label} aria-hidden=${label ? undefined : 'true'} dangerouslySetInnerHTML=${{ __html: ICONS[name] || ICONS.unknown }} />`;

// Each family has a colour of its own, so that one is found again on a crest,
// round a face, in a tree and over the heads in the village.
const DYES = ['#a8452f', '#2f6c7c', '#b98424', '#5b7a2f', '#7a4a7c', '#c0683a', '#3d5f96', '#8a6a3c', '#2f7d63', '#a64a6a', '#6a6f2a', '#55606e'];
export const familyColor = id => id ? DYES[(id * 7) % DYES.length] : '#8b815f';
export const Crest = ({ id, name, size = '' }) => html`<span class=${'crest ' + size} style=${{ '--dye': familyColor(id) }} aria-hidden="true"><svg viewBox="0 0 40 46"><path d="M3 3h34v22c0 9-8 15-17 19C11 40 3 34 3 25Z" /><path class="rim" d="M6 6h28v19c0 7-6.500 12-14 15.600C12.500 37 6 32 6 25Z" /></svg><b>${(name || '?')[0]}</b></span>`;

export function Face({ v, size = '', gone = false }) {
  const key = keyOf(v), [src, put] = useState(null);
  useEffect(() => { let on = true; put(null); portrait(v).then(s => on && put(s)); return () => { on = false; }; }, [key]);
  return html`<span class=${`face ${size}${gone ? ' gone' : ''}`} style=${{ '--dye': familyColor(v.family_id ?? v.family) }} aria-hidden="true">${src ? html`<img src=${src} alt="" draggable=${false} />` : html`<b>${(v.name || '?')[0]}</b>`}</span>`;
}

export const Button = ({ icon, children, tip, side, kind = '', ...rest }) => html`<button type="button" class=${'btn ' + kind} data-tip=${tip} data-side=${side} aria-label=${children ? undefined : tip} ...${rest}>${icon && html`<${Icon} name=${icon} />`}${children}</button>`;

// A need or a share, 0..100. Low is told by words and colour, not by colour alone.
export function Meter({ icon, label, value, low = 30, text }) {
  const n = Math.max(0, Math.min(100, Math.round(value)));
  return html`<div class=${'meter' + (n < low ? ' low' : '')} role="meter" aria-label=${label} aria-valuenow=${n} aria-valuemin="0" aria-valuemax="100"><span class="name">${icon && html`<${Icon} name=${icon} />`}${label}</span><span class="track"><i style=${{ transform: `scaleX(${n / 100})` }}></i></span><span class="n">${text ?? n}</span></div>`;
}
export const Pips = ({ n, of }) => html`<span class="pips" role="img" aria-label=${`${n} of ${of}`}>${Array.from({ length: of }, (_, i) => html`<i class=${i < n ? 'on' : ''} />`)}</span>`;
export const Empty = ({ icon, children }) => html`<p class="empty">${icon && html`<${Icon} name=${icon} />`}<span>${children}</span></p>`;

export function Tabs({ tabs, at, go, kind = '' }) {
  const move = e => { const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]; if (!d) return; e.preventDefault(); const i = tabs.findIndex(t => t[0] === at), to = tabs[(i + d + tabs.length) % tabs.length][0], bar = e.currentTarget; go(to); requestAnimationFrame(() => bar.querySelector('[aria-selected=true]')?.focus()); };
  return html`<div class=${'tabs ' + kind} role="tablist" onKeyDown=${move}>${tabs.map(([id, text, icon]) => html`<button type="button" role="tab" key=${id} aria-selected=${id === at ? 'true' : 'false'} tabindex=${id === at ? 0 : -1} onClick=${() => go(id)}>${icon && html`<${Icon} name=${icon} />`}<span>${text}</span></button>`)}</div>`;
}

// A long list draws only the rows that can be seen: a village of thousands
// costs as much as one of twenty. `row` is the height of one in rem.
export function LongList({ items, row, render, cols = 1, label }) {
  const box = useRef(), [view, put] = useState({ top: 0, h: 800, px: 16 });
  const read = () => { const e = box.current; if (!e) return; const px = parseFloat(getComputedStyle(document.documentElement).fontSize), h = row * px, next = { top: Math.floor(e.scrollTop / h), h: e.clientHeight, px }; put(o => o.top === next.top && o.h === next.h && o.px === px ? o : next); };
  useLayoutEffect(() => { read(); const o = new ResizeObserver(read); o.observe(box.current); return () => o.disconnect(); }, []);
  const h = row * view.px, first = Math.max(0, view.top - 4) * cols, last = Math.min(items.length, (view.top + Math.ceil(view.h / h) + 5) * cols);
  return html`<div class="long" ref=${box} onScroll=${read} role="list" aria-label=${label}><div style=${{ height: Math.ceil(items.length / cols) * row + 'rem', position: 'relative' }}><div class="window" style=${{ transform: `translateY(${first / cols * row}rem)`, gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))`, gridAutoRows: row + 'rem' }}>${items.slice(first, last).map(render)}</div></div></div>`;
}

// One page of the book.
export const Page = ({ title, intro, aside, children, kind = '' }) => html`<header class="page-head"><div><h2>${title}</h2>${intro && html`<p>${intro}</p>`}</div>${aside}</header><div class=${'page ' + kind}>${children}</div>`;
