// Web Awesome for the panels (see web/PANELS.md). One module script,
// loaded before the panel scripts: it registers the page's own icon
// library, then imports only the parts the panels use, from the
// vendored copy under /vendor/webawesome/ (tools/copy-webawesome.mjs).
// Nothing is fetched from another site: the default icon library
// would resolve names to a Font Awesome CDN, so it is replaced here
// with a handful of inline SVG data URIs drawn in the game's square,
// stroke style. The "system" library the components use internally
// (for example the drawer close button) is already baked into the
// vendored files as data URIs. Panel code opens a drawer by setting
// its `open` property — calling show() re-enters the component's own
// open-change watcher and closes it again.
import { registerIconLibrary } from '/vendor/webawesome/components/icon/library.js';

const svg = inner =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" stroke-linejoin="miter">${inner}</svg>`;
const ICONS = {
  'xmark': svg('<path d="M5 5 L19 19 M19 5 L5 19"/>'),
  'arrow-left': svg('<path d="M19 12 H5 M11 6 L5 12 L11 18"/>'),
  'arrow-down': svg('<path d="M12 5 V19 M6 13 L12 19 L18 13"/>'),
  'users': svg('<circle cx="9" cy="8" r="3.5"/><path d="M3.5 20 C3.5 16.5 6 15 9 15 C12 15 14.5 16.5 14.5 20"/><circle cx="17" cy="9" r="2.6"/><path d="M16.5 15.2 C19 15.6 20.5 17.2 20.5 20"/>'),
};
registerIconLibrary('default', {
  resolver: name => 'data:image/svg+xml;charset=utf-8,' +
    encodeURIComponent(ICONS[name] || ICONS['xmark']),
});

import '/vendor/webawesome/components/button/button.js';
import '/vendor/webawesome/components/drawer/drawer.js';
import '/vendor/webawesome/components/dialog/dialog.js';
import '/vendor/webawesome/components/tab-group/tab-group.js';
import '/vendor/webawesome/components/tab/tab.js';
import '/vendor/webawesome/components/tab-panel/tab-panel.js';
import '/vendor/webawesome/components/details/details.js';
import '/vendor/webawesome/components/card/card.js';
import '/vendor/webawesome/components/badge/badge.js';
import '/vendor/webawesome/components/divider/divider.js';
import '/vendor/webawesome/components/tooltip/tooltip.js';
import '/vendor/webawesome/components/callout/callout.js';
import '/vendor/webawesome/components/input/input.js';
import '/vendor/webawesome/components/icon/icon.js';
