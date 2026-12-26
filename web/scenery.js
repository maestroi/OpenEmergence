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

  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  const pool = [];
  let trees = [], last = -Infinity;

  function foliage(layer) {
    trees = layer.children.filter(o => o.label === 'tree');
  }

  // Step ambient pixels at 12 fps. Reuse a bounded number of sprites even
  // on a fully zoomed-out 128-square map.
  function animate(now, season, houses, water) {
    if (now - last < 80) return;
    last = now;
    const still = reduced.matches;
    const t = still ? 0 : now/1000;
    for (let i = 0; i < water.length; i++) {
      const phase = (t*.55 + i*.381966) % 1;
      water[i].texture = textures.get('ring' + Math.floor(phase*4));
      water[i].alpha = .25 + .65*Math.sin(Math.PI*phase);
    }

    let used = 0;
    function put(key, x, y, alpha = 1) {
      if (used >= 48 || x < 0 || y < 0 || x >= MAP_PX || y >= MAP_PX) return;
      if (!pool[used]) pool.push(overlay.addChildAt(new PIXI.Sprite(), 0));
      const sprite = pool[used++];
      sprite.visible = true;
      sprite.texture = textures.get(key);
      sprite.position.set(Math.round(x), Math.round(y));
      sprite.alpha = alpha;
    }

    const left = -app.stage.x/mapScale, top = -app.stage.y/mapScale;
    const right = left + width/mapScale, bottom = top + height/mapScale;
    function near({x, y}) {
      return x >= left-32 && y >= top && x <= right+32 && y <= bottom+64;
    }
    if (!still && !night.alpha) {
      const x = (t*23) % (MAP_PX+80) - 40;
      for (let i=0; i<3; i++) {
        const y = MAP_PX*.46 + 30*Math.sin(t*.3) + [0, -6, 8][i];
        put(Math.floor(t*5+i*.6)%2 ? 'up' : 'down', x-(i ? 12 : 0), y);
      }
    }
    if (!still && season === 'winter') {
      for (const {sprite} of houses.values()) {
        if (!near(sprite)) continue;
        const phase = (t*.36 + sprite.x*.013 + sprite.y*.023) % 1;
        put('wisp', sprite.x+7+phase*6, sprite.y-36-phase*14, .62*Math.sin(Math.PI*phase));
      }
    }
    if (!still && season === 'autumn') {
      for (const tree of trees) {
        if (used >= 48) break;
        if (!near(tree)) continue;
        const seed = variation(tree.x + tree.y*2048);
        if (seed%5) continue;
        const phase = (t*.21 + seed/4294967296) % 1;
        put(seed%2 ? 'leaf' : 'gold', tree.x+6*Math.sin(phase*10)+phase*10,
          tree.y-tree.height*.8*(1-phase), Math.min(1, 6*(1-phase)));
      }
    }
    for (let i=used; i<pool.length; i++) pool[i].visible = false;
  }

  return {animate, foliage, load, dress, lights, clearNames, name, showName};
})();
