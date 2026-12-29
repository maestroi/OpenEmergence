# Panels: the ready-made parts

The panels of the page are built from Web Awesome 3.16.0 (npm package
`@awesome.me/webawesome`, MIT licence) — plain web components, no build
step. Only the files the page uses are copied into
`web/vendor/webawesome/`, with the licence beside them, and the program
serves them like PixiJS. To copy them again from the package, run
`node tools/copy-webawesome.mjs` (it needs `npm` and the registry, or a
local `node_modules/@awesome.me/webawesome`). A new part needs one more
line in that script's `ENTRIES`, then a re-run; the script copies the
part's whole import chain, so nothing else has to be listed by hand.
The library's own guide for the parts that are used is in
`web/PANELS-guide/` (`SKILL.md` and `references/`), copied by the same
script — read the part's page there before using it.

Everything a panel needs is loaded once, in `web/index.html`, in this
order: the vendored default theme, then `web/wa-theme.css`, then
`web/wa.js` (a module script), then `web/list-helper.js`, then the
panel's own script. `wa.js` imports only the parts in the copy script's
list and registers the page's own icon library, so no icon or letter
ever comes from another site.

## Which part for what

| Part | Use it for |
| --- | --- |
| `wa-drawer` | A panel that comes up from below on a phone and stands at the side on a wide window. Open it by setting its `open` property, never by calling `show()` — calling it re-enters the part's own open-change watcher and closes the drawer again. Keep `hidden` in step so the rest of the page sees the same open/closed state, and set it again only on `wa-after-hide`. Set `placement` to `bottom` below 700 px, `end` above it — and keep it in step on `resize` while the drawer is open, re-showing the underlying dialog modal on a phone and plain on a wide window, or an open panel keeps the shape (and modal-ness) it opened with after the window crosses 700 px (see `web/families.js`). The drawer owns Escape and focus return, and on a phone its modal backdrop and light dismissal. On a wide window the dialog must be shown without a modal — `wa-drawer` always calls `showModal()`, which inerts the header behind a backdrop — so shim `showModal` to `show()` for that drawer only while the window is wide (see `web/families.js`), and give the dialog `position: fixed` (a non-modal dialog otherwise positions against the nearest positioned ancestor, not the viewport) and a `z-index` above the map canvas. When a step back must win over the drawer's own Escape handling, listen for `Escape` in the capture phase and `stopImmediatePropagation()` — both handlers sit on `document`, so `stopPropagation` alone does not stop the drawer's. |
| `wa-button` | Anything that can be pressed: rows, tree nodes, close buttons. Focus lands on the host, so ids and `activeElement` checks keep working; style the inside with `::part(button)`. Set `tabIndex: 0` on the host (the shadow button is tabbable too, but a host left at `-1` reads as untabbable). An overlay that is not a drawer (such as the family chooser) must move the focus into itself on opening and keep Tab cycling inside it while it is open, or Tab walks the whole page first — the chooser sits in `#mapwrap`, long before the panel in the tab order (see `web/person.js`). |
| `wa-badge` | A short label beside a row, such as `this family`. Slotted inside a `wa-button` it becomes a corner overlay, so put it beside the button inside the same row. |
| `wa-divider` | The line above a group heading, such as `Died out`. |
| `wa-icon` | Icons, by name from the page's own library (`xmark`, `arrow-left`, `arrow-down`, `users` in `wa.js`). Add a name there, never a URL. |
| `wa-tab-group` / `wa-tab` / `wa-tab-panel` | Tabs inside a panel, such as the Inspector's lists. |
| `wa-dialog` | A centred box that must stay on top, when a side panel is not what is wanted. |
| `wa-details` | A collapsible section, such as the header's `more` menu. |
| `wa-card` | A boxed block of content inside a panel. |
| `wa-callout` | A note that stands out from the text around it. |
| `wa-tooltip` | A short hint on hover or focus, not the only way to learn something. |
| `wa-input` | A text field. |

## The theme

`web/wa-theme.css` is the one theme for the whole page. It is loaded
after the vendored default theme, and because the default theme lives
in a cascade layer, these unlayered `:root` rules win over it — no
vendored file is ever edited. The game's own colours (set on `:root`
in `index.html`) become Web Awesome's surface, text and brand colours;
corners are square (`--wa-border-radius-scale: 0`); the letters are
the page's system stack, so no webfont is fetched. Buttons and form
controls take their height from `--wa-form-control-padding-block`:
1 em makes a standard button 3.2 em high (45 px at the page's 14 px
base), above the 44 px a phone needs, and 1.15 em on a phone lifts
it further. To change how a part looks, change a variable here, not a
rule in a panel's stylesheet.

## One way to refresh a list

`web/list-helper.js` exposes `window.OEList.sync(container, items,
opts)`. Each item gets a stable key from `key(item)`; `build(item)`
makes a row the first time its key appears, and `update(row, item)`
patches only what is different on later refreshes. Rows that survive
keep their node, so focus stays on the same row and the container
keeps its scroll position while the world refreshes under it. Pass
`scrollEl` when the wrapper scrolls, not the list itself. Every list
that is refreshed uses this helper for every such list — never
`replaceChildren` for a polled list.

## The villager's panel

`web/person.js` and `web/app.js` build the villager's panel (`#person`)
and the life story (`#life`) from the same parts, in place: every
pressable is a `wa-button` host keeping the id, class and `aria-*`
attributes it had as a plain button, so the rest of the page and the
checks find it as before (clicks bubble up from the shadow button).
The selected villager gets a stable header, action and needs, with
`wa-details` sections for the rest. The structure is built once per
selection. Live polls update the same text, meters and disclosure
hosts in place, so open sections, focus and scroll position persist.
The detail lists, life story, kin and family chooser use `OEList.sync`.
The bottom AI status uses a persistent `wa-details` host too, with
its short status in the summary and the usage table below it.

Escape in the panel goes back one step, in the capture phase: the
away card, then the family chooser, then the panel itself, returning
the focus to the villager row (or the Inspector button when the
selection came from the map). A drawer open on top of the panel
(Families from the family-name button, Discoveries) takes the first
Escape instead, and a story opened from a family tree leaves it to
`families.js`, which sends Escape back to the families list. The
panel's close button returns the focus the same way.

## An example that runs

`web/PANELS-example.html` is one drawer and one list, with the same
shape as `web/families.js` and sample data instead of `/api/families`.
Start `openemergence serve` and open `/PANELS-example.html`: the list
refreshes every two seconds, and the focused row and the scroll
position stay put. It shows the `open`-property rule, the placement
by window width, and a `build`/`update` pair.

## Adding a panel to the layout check

`checks/layout-check.sh` opens every panel at 1280x800 and 390x844
and measures what a person would call broken. A new panel is one more
block in `runSize`: open it, wait for it, `collect(name, width,
height, errStart)`, close it. The audit looks into shadow roots and
leaves out what is scrolled out of view. Any fault it finds that was
not there before must be fixed, or, if it is genuinely pre-existing,
written into `checks/layout-baseline.txt` as one line
(`size | panel | kind | element | detail`) — a line on the list that
is no longer true fails the check too.
