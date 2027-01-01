// Two small charts in one colour: a line over time, and columns.
import { html, useState, useRef } from './ui.js';
import { num } from './words.js';
const round = n => { const p = 10 ** Math.floor(Math.log10(Math.max(1, n))), k = n / p; return (k <= 1 ? 1 : k <= 2 ? 2 : k <= 4 ? 4 : k <= 5 ? 5 : k <= 8 ? 8 : 10) * p; };

// values[i] at place i; label(i) says when that was. Pointer or arrow keys read one off.
export function Trend({ values, label, unit, title }) {
  const [at, put] = useState(null), box = useRef(), n = values.length, top = round(Math.max(1, ...values)), x = i => n > 1 ? i / (n - 1) * 100 : 50, y = v => 100 - v / top * 100, i = at == null ? n - 1 : Math.min(at, n - 1);
  if (n < 2) return html`<p class="hint">There is nothing to draw yet.</p>`;
  const path = values.map((v, j) => `${j ? 'L' : 'M'}${x(j).toFixed(2)} ${y(v).toFixed(2)}`).join(''), point = e => { const r = box.current.getBoundingClientRect(); put(Math.max(0, Math.min(n - 1, Math.round((e.clientX - r.left) / r.width * (n - 1))))); };
  const key = e => { const d = { ArrowLeft: -1, ArrowRight: 1 }[e.key]; if (d) { e.preventDefault(); put(Math.max(0, Math.min(n - 1, i + d))); } };
  return html`<figure class="trend"><div class="plot" ref=${box} tabindex="0" role="img" aria-label=${`${title}: ${num(values[0])} ${unit} at ${label(0)}, ${num(values[n - 1])} at ${label(n - 1)}, at most ${num(Math.max(...values))}`} onPointerMove=${point} onPointerLeave=${() => put(null)} onKeyDown=${key} onBlur=${() => put(null)}>
    ${[0, .5, 1].map(k => html`<i class="grid" style=${{ bottom: k * 100 + '%' }}><span>${num(top * k)}</span></i>`)}<svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path class="under" d=${`${path}L100 100L0 100Z`} /><path class="line" d=${path} /></svg>
    ${at != null && html`<i class="cross" style=${{ left: x(i) + '%' }} />`}<i class="dot" style=${{ left: x(i) + '%', top: y(values[i]) + '%' }} />${at != null && html`<div class="tip" style=${{ left: x(i) + '%', transform: `translateX(${-x(i)}%)` }}><b>${num(values[i])}</b> ${unit}<br />${label(i)}</div>`}</div><figcaption><span>${label(0)}</span><span>${label(n - 1)}</span></figcaption></figure>`;
}
// items {label, up, down?, tip}. With `down` the second number hangs below the line.
export function Columns({ items, title, names }) {
  const most = Math.max(1, ...items.map(c => Math.max(c.up, c.down || 0))), two = items.some(c => c.down != null);
  return html`<figure class=${'columns' + (two ? ' two' : '')} role="group" aria-label=${title}>${names && html`<div class="ends" aria-hidden="true"><span>${names[0]}</span><span>${names[1]}</span></div>`}<div class="plot">${items.map((c, i) => html`<div key=${i} class="col" tabindex="0" role="img" aria-label=${c.tip} data-tip=${c.tip} data-side="up"><span class="up">${!two && c.up > 0 && items.length < 15 && html`<b>${num(c.up)}</b>`}<i style=${{ height: c.up / most * 100 + '%' }} /></span>${two && html`<span class="down"><i style=${{ height: c.down / most * 100 + '%' }} /></span>`}</div>`)}</div><div class="axis" aria-hidden="true">${items.map((c, i) => html`<span key=${i}>${c.label}</span>`)}</div></figure>`;
}
