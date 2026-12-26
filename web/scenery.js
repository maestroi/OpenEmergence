// Page-only decorations. Keep names in the overlay above the night wash.
const scenery = (() => {
  const textures = new Map();
  async function load() {
    const [{source}, atlas] = await Promise.all([
      PIXI.Assets.load('/art/scenery.png'),
      fetch('/art/scenery.json').then(r => r.json())
    ]);
    source.scaleMode = 'nearest';
    for (const [key, box] of Object.entries(atlas)) {
      textures.set(key, new PIXI.Texture({source, frame: new PIXI.Rectangle(...box)}));
    }
  }

  function dress(sprite, season, key, b) {
    if (key === 'house' || key === 'stone_house') {
      key += variation(b.y * 128 + b.x) % 4;
      if (season !== 'winter' && season !== 'autumn') season = '';
    }
    const texture = textures.get(season + '_' + key) || textures.get('_' + key);
    if (texture) sprite.texture = texture;
    return sprite;
  }

  function lights(s, houses, dark) {
    const home = new Set();
    if (dark) for (const v of s.villagers) {
      const b = v.home != null && s.buildings?.[v.home];
      if (b && v.x >= b.x && v.x < b.x+2 && v.y >= b.y && v.y < b.y+2 ||
          b?.doors?.includes(at(v))) home.add(spot(b));
    }
    for (const [key, house] of houses) {
      const lit = dark && (house.count > 0 || home.has(key));
      if (lit && !house.light) {
        const lamp = new PIXI.Sprite(textures.get('windows'));
        lamp.anchor.set(.5, 1);
        lamp.position.copyFrom(house.sprite.position);
        overlay.addChildAt(lamp, 0);
        house.light = lamp;
      }
      if (house.light) house.light.visible = lit;
    }
  }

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

  return {load, dress, lights, clearNames, name, showName};
})();
