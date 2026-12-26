// Page-only decorations. Keep names in the overlay above the night wash.
const scenery = (() => {
  const names = new Map();
  let hover, shown;

  function clearNames() {
    for (const label of names.values()) label.destroy();
    names.clear();
    hover = shown = null;
  }

  function name(sprite, b) {
    const label = new PIXI.Text({text: nameOf(b), style: {
      fontFamily: 'sans-serif', fontWeight: 'bold', fontSize: 12,
      fill: '#fff6ce', stroke: {color: '#302339', width: 3}
    }});
    label.anchor.set(.5, 1);
    label.visible = false;
    label.kind = b.kind;
    label.scale.set(0);
    label.position.set(sprite.x, sprite.y - sprite.height);
    overlay.addChild(label);
    names.set(spot(b), label);
    sprite.on('pointerover', e => {
      if (e.pointerType !== 'touch') hover = label;
    });
    sprite.on('pointerout', () => {
      if (hover === label) hover = null;
    });
  }

  function showName(selected) {
    const next = hover || (selected && names.get(spot(selected)));
    if (shown && shown !== next) {
      shown.visible = false;
      shown.scale.set(0);
    }
    shown = next;
    if (!shown) return;
    shown.visible = true;
    shown.scale.set(1 / mapScale);
    shown.pivot.y = 5;
  }

  return {clearNames, name, showName};
})();
