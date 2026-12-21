// The current map can boot independently of the next village's artwork.
Object.defineProperty(art, 'ready', {value: loadAtlas()});

async function loadAtlas() {
  const response = await fetch('/art/atlas.json');
  if (!response.ok) throw new Error('Cannot load village atlas');
  const frames = await response.json();
  const sources = new Map();
  await Promise.all([...new Set(Object.values(frames).map(f => f.sheet))].map(async file => {
    const {source} = await PIXI.Assets.load('/art/' + file);
    source.scaleMode = 'nearest';
    sources.set(file, source);
  }));
  const textures = new Map();
  for (const [name, {sheet,x,y,w,h}] of Object.entries(frames)) {
    textures.set(name, new PIXI.Texture({
      source: sources.get(sheet), frame: new PIXI.Rectangle(x,y,w,h)
    }));
  }
  // Keep the manifest enumerable only over regular grid sheets.
  Object.defineProperty(art, 'sprite', {value(name) {
    if (!textures.has(name)) throw new RangeError('Unknown sprite: ' + name);
    return new PIXI.Sprite(textures.get(name));
  }});
}
