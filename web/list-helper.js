// One way to refresh a list (GOAL.md "One way to refresh a list").
//
//   OEList.sync(container, items, { key, build, update, scrollEl })
//
// `container` is a <ul> (or any element whose children are the rows).
// Each item gets a stable key from `key(item)`; `build(item)` makes a
// row the first time its key appears, and `update(row, item)` patches
// only what is different on later refreshes. Rows that survive keep
// their node, so focus stays on the same row and the container keeps
// its scroll position while the world refreshes under it — no
// replaceChildren, no rebuild of the whole list. Rows whose key
// disappears are removed; new rows are built in place.
//
// `scrollEl` is the element that actually scrolls (the list itself
// when it scrolls, a wrapping panel when the wrapper scrolls). Focus
// is kept by the focused row's `id`, when it has one. Every panel
// that refreshes a list uses this helper for every such list.
window.OEList = {
  sync(container, items, opts) {
    if (!container || !opts || typeof opts.build !== 'function') return;
    const keyOf = opts.key || (item => item.key ?? item.id);
    const update = opts.update || (() => {});
    const scrollEl = opts.scrollEl || container;
    const keepScroll = scrollEl.scrollTop;
    const focused = document.activeElement;
    const focusId = focused && container.contains(focused) && focused.id ? focused.id : '';
    const byKey = new Map();
    for (const child of [...container.children]) {
      if (child.dataset && child.dataset.oeKey !== undefined) byKey.set(child.dataset.oeKey, child);
    }
    const keys = items.map((item, index) => String(keyOf(item, index)));
    const wanted = new Set(keys);
    for (const [k, row] of byKey) if (!wanted.has(k)) row.remove();
    let next = container.firstElementChild;
    for (let index = 0; index < items.length; index++) {
      const item = items[index];
      const k = keys[index];
      let row = byKey.get(k);
      if (!row) {
        row = opts.build(item);
        row.dataset.oeKey = k;
        byKey.set(k, row);
      }
      update(row, item);
      if (row === next) next = next.nextElementSibling;
      else container.insertBefore(row, next);
    }
    if (scrollEl.scrollTop !== keepScroll) scrollEl.scrollTop = keepScroll;
    if (focusId) {
      const row = document.getElementById(focusId);
      if (row && container.contains(row) && document.activeElement !== row) {
        // A wa-button row that was just built throws on focus()
        // until its shadow has rendered; retry on the next frame
        // if the focus was lost in the meantime.
        const retry = () => {
          if ((document.activeElement === document.body || document.activeElement === document.documentElement) && row.isConnected) {
            try { row.focus({ preventScroll: true }); } catch { /* not rendered yet */ }
          }
        };
        try { row.focus({ preventScroll: true }); } catch { requestAnimationFrame(retry); }
      }
    }
  },
};
